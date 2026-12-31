package tlog

import (
	"bytes"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

const dictCodes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// Work on exact byte spans. Commas are cheap anchors even inside quoted
// strings. On other lines, keep varying decimal runs outside the phrases.
func spans(p []byte, visit func(int, int)) {
	comma := bytes.Count(p, []byte{','}) >= 3
	start := 0
	if comma {
		for {
			n := bytes.IndexByte(p[start:], ',')
			if n < 0 {
				break
			}
			if n >= 12 && n <= 512 {
				visit(start, start+n)
			}
			start += n + 1
		}
	} else {
		for i, b := range p {
			if b >= '0' && b <= '9' {
				if i-start >= 7 && i-start <= 512 {
					visit(start, i)
				}
				start = i + 1
			}
		}
	}
	if len(p)-start >= 12 && len(p)-start <= 512 {
		visit(start, len(p))
	}
}

// A dictionary never spans blocks or changes the number of body lines.
// All input must already have passed safe(). Definitions are not recursive.
func dictBlock(rows []record, first int64) []byte {
	if len(rows) < 3 {
		return nil
	}
	codes := make(map[string]*sequence)
	size := 0
	for _, r := range rows {
		if r.escaped {
			return nil
		}
		size += len(r.raw)
		p := body(r.raw)
		spans(p, func(i, j int) {
			if v := codes[string(p[i:j])]; v != nil {
				v.count++
			} else if len(codes) < 512 {
				key := string(p[i:j])
				codes[key] = &sequence{data: key, count: 1}
			}
		})
	}
	var best []*sequence
	for _, v := range codes {
		if v.count < 2 || (len(v.data) < 12 && v.count < 5) || strings.TrimSpace(v.data) == "" {
			continue
		}
		v.savings = (len(v.data)-2)*v.count - (len(strconv.Quote(v.data)) + 4)
		if v.savings > 0 {
			best = append(best, v)
		}
	}
	if len(best) == 0 {
		return nil
	}
	slices.SortFunc(best, func(a, b *sequence) int {
		if a.savings != b.savings {
			return b.savings - a.savings
		}
		return strings.Compare(a.data, b.data)
	})
	best = best[:min(len(best), len(dictCodes))]
	out := make([]byte, 0, size)
	out = fmt.Appendf(out, "@t dict L%d-%d %d\n", first, first+int64(len(rows))-1, len(best))
	for i, v := range best {
		v.code = dictCodes[i]
		out = append(out, '~', v.code, ' ')
		out = strconv.AppendQuote(out, v.data)
		out = append(out, '\n')
	}
	literal := func(p []byte) {
		for {
			i := bytes.IndexByte(p, '~')
			if i < 0 {
				out = append(out, p...)
				return
			}
			out = append(out, p[:i+1]...)
			out = append(out, '~')
			p = p[i+1:]
		}
	}
	for _, r := range rows {
		start := 0
		spans(body(r.raw), func(i, j int) {
			if v := codes[string(r.raw[i:j])]; v != nil && v.code != 0 {
				literal(r.raw[start:i])
				out = append(out, '~', v.code)
				start = j
			}
		})
		literal(r.raw[start:])
	}
	if len(out) >= size {
		return nil
	}
	return out
}
