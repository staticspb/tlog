package tlog

import (
	"encoding/json"
	"log/slog"
	"strconv"
	"time"
)

// flatRecord handles common scalar events using caller-owned scratch space.
// Delegate deep groups and custom values to the full JSON path.
func flatRecord(r slog.Record, bound []field, buf *[512]byte) (record, bool) {
	if r.NumAttrs()+len(bound) > 12 || len(r.Message) > 192 {
		return record{}, false
	}
	var cuts [15]uint8
	n := 0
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
		if len(vals) <= 255 {
			cuts[n] = uint8(len(vals))
		}
		n++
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
	ascii := len(bound) == 0
	r.Attrs(func(a slog.Attr) bool {
		if len(a.Key) > 80 || !simple(a.Key) {
			ok = false
			return false
		}
		var k [82]byte
		var v [130]byte
		var p []byte
		if a.Value.Kind() == slog.KindGroup {
			// Empty or anonymous groups require flattening on the general path.
			fields := a.Value.Group()
			if a.Key == "" || len(fields) == 0 || len(fields) > 12 {
				ok = false
				return false
			}
			ascii = false
			p = append(v[:0], '{')
			for i, f := range fields {
				if len(f.Key) > 80 || !simple(f.Key) {
					ok = false
					return false
				}
				if i > 0 {
					p = append(p, ',')
				}
				p = append(quoted(p, f.Key), ':')
				p = scalarValue(p, f.Value, &ascii)
				if p == nil {
					ok = false
					return false
				}
			}
			p = append(p, '}')
		} else {
			p = scalarValue(v[:0], a.Value, &ascii)
			if p == nil {
				ok = false
				return false
			}
		}
		add(quoted(k[:0], a.Key), p)
		return true
	})
	if !ok || len(raw)+2 > MaxLine {
		return record{}, false
	}
	if len(vals) > 255 {
		cuts = [15]uint8{}
	}
	return record{cuts: cuts, ascii: ascii, raw: append(raw, '}', '\n'), keys: append(keys, ']'), values: append(vals, ']')}, true
}

// Resolve no custom values here. A fallback must never invoke a user
// LogValuer or Marshaler twice.
func scalarValue(dst []byte, v slog.Value, ascii *bool) []byte {
	switch v.Kind() {
	case slog.KindInt64:
		return strconv.AppendInt(dst, v.Int64(), 10)
	case slog.KindUint64:
		return strconv.AppendUint(dst, v.Uint64(), 10)
	case slog.KindBool:
		return strconv.AppendBool(dst, v.Bool())
	case slog.KindString:
		s := v.String()
		if len(s) > 128 {
			return nil
		}
		if simple(s) {
			return quoted(dst, s)
		}
		*ascii = false
		p, _ := json.Marshal(s)
		return append(dst, p...)
	}
	return nil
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
