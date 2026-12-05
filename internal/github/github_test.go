// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package github

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const page1 = `[
 {"name":"zeta","full_name":"me/zeta","owner":{"login":"me"},"description":null,
  "private":true,"fork":false,"archived":false,"html_url":"https://github.com/me/zeta",
  "clone_url":"https://github.com/me/zeta.git","ssh_url":"git@github.com:me/zeta.git",
  "default_branch":"main","pushed_at":"2026-11-01T10:00:00Z"},
 {"name":"Alpha","full_name":"org/Alpha","owner":{"login":"org"},"description":"the first",
  "private":false,"fork":true,"archived":true,"html_url":"https://github.com/org/Alpha",
  "clone_url":"https://github.com/org/Alpha.git","ssh_url":"git@github.com:org/Alpha.git",
  "default_branch":"dev","pushed_at":null}
]`

const page2 = `[
 {"name":"zeta","full_name":"me/zeta","owner":{"login":"me"}},
 {"name":"alpha","full_name":"me/alpha","owner":{"login":"me"},
  "clone_url":"https://github.com/me/alpha.git"}
]`

func TestParseRepos(t *testing.T) {
	repos, err := parseRepos(strings.NewReader(page1 + "\n" + page2))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, r := range repos {
		names = append(names, r.FullName)
	}
	// deduplicated, sorted by name ignoring case, then owner
	if got := strings.Join(names, " "); got != "me/alpha org/Alpha me/zeta" {
		t.Fatalf("order = %q", got)
	}
	a := repos[1]
	if a.Owner != "org" || a.Description != "the first" || a.Private || !a.Fork || !a.Archived ||
		a.DefaultBranch != "dev" || !a.PushedAt.IsZero() || a.URL != "https://github.com/org/Alpha" {
		t.Errorf("org/Alpha = %+v", a)
	}
	z := repos[2]
	if !z.Private || z.Description != "" || z.PushedAt.Format(time.RFC3339) != "2026-11-01T10:00:00Z" {
		t.Errorf("me/zeta = %+v", z)
	}
	if _, err := parseRepos(strings.NewReader(`[{"name":`)); err == nil {
		t.Error("want an error for truncated output")
	}
	if rs, err := parseRepos(strings.NewReader("")); err != nil || len(rs) != 0 {
		t.Errorf("empty output: %v, %v", rs, err)
	}
}

func TestFilterOwners(t *testing.T) {
	repos, _ := parseRepos(strings.NewReader(page1))
	if got := filterOwners(repos, []string{"ORG"}); len(got) != 1 || got[0].FullName != "org/Alpha" {
		t.Errorf("got %+v", got)
	}
	if got := filterOwners(repos, nil); len(got) != 2 {
		t.Errorf("no owners should keep all, got %d", len(got))
	}
}

// fakeGh puts a gh on PATH that logs its arguments, prints pagesFile for
// `gh api`, and for `gh repo clone` makes the folder; or fails with msg.
func fakeGh(t *testing.T, failMsg string) (logFile string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell script")
	}
	dir := t.TempDir()
	logFile = filepath.Join(dir, "log")
	pages := filepath.Join(dir, "pages.json")
	if err := os.WriteFile(pages, []byte(page1+page2), 0o644); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\necho \"$@\" >> '" + logFile + "'\n"
	if failMsg != "" {
		script += "echo '" + failMsg + "' >&2\necho 'second line' >&2\nexit 1\n"
	} else {
		script += "case \"$1\" in\napi) cat '" + pages + "';;\nrepo) mkdir -p \"$4/.git\";;\nesac\n"
	}
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return logFile
}

func TestGhSource(t *testing.T) {
	logFile := fakeGh(t, "")
	src := CLI{Owners: []string{"me"}}
	repos, err := src.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 2 || repos[0].FullName != "me/alpha" || repos[1].FullName != "me/zeta" {
		t.Fatalf("List = %+v", repos)
	}
	dest := filepath.Join(t.TempDir(), "zeta")
	if err := src.Clone(context.Background(), repos[1], dest); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dest, ".git")); err != nil {
		t.Error("clone did not create the folder")
	}
	log, _ := os.ReadFile(logFile)
	want := "api --paginate user/repos?per_page=100&affiliation=owner,collaborator,organization_member\n" +
		"repo clone me/zeta " + dest + " -- --quiet\n"
	if string(log) != want {
		t.Errorf("gh was run as:\n%s\nwant:\n%s", log, want)
	}
}

func TestGhSourceError(t *testing.T) {
	fakeGh(t, "To get started with GitHub CLI, please run:  gh auth login")
	_, err := CLI{}.List(context.Background())
	if err == nil || err.Error() != "gh: To get started with GitHub CLI, please run:  gh auth login" {
		t.Errorf("err = %v", err)
	}
	err = CLI{}.Clone(context.Background(), Remote{FullName: "me/x"}, t.TempDir())
	if err == nil || !strings.HasPrefix(err.Error(), "To get started") {
		t.Errorf("clone err = %v", err)
	}
}

func TestGhMissing(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	_, err := CLI{}.List(context.Background())
	if err == nil || !strings.Contains(err.Error(), "gh is not installed") {
		t.Errorf("err = %v", err)
	}
}
