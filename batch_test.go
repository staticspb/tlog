package tlog

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"
)

// Use the standard JSON encoder as an independent source, including group
// flattening and duplicate fields. Check across automatic and manual flushes.
func TestBatchStorage(t *testing.T) {
	var source, want, got bytes.Buffer
	h := NewHandler(&got)
	standard := slog.NewJSONHandler(&source, nil)
	first := int64(1)
	check := func() {
		t.Helper()
		if err := h.Flush(); err != nil {
			t.Fatal(err)
		}
		st, err := View(t.Context(), &want, &source, Options{FirstLine: first})
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(want.Bytes(), got.Bytes()) {
			t.Fatalf("batch mismatch from line %d", first)
		}
		first += st.Lines
		want.Reset()
		got.Reset()
	}
	for i := range 3500 {
		r := slog.NewRecord(time.Unix(int64(i), 0).UTC(), slog.LevelInfo, "response", 0)
		r.AddAttrs(slog.String("service", "orders"), slog.Int("id", i), slog.Int("id", -i))
		switch i / 500 {
		case 1:
			r.AddAttrs(slog.Group("peer", slog.String("tag", "東京 \"\\\""), slog.Bool("ok", i%17 != 0)))
		case 2:
			r.AddAttrs(slog.String("msg", strings.Repeat("a", 128)), slog.String("memo", strings.Repeat("b", i%129)))
		case 3:
			r.AddAttrs(slog.Group("", slog.String("k", "v")), slog.Group("n", slog.Group("inner", slog.Int("id", i))))
		case 4:
			r.AddAttrs(slog.Any("extra", nil), slog.String("region", "a,b"))
		case 5:
			r.AddAttrs(slog.String("value", strings.Repeat("u", 300)))
		}
		if err := standard.Handle(t.Context(), r); err != nil {
			t.Fatal(err)
		}
		if err := h.Handle(t.Context(), r); err != nil {
			t.Fatal(err)
		}
		if i == 0 || i == 1700 || i == 2987 {
			check()
		}
	}
	check()
	if first != 3501 || h.Close() != nil || h.sink.arena != nil || h.sink.rows != nil {
		t.Fatal("batch lifetime")
	}
}

func TestScalarSafety(t *testing.T) {
	for _, a := range []slog.Attr{
		slog.String("zone", "a\u202eb"),
		slog.Group("peer", slog.String("zone", "a\u202eb")),
	} {
		var out bytes.Buffer
		h := NewHandler(&out)
		r := slog.NewRecord(time.Time{}, slog.LevelInfo, "test", 0)
		r.AddAttrs(a)
		if h.Handle(t.Context(), r) != nil || h.Close() != nil || !strings.HasPrefix(out.String(), "@t escaped L1 ") || strings.Contains(out.String(), "\u202e") {
			t.Fatal("unsafe generated text")
		}
	}
}

func TestScalarLimits(t *testing.T) {
	h := NewHandler(io.Discard)
	for _, n := range []int{12, 13, 63, 65} {
		for i := range 10 {
			r := slog.NewRecord(time.Unix(int64(i), 0), slog.LevelInfo, "test", 0)
			for k := range n {
				r.AddAttrs(slog.Int(fmt.Sprint(k), i+k))
			}
			if err := h.Handle(t.Context(), r); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := h.Close(); err != nil {
		t.Fatal(err)
	}
}
