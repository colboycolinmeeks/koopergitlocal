// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/colboycolinmeeks/koopergitlocal/internal/github"
	"github.com/colboycolinmeeks/koopergitlocal/internal/testutil"
	"github.com/colboycolinmeeks/koopergitlocal/internal/ui"
	"github.com/colboycolinmeeks/koopergitlocal/internal/version"
)

func useSource(t *testing.T, src github.Source) {
	old := newSource
	newSource = func([]string) github.Source { return src }
	t.Cleanup(func() { newSource = old })
}

func TestRunPrintAndJSON(t *testing.T) {
	f := testutil.NewFixture(t)
	useSource(t, f.Src)
	var out, errb bytes.Buffer
	if code := run([]string{"-p", f.Root}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 5 || !strings.Contains(lines[1], "local") || !strings.Contains(lines[1], "alpha-renamed") ||
		!strings.Contains(lines[2], "name taken") {
		t.Errorf("table:\n%s", out.String())
	}

	// with -dest, beta's name is free there and repos cloned there count
	dest := filepath.Join(f.Base, "other")
	testutil.Git(t, f.Base, "clone", "-q", f.Src.Repos[3].CloneURL, filepath.Join(dest, "gamma"))
	out.Reset()
	if code := run([]string{"-json", "-dest", dest, f.Root}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	var got []ui.JSONRepo
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	status := map[string]string{}
	for _, r := range got {
		status[r.Name] = r.Status
	}
	want := map[string]string{"alpha": "local", "beta": "not local", "delta": "not local", "gamma": "local"}
	for k, v := range want {
		if status[k] != v {
			t.Errorf("%s: %q, want %q (all: %v)", k, status[k], v, status)
		}
	}
}

// TestRunMissingRoot: a root that doesn't exist yet is fine (a new
// machine): nothing is local.
func TestRunMissingRoot(t *testing.T) {
	f := testutil.NewFixture(t)
	useSource(t, f.Src)
	var out, errb bytes.Buffer
	if code := run([]string{"-p", filepath.Join(f.Base, "nope")}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if n := strings.Count(out.String(), "not local"); n != 4 {
		t.Errorf("%d not local, want 4:\n%s", n, out.String())
	}
}

func TestRunExitCodes(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	useSource(t, testutil.FakeSource{})
	for _, c := range []struct {
		args []string
		code int
		out  string
	}{
		{[]string{"-version"}, 0, "Kooper Git Local (kgl) " + version.Version},
		{[]string{"--version"}, 0, "  Release:     " + version.ReleaseName()},
		{[]string{"--changelog"}, 0, "# Changelog"},
		{[]string{"--release-notes", "v" + version.Version}, 0, "**Kooper Git Local " + version.Version},
		{[]string{"--release-notes", "0.0.1"}, 1, "no release notes"},
		{[]string{"-h"}, 0, "Usage: kgl"},
		{[]string{"-nope"}, 2, "flag provided but not defined"},
		{[]string{"a", "b"}, 2, "Usage"},
		{[]string{"-depth", "0"}, 2, "Usage"},
		{[]string{"-p", "-theme", "pink"}, 2, "unknown theme"},
		{[]string{"-p", file}, 1, "is not a folder"},
		{[]string{"-p", "-dest", file, "."}, 1, "is not a folder"},
	} {
		var out, errb bytes.Buffer
		code := run(c.args, &out, &errb)
		if code != c.code || !strings.Contains(out.String()+errb.String(), c.out) {
			t.Errorf("%v: exit %d (want %d), output %q (want %q)", c.args, code, c.code, out.String()+errb.String(), c.out)
		}
	}
}

func TestRunListError(t *testing.T) {
	useSource(t, testutil.FakeSource{Err: os.ErrPermission})
	var out, errb bytes.Buffer
	if code := run([]string{"-p", t.TempDir()}, &out, &errb); code != 1 || !strings.Contains(errb.String(), "permission") {
		t.Errorf("exit %d, %q", code, errb.String())
	}
}

func TestVersionReportFolder(t *testing.T) {
	t.Setenv(rootEnv, "")
	var out bytes.Buffer
	run([]string{"--version"}, &out, &out)
	if !strings.Contains(out.String(), "Folder:      ~/git\n") {
		t.Fatalf("default folder missing:\n%s", out.String())
	}
	t.Setenv(rootEnv, "/srv/src")
	out.Reset()
	run([]string{"--version"}, &out, &out)
	if !strings.Contains(out.String(), "Folder:      /srv/src (from $"+rootEnv+")") {
		t.Fatalf("KGL_ROOT folder missing:\n%s", out.String())
	}
}
