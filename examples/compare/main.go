// Command compare emits the same typed records through three logging paths.
// The optional timing mode includes handler creation and final delivery.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"runtime"
	"time"

	"github.com/staticspb/tlog"
)

func workload(name string) []slog.Record {
	n, ok := map[string]int{"single": 1, "short": 10, "orders": 1000, "nested": 128, "immediate": 1000}[name]
	if !ok {
		log.Fatal("unknown case")
	}
	events := make([]slog.Record, n)
	start := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	for i := range events {
		id := i + 1
		status := 200
		if id%100 == 7 {
			status = 504
		}
		r := slog.NewRecord(start.Add(time.Duration(id)*time.Millisecond), slog.LevelInfo, "response", 0)
		r.AddAttrs(slog.String("service", "orders"), slog.Int("request_id", id), slog.Int("status", status))
		if name == "nested" {
			r.AddAttrs(slog.Group("peer", slog.String("region", "東京"), slog.String("route", "/carts/\"active\""), slog.Bool("retry", status == 504)))
		}
		events[i] = r
	}
	return events
}

func deliver(dst io.Writer, events []slog.Record, path string, immediate bool) error {
	ctx := context.Background()
	var buf bytes.Buffer
	var direct *tlog.Handler
	var handler slog.Handler
	switch path {
	case "json":
		handler = slog.NewJSONHandler(dst, nil)
	case "staged":
		handler = slog.NewJSONHandler(&buf, nil)
	case "direct":
		direct = tlog.NewHandler(dst)
		handler = direct
	default:
		return fmt.Errorf("unknown path %q", path)
	}
	flush := func(first int64) error {
		switch path {
		case "staged":
			_, err := tlog.View(ctx, dst, &buf, tlog.Options{FirstLine: first})
			return err
		case "direct":
			return direct.Flush()
		}
		return nil
	}
	for i, r := range events {
		if err := handler.Handle(ctx, r); err != nil {
			return err
		}
		if immediate {
			if err := flush(int64(i + 1)); err != nil {
				return err
			}
		}
	}
	if direct != nil {
		return direct.Close()
	}
	if path == "staged" && !immediate {
		return flush(1)
	}
	return nil
}

func main() {
	name := flag.String("case", "short", "single, short, orders, nested or immediate")
	path := flag.String("path", "direct", "json, staged or direct")
	repeat := flag.Int("measure", 0, "time this many complete deliveries instead of printing logs")
	flag.Parse()
	if *repeat < 0 || flag.NArg() != 0 {
		log.Fatal("invalid options")
	}
	events := workload(*name)
	run := func(w io.Writer) {
		if err := deliver(w, events, *path, *name == "immediate"); err != nil {
			log.Fatal(err)
		}
	}
	if *repeat == 0 {
		run(os.Stdout)
		return
	}
	runtime.GOMAXPROCS(1)
	run(io.Discard)
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	start := time.Now()
	for range *repeat {
		run(io.Discard)
	}
	elapsed := time.Since(start)
	runtime.ReadMemStats(&b)
	if err := json.NewEncoder(os.Stdout).Encode(map[string]any{
		"ns": elapsed.Nanoseconds(), "bytes": b.TotalAlloc - a.TotalAlloc, "allocs": b.Mallocs - a.Mallocs,
		"events": len(events) * (*repeat), "go": runtime.Version(), "target": runtime.GOOS + "/" + runtime.GOARCH,
	}); err != nil {
		log.Fatal(err)
	}
}
