package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSessionCLI(t *testing.T) {
	d := t.TempDir()
	t.Setenv("TLOG_STATE_DIR", d)
	path := filepath.Join(d, "x")
	if err := os.WriteFile(path, []byte("msg\ntail"), 0600); err != nil {
		t.Fatal(err)
	}
	a := []string{path, "--session", "demo", "--new"}
	if out := cli(t, 0, "", a...); !strings.HasSuffix(out, "\nmsg\n") {
		t.Fatal(out)
	}
	if out := cli(t, 0, "", a...); len(out) != 0 {
		t.Fatal(out)
	}
	if out := cli(t, 0, "", "--session", "demo", "--status"); !strings.Contains(out, `"pending_bytes":4`) {
		t.Fatal(out)
	}
	cli(t, 0, "", "--session", "demo", "--reset")
	cli(t, 2, "", "--new")
}
