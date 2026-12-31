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
	arena  []byte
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
		var scratch [512]byte
		if row, ok := flatRecord(r, h.groups[0].attrs, &scratch); ok {
			return h.sink.pushScalar(row)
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
	row := record{raw: append(object(fields), '\n'), keys: []byte{'['}, values: []byte{'['}}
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

// Copy the short-lived scalar scratch into reusable batch storage. Old
// backing arrays stay alive through the rows that reference them until flush.
// A normal block needs at most twice its raw size plus one byte per row.
func (b *batchWriter) pushScalar(r record) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := b.prepare(len(r.raw)); err != nil {
		return err
	}
	needed := len(r.raw) + len(r.keys) + len(r.values)
	if cap(b.arena)-len(b.arena) < needed {
		next := max(512, cap(b.arena)*4)
		if next > blockSize {
			next = 2*blockSize + maxRows
		}
		b.arena = make([]byte, 0, max(needed, next))
	}
	save := func(p []byte) []byte {
		start := len(b.arena)
		b.arena = append(b.arena, p...)
		return b.arena[start:len(b.arena):len(b.arena)]
	}
	return b.enqueue(record{raw: save(r.raw), keys: save(r.keys), values: save(r.values), cuts: r.cuts, ascii: r.ascii})
}

func (b *batchWriter) push(r record) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := b.prepare(len(r.raw)); err != nil {
		return err
	}
	return b.enqueue(r)
}

func (b *batchWriter) prepare(size int) error {
	if b.closed {
		return io.ErrClosedPipe
	}
	if b.err != nil {
		return b.err
	}
	if b.size+size > blockSize {
		return b.flush()
	}
	return nil
}

func (b *batchWriter) enqueue(r record) error {
	// Once a batch has some history, estimate the remaining number of
	// events from observed sizes instead of repeatedly copying the rows.
	if len(b.rows) == cap(b.rows) && len(b.rows) >= 32 {
		want := min(maxRows, blockSize*len(b.rows)/b.size+1)
		if want > len(b.rows) {
			b.rows = slices.Grow(b.rows, want-len(b.rows))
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
		if len(b.rows) == 1 && (b.rows[0].ascii || safe(body(b.rows[0].raw))) {
			b.err = write(b.dest, b.rows[0].raw)
		} else {
			_, b.err = renderRecords(b.dest, b.rows, Options{FirstLine: b.lines + 1})
		}
		b.lines += int64(len(b.rows))
		clear(b.rows)
		b.rows = b.rows[:0]
		if cap(b.arena) > 2*blockSize+maxRows {
			b.arena = nil
		} else {
			b.arena = b.arena[:0]
		}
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
		err := b.flush()
		b.arena, b.rows = nil, nil
		return err
	}
	return b.err
}
