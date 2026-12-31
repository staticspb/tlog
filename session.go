package tlog

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Session identifies one cursor in a caller-controlled private directory.
type Session struct{ Dir, Name string }

type PollOptions struct {
	View   Options
	Final  bool
	Strict bool
}

// Update identifies the delivered interval. Occurrences use Generation and
// one-based physical line numbers. Offsets identify a half-open byte interval.
type Update struct {
	Version    int    `json:"version"`
	Status     string `json:"status"`
	Generation string `json:"generation"`
	From       int64  `json:"from_byte"`
	To         int64  `json:"to_byte"`
	First      int64  `json:"first_line"`
	Pending    int64  `json:"pending_bytes"`
	Read       int64  `json:"source_bytes_read"`
	Metrics    Stats  `json:"metrics"`
}

type checkpoint struct {
	Version                       int
	Path, Generation, Fingerprint string
	Offset, Seen, Lines           int64
	Strict, Final                 bool
}

var (
	ErrGap   = errors.New("log continuity lost")
	ErrState = errors.New("invalid cursor state")
	ErrLock  = errors.New("cursor busy or inaccessible")
)

func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func (s Session) lock() (string, *os.File, error) {
	if s.Name == "" || s.Dir == "" || len(s.Name) > 256 {
		return "", nil, ErrState
	}
	if e := os.MkdirAll(s.Dir, 0700); e != nil {
		return "", nil, e
	}
	base := filepath.Join(s.Dir, digest([]byte(s.Name)))
	l, e := lockFile(base + ".lock")
	if e != nil {
		return "", nil, ErrLock
	}
	return base + ".json", l, nil
}

func load(path string) (checkpoint, error) {
	var c checkpoint
	f, e := os.Open(path)
	if e != nil {
		return c, e
	}
	defer f.Close()
	p, e := io.ReadAll(io.LimitReader(f, 4097))
	if e != nil {
		return c, e
	}
	var env struct {
		Data json.RawMessage
		Sum  string
	}
	if len(p) > 4096 || json.Unmarshal(p, &env) != nil || digest(env.Data) != env.Sum || json.Unmarshal(env.Data, &c) != nil ||
		c.Version != 1 || c.Offset < 0 || c.Seen < c.Offset || c.Seen-c.Offset > MaxLine || c.Lines < 0 || c.Lines > c.Offset || len(c.Generation) != 16 || len(c.Path) != 64 || len(c.Fingerprint) != 64 {
		return checkpoint{}, ErrState
	}
	return c, nil
}

func save(path string, c checkpoint) error {
	p, e := json.Marshal(c)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".cursor-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	e = json.NewEncoder(f).Encode(struct {
		Data json.RawMessage
		Sum  string
	}{p, digest(p)})
	if e == nil {
		e = f.Sync()
	}
	if closeErr := f.Close(); e == nil {
		e = closeErr
	}
	if e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}

// Reset removes the checkpoint. The next poll starts at byte zero.
func (s Session) Reset() error {
	path, l, e := s.lock()
	if e != nil {
		return e
	}
	defer l.Close()
	if e := os.Remove(path); !os.IsNotExist(e) {
		return e
	}
	return nil
}

// Status returns the saved position without opening the log.
func (s Session) Status() (Update, error) {
	path, l, e := s.lock()
	if e != nil {
		return Update{}, e
	}
	defer l.Close()
	c, e := load(path)
	if e != nil {
		return Update{}, e
	}
	u := Update{Version: 1, Status: "saved", Generation: c.Generation, First: c.Lines + 1, From: c.Offset, To: c.Offset, Pending: c.Seen - c.Offset}
	if c.Final {
		u.Status = "final"
	}
	return u, nil
}

type source struct {
	f *os.File
	n int64
}

// Show limits evidence to a previously delivered span of the named generation.
func (s Session) Show(ctx context.Context, w io.Writer, path, generation string, first, last int64) error {
	cp, l, e := s.lock()
	if e != nil {
		return e
	}
	defer l.Close()
	c, e := load(cp)
	if e != nil {
		return e
	}
	if generation != c.Generation || last > c.Lines {
		return ErrGap
	}
	abs, e := filepath.Abs(path)
	if e != nil {
		return e
	}
	if digest([]byte(abs)) != c.Path {
		return ErrGap
	}
	f, e := os.Open(abs)
	if e != nil {
		return e
	}
	defer f.Close()
	id, e := fileID(f)
	if e != nil {
		return e
	}
	if digest([]byte(abs + "\x00" + id))[:16] != generation {
		return ErrGap
	}
	src := source{f: f}
	mark, e := src.fingerprint(ctx, c.Seen, c.Strict)
	if e != nil || mark != c.Fingerprint {
		return ErrGap
	}
	return Show(w, io.NewSectionReader(f, 0, c.Offset), first, last)
}

func (r *source) ReadAt(p []byte, off int64) (int, error) {
	n, e := r.f.ReadAt(p, off)
	r.n += int64(n)
	return n, e
}

func (r *source) fingerprint(ctx context.Context, n int64, strict bool) (string, error) {
	h := sha256.New()
	span := func(start, size int64) error {
		for size > 0 {
			if e := ctx.Err(); e != nil {
				return e
			}
			k := min(size, 1<<20)
			if _, e := io.CopyN(h, io.NewSectionReader(r, start, k), k); e != nil {
				return e
			}
			size -= k
			start += k
		}
		return nil
	}
	if !strict && n > 8192 {
		if e := span(0, 4096); e != nil {
			return "", e
		}
		if e := span(n-4096, 4096); e != nil {
			return "", e
		}
	} else if e := span(0, n); e != nil {
		return "", e
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// Find the final LF in the newly observed suffix. Re-read a pending fragment
// only once a line closes. No checkpoint stores log contents.
func (r *source) cut(prev checkpoint, end int64) (int64, error) {
	if end == prev.Seen {
		return prev.Offset, nil
	}
	buf := make([]byte, min(4096, end-prev.Seen))
	lo := max(prev.Seen, end-MaxLine)
	for pos := end; pos > lo; {
		n := min(int64(len(buf)), pos-lo)
		pos -= n
		if _, e := r.ReadAt(buf[:n], pos); e != nil {
			return 0, e
		}
		if i := bytes.LastIndexByte(buf[:n], '\n'); i >= 0 {
			return pos + int64(i) + 1, nil
		}
	}
	if end-prev.Offset > MaxLine {
		return 0, ErrLimit
	}
	return prev.Offset, nil
}

// Poll snapshots the file size, renders new complete lines and only then
// advances the checkpoint. On failure ignore partial output and retry.
// The caller acknowledges delivery through Write and, if available, Flush.
func (s Session) Poll(ctx context.Context, w io.Writer, path string, opt PollOptions) (u Update, err error) {
	u.Version = 1
	cp, l, e := s.lock()
	if e != nil {
		return u, e
	}
	defer l.Close()
	abs, e := filepath.Abs(path)
	if e != nil {
		return u, e
	}
	c, e := load(cp)
	fresh := os.IsNotExist(e)
	if !fresh && e != nil {
		return u, e
	}
	f, e := os.Open(abs)
	if e != nil {
		if !fresh && os.IsNotExist(e) {
			return u, fmt.Errorf("%w: missing source", ErrGap)
		}
		return u, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		return u, e
	}
	if !st.Mode().IsRegular() {
		return u, errors.New("session requires a regular file")
	}
	id, e := fileID(f)
	if e != nil {
		return u, e
	}
	gen := digest([]byte(abs + "\x00" + id))[:16]
	end := st.Size()
	src := &source{f: f}
	defer func() { u.Read = src.n }()
	if fresh {
		c = checkpoint{Version: 1, Path: digest([]byte(abs)), Generation: gen, Strict: opt.Strict}
	} else {
		switch {
		case c.Path != digest([]byte(abs)):
			return u, fmt.Errorf("%w: different source", ErrGap)
		case c.Strict != opt.Strict:
			return u, fmt.Errorf("%w: incompatible verification mode", ErrState)
		case c.Generation != gen:
			return u, fmt.Errorf("%w: replaced or rotated", ErrGap)
		case end < c.Seen:
			return u, fmt.Errorf("%w: truncated", ErrGap)
		case c.Final && end > c.Seen:
			return u, fmt.Errorf("%w: append after finalization", ErrGap)
		}
		old, e := src.fingerprint(ctx, c.Seen, c.Strict)
		if e != nil {
			return u, e
		}
		if old != c.Fingerprint {
			return u, fmt.Errorf("%w: changed history", ErrGap)
		}
	}
	u.Generation = gen
	u.First = c.Lines + 1
	u.From = c.Offset
	u.To = c.Offset
	u.Pending = end - c.Offset
	u.Status = "unchanged"
	if !fresh && end == c.Seen && (!opt.Final || c.Final) {
		if c.Final {
			u.Status = "final"
		}
		return u, nil
	}
	cut := end
	if !opt.Final {
		cut, e = src.cut(c, end)
		if e != nil {
			return u, e
		}
	}
	mark, e := src.fingerprint(ctx, end, c.Strict)
	if e != nil {
		return u, e
	}
	if cut > c.Offset {
		u.Status = "appended"
		if fresh {
			u.Status = "initial"
		}
		opt.View.FirstLine = u.First
		header := fmt.Sprintf("@t delta %s L%d bytes [%d,%d)\n", gen, u.First, c.Offset, cut)
		if e := write(w, []byte(header)); e != nil {
			return u, e
		}
		u.Metrics, e = View(ctx, w, io.NewSectionReader(src, c.Offset, cut-c.Offset), opt.View)
		if e != nil {
			return u, e
		}
		if u.Metrics.In != cut-c.Offset {
			return u, ErrGap
		}
		if flusher, ok := w.(interface{ Flush() error }); ok {
			if e := flusher.Flush(); e != nil {
				return u, e
			}
		}
	} else if end > cut {
		u.Status = "pending"
	}
	after, e := src.fingerprint(ctx, end, c.Strict)
	if e != nil {
		return u, e
	}
	current, e := os.Stat(abs)
	if e != nil || !os.SameFile(st, current) || current.Size() < end || mark != after {
		return u, ErrGap
	}
	if e := ctx.Err(); e != nil {
		return u, e
	}
	c.Offset = cut
	c.Seen = end
	c.Lines += u.Metrics.Lines
	c.Fingerprint = mark
	c.Final = opt.Final
	u.To = cut
	u.Pending = end - cut
	if opt.Final {
		u.Status = "final"
	}
	return u, save(cp, c)
}
