package tlog

import (
	"log/slog"
	"strconv"
	"time"
)

// flatRecord handles common scalar events in a single contiguous allocation.
// Delegate escaping, groups and custom values to the full JSON path.
func flatRecord(r slog.Record, bound []field) (record, bool) {
	if r.NumAttrs()+len(bound) > 12 || len(r.Message) > 192 {
		return record{}, false
	}
	var buf [512]byte
	raw, keys, vals := buf[:1:256], buf[256:257:352], buf[352:353:512]
	raw[0] = '{'
	keys[0] = '['
	vals[0] = '['
	add := func(key, val []byte) {
		if len(raw) > 1 {
			raw = append(raw, ',')
			keys = append(keys, ',')
			vals = append(vals, ',')
		}
		raw = append(raw, key...)
		raw = append(raw, ':')
		raw = append(raw, val...)
		keys = append(keys, key...)
		vals = append(vals, val...)
	}
	if !r.Time.IsZero() {
		year := r.Time.Year()
		_, offset := r.Time.Zone()
		if year < 0 || year > 9999 || offset <= -86400 || offset >= 86400 {
			return record{}, false
		}
		var ts [48]byte
		ts[0] = '"'
		add([]byte(`"time"`), append(r.Time.AppendFormat(ts[:1], time.RFC3339Nano), '"'))
	}
	switch r.Level {
	case slog.LevelInfo:
		add([]byte(`"level"`), []byte(`"INFO"`))
	case slog.LevelWarn:
		add([]byte(`"level"`), []byte(`"WARN"`))
	case slog.LevelError:
		add([]byte(`"level"`), []byte(`"ERROR"`))
	case slog.LevelDebug:
		add([]byte(`"level"`), []byte(`"DEBUG"`))
	default:
		return record{}, false
	}
	var msg [194]byte
	if !simple(r.Message) {
		return record{}, false
	}
	add([]byte(`"msg"`), quoted(msg[:0], r.Message))
	for _, f := range bound {
		add(f.key, f.value)
	}
	ok := true
	r.Attrs(func(a slog.Attr) bool {
		if len(a.Key) > 80 || !simple(a.Key) {
			ok = false
			return false
		}
		var k [82]byte
		var v [130]byte
		var p []byte
		switch a.Value.Kind() {
		case slog.KindInt64:
			p = strconv.AppendInt(v[:0], a.Value.Int64(), 10)
		case slog.KindUint64:
			p = strconv.AppendUint(v[:0], a.Value.Uint64(), 10)
		case slog.KindBool:
			p = strconv.AppendBool(v[:0], a.Value.Bool())
		case slog.KindString:
			s := a.Value.String()
			if len(s) > 128 || !simple(s) {
				ok = false
				return false
			}
			p = quoted(v[:0], s)
		default:
			ok = false
			return false
		}
		add(quoted(k[:0], a.Key), p)
		return true
	})
	if !ok || len(raw)+2 > MaxLine {
		return record{}, false
	}
	return record{native: true, raw: append(raw, '}', '\n'), keys: append(keys, ']'), values: append(vals, ']')}, true
}

func simple(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 32 || c >= 127 || c == '"' || c == '\\' || c == '<' || c == '>' || c == '&' {
			return false
		}
	}
	return true
}
func quoted(dst []byte, s string) []byte {
	dst = append(dst, '"')
	dst = append(dst, s...)
	return append(dst, '"')
}
