package tlog

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"slices"
	"sync"
)

// Handler accepts typed slog records and batches them into the readable view.
// Its derived loggers share an ordered destination. Call Flush or Close to
// observe pending errors. Neither call closes the caller's writer.
type Handler struct {
	sink   *batchWriter
	groups []group
}

type field struct{ key, value []byte }
type group struct {
	name  string
	attrs []field
}
type batchWriter struct {
	mu     sync.Mutex
	dest   io.Writer
	rows   []record
	size   int
	lines  int64
	err    error
	closed bool
}

// NewHandler retains all levels. Wrap it with a level filter if needed.
func NewHandler(w io.Writer) *Handler {
	return &Handler{sink: &batchWriter{dest: w}, groups: []group{{}}}
}

func (h *Handler) Enabled(context.Context, slog.Level) bool { return true }

func (h *Handler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	if len(h.groups) > 64 || len(name) > MaxLine {
		h.sink.fail(ErrLimit)
		return h
	}
	return &Handler{h.sink, append(slices.Clip(h.groups), group{name: name})}
}

func (h *Handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if len(attrs) == 0 {
		return h
	}
	fields, e := encodeAttrs(nil, attrs, 0)
	if e != nil {
		h.sink.fail(e)
		return h
	}
	g := slices.Clone(h.groups)
	last := &g[len(g)-1]
	last.attrs = append(slices.Clip(last.attrs), fields...)
	if fieldSize(last.attrs) > MaxLine {
		h.sink.fail(ErrLimit)
		return h
	}
	return &Handler{h.sink, g}
}

func fieldSize(a []field) int {
	n := 2
	for _, f := range a {
		n += len(f.key) + len(f.value) + 2
	}
	return n
}

func encodeAttrs(dst []field, a []slog.Attr, depth int) ([]field, error) {
	size := fieldSize(dst)
	if depth > 64 {
		return nil, ErrLimit
	}
	for _, attr := range a {
		val := attr.Value.Resolve()
		if attr.Key == "" && val.Equal(slog.Value{}) {
			continue
		}
		var p []byte
		var err error
		if val.Kind() == slog.KindGroup {
			sub, e := encodeAttrs(nil, val.Group(), depth+1)
			if e != nil {
				return nil, e
			}
			if len(sub) == 0 {
				continue
			}
			if attr.Key == "" {
				size += fieldSize(sub) - 2
				if size > MaxLine || len(dst)+len(sub) > 65536 {
					return nil, ErrLimit
				}
				dst = append(dst, sub...)
				continue
			}
			if fieldSize(sub) > MaxLine {
				return nil, ErrLimit
			}
			p = object(sub)
		} else {
			x := val.Any()
			if e, ok := x.(error); ok {
				if _, custom := x.(json.Marshaler); !custom {
					x = e.Error()
				}
			}
			p, err = json.Marshal(x)
			if err != nil {
				return nil, errors.New("cannot serialize log attribute")
			}
		}
		key, _ := json.Marshal(attr.Key)
		size += len(key) + len(p) + 2
		if size > MaxLine || len(dst) >= 65536 {
			return nil, ErrLimit
		}
		dst = append(dst, field{key, p})
	}
	return dst, nil
}

func object(fields []field) []byte {
	p := make([]byte, 1, fieldSize(fields))
	p[0] = '{'
	for i, f := range fields {
		if i > 0 {
			p = append(p, ',')
		}
		p = append(p, f.key...)
		p = append(p, ':')
		p = append(p, f.value...)
	}
	return append(p, '}')
}

// Handle resolves values synchronously and creates columns directly from
// ordered attributes. It never reparses text or retains the original Record.
func (h *Handler) Handle(_ context.Context, r slog.Record) error {
	if len(h.groups) == 1 {
		if row, ok := flatRecord(r, h.groups[0].attrs); ok {
			return h.sink.push(row)
		}
	}
	var attrs []slog.Attr
	if !r.Time.IsZero() {
		attrs = append(attrs, slog.Time(slog.TimeKey, r.Time))
	}
	attrs = append(attrs, slog.String(slog.LevelKey, r.Level.String()), slog.String(slog.MessageKey, r.Message))
	fields, e := encodeAttrs(nil, attrs, 0)
	if e != nil {
		return h.sink.fail(e)
	}
	attrs = attrs[:0]
	r.Attrs(func(a slog.Attr) bool { attrs = append(attrs, a); return true })
	tail, e := encodeAttrs(nil, attrs, 0)
	if e != nil {
		return h.sink.fail(e)
	}
	for i := len(h.groups) - 1; i >= 0; i-- {
		group := h.groups[i]
		if len(group.attrs) > 0 {
			tail = append(slices.Clip(group.attrs), tail...)
		}
		if fieldSize(tail) > MaxLine {
			return h.sink.fail(ErrLimit)
		}
		if i > 0 && len(tail) > 0 {
			k, _ := json.Marshal(group.name)
			tail = []field{{k, object(tail)}}
		}
	}
	fields = append(fields, tail...)
	if fieldSize(fields) > MaxLine {
		return h.sink.fail(ErrLimit)
	}
	row := record{native: true, raw: append(object(fields), '\n'), keys: []byte{'['}, values: []byte{'['}}
	for i, f := range fields {
		if i > 0 {
			row.keys = append(row.keys, ',')
			row.values = append(row.values, ',')
		}
		row.keys = append(row.keys, f.key...)
		row.values = append(row.values, f.value...)
	}
	row.keys = append(row.keys, ']')
	row.values = append(row.values, ']')
	return h.sink.push(row)
}

func (b *batchWriter) fail(e error) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.err == nil {
		b.err = e
	}
	return b.err
}
func (b *batchWriter) push(r record) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return io.ErrClosedPipe
	}
	if b.err != nil {
		return b.err
	}
	if b.size+len(r.raw) > blockSize {
		if e := b.flush(); e != nil {
			return e
		}
	}
	b.rows = append(b.rows, r)
	b.size += len(r.raw)
	if b.size >= blockSize || len(b.rows) >= maxRows {
		return b.flush()
	}
	return nil
}

func (b *batchWriter) flush() error {
	if b.err != nil {
		return b.err
	}
	if len(b.rows) > 0 {
		_, b.err = renderRecords(b.dest, b.rows, Options{FirstLine: b.lines + 1})
		b.lines += int64(len(b.rows))
		clear(b.rows)
		b.rows = b.rows[:0]
		b.size = 0
	}
	if f, ok := b.dest.(interface{ Flush() error }); ok && b.err == nil {
		b.err = f.Flush()
	}
	return b.err
}

// Flush synchronously delivers buffered events. The first failure is sticky.
func (h *Handler) Flush() error {
	b := h.sink
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return b.err
	}
	return b.flush()
}

// Close drains the final block and rejects subsequent records.
func (h *Handler) Close() error {
	b := h.sink
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.closed {
		b.closed = true
		return b.flush()
	}
	return b.err
}
