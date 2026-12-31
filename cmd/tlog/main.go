package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/staticspb/tlog"
	"github.com/tiktoken-go/tokenizer"
)

const version = "0.1.0-dev"
const usage = `tlog 0.1.0-dev  Local log evidence for agents
  tlog [view] [FILE ...] [--strategy auto|runs|rows|raw] [--tokenizer NAME]
  tlog stats [FILE] [--json] [--tokenizer o200k_base|cl100k_base]
  tlog show FILE --lines FIRST-LAST
  tlog pack [FILE] -o ARCHIVE
  tlog unpack [ARCHIVE] -o FILE [--limit BYTES]
  tlog verify [ARCHIVE] [--limit BYTES]
  tlog --help | --version
Use - or omit FILE for stdin. Data goes to stdout unless -o PATH is given.
Paths must be new. show and unpack emit raw bytes. Use -- before flag-like paths.
Default view compares bytes per block. Explicit tokenizer compares block tokens.
`

type config struct {
	cmd, path, lines, strategy, encoding string
	files                                []string
	limit                                int64
	json                                 bool
}

func parse(args []string) (config, error) {
	c := config{cmd: "view"}
	if len(args) > 0 {
		switch args[0] {
		case "pack", "unpack", "verify", "show", "stats", "view":
			c.cmd = args[0]
			args = args[1:]
		case "--version", "version":
			c.cmd = "version"
			return c, nil
		case "help":
			return c, flag.ErrHelp
		}
	}
	fs := flag.NewFlagSet("tlog", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	if c.cmd != "verify" {
		fs.StringVar(&c.path, "o", "", "")
	}
	if c.cmd == "view" || c.cmd == "stats" {
		fs.StringVar(&c.strategy, "strategy", "auto", "")
		fs.StringVar(&c.encoding, "tokenizer", "", "")
	}
	if c.cmd == "stats" {
		fs.BoolVar(&c.json, "json", false, "")
	}
	if c.cmd == "show" {
		fs.StringVar(&c.lines, "lines", "", "")
	}
	if c.cmd == "unpack" || c.cmd == "verify" {
		fs.Int64Var(&c.limit, "limit", tlog.DefaultLimit, "")
	}
	var opts []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			c.files = append(c.files, args[i+1:]...)
			break
		}
		if a == "-" || !strings.HasPrefix(a, "-") {
			c.files = append(c.files, a)
			continue
		}
		opts = append(opts, a)
		key := fs.Lookup(strings.TrimLeft(a, "-"))
		if key != nil && key.DefValue != "false" && i+1 < len(args) {
			i++
			opts = append(opts, args[i])
		}
	}
	if err := fs.Parse(opts); err != nil {
		return c, err
	}
	if len(c.files) == 0 {
		c.files = []string{"-"}
	}
	if c.cmd != "view" && len(c.files) != 1 {
		return c, errors.New("expected one input")
	}
	if c.limit < 0 {
		return c, errors.New("negative output limit")
	}
	if c.cmd == "stats" && c.encoding == "" {
		c.encoding = "o200k_base"
	}
	if c.encoding != "" && c.encoding != "o200k_base" && c.encoding != "cl100k_base" {
		return c, errors.New("unsupported tokenizer")
	}
	return c, nil
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	n := run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	stop()
	os.Exit(n)
}

func run(ctx context.Context, args []string, in io.Reader, out, diag io.Writer) int {
	c, e := parse(args)
	if errors.Is(e, flag.ErrHelp) {
		fmt.Fprint(out, usage)
		return 0
	}
	if e == nil && c.cmd == "version" {
		fmt.Fprintln(out, version)
		return 0
	}
	code := 2
	if e == nil {
		code = 1
		e = destination(c.path, out, func(w io.Writer) error { return c.execute(ctx, in, w, diag) })
		if errors.Is(e, tlog.ErrArchive) {
			code = 3
		}
		if errors.Is(e, tlog.ErrLimit) {
			code = 4
		}
		if errors.Is(e, tlog.ErrStrategy) {
			code = 2
		}
	}
	if e == nil {
		return 0
	}
	var pe *os.PathError
	if errors.As(e, &pe) {
		e = fmt.Errorf("%s: %w", pe.Op, pe.Err)
	}
	if c.json {
		json.NewEncoder(diag).Encode(map[string]any{"version": 1, "error": e.Error(), "code": code})
	} else {
		fmt.Fprintf(diag, "tlog: %s\n", strconv.QuoteToASCII(e.Error()))
	}
	return code
}

// Validate before publishing. On filesystems without hard links use an
// exclusive create and copy, which can be visible to concurrent readers.
func destination(path string, out io.Writer, fn func(io.Writer) error) error {
	if path == "" || path == "-" {
		return fn(out)
	}
	if _, err := os.Lstat(path); err == nil {
		return errors.New("destination exists")
	} else if !os.IsNotExist(err) {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".tlog-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = fn(f)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Link(f.Name(), path); err == nil {
		return nil
	}
	src, err := os.Open(f.Name())
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, src)
	if closeErr := dst.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(path)
	}
	return err
}

func (c config) execute(ctx context.Context, in io.Reader, w, diag io.Writer) error {
	o := tlog.Options{Strategy: c.strategy}
	if c.encoding != "" {
		codec, e := tokenizer.Get(tokenizer.Encoding(c.encoding))
		if e != nil {
			return e
		}
		o.Count = codec.Count
	}
	for i, path := range c.files {
		if len(c.files) > 1 {
			if i > 0 {
				if _, e := io.WriteString(w, "\n"); e != nil {
					return e
				}
			}
			if _, e := fmt.Fprintf(w, "@t source %d %s\n", i+1, strconv.QuoteToASCII(filepath.Base(path))); e != nil {
				return e
			}
		}
		r := in
		var file *os.File
		if path != "-" {
			f, e := os.Open(path)
			if e != nil {
				return e
			}
			file = f
			r = f
		}
		err := c.one(ctx, w, r, o)
		if file != nil {
			file.Close()
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (c config) one(ctx context.Context, w io.Writer, r io.Reader, o tlog.Options) error {
	switch c.cmd {
	case "pack":
		return tlog.Pack(ctx, w, r)
	case "unpack":
		return tlog.Unpack(ctx, w, r, c.limit)
	case "verify":
		return tlog.Unpack(ctx, io.Discard, r, c.limit)
	case "show":
		a, b, found := strings.Cut(c.lines, "-")
		if !found {
			b = a
		}
		first, e := strconv.ParseInt(a, 10, 64)
		last, f := strconv.ParseInt(b, 10, 64)
		if e != nil || f != nil {
			return errors.New("use --lines FIRST-LAST")
		}
		return tlog.Show(w, r, first, last)
	case "stats":
		return stats(ctx, w, r, c.encoding, o)
	default:
		_, err := tlog.View(ctx, w, r, o)
		return err
	}
}

type capture struct {
	buf  bytes.Buffer
	full bool
}

func (c *capture) Write(p []byte) (int, error) {
	if c.full || c.buf.Len()+len(p) > 1<<20 {
		c.full = true
		return len(p), nil
	}
	return c.buf.Write(p)
}
func stats(ctx context.Context, w io.Writer, r io.Reader, name string, o tlog.Options) error {
	var input, output capture
	s, e := tlog.View(ctx, &output, io.TeeReader(r, &input), o)
	if e != nil {
		return e
	}
	m := map[string]any{"version": 1, "mode": "view", "tokenizer": name, "strategy": o.Strategy, "metrics": s, "omitted_lines": 0, "external_map": false, "input_tokens": nil, "output_tokens": nil, "reduction_pct": nil}
	switch {
	case input.full || output.full:
		m["count"] = "unavailable_over_1_MiB"
	case !utf8.Valid(input.buf.Bytes()):
		m["count"] = "unavailable_non_utf8"
	default:
		a, e := o.Count(input.buf.String())
		if e != nil {
			return e
		}
		b, e := o.Count(output.buf.String())
		if e != nil {
			return e
		}
		m["count"] = "whole_text"
		m["input_tokens"] = a
		m["output_tokens"] = b
		if a > 0 {
			m["reduction_pct"] = 100 * float64(a-b) / float64(a)
		}
	}
	return json.NewEncoder(w).Encode(m)
}
