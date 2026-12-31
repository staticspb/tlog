package tlog

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// Only count short CSI sequences with printable numeric parameters.
// Unrecognized controls still have an unambiguous escaped representation.
func csi(p []byte) []byte {
	if len(p) < 3 || p[0] != 27 || p[1] != '[' {
		return nil
	}
	for j := 2; j < min(32, len(p)); j++ {
		c := p[j]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' {
			return p[:j+1]
		}
		if (c < '0' || c > '9') && c != ';' && c != '?' && c != ':' {
			break
		}
	}
	return nil
}

const ansiCodes = "abcdefghijklmnopqrstuvwyz" // x is the byte escape.
const hexDigits = "0123456789abcdef"

type sequence struct {
	data           string
	count, savings int
	code           byte
}

// Each coded block is self-contained. A literal tilde is doubled, so even
// inputs using every printable character can use the dictionary.
func ansiBlock(rows []record, first int64) []byte {
	codes := make(map[string]*sequence)
	var controls, size int
	for _, r := range rows {
		size += len(r.raw)
		if !r.escaped {
			continue
		}
		p := body(r.raw)
		for i := 0; i < len(p); i++ {
			switch p[i] {
			case '\b', '\r':
				controls++
			case 27:
				controls++
				if seq := csi(p[i:]); seq != nil {
					if v := codes[string(seq)]; v != nil {
						v.count++
					} else if len(codes) < 128 {
						key := string(seq)
						codes[key] = &sequence{data: key, count: 1}
					}
					i += len(seq) - 1
				}
			}
		}
	}
	if controls < 4 {
		return nil
	}
	var common []*sequence
	for _, v := range codes {
		v.savings = (len(v.data)-2)*v.count - (len(v.data) + 6)
		if v.savings > 0 {
			common = append(common, v)
		}
	}
	slices.SortFunc(common, func(a, b *sequence) int {
		if a.savings != b.savings {
			return b.savings - a.savings
		}
		return strings.Compare(a.data, b.data)
	})
	out := fmt.Appendf(make([]byte, 0, size+128), "@t ansi L%d-%d ~E=ESC ~R=CR ~B=BS ~~=~ ~xHH=byte", first, first+int64(len(rows))-1)
	for j, v := range common[:min(len(common), len(ansiCodes))] {
		v.code = ansiCodes[j]
		out = fmt.Appendf(out, " ~%c=ESC%s", v.code, v.data[1:])
	}
	out = append(out, '\n')
	for _, r := range rows {
		p := body(r.raw)
		for i := 0; i < len(p); {
			c := p[i]
			if i == 0 && bytes.HasPrefix(p, []byte("@t ")) {
				out = append(out, "~x40"...)
				i++
				continue
			}
			switch c {
			case '~':
				out = append(out, '~', '~')
			case '\r':
				out = append(out, '~', 'R')
			case '\b':
				out = append(out, '~', 'B')
			case 27:
				if v := codes[string(csi(p[i:]))]; v != nil && v.code != 0 {
					out = append(out, '~', v.code)
					i += len(v.data)
					continue
				}
				out = append(out, '~', 'E')
			default:
				if c < 128 && (c >= 32 && c != 127 || c == '\t') {
					out = append(out, c)
				} else {
					_, n := utf8.DecodeRune(p[i:])
					if safe(p[i : i+n]) {
						out = append(out, p[i:i+n]...)
					} else {
						for _, b := range p[i : i+n] {
							out = append(out, '~', 'x', hexDigits[b>>4], hexDigits[b&15])
						}
					}
					i += n
					continue
				}
			}
			i++
		}
		out = append(out, r.raw[len(p):]...)
	}
	return out
}
