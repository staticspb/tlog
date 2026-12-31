// Package tlog renders ordered log evidence and packs lossless byte archives.
package tlog

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"unicode"
	"unicode/utf8"
)

const MaxLine = 1 << 20
const maxRows = 1024

type Counter func(string) (int, error)

// Options selects a block strategy. A nil Count uses a fast byte comparison.
type Options struct {
	Strategy  string
	Count     Counter
	FirstLine int64
	// BatchLines limits buffering to this many physical lines (0 defaults
	// to 1024). Use 1 to deliver each complete line as it arrives.
	BatchLines int
}

type Stats struct {
	Lines    int64 `json:"lines"`
	In       int64 `json:"input_bytes"`
	Out      int64 `json:"output_bytes"`
	Raw      int64 `json:"literal_lines"`
	Escaped  int64 `json:"escaped_lines"`
	Runs     int64 `json:"runs"`
	Tables   int64 `json:"tables"`
	Factored int64 `json:"fixed_tables"`
	Controls int64 `json:"control_tables"`
	Dict     int64 `json:"dict_blocks"`
	ANSI     int64 `json:"ansi_blocks"`
	Prefixes int64 `json:"prefixes"`
	Cycles   int64 `json:"cycles"`
}

func (s *Stats) Add(t Stats) {
	s.Lines += t.Lines
	s.In += t.In
	s.Out += t.Out
	s.Raw += t.Raw
	s.Escaped += t.Escaped
	s.Runs += t.Runs
	s.Tables += t.Tables
	s.Factored += t.Factored
	s.Controls += t.Controls
	s.Dict += t.Dict
	s.ANSI += t.ANSI
	s.Prefixes += t.Prefixes
	s.Cycles += t.Cycles
}

var ErrStrategy = errors.New("strategy must be auto, basic, raw, runs, rows, dict or ansi")

var ErrBatch = errors.New("batch size must be between 1 and 1024 lines")

// View groups only adjacent physical lines. It buffers up to 1024 lines or
// 64 KiB plus one lookahead line. No global state or external map is required.
func View(ctx context.Context, w io.Writer, r io.Reader, o Options) (Stats, error) {
	var s Stats
	switch o.Strategy {
	case "", "auto", "basic", "raw", "runs", "rows", "dict", "ansi":
	default:
		return s, ErrStrategy
	}
	if o.FirstLine < 1 {
		o.FirstLine = 1
	}
	if o.BatchLines == 0 {
		o.BatchLines = maxRows
	}
	if o.BatchLines < 1 || o.BatchLines > maxRows {
		return s, ErrBatch
	}
	br := bufio.NewReaderSize(r, blockSize)
	var data []byte
	var scratch viewScratch
	ends := make([]int, 0, o.BatchLines)
	flush := func() error {
		if len(ends) == 0 {
			return nil
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		t, err := scratch.render(w, data, ends, o)
		if err != nil {
			return err
		}
		s.Add(t)
		o.FirstLine += t.Lines
		ends = ends[:0]
		data = data[:0]
		return nil
	}
	var extra []byte
	for {
		if err := ctx.Err(); err != nil {
			return s, err
		}
		p, err := br.ReadSlice('\n')
		if len(p)+len(extra) > MaxLine {
			return s, fmt.Errorf("line %d exceeds %d bytes: %w", o.FirstLine+int64(len(ends)), MaxLine, ErrLimit)
		}
		if err == bufio.ErrBufferFull {
			extra = append(extra, p...)
			continue
		}
		if err != nil && err != io.EOF {
			return s, err
		}
		if len(extra) > 0 {
			p = append(extra, p...)
			extra = extra[:0]
		}
		if len(p) > 0 {
			if len(data)+len(p) > blockSize {
				if e := flush(); e != nil {
					return s, e
				}
			}
			data = append(data, p...)
			ends = append(ends, len(data))
			if len(ends) == o.BatchLines || len(data) >= blockSize {
				if e := flush(); e != nil {
					return s, e
				}
			}
		}
		if err == io.EOF {
			e := flush()
			return s, e
		}
	}
}

func body(p []byte) []byte {
	if len(p) > 0 && p[len(p)-1] == '\n' {
		p = p[:len(p)-1]
		if len(p) > 0 && p[len(p)-1] == '\r' {
			p = p[:len(p)-1]
		}
	}
	return p
}

func safe(p []byte) bool {
	if bytes.HasPrefix(p, []byte("@t ")) {
		return false
	}
	for len(p) > 0 {
		// Skip eight printable ASCII bytes. Any high bit, byte below space
		// or DEL falls through to the original control and UTF-8 checks.
		if len(p) >= 8 {
			x := binary.LittleEndian.Uint64(p)
			const high = 0x8080808080808080
			if (x|(x-0x2020202020202020)|(x+0x0101010101010101))&high == 0 {
				p = p[8:]
				continue
			}
		}
		if p[0] < 128 {
			if p[0] < 32 && p[0] != '\t' || p[0] == 127 {
				return false
			}
			p = p[1:]
			continue
		}
		c, n := utf8.DecodeRune(p)
		if c == utf8.RuneError && n == 1 || unicode.IsControl(c) || unicode.Is(unicode.Cf, c) || c == '\u2028' || c == '\u2029' {
			return false
		}
		p = p[n:]
	}
	return true
}

type record struct {
	cuts                       [15]uint8 // End positions of short scalar values, zero when unavailable.
	ascii                      bool      // Known-safe generated ASCII JSON.
	raw, literal, keys, values []byte
	escaped                    bool
}

// Scratch belongs to a single View. No record survives a block write.
type viewScratch struct {
	rows         []record
	keys, values []byte
	output       bytes.Buffer
}

func (s *viewScratch) render(w io.Writer, data []byte, ends []int, o Options) (Stats, error) {
	if cap(s.rows) < len(ends) {
		s.rows = make([]record, len(ends))
	}
	rows := s.rows[:len(ends)]
	clear(rows)
	s.keys, s.values = s.keys[:0], s.values[:0]
	start := 0
	for i, end := range ends {
		p := data[start:end]
		start = end
		rows[i].raw = p
	}
	return s.encode(w, rows, o)
}

func renderRecords(w io.Writer, rows []record, o Options) (Stats, error) {
	var s viewScratch
	return s.encode(w, rows, o)
}

func (s *viewScratch) encode(w io.Writer, rows []record, o Options) (Stats, error) {
	var base bytes.Buffer
	compressed := &s.output
	compressed.Reset()
	st := Stats{Lines: int64(len(rows))}
	for i := range rows {
		r := &rows[i]
		p := r.raw
		st.In += int64(len(p))
		r.literal = p
		if !r.ascii && !safe(body(p)) {
			r.keys = nil
			r.escaped = true
			st.Escaped++
			r.literal = nil
			if o.Count != nil {
				r.ensureLiteral(o.FirstLine + int64(i))
			}
		} else if o.Strategy == "raw" || o.Strategy == "runs" || o.Strategy == "ansi" || o.Strategy == "dict" {
			r.keys = nil
		} else if r.keys == nil {
			if i > 0 && bytes.Equal(rows[i-1].raw, p) {
				r.keys, r.values = rows[i-1].keys, rows[i-1].values
			} else {
				if s.keys == nil && len(p) > 0 && p[0] == '{' && len(rows) > 1 {
					n := min(blockSize, len(rows)*len(p))
					s.keys = make([]byte, 0, n/2)
					s.values = make([]byte, 0, n)
				}
				r.keys, r.values = s.splitObject(body(p))
			}
		}
		if o.Count != nil {
			base.Write(r.literal)
		}
	}
	auto := o.Strategy == "" || o.Strategy == "auto" || o.Strategy == "basic"
	var alternative []byte
	if (auto || o.Strategy == "ansi") && st.Escaped > 0 {
		alternative = ansiBlock(rows, o.FirstLine)
	}
	if auto && st.Escaped > 0 {
		if legend := controlTable(rows, o.FirstLine); legend != nil {
			compressed.Write(legend)
			st.Controls++
		}
	}
	if st.Escaped > 0 {
		for i := range rows {
			rows[i].ensureLiteral(o.FirstLine + int64(i))
		}
	}
	for i := 0; i < len(rows); {
		first := o.FirstLine + int64(i)
		r := rows[i]
		j := i + 1
		if !r.escaped && (auto || o.Strategy == "runs") {
			for j < len(rows) && bytes.Equal(r.raw, rows[j].raw) {
				j++
			}
			if j-i >= 2 {
				var b bytes.Buffer
				fmt.Fprintf(&b, "@t repeat L%d-%d x%d ", first, first+int64(j-i)-1, j-i)
				b.Write(body(r.raw))
				b.WriteByte('\n')
				if b.Len() < len(r.raw)*(j-i) {
					compressed.Write(b.Bytes())
					st.Runs++
					i = j
					continue
				}
			}
		}
		if auto {
			if payload, n := cycle(rows[i:], first); n > 0 {
				compressed.Write(payload)
				st.Cycles++
				i += n
				continue
			}
			if !bytes.HasPrefix(r.literal, []byte("@t ")) {
				if payload, n := prefix(rows[i:], first); n > 0 {
					compressed.Write(payload)
					st.Prefixes++
					i += n
					continue
				}
			}
		}
		if r.keys != nil {
			j = i + 1
			size := len(r.raw)
			for j < len(rows) && bytes.Equal(r.keys, rows[j].keys) {
				if o.Strategy != "rows" && j+1 < len(rows) && bytes.Equal(rows[j].raw, rows[j+1].raw) {
					break
				}
				size += len(rows[j].raw)
				j++
			}
			if j-i >= 2 {
				if ok, fixed := writeTable(compressed, rows[i:j], first, size, auto); ok {
					st.Tables++
					if fixed {
						st.Factored++
					}
					i = j
					continue
				}
			}
		}
		compressed.Write(r.literal)
		st.Raw++
		i++
	}
	// Short adjacent JSON tables can hide repetition across schemas.
	mixed := st.Raw > 0 || st.Tables > 1
	tryDict := auto && o.Strategy != "basic" && st.In >= 512 && (st.Raw == st.Lines || mixed && (st.Tables > 0 || o.Count != nil))
	if st.Escaped == 0 && (o.Strategy == "dict" || tryDict) {
		alternative = dictBlock(rows, o.FirstLine)
	}

	result := compressed.Bytes()
	literal := Stats{Lines: st.Lines, In: st.In, Raw: st.Lines, Escaped: st.Escaped}
	grouped := st.Tables+st.Runs+st.Controls+st.Prefixes+st.Cycles > 0
	useAlternative := alternative != nil && len(alternative) < len(result)
	if o.Count != nil && (alternative != nil || grouped) {
		best, err := o.Count(base.String())
		if err != nil {
			return Stats{}, err
		}
		if grouped {
			n, err := o.Count(compressed.String())
			if err != nil {
				return Stats{}, err
			}
			if n < best {
				best = n
			} else {
				result = base.Bytes()
				st = literal
			}
		}
		if alternative != nil {
			n, err := o.Count(string(alternative))
			if err != nil {
				return Stats{}, err
			}
			useAlternative = n < best
		}
	}
	if useAlternative {
		result = alternative
		st = literal
		if st.Escaped > 0 {
			st.ANSI = 1
		} else {
			st.Dict = 1
		}
	}
	st.Out = int64(len(result))
	return st, write(w, result)
}

// Defer full quoting when a control table can safely represent the line.
func (r *record) ensureLiteral(line int64) {
	if r.literal != nil {
		return
	}
	b := make([]byte, 0, len(r.raw)+32)
	b = append(b, "@t escaped L"...)
	b = strconv.AppendInt(b, line, 10)
	b = append(b, ' ')
	b = strconv.AppendQuoteToASCII(b, string(r.raw))
	r.literal = append(b, '\n')
}

// splitObject copies raw JSON lexemes in order, including duplicate keys.
// json.Valid checks grammar before the scan. No map or float conversion occurs.
func splitObject(p []byte) ([]byte, []byte) {
	var s viewScratch
	return s.splitObject(p)
}

func (s *viewScratch) splitObject(p []byte) ([]byte, []byte) {
	p = bytes.Trim(p, " \t")
	if len(p) < 3 || p[0] != '{' || !json.Valid(p) {
		return nil, nil
	}
	k, offset := len(s.keys), len(s.values)
	keys, values := append(s.keys, '['), append(s.values, '[')
	depth, start := 0, 1
	quoted := false
	for i := 1; i < len(p); i++ {
		c := p[i]
		if quoted {
			if c == '\\' {
				i++
			} else if c == '"' {
				quoted = false
			}
			continue
		}
		switch c {
		case '"':
			quoted = true
		case '{', '[':
			depth++
		case '}', ']', ',':
			if depth > 0 {
				if c != ',' {
					depth--
				}
				continue
			}
			v := bytes.Trim(p[start:i], " \t\r\n")
			if len(v) == 0 {
				return nil, nil
			}
			if len(values) > offset+1 {
				values = append(values, ',')
			}
			values = append(values, v...)
			start = i + 1
		case ':':
			if depth == 0 {
				if len(keys) > k+1 {
					keys = append(keys, ',')
				}
				keys = append(keys, bytes.Trim(p[start:i], " \t\r\n")...)
				start = i + 1
			}
		}
	}
	s.keys, s.values = append(keys, ']'), append(values, ']')
	return s.keys[k:len(s.keys):len(s.keys)], s.values[offset:len(s.values):len(s.values)]
}

// Show retrieves a one-based physical line range, retaining its original bytes.
func Show(w io.Writer, r io.Reader, first, last int64) error {
	if first < 1 || last < first {
		return errors.New("expected a positive, inclusive line range")
	}
	br := bufio.NewReader(r)
	partial := false
	for line := int64(1); ; {
		p, e := br.ReadSlice('\n')
		if e == io.EOF && len(p) == 0 {
			// An unterminated final record can fill the read buffer exactly.
			if partial && line == last {
				return nil
			}
			return io.ErrUnexpectedEOF
		}
		if e != nil && e != bufio.ErrBufferFull && e != io.EOF {
			return e
		}
		if line >= first {
			if err := write(w, p); err != nil {
				return err
			}
		}
		partial = e == bufio.ErrBufferFull
		if !partial {
			if line == last {
				return nil
			}
			line++
		}
	}
}
