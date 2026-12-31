package tlog

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"testing/slogtest"
	"time"
)

func TestHandler(t *testing.T) {
	var out bytes.Buffer
	h := NewHandler(&out)
	// Flush after each record to exercise slogtest's one-object-per-line reader.
	err := slogtest.TestHandler(unbuffered{h}, func() []map[string]any {
		var rows []map[string]any
		for _, p := range bytes.Split(bytes.TrimSpace(out.Bytes()), []byte("\n")) {
			var m map[string]any
			if e := json.Unmarshal(p, &m); e != nil {
				t.Fatal(e)
			}
			rows = append(rows, m)
		}
		return rows
	})
	if err != nil {
		t.Fatal(err)
	}
}

type unbuffered struct{ *Handler }

func (h unbuffered) WithGroup(k string) slog.Handler {
	return unbuffered{h.Handler.WithGroup(k).(*Handler)}
}
func (h unbuffered) WithAttrs(a []slog.Attr) slog.Handler {
	return unbuffered{h.Handler.WithAttrs(a).(*Handler)}
}
func (h unbuffered) Handle(c context.Context, r slog.Record) error {
	if err := h.Handler.Handle(c, r); err != nil {
		return err
	}
	return h.Flush()
}
func TestDirect(t *testing.T) {
	var out bytes.Buffer
	h := NewHandler(&out)
	r := slog.NewRecord(time.Time{}, slog.LevelWarn, "retry", 0)
	r.AddAttrs(slog.String("id", "1"), slog.Int("id", 1), slog.Any("empty", nil))
	if err := h.Handle(t.Context(), r); err != nil {
		t.Fatal(err)
	}
	if h.Flush() != nil || !strings.Contains(out.String(), `"id":"1","id":1,"empty":null`) {
		t.Fatal(out.String())
	}
	out.Reset()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) { defer wg.Done(); slog.New(h).With("tag", "x").WithGroup("request").Info("hello", "id", i) }(i)
	}
	wg.Wait()
	if h.Close() != nil || !strings.HasPrefix(out.String(), "@t rows L2-21") || strings.Count(out.String(), "\n") != 21 {
		t.Fatal(out.String())
	}
	if !errors.Is(h.Handle(t.Context(), r), io.ErrClosedPipe) {
		t.Fatal("write after close")
	}
}
func TestWriteErrors(t *testing.T) {
	h := NewHandler(&failedFlush{})
	slog.New(h).Info("queued")
	if h.Flush() != io.ErrClosedPipe || h.Close() != io.ErrClosedPipe {
		t.Fatal("lost flush error")
	}
	h = NewHandler(io.Discard)
	slog.New(h).Info("test", "bad", make(chan int))
	if h.Close() == nil {
		t.Fatal("unsupported value")
	}
}

func TestScalarPath(t *testing.T) {
	for _, msg := range []string{"a", "embedded \"quote\"", "<unsafe>", "日本語", strings.Repeat("x", 220)} {
		var b bytes.Buffer
		h := NewHandler(&b)
		entry := slog.NewRecord(time.Date(2026, 1, 2, 3, 4, 5, 6789, time.UTC), slog.LevelInfo, msg, 0)
		entry.AddAttrs(slog.Int("negative", -42), slog.Bool("flag", true), slog.String("id", "001"))
		if e := h.Handle(t.Context(), entry); e != nil {
			t.Fatal(e)
		}
		if e := h.Close(); e != nil {
			t.Fatal(e)
		}
		var decoded map[string]any
		if e := json.Unmarshal(b.Bytes(), &decoded); e != nil || decoded["msg"] != msg || decoded["id"] != "001" || decoded["flag"] != true || decoded["negative"] != float64(-42) {
			t.Fatalf("scalar event changed: %s", b.String())
		}
	}
}
