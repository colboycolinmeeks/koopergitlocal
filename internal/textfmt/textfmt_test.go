// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package textfmt

import (
	"fmt"
	"testing"
	"time"
)

func mustTime(t *testing.T, s string) time.Time {
	t.Helper()
	tm, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return tm
}

func TestAgo(t *testing.T) {
	now := mustTime(t, "2026-12-04T12:00:00Z")
	for d, want := range map[string]string{
		"2026-12-04T11:59:30Z": "just now",
		"2026-12-04T11:15:00Z": "45m ago",
		"2026-12-03T00:00:00Z": "36h ago",
		"2026-11-01T12:00:00Z": "33d ago",
		"2026-06-04T12:00:00Z": "6mo ago",
		"2023-12-04T12:00:00Z": "3y ago",
	} {
		if got := Ago(mustTime(t, d), now); got != want {
			t.Errorf("Ago(%s) = %q, want %q", d, got, want)
		}
	}
}

func TestPlural(t *testing.T) {
	if got := fmt.Sprint(Plural(1, "repo"), " ", Plural(3, "repo")); got != "1 repo 3 repos" {
		t.Error(got)
	}
}

func TestCleanAndPad(t *testing.T) {
	for in, want := range map[string]string{
		"plain":       "plain",
		"a\x1b[2Jb":   "a?[2Jb",
		"bell\a":      "bell?",
		"c1\u009bx":   "c1?x",
		"bad\xffutf8": "bad?utf8",
		"wide 日本 ok":  "wide 日本 ok",
		"tab\there":   "tab?here",
	} {
		if got := Clean(in); got != want {
			t.Errorf("Clean(%q) = %q, want %q", in, got, want)
		}
	}
	if got := Pad("abc", 5); got != "abc  " {
		t.Errorf("Pad short = %q", got)
	}
	if got := Pad("abcdef", 4); got != "abc…" {
		t.Errorf("Pad long = %q", got)
	}
	if got := Pad("日本語", 4); got != "日… " {
		t.Errorf("Pad wide = %q", got)
	}
}
