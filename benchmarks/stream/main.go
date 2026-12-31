// Command stream checks one complete real log through the public Go API.
// Reads local pinned input only. Reports counts and hashes, never log text.
package main

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/metrics"
	"time"

	"github.com/staticspb/tlog"
)

const archiveDigest = "0c11428f9046d7839d80eb1fab0a4a6eb8a97f2184ef708900dab5534aae53d6"
const sourceDigest = "97630f3675bb3e75e33e757444ba46154fc619eb468a7d8739da01f0882b2c91"
const step = 16 << 20

type sampled struct {
	io.Reader
	bytes, next, peak, samples uint64
}

func (s *sampled) Read(p []byte) (int, error) {
	n, err := s.Reader.Read(p)
	s.bytes += uint64(n)
	if s.bytes >= s.next {
		s.next += step
		values := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
		metrics.Read(values)
		s.peak = max(s.peak, values[0].Value.Uint64())
		s.samples++
	}
	return n, err
}

func run(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, f); err != nil {
		return err
	}
	if hex.EncodeToString(hash.Sum(nil)) != archiveDigest {
		return errors.New("unexpected archive digest")
	}
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	z, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer z.Close()
	t := tar.NewReader(z)
	for {
		h, err := t.Next()
		if err != nil {
			return err
		}
		if h.Name != "elasticsearch/elasticsearch.log" || !h.FileInfo().Mode().IsRegular() {
			continue
		}
		hash.Reset()
		r := &sampled{Reader: io.TeeReader(t, hash), next: step}
		out := sha256.New()
		start := time.Now()
		stats, err := tlog.View(context.Background(), out, r, tlog.Options{})
		elapsed := time.Since(start)
		if err != nil {
			return err
		}
		if stats.In != h.Size || stats.Lines != 14001234 || hex.EncodeToString(hash.Sum(nil)) != sourceDigest {
			return errors.New("incomplete or unexpected stream")
		}
		return json.NewEncoder(os.Stdout).Encode(map[string]any{
			"source_sha256": sourceDigest, "output_sha256": hex.EncodeToString(out.Sum(nil)),
			"target": runtime.GOOS + "/" + runtime.GOARCH, "go": runtime.Version(), "elapsed_ns": elapsed.Nanoseconds(),
			"sample_interval_bytes": step, "heap_samples": r.samples, "max_sampled_heap_object_bytes": r.peak,
			"stats": stats,
		})
	}
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Usage: stream PATH_TO_ELASTICSEARCH_TAR_GZ")
		os.Exit(2)
	}
	if err := run(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
