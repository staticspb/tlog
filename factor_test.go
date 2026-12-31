package tlog

import (
	"bytes"
	"strings"
	"testing"
)

func TestFactoring(t *testing.T) {
	for _, item := range []struct{ input, expected string }{
		{strings.Repeat("a: hello\nb: later\nc: bye\n", 12) + "a: failure\n", "@t cycle L1-36 x12 next 3 lines\na: hello\nb: later\nc: bye\na: failure\n"},
		{"example very long prefix shared=1\nexample very long prefix shared=2\nexample very long prefix shared=3\n", "@t prefix L1-3 \"example very long prefix shared=\"\n1\n2\n3\n"},
		{strings.Repeat("\x1b[32mOK\x1b[0m\r\n", 6), "@t controls L1-6 ~=ESC ^=CR\n" + strings.Repeat("~[32mOK~[0m\r\n", 6)},
	} {
		var out bytes.Buffer
		if _, e := View(t.Context(), &out, strings.NewReader(item.input), Options{}); e != nil || out.String() != item.expected {
			t.Fatalf("%q: %v", out.String(), e)
		}
	}
}
func TestFixedColumns(t *testing.T) {
	var input, out bytes.Buffer
	for _, n := range []string{"1.0", "null", "false", "\"\"", "{}"} {
		input.WriteString(`{"k":{"a":[1,2,"x,y"]},"k":` + n + `,"c":"repeat,repeat"}` + "\n")
	}
	s, e := View(t.Context(), &out, &input, Options{})
	if e != nil || s.Factored != 1 || out.String() != `@t rows L1-5 keys (objects fixed) [{"k":{"a":[1,2,"x,y"]}},"k",{"c":"repeat,repeat"}]
[1.0]
[null]
[false]
[""]
[{}]
` {
		t.Fatal(s, e, out.String())
	}
}

func TestPrefixKeepsStatusWhole(t *testing.T) {
	var out bytes.Buffer
	text := "long common gateway status=502\nlong common gateway status=503\nlong common gateway status=504\n"
	_, e := View(t.Context(), &out, strings.NewReader(text), Options{})
	if e != nil || !strings.Contains(out.String(), "504") {
		t.Fatal(out.String(), e)
	}
}

func FuzzView(f *testing.F) {
	f.Add([]byte("test\nnext\n"))
	f.Add([]byte("{\"a\":1,\"a\":2}\n"))
	f.Fuzz(func(t *testing.T, p []byte) {
		if len(p) > MaxLine {
			t.Skip()
		}
		var out bytes.Buffer
		s, e := View(t.Context(), &out, bytes.NewReader(p), Options{})
		if e != nil || s.In != int64(len(p)) || s.Out != int64(out.Len()) || bytes.ContainsAny(out.Bytes(), "\x1b\x00") {
			t.Fatal(s, e)
		}
	})
}
