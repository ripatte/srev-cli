package main

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// Mode names the unit that Reverse operates on. The zero value is treated as
// ModeRunes by ParseMode so the CLI works without an explicit flag.
type Mode string

const (
	// ModeRunes reverses the order of Unicode code points.
	ModeRunes Mode = "runes"
	// ModeWords reverses the order of whitespace-delimited word tokens.
	ModeWords Mode = "words"
)

// ErrUnknownMode reports a mode token outside the supported set.
var ErrUnknownMode = errors.New("unknown mode")

// ParseMode maps a raw flag value onto a Mode. Case and surrounding spaces are
// ignored; an empty value falls back to ModeRunes.
func ParseMode(raw string) (Mode, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", string(ModeRunes):
		return ModeRunes, nil
	case string(ModeWords):
		return ModeWords, nil
	default:
		return "", fmt.Errorf("%w: %q", ErrUnknownMode, raw)
	}
}

// Reverse dispatches on mode and returns the transformed string. An unknown
// mode is rejected rather than silently treated as the default.
func Reverse(s string, mode Mode) (string, error) {
	switch mode {
	case ModeRunes:
		return ReverseRunes(s), nil
	case ModeWords:
		return ReverseWords(s), nil
	default:
		return "", fmt.Errorf("%w: %q", ErrUnknownMode, string(mode))
	}
}

// ReverseRunes reverses code points in place. Invalid UTF-8 bytes decode to
// U+FFFD, matching the behaviour of a plain []rune conversion.
func ReverseRunes(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

// ReverseWords reverses the order of word tokens while leaving the runs of
// whitespace between them at their original positions, so column layout of the
// input survives a single pass.
func ReverseWords(s string) string {
	type token struct {
		text string
		word bool
	}
	tokens := make([]token, 0, 16)
	start := 0
	inWord := false
	first := true
	for i, r := range s {
		w := !unicode.IsSpace(r)
		if first {
			inWord = w
			first = false
			continue
		}
		if w != inWord {
			tokens = append(tokens, token{text: s[start:i], word: inWord})
			start = i
			inWord = w
		}
	}
	if !first && start < len(s) {
		tokens = append(tokens, token{text: s[start:], word: inWord})
	}
	positions := make([]int, 0, len(tokens))
	for i, t := range tokens {
		if t.word {
			positions = append(positions, i)
		}
	}
	for i, j := 0, len(positions)-1; i < j; i, j = i+1, j-1 {
		a, b := positions[i], positions[j]
		tokens[a].text, tokens[b].text = tokens[b].text, tokens[a].text
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, t := range tokens {
		b.WriteString(t.text)
	}
	return b.String()
}

// CountRunes reports the number of code points in s.
func CountRunes(s string) int {
	return len([]rune(s))
}
