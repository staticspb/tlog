package tlog

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"testing"
	"time"
)

func BenchmarkEngine(b *testing.B) {
	data := bytes.Repeat([]byte("{\"service\":\"orders\",\"method\":\"GET\",\"status\":200,\"time\":100}\n{\"service\":\"orders\",\"method\":\"GET\",\"status\":504,\"time\":101}\n"), 2000)
	var packed bytes.Buffer
	if e := Pack(b.Context(), &packed, bytes.NewReader(data)); e != nil {
		b.Fatal(e)
	}
	for _, kind := range []string{"read", "raw", "rows", "auto", "pack", "unpack"} {
		b.Run(kind, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(data)))
			target := make([]byte, len(data))
			for b.Loop() {
				var e error
				r := bytes.NewReader(data)
				switch kind {
				case "read":
					_, e = io.ReadFull(r, target)
				case "pack":
					e = Pack(b.Context(), io.Discard, r)
				case "unpack":
					e = Unpack(b.Context(), io.Discard, bytes.NewReader(packed.Bytes()), DefaultLimit)
				default:
					_, e = View(b.Context(), io.Discard, r, Options{Strategy: kind})
				}
				if e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}

// One operation is a complete batch including handler creation and the
// final drain. Keep this separate from the historical single-write series.
func BenchmarkWriterBatch(b *testing.B) {
	var events [256]slog.Record
	for i := range events {
		events[i] = slog.NewRecord(time.Unix(0, int64(i)*1e6).UTC(), slog.LevelInfo, "response", 0)
		events[i].AddAttrs(slog.String("service", "orders"), slog.Int("request_id", i), slog.Int("status", 200))
	}
	for _, name := range []string{"json", "direct"} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			ctx := b.Context()
			for b.Loop() {
				var h slog.Handler
				var direct *Handler
				if name == "json" {
					h = slog.NewJSONHandler(io.Discard, nil)
				} else {
					direct = NewHandler(io.Discard)
					h = direct
				}
				for _, r := range events {
					if err := h.Handle(ctx, r); err != nil {
						b.Fatal(err)
					}
				}
				if direct != nil {
					if err := direct.Close(); err != nil {
						b.Fatal(err)
					}
				}
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(len(events)), "ns/event")
		})
	}
}

func BenchmarkTerminal(b *testing.B) {
	var input bytes.Buffer
	for i := range 1024 {
		fmt.Fprintf(&input, "\x1b[32mjob=%d\x1b[0m progress=%d%%\rphase=build\r\n", i, i%101)
	}
	for _, strategy := range []string{"raw", "ansi", "auto"} {
		b.Run(strategy, func(b *testing.B) {
			b.SetBytes(int64(input.Len()))
			b.ReportAllocs()
			for b.Loop() {
				if _, err := View(b.Context(), io.Discard, bytes.NewReader(input.Bytes()), Options{Strategy: strategy}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
