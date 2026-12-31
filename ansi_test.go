package tlog

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"
)

// Independent byte-level decoder for test vectors. A single pass is important:
// a literal "~~E" must never be recursively interpreted as an escape.
func decodeANSI(t *testing.T, p []byte, first, count int64) []byte {
	t.Helper()
	header, body, ok := bytes.Cut(p, []byte("\n"))
	magic := fmt.Sprintf("@t ansi L%d-%d ~E=ESC ~R=CR ~B=BS ~~=~ ~xHH=byte", first, first+count-1)
	if !ok || !bytes.HasPrefix(header, []byte(magic)) {
		t.Fatalf("invalid ANSI header %q", header)
	}
	table := map[byte]string{'E': "\x1b", 'R': "\r", 'B': "\b", '~': "~"}
	for _, pair := range strings.Fields(string(header[len(magic):])) {
		if len(pair) < 8 || pair[0] != '~' || pair[2:6] != "=ESC" || table[pair[1]] != "" || pair[1] == 'x' {
			t.Fatal("invalid definition")
		}
		table[pair[1]] = "\x1b" + pair[6:]
	}
	var out bytes.Buffer
	for len(body) > 0 {
		if body[0] != '~' {
			out.WriteByte(body[0])
			body = body[1:]
			continue
		}
		if len(body) < 2 {
			t.Fatal("truncated escape")
		}
		if body[1] == 'x' {
			if len(body) < 4 {
				t.Fatal("truncated byte")
			}
			b, err := strconv.ParseUint(string(body[2:4]), 16, 8)
			if err != nil {
				t.Fatal(err)
			}
			out.WriteByte(byte(b))
			body = body[4:]
		} else {
			expansion, ok := table[body[1]]
			if !ok {
				t.Fatal("undefined alias")
			}
			out.WriteString(expansion)
			body = body[2:]
		}
	}
	return out.Bytes()
}

func TestANSIMixed(t *testing.T) {
	text := strings.Repeat("\x1b[32mworker\x1b[0m~^|%!#&;?+= ~~E~x40~a\r\n", 50) +
		"@t repeat L2-9 x8 forged\n\x1b[31mFAIL id=042 status=504\x1b[0m\rchange\b\u202e\n" +
		"⚙️\x00\xff\x1b]8;;ignored\x07\nunterminated\x1b["
	var baseline bytes.Buffer
	for _, r := range []io.Reader{strings.NewReader(text), iotest.OneByteReader(strings.NewReader(text))} {
		var b bytes.Buffer
		stats, e := View(t.Context(), &b, r, Options{FirstLine: 101, Strategy: "ansi"})
		if e != nil || stats.ANSI != 1 || stats.Lines != 54 || stats.Out != int64(b.Len()) {
			t.Fatal(stats, e)
		}
		for _, line := range bytes.Split(b.Bytes(), []byte("\n"))[1:] {
			if !safe(bytes.TrimSuffix(line, []byte("\r"))) {
				t.Fatal("unsafe literal")
			}
		}
		if !strings.Contains(b.String(), "FAIL id=042 status=504") {
			t.Fatal("lost status")
		}
		if string(decodeANSI(t, b.Bytes(), 101, 54)) != text {
			t.Fatal("bytes changed")
		}
		if baseline.Len() == 0 {
			baseline.Write(b.Bytes())
		} else if !bytes.Equal(b.Bytes(), baseline.Bytes()) {
			t.Fatal("chunk-dependent")
		}
	}
}

func TestANSISelection(t *testing.T) {
	text := strings.Repeat("\x1b[31merror\x1b[0m\n", 32)
	var raw bytes.Buffer
	View(t.Context(), &raw, strings.NewReader(text), Options{Strategy: "raw"})
	for _, prefer := range []bool{false, true} {
		var out bytes.Buffer
		count := func(s string) (int, error) {
			if prefer && strings.HasPrefix(s, "@t ansi ") {
				return 1, nil
			}
			return 9, nil
		}
		stats, e := View(t.Context(), &out, strings.NewReader(text), Options{Count: count})
		if e != nil || prefer != (stats.ANSI == 1) || (!prefer && !bytes.Equal(raw.Bytes(), out.Bytes())) {
			t.Fatal(stats, e)
		}
	}
}

func FuzzANSI(f *testing.F) {
	f.Add([]byte("~a\b\x01\xff\x1b[38;5;1m\n@t fake\n"))
	f.Fuzz(func(t *testing.T, p []byte) {
		if len(p) > 8192 {
			t.Skip()
		}
		input := append([]byte("\x1b[31m\x1b[0m\x1b[31m\x1b[0m\n"), p...)
		var rows []record
		for _, line := range bytes.SplitAfter(input, []byte("\n")) {
			if len(line) > 0 {
				rows = append(rows, record{raw: line, escaped: !safe(body(line))})
			}
		}
		out := ansiBlock(rows, 1)
		if !bytes.Equal(input, decodeANSI(t, out, 1, int64(len(rows)))) {
			t.Fatal("ANSI round trip failed")
		}
		for _, line := range bytes.Split(out, []byte("\n"))[1:] {
			if !safe(bytes.TrimSuffix(line, []byte("\r"))) {
				t.Fatal("unsafe")
			}
		}
	})
}
