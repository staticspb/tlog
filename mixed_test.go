package tlog

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestMixedDictionary(t *testing.T) {
	var data bytes.Buffer
	for i := 0; i < 60; i++ {
		key := "elapsed"
		if i%3 == 2 {
			key = "latency"
		}
		status := 200
		if i == 17 {
			status = 504
		}
		fmt.Fprintf(&data, `{"service":"checkout-production-cluster","zone":"europe-west-datacenter","message":"completed authorization request","trace":%d,"%s":1.00e+2,"status":%d,"status":null,"tag":"~a"}`, i, key, status)
		if i%2 == 0 {
			data.WriteString("\r\n")
		} else if i < 59 {
			data.WriteByte('\n')
		}
	}
	var out bytes.Buffer
	base, err := View(t.Context(), &out, bytes.NewReader(data.Bytes()), Options{Strategy: "basic"})
	if err != nil || base.Tables < 2 || base.Dict != 0 {
		t.Fatal(base, err)
	}
	for _, strategy := range []string{"", "auto", "dict"} {
		out.Reset()
		st, err := View(t.Context(), &out, bytes.NewReader(data.Bytes()), Options{Strategy: strategy, FirstLine: 81})
		if err != nil || st.Dict != 1 || st.Out >= base.Out || !bytes.Equal(expandDict(t, out.Bytes(), 81, 60), data.Bytes()) {
			t.Fatal(strategy, st, err)
		}
	}
}

func TestShortDictionaryPhrases(t *testing.T) {
	var data, out bytes.Buffer
	for i := 0; i < 25; i++ {
		fmt.Fprintf(&data, "%d worker=%d            %d\n", i, i+1, i+2)
	}
	st, err := View(t.Context(), &out, bytes.NewReader(data.Bytes()), Options{Strategy: "dict"})
	if err != nil || st.Dict != 1 || bytes.Contains(out.Bytes(), []byte(`"            "`)) || !bytes.Equal(expandDict(t, out.Bytes(), 1, 25), data.Bytes()) {
		t.Fatal(st, err)
	}
}

func TestSafeASCIILanes(t *testing.T) {
	for pos := 0; pos < 16; pos++ {
		for n := 0; n < 256; n++ {
			p := bytes.Repeat([]byte("a"), 24)
			p[pos] = byte(n)
			if safe(p) != (n == 9 || n >= 32 && n < 127) {
				t.Fatalf("pos=%d byte=%d", pos, n)
			}
		}
		for _, s := range []string{"\u202e", "\u2029", "\u0080", "日本語", "🙂"} {
			if safe([]byte(strings.Repeat("a", pos)+s+"12345678")) != (s == "日本語" || s == "🙂") {
				t.Fatal(pos, s)
			}
		}
	}
}

func TestScratchAcrossBlocks(t *testing.T) {
	blocks := []string{
		"@t forged\n\x00unsafe\n",
		"{\"a\":1,\"a\":2}\n{\"a\":2,\"a\":3}\n",
		"literal\nnext\n",
		"{\"nested\":{\"k\":[0,1]},\"long_field\":\"x\"}\n{\"nested\":{},\"long_field\":\"y\"}\n",
		"{\"bad\":\n{\"bad\":\n",
		"tail",
	}
	for _, strategy := range []string{"auto", "rows", "basic", "raw"} {
		var together, separate bytes.Buffer
		opt := Options{Strategy: strategy, BatchLines: 2}
		got, err := View(t.Context(), &together, strings.NewReader(strings.Join(blocks, "")), opt)
		if err != nil {
			t.Fatal(err)
		}
		var want Stats
		for i, b := range blocks {
			opt.FirstLine = int64(2*i + 1)
			st, err := View(t.Context(), &separate, strings.NewReader(b), opt)
			if err != nil {
				t.Fatal(err)
			}
			want.Add(st)
		}
		if got != want || !bytes.Equal(together.Bytes(), separate.Bytes()) {
			t.Fatal(strategy, got, want)
		}
	}
}
