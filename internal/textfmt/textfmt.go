// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

// Package textfmt formats text for the terminal. Clean is the safety rule
// every piece of outside text (repo names, descriptions, paths, error
// messages) passes through before it is written to the screen.
package textfmt

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mattn/go-runewidth"
)

// Ago describes how long before now t was: "just now", "5m ago", "3h ago",
// "2d ago", "4mo ago", "2y ago".
func Ago(t, now time.Time) string {
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d/time.Minute))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh ago", int(d/time.Hour))
	case d < 60*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d/(24*time.Hour)))
	case d < 730*24*time.Hour:
		return fmt.Sprintf("%dmo ago", int(d/(30*24*time.Hour)))
	}
	return fmt.Sprintf("%dy ago", int(d/(365*24*time.Hour)))
}

// Plural returns "1 word" or "n words".
func Plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}

// Clean makes s safe to write to a terminal by replacing control
// characters (C0, DEL, C1) and invalid UTF-8 with '?'. Repo names,
// descriptions, paths and error messages come from elsewhere; an escape
// sequence in one could otherwise rewrite the screen or set the clipboard.
func Clean(s string) string {
	unsafe := func(r rune, size int) bool {
		return r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) ||
			(r == utf8.RuneError && size == 1)
	}
	i := 0
	for i < len(s) {
		r, size := utf8.DecodeRuneInString(s[i:])
		if unsafe(r, size) {
			break
		}
		i += size
	}
	if i == len(s) {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	b.WriteString(s[:i])
	for i < len(s) {
		r, size := utf8.DecodeRuneInString(s[i:])
		if unsafe(r, size) {
			b.WriteByte('?')
		} else {
			b.WriteString(s[i : i+size])
		}
		i += size
	}
	return b.String()
}

// Pad cleans s, then truncates or right-pads it to exactly w display cells.
func Pad(s string, w int) string {
	s = Clean(s)
	if runewidth.StringWidth(s) > w {
		s = runewidth.Truncate(s, w, "…")
	}
	return runewidth.FillRight(s, w)
}
