package tlog

import (
	"bytes"
	"io"
	"os"
	"testing"
)

// Keep this benchmark compatible with the prior preview for paired runs.
func BenchmarkField(b *testing.B) { benchmarkFields(b, "auto") }
func BenchmarkBasic(b *testing.B) { benchmarkFields(b, "basic") }

func benchmarkFields(b *testing.B, strategy string) {
	for _, name := range []string{"services", "search", "syslog"} {
		fixture, err := os.ReadFile("examples/lab/" + name + ".log")
		if err != nil {
			b.Fatal(err)
		}
		data := bytes.Repeat(fixture, 32768/len(fixture))
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(data)))
			for b.Loop() {
				if _, err := View(b.Context(), io.Discard, bytes.NewReader(data), Options{Strategy: strategy}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
