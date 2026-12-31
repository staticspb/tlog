package main

import (
	"errors"
	"sync"

	"github.com/dlclark/regexp2/v2"
	"github.com/tiktoken-go/tokenizer"
)

// Registration keys from tiktoken-go/tokenizer v0.10.0, codec/{o,cl}*base.go
// (MIT, see THIRD_PARTY.md). Keep this compatibility adapter in the executable.
// The generated splitter in this version stops at the first newline run in
// "\r\n    \r\n". A greedy match must include the last line break as well.
const (
	oPattern  = `[^\r\n\p{L}\p{N}]?[\p{Lu}\p{Lt}\p{Lm}\p{Lo}\p{M}]*[\p{Ll}\p{Lm}\p{Lo}\p{M}]+(?i:'s|'t|'re|'ve|'m|'ll|'d)?|[^\r\n\p{L}\p{N}]?[\p{Lu}\p{Lt}\p{Lm}\p{Lo}\p{M}]+[\p{Ll}\p{Lm}\p{Lo}\p{M}]*(?i:'s|'t|'re|'ve|'m|'ll|'d)?|\p{N}{1,3}| ?[^\s\p{L}\p{N}]+[\r\n/]*|\s*[\r\n]+|\s+(?!\S)|\s+`
	clPattern = `(?i:'s|'t|'re|'ve|'m|'ll|'d)|[^\r\n\p{L}\p{N}]?\p{L}+|\p{N}{1,3}| ?[^\s\p{L}\p{N}]+[\r\n]*|\s*[\r\n]+|\s+(?!\S)|\s+`
)

var prepareCounters = sync.OnceValue(func() error {
	for _, pattern := range []string{oPattern, clPattern} {
		// Compile uses the interpreter. Register only these two exact tokenizer
		// patterns. Continue using the library's vocabulary and heap-based BPE.
		re, err := regexp2.Compile(pattern)
		if err != nil {
			return err
		}
		regexp2.RegisterEngine(pattern, regexp2.RuntimeEngineData{
			CapSize:       1,
			FindFirstChar: func(r *regexp2.Runner) bool { return r.Runtextpos < r.Runtextend },
			Execute: func(r *regexp2.Runner) error {
				start := r.Runtextpos
				match, err := re.FindRunesMatchStartingAt(r.Runtext, start)
				if err != nil {
					return err
				}
				if match == nil || match.RuneIndex != start || match.RuneLength == 0 {
					return errors.New("token splitter lost coverage")
				}
				r.Runtextpos = start + match.RuneLength
				r.Capture(0, start, r.Runtextpos)
				return nil
			},
		}, regexp2.None)
	}
	return nil
})

func counter(name string) (tokenizer.Codec, error) {
	if err := prepareCounters(); err != nil {
		return nil, err
	}
	return tokenizer.Get(tokenizer.Encoding(name))
}
