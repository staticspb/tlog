package tlog

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"testing"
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

func BenchmarkWriter(b *testing.B) {
	for _, name := range []string{"json", "direct"} {
		b.Run(name, func(b *testing.B) {
			h := NewHandler(io.Discard)
			logger := slog.New(h)
			if name == "json" {
				logger = slog.New(slog.NewJSONHandler(io.Discard, nil))
			}
			b.ReportAllocs()
			for b.Loop() {
				logger.LogAttrs(b.Context(), slog.LevelInfo, "response", slog.String("service", "orders"), slog.Int("status", 200))
			}
			if e := h.Close(); e != nil {
				b.Fatal(e)
			}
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
