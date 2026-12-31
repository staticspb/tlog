package tlog

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math/rand"
	"strings"
	"testing"
	"testing/iotest"
)

func archive(t *testing.T, p []byte) []byte {
	t.Helper()
	var b bytes.Buffer
	if e := Pack(t.Context(), &b, bytes.NewReader(p)); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}

func roundTrip(t *testing.T, p []byte) {
	t.Helper()
	var b bytes.Buffer
	a := archive(t, p)
	if e := Unpack(t.Context(), &b, bytes.NewReader(a), int64(len(p))); e != nil || !bytes.Equal(b.Bytes(), p) {
		t.Fatalf("round trip %d: %v", len(p), e)
	}
}
func TestArchive(t *testing.T) {
	p := make([]byte, 3*blockSize+77)
	rand.New(rand.NewSource(1)).Read(p)
	for _, input := range [][]byte{nil, {0, 255, 13, 10, 1}, p, bytes.Repeat([]byte("a"), blockSize*4), []byte("ɛ\r\nα\n🚦")} {
		roundTrip(t, input)
	}
	for _, input := range [][]byte{p[:12], bytes.Repeat([]byte("ABC"), 600)} {
		a := archive(t, input)
		for i := 0; i < len(a); i++ {
			if e := Unpack(t.Context(), io.Discard, bytes.NewReader(a[:i]), DefaultLimit); e == nil {
				t.Fatalf("accepted truncation %d", i)
			}
		}
		if Unpack(t.Context(), io.Discard, bytes.NewReader(append(a, 1)), DefaultLimit) == nil {
			t.Fatal("trailing bytes")
		}
		if !errors.Is(Unpack(t.Context(), io.Discard, bytes.NewReader(a), 1), ErrLimit) {
			t.Fatal("limit ignored")
		}
		a[len(magic)+9] ^= 1
		if Unpack(t.Context(), io.Discard, bytes.NewReader(a), DefaultLimit) == nil {
			t.Fatal("checksum")
		}
	}
}

func FuzzArchive(f *testing.F) {
	f.Add([]byte("A\r\nB\x00\xff"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) > 2*blockSize {
			t.Skip()
		}
		roundTrip(t, b)
		_ = Unpack(t.Context(), io.Discard, bytes.NewReader(b), 2*blockSize)
	})
}

func TestView(t *testing.T) {
	entry := "INFO worker heartbeat queue=orders\n"
	data := strings.Repeat(entry, 8) + "ERROR req=A status=504\nINFO req=A status=200\n"
	want := "@t repeat L1-8 x8 " + entry + "ERROR req=A status=504\nINFO req=A status=200\n"
	for _, reader := range []io.Reader{strings.NewReader(data), iotest.OneByteReader(strings.NewReader(data))} {
		var b bytes.Buffer
		s, e := View(t.Context(), &b, reader, Options{})
		if e != nil || s.Runs != 1 || s.Lines != 10 || b.String() != want {
			t.Fatal(s, e, b.String())
		}
	}
	var b bytes.Buffer
	_, e := View(t.Context(), &b, strings.NewReader(data), Options{Count: func(string) (int, error) { return 7, nil }})
	if e != nil || b.String() != data {
		t.Fatal("tie must select original")
	}
}
func TestValues(t *testing.T) {
	obj := `{"a":1.00,"a":null,"b": [true,{"x":"a,b"}],"c":"","d":"1.00","e":"\\"}`
	k, v := splitObject([]byte(obj))
	if string(k) != `["a","a","b","c","d","e"]` || string(v) != `[1.00,null,[true,{"x":"a,b"}],"","1.00","\\"]` {
		t.Fatal(string(k), string(v))
	}
	var b bytes.Buffer
	s, e := View(t.Context(), &b, strings.NewReader("@t rows L3\n\xff\x1b\n{\"broken\":\n"), Options{})
	if e != nil || s.Escaped != 2 || strings.Contains(b.String(), "\x1b") || !strings.HasSuffix(b.String(), "{\"broken\":\n") {
		t.Fatal(s, e, b.String())
	}
}
func TestBounds(t *testing.T) {
	for _, n := range []int{1, blockSize - 1, blockSize, blockSize + 1, MaxLine} {
		line := strings.Repeat("x", n)
		var b bytes.Buffer
		s, e := View(t.Context(), &b, strings.NewReader(line), Options{})
		if e != nil || s.Lines != 1 || b.String() != line {
			t.Fatal(n, s, e)
		}
	}
	if _, e := View(t.Context(), io.Discard, strings.NewReader(strings.Repeat("x", MaxLine+1)), Options{}); !errors.Is(e, ErrLimit) {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, e := View(ctx, io.Discard, strings.NewReader("data"), Options{}); e != context.Canceled {
		t.Fatal(e)
	}
}
