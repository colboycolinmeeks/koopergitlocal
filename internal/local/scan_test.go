// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package local

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/colboycolinmeeks/koopergitlocal/internal/proc"
	"github.com/colboycolinmeeks/koopergitlocal/internal/testutil"
)

func TestParseRemotes(t *testing.T) {
	out := []byte("remote.origin.url https://github.com/me/a.git\n" +
		"remote.upstream.url git@github.com:them/a.git\n" +
		"remote.origin.url https://second.example/a.git\n" + // a second URL: git fetches from the first
		"remote.my.fork.url /srv/x\n" +
		"garbage\n")
	want := map[string]string{
		"origin":   "https://github.com/me/a.git",
		"upstream": "git@github.com:them/a.git",
		"my.fork":  "/srv/x",
	}
	if got := parseRemotes(out); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// TestScanAndMatch: a clone counts as local whatever its folder is called,
// only through its origin (not other remotes), and a plain folder with the
// repo's name doesn't count.
func TestScanAndMatch(t *testing.T) {
	f := testutil.NewFixture(t)
	// A clone of gamma that has origin pointing elsewhere and gamma only as
	// "upstream": it is not a clone of gamma.
	fork := filepath.Join(f.Root, "gamma-fork")
	testutil.Git(t, f.Root, "clone", "-q", f.Src.Repos[2].CloneURL, "gamma-fork")
	testutil.Git(t, fork, "remote", "rename", "origin", "upstream")
	testutil.Git(t, fork, "remote", "add", "origin", "https://example.test/me/gamma-fork.git")

	locals, err := Scan([]string{f.Root, filepath.Join(f.Base, "missing")}, false, 1, proc.NewCPULimiter())
	if err != nil {
		t.Fatal(err)
	}
	if len(locals) != 3 {
		t.Fatalf("found %d repos, want 3 (alpha-renamed, gamma-fork, notes): %+v", len(locals), locals)
	}
	byName := map[string]Repo{}
	for _, l := range locals {
		byName[filepath.Base(l.Path)] = l
	}
	if l := byName["notes"]; l.URL != "" || l.Err != "" {
		t.Errorf("notes: %+v, want no remote and no error", l)
	}
	if l := byName["gamma-fork"]; l.Remote != "origin" {
		t.Errorf("gamma-fork matched by %q, want origin", l.Remote)
	}

	got := map[string][]string{}
	for i, paths := range Match(f.Src.Repos, locals) {
		got[f.Src.Repos[i].Name] = paths
	}
	want := map[string][]string{"alpha": {filepath.Join(f.Root, "alpha-renamed")}, "beta": nil, "gamma": nil, "delta": nil}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Match = %v", got)
	}
}

func TestScanDepthAndHidden(t *testing.T) {
	testutil.NeedGit(t)
	root := t.TempDir()
	for _, d := range []string{"org/one", "org/two/deep", ".hidden", "top"} {
		p := filepath.Join(root, d)
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
		testutil.Git(t, p, "init", "-q")
	}
	// a repo inside a repo is never reported
	inner := filepath.Join(root, "top", "inner")
	if err := os.MkdirAll(inner, 0o755); err != nil {
		t.Fatal(err)
	}
	testutil.Git(t, inner, "init", "-q")

	names := func(hidden bool, depth int) []string {
		ls, err := Scan([]string{root}, hidden, depth, proc.NewCPULimiter())
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, l := range ls {
			rel, _ := filepath.Rel(root, l.Path)
			out = append(out, filepath.ToSlash(rel))
		}
		return out
	}
	for _, c := range []struct {
		hidden bool
		depth  int
		want   []string
	}{
		{false, 1, []string{"top"}},
		{true, 1, []string{".hidden", "top"}},
		{false, 2, []string{"org/one", "top"}},
		{false, 3, []string{"org/one", "org/two/deep", "top"}},
	} {
		if got := names(c.hidden, c.depth); !reflect.DeepEqual(got, c.want) {
			t.Errorf("hidden=%v depth=%d: got %v, want %v", c.hidden, c.depth, got, c.want)
		}
	}
}

func TestScanRootIsFile(t *testing.T) {
	f := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(f, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Scan([]string{f}, false, 1, proc.NewCPULimiter()); err == nil {
		t.Error("want an error for a root that is a file")
	}
}
