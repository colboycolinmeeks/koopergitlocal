// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package local

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExpandHome(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip(err)
	}
	for in, want := range map[string]string{
		"~":       home,
		"~/git":   filepath.Join(home, "git"),
		" ~/git ": filepath.Join(home, "git"),
		"/tmp/x/": "/tmp/x",
	} {
		if got, err := ExpandHome(in); err != nil || got != want {
			t.Errorf("ExpandHome(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := ExpandHome("  "); err == nil {
		t.Error("want an error for an empty folder")
	}
	if got := TildePath(filepath.Join(home, "git")); got != filepath.Join("~", "git") {
		t.Errorf("tildePath = %q", got)
	}
}
