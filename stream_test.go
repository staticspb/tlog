package tlog

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

func TestShowFinalBuffer(t *testing.T) {
	for _, size := range []int{4095, 4096, 4097, 8192, 1 << 20} {
		for _, end := range []string{"", "\n"} {
			line := strings.Repeat("x", size) + end
			var b bytes.Buffer
			if e := Show(&b, strings.NewReader("a\n"+line), 2, 2); e != nil || b.String() != line {
				t.Fatal(size, e)
			}
			if e := Show(io.Discard, strings.NewReader(line), 1, 2); e != io.ErrUnexpectedEOF {
				t.Fatal(size, e)
			}
		}
	}
}

func TestLiveBatch(t *testing.T) {
	in, feed := io.Pipe()
	read, out := io.Pipe()
	defer in.Close()
	defer read.Close()
	defer feed.Close()
	defer out.Close()
	done := make(chan error, 1)
	go func() { _, e := View(t.Context(), out, in, Options{BatchLines: 1}); out.CloseWithError(e); done <- e }()
	// A producer can wait for a response before writing the next event.
	for _, line := range []string{"start\n", "complete\r\n"} {
		if _, e := io.WriteString(feed, line); e != nil {
			t.Fatal(e)
		}
		data := make([]byte, len(line))
		result := make(chan error, 1)
		go func() { _, e := io.ReadFull(read, data); result <- e }()
		select {
		case err := <-result:
			if err != nil || string(data) != line {
				t.Fatal(err)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("blocked waiting for next line or EOF")
		}
	}
	feed.Close()
	if e := <-done; e != nil {
		t.Fatal(e)
	}
}

func TestBatchRange(t *testing.T) {
	for _, n := range []int{-1, 1025} {
		if _, e := View(t.Context(), io.Discard, strings.NewReader("x\n"), Options{BatchLines: n}); !errors.Is(e, ErrBatch) {
			t.Fatal(e)
		}
	}
	var b bytes.Buffer
	line := "INFO long repeated heartbeat\n"
	s, e := View(t.Context(), &b, strings.NewReader(strings.Repeat(line, 8)), Options{FirstLine: 10, BatchLines: 4})
	if e != nil || s.Runs != 2 || !strings.Contains(b.String(), "L10-13 x4") || !strings.Contains(b.String(), "L14-17 x4") {
		t.Fatal(s, e, b.String())
	}
}
