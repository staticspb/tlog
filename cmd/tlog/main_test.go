package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func cli(t *testing.T, code int, in string, args ...string) string {
	t.Helper()
	var out, diag bytes.Buffer
	got := run(t.Context(), args, strings.NewReader(in), &out, &diag)
	if got != code || code == 0 && diag.Len() > 0 {
		t.Fatalf("%q exit=%d diag=%q", args, got, diag.String())
	}
	return out.String()
}
func TestCLI(t *testing.T) {
	d := t.TempDir()
	path := filepath.Join(d, "α-測試.tlog")
	data := "\xff\n\r\n 🚦\x00"
	cli(t, 0, data, "pack", "-o", path)
	cli(t, 1, "other", "pack", "-o", path)
	cli(t, 0, "", "verify", path)
	cli(t, 3, "malformed", "verify")
	if cli(t, 0, "", "unpack", path) != data {
		t.Fatal("archived bytes changed")
	}
	cli(t, 4, "", "unpack", path, "--limit", "1")
	cli(t, 3, "bad", "unpack", "-o", path+".bad")
	if _, err := os.Stat(path + ".bad"); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if cli(t, 0, "", "show", "../../examples/quickstart/retry.log", "--lines", "5") != "gateway req=A attempt=3 region=us status=200\n" {
		t.Fatal("wrong source line")
	}
	var m map[string]any
	if json.Unmarshal([]byte(cli(t, 0, "", "stats", "--json", "../../examples/quickstart/events.jsonl")), &m) != nil || m["input_tokens"] != float64(200) || m["output_tokens"] != float64(98) {
		t.Fatal(m)
	}
	cli(t, 2, "", "--missing")
}
func TestTokenCounts(t *testing.T) {
	for name, want := range map[string][]int{"o200k_base": {1, 15, 6, 512, 2}, "cl100k_base": {1, 16, 9, 512, 2}} {
		c, e := counter(name)
		if e != nil {
			t.Fatal(e)
		}
		for i, s := range []string{"hello", "支付🔥 café <|endoftext|> 000.120\r\n", "おはようございます\t🙂", strings.Repeat("a", 4096), "   \n\n\t"} {
			got, e := c.Count(s)
			if e != nil || got != want[i] {
				t.Fatal(name, i, got, want[i], e)
			}
		}
	}
}

func TestBatchCLI(t *testing.T) {
	data := strings.Repeat("repeated worker message\n", 20)
	if cli(t, 0, data, "--batch-lines", "1") != data {
		t.Fatal("unexpected grouping")
	}
	if !strings.Contains(cli(t, 0, data, "stats", "--batch-lines=4"), `"batch_lines":4`) {
		t.Fatal("missing batch size")
	}
	for _, n := range []string{"0", "-1", "1025"} {
		cli(t, 2, data, "--batch-lines", n)
	}
}

// Whole-input reference counts from tiktoken 0.14.0, encode_ordinary.
func TestWhitespaceParity(t *testing.T) {
	for _, name := range []string{"o200k_base", "cl100k_base"} {
		c, e := counter(name)
		if e != nil {
			t.Fatal(e)
		}
		for input, want := range map[string]int{
			"\r\n    \r\n": 1, "A\r\n    \r\nB": 3, "x\n \ny": 3, "\t\n\t\n": 1, "\n \n    \n": 2,
			"abcd!\n  \nx": 4, strings.Repeat("a\r\n    \r\nb", 20): 41,
		} {
			n, e := c.Count(input)
			if e != nil || n != want {
				t.Errorf("%s %q: got %d want %d (%v)", name, input, n, want, e)
			}
		}
	}
}
