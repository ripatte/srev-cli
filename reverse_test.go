package main

import (
	"errors"
	"testing"
)

func TestParseMode(t *testing.T) {
	cases := []struct {
		raw     string
		want    Mode
		wantErr bool
	}{
		{"", ModeRunes, false},
		{"runes", ModeRunes, false},
		{"WORDS", ModeWords, false},
		{" words ", ModeWords, false},
		{"chars", "", true},
	}
	for _, c := range cases {
		got, err := ParseMode(c.raw)
		if c.wantErr {
			if !errors.Is(err, ErrUnknownMode) {
				t.Fatalf("ParseMode(%q) error = %v, want ErrUnknownMode", c.raw, err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("ParseMode(%q) unexpected error: %v", c.raw, err)
		}
		if got != c.want {
			t.Fatalf("ParseMode(%q) = %q, want %q", c.raw, got, c.want)
		}
	}
}

func TestReverseRunes(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", ""},
		{"a", "a"},
		{"abc", "cba"},
		{"héllo", "olléh"},
		{"日本語", "語本日"},
		{"a b", "b a"},
	}
	for _, c := range cases {
		if got := ReverseRunes(c.in); got != c.want {
			t.Errorf("ReverseRunes(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestReverseWords(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", ""},
		{"alpha", "alpha"},
		{"alpha beta", "beta alpha"},
		{"alpha  beta", "beta  alpha"},
		{"  lead trail  ", "  trail lead  "},
		{"a\tb\nc", "c\tb\na"},
	}
	for _, c := range cases {
		if got := ReverseWords(c.in); got != c.want {
			t.Errorf("ReverseWords(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestReverseDispatch(t *testing.T) {
	got, err := Reverse("alpha beta", ModeWords)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "beta alpha" {
		t.Fatalf("Reverse words = %q, want %q", got, "beta alpha")
	}
	if _, err := Reverse("x", Mode("bogus")); !errors.Is(err, ErrUnknownMode) {
		t.Fatalf("Reverse bogus error = %v, want ErrUnknownMode", err)
	}
}

func TestCountRunes(t *testing.T) {
	if n := CountRunes(""); n != 0 {
		t.Fatalf("CountRunes empty = %d, want 0", n)
	}
	if n := CountRunes("日本語"); n != 3 {
		t.Fatalf("CountRunes unicode = %d, want 3", n)
	}
}
