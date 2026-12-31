package tlog

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func appendData(t *testing.T, path string, p []byte) {
	t.Helper()
	f, e := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if e != nil {
		t.Fatal(e)
	}
	if e := write(f, p); e != nil {
		t.Fatal(e)
	}
	if e := f.Close(); e != nil {
		t.Fatal(e)
	}
}

func TestResume(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "events.log")
	input, e := os.ReadFile("examples/quickstart/retry.log")
	if e != nil {
		t.Fatal(e)
	}
	rows := bytes.SplitAfter(input, []byte("\n"))
	if len(rows) != 6 {
		t.Fatal("fixture needs trailing LF")
	}
	p := bytes.Join(rows[:3], nil)
	q := bytes.Join(rows[3:5], nil)
	split := len(q) - len(rows[4])/2
	var got []byte
	for i, b := range [][]byte{p, nil, nil, q[:split], q[split:]} {
		appendData(t, path, b)
		var out bytes.Buffer
		u, e := (Session{dir, "test"}).Poll(t.Context(), &out, path, PollOptions{})
		n := []int64{3, 0, 0, 1, 1}[i]
		if e != nil || u.Metrics.Lines != n {
			t.Fatal(i, e, u)
		}
		if n == 0 && out.Len() != 0 {
			t.Fatal("idle output")
		}
		if n > 0 {
			_, body, ok := bytes.Cut(out.Bytes(), []byte("\n"))
			if !ok {
				t.Fatal("missing header")
			}
			got = append(got, body...)
		}
	}
	if !bytes.Equal(input, got) {
		t.Fatalf("changed: %q", got)
	}
	s := Session{dir, "test"}
	u, e := s.Status()
	if e != nil {
		t.Fatal(e)
	}
	var b bytes.Buffer
	if e = s.Show(t.Context(), &b, path, u.Generation, 5, 5); e != nil || !bytes.Equal(b.Bytes(), rows[4]) {
		t.Fatal(e)
	}
	if s.Show(t.Context(), &b, path, "old", 1, 1) != ErrGap {
		t.Fatal("accepted stale generation")
	}
}

type failedFlush struct{ bytes.Buffer }

func (f *failedFlush) Flush() error { return io.ErrClosedPipe }

func TestReplayAndReset(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app")
	s := Session{dir, "../../test"}
	appendData(t, path, []byte("first\nfirst\nnext\r"))
	bad := &failedFlush{}
	if _, e := s.Poll(t.Context(), bad, path, PollOptions{}); !errors.Is(e, io.ErrClosedPipe) {
		t.Fatal(e)
	}
	var b bytes.Buffer
	u, e := s.Poll(t.Context(), &b, path, PollOptions{})
	if e != nil || bad.String() != b.String() || u.Pending != 5 || u.Metrics.Lines != 2 {
		t.Fatal(u, b.String(), e)
	}
	appendData(t, path, []byte("\n\xee"))
	u, e = s.Poll(t.Context(), io.Discard, path, PollOptions{})
	if e != nil || u.Pending != 1 || u.Metrics.Lines != 1 {
		t.Fatal(u, e)
	}
	for _, n := range []int64{1, 0} {
		u, e = s.Poll(t.Context(), io.Discard, path, PollOptions{Final: true})
		if e != nil || u.Pending != 0 || u.Metrics.Lines != n {
			t.Fatal(u, e)
		}
	}
	appendData(t, path, []byte("x"))
	if _, e = s.Poll(t.Context(), io.Discard, path, PollOptions{}); !errors.Is(e, ErrGap) {
		t.Fatal(e)
	}
	if e = s.Reset(); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Status(); !os.IsNotExist(e) {
		t.Fatal(e)
	}
}
func TestContinuity(t *testing.T) {
	for _, kind := range []string{"truncate", "rotate", "rewrite", "remove", "strict", "corrupt", "busy"} {
		t.Run(kind, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "app")
			s := Session{dir, "test"}
			opt := PollOptions{Strict: kind == "strict"}
			orig := []byte(strings.Repeat("ok\n", 5000))
			appendData(t, path, orig)
			if _, e := s.Poll(t.Context(), io.Discard, path, opt); e != nil {
				t.Fatal(e)
			}
			want := ErrGap
			var err error
			switch kind {
			case "truncate":
				err = os.Truncate(path, 4)
			case "rotate":
				err = os.Rename(path, path+".old")
				appendData(t, path, orig)
			case "remove":
				err = os.Remove(path)
			case "rewrite", "strict":
				i := 0
				if opt.Strict {
					i = 7300
				}
				orig[i] = '!'
				err = os.WriteFile(path, orig, 0600)
			case "corrupt":
				err = os.WriteFile(filepath.Join(dir, digest([]byte("test"))+".json"), []byte("{}"), 0600)
				want = ErrState
			case "busy":
				_, l, e := s.lock()
				if e != nil {
					t.Fatal(e)
				}
				defer l.Close()
				want = ErrLock
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, e := s.Poll(t.Context(), io.Discard, path, opt); !errors.Is(e, want) {
				t.Fatal(e, want)
			}
		})
	}
}
func TestSuffixCost(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "big.log")
	s := Session{dir, "work"}
	appendData(t, path, bytes.Repeat([]byte("event=0\n"), 131072))
	if _, e := s.Poll(t.Context(), io.Discard, path, PollOptions{}); e != nil {
		t.Fatal(e)
	}
	u, e := s.Poll(t.Context(), io.Discard, path, PollOptions{})
	if e != nil || u.Read > 8192 {
		t.Fatal(u, e)
	}
	appendData(t, path, []byte("event=1\n"))
	u, e = s.Poll(t.Context(), io.Discard, path, PollOptions{})
	if e != nil || u.Read > 3*8192+16 || u.Metrics.Lines != 1 {
		t.Fatal(u, e)
	}
}
