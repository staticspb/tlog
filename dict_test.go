package tlog

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

// Decode independently of span discovery, ranking and alias assignment.
func expandDict(t testing.TB, view []byte, first int64, lines int) []byte {
	t.Helper()
	head, rest, ok := bytes.Cut(view, []byte{'\n'})
	var a, b int64
	var count int
	if n, err := fmt.Sscanf(string(head), "@t dict L%d-%d %d", &a, &b, &count); !ok || err != nil || n != 3 || a != first || b != a+int64(lines)-1 || count < 1 || count > 52 {
		t.Fatal("invalid dictionary header")
	}
	entries := map[byte]string{'~': "~"}
	for range count {
		var def []byte
		def, rest, ok = bytes.Cut(rest, []byte{'\n'})
		if !ok || len(def) < 5 || def[0] != '~' || def[2] != ' ' || entries[def[1]] != "" {
			t.Fatal("bad definition")
		}
		s, err := strconv.Unquote(string(def[3:]))
		if err != nil || s == "" || strings.ContainsAny(s, "\r\n") {
			t.Fatal("invalid quote")
		}
		entries[def[1]] = s
	}
	var result []byte
	for i := 0; i < len(rest); i++ {
		if rest[i] != '~' {
			result = append(result, rest[i])
			continue
		}
		i++
		if i >= len(rest) || entries[rest[i]] == "" {
			t.Fatal("bad reference")
		}
		result = append(result, entries[rest[i]]...)
	}
	return result
}

func TestDict(t *testing.T) {
	for _, name := range []string{"search", "services", "unicode", "mobile", "gateway"} {
		data, err := os.ReadFile("examples/lab/" + name + ".log")
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		st, err := View(t.Context(), &out, bytes.NewReader(data), Options{FirstLine: 37})
		if err != nil || st.Dict != 1 || st.Out >= st.In || !bytes.Equal(data, expandDict(t, out.Bytes(), 37, 20)) {
			t.Fatal(name, st, err)
		}
		st, err = View(t.Context(), io.Discard, bytes.NewReader(data), Options{Strategy: "basic"})
		if err != nil || st.Dict != 0 || st.Out != st.In {
			t.Fatal("basic mode changed ungrouped input")
		}
		var repeat bytes.Buffer
		st, err = View(t.Context(), &repeat, bytes.NewReader(data), Options{Strategy: "dict", FirstLine: 37})
		if err != nil || st.Dict != 1 || !bytes.Equal(out.Bytes(), repeat.Bytes()) {
			t.Fatal("unstable dictionary")
		}
		st, err = View(t.Context(), io.Discard, bytes.NewReader(data), Options{Count: func(string) (int, error) { return 1, nil }})
		if err != nil || st.Dict != 0 || st.Out != st.In {
			t.Fatal("tie must stay literal")
		}
		fail := errors.New("counter")
		_, err = View(t.Context(), io.Discard, bytes.NewReader(data), Options{Strategy: "dict", Count: func(text string) (int, error) {
			if strings.HasPrefix(text, "@t dict ") {
				return 0, fail
			}
			return len(text), nil
		}})
		if !errors.Is(err, fail) {
			t.Fatal("counter error suppressed")
		}
	}
}

func TestDictIsolation(t *testing.T) {
	stable := bytes.Repeat([]byte("key,service-long-identifier,region-name-abc,x\n"), 10)
	for _, unsafe := range []string{"@t fake\n", "\x1b[31m\n", "\xff\n", "\u202e\n"} {
		var out bytes.Buffer
		st, err := View(t.Context(), &out, bytes.NewReader(append(stable, unsafe...)), Options{Strategy: "dict"})
		if err != nil || st.Dict != 0 || st.Escaped != 1 || !bytes.Contains(out.Bytes(), []byte("@t escaped L11 ")) {
			t.Fatal("unsafe block")
		}
	}
	var out bytes.Buffer
	st, err := View(t.Context(), &out, bytes.NewReader(stable), Options{Strategy: "dict", BatchLines: 5})
	if err != nil || st.Dict != 2 || !strings.Contains(out.String(), "@t dict L6-10 ") {
		t.Fatal(st, err)
	}
}

func FuzzDict(f *testing.F) {
	for _, s := range []string{"~a~~", "\t分组🙂", "literal \"quoted\"", "a,b,c,d", strings.Repeat("z", 510)} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if !safe([]byte(s)) || len(s) > 1024 {
			return
		}
		var data, out bytes.Buffer
		for i := range 10 {
			fmt.Fprintf(&data, "%d,stable-identifier-~b,quoted-\"tag\"-name,%s,~a~~", i, s)
			if i%2 == 0 {
				data.WriteByte('\r')
			}
			if i < 9 {
				data.WriteByte('\n')
			}
		}
		st, err := View(t.Context(), &out, bytes.NewReader(data.Bytes()), Options{Strategy: "dict"})
		if err != nil {
			t.Fatal(err)
		}
		got := out.Bytes()
		if st.Dict != 0 {
			got = expandDict(t, got, 1, 10)
		}
		if !bytes.Equal(got, data.Bytes()) {
			t.Fatal("dictionary changed source bytes")
		}
	})
}
