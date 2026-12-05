// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

// Package testutil builds real git repositories for tests: bare
// repositories that stand in for GitHub, and a git folder with clones in
// it. Tests need git, but no network and no gh.
package testutil

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/colboycolinmeeks/koopergitlocal/internal/github"
	"github.com/colboycolinmeeks/koopergitlocal/internal/proc"
)

// FakeSource lists fixed repos and clones with plain git.
type FakeSource struct {
	Repos     []github.Remote
	Err       error
	FailClone map[string]string // full name → error message
}

func (f FakeSource) List(context.Context) ([]github.Remote, error) {
	if f.Err != nil {
		return nil, f.Err
	}
	return append([]github.Remote(nil), f.Repos...), nil
}

func (f FakeSource) Clone(ctx context.Context, r github.Remote, dest string) error {
	if msg := f.FailClone[r.FullName]; msg != "" {
		return &cloneError{msg}
	}
	_, err := proc.Run(ctx, time.Minute, "git", "clone", "--quiet", r.CloneURL, dest)
	return err
}

type cloneError struct{ s string }

func (e *cloneError) Error() string { return e.s }

// NeedGit skips the test when git isn't installed.
func NeedGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
}

// Git runs git in dir, isolated from the user's git configuration, and
// fails the test on error.
func Git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com",
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

// IsRepo reports whether dir has a .git entry.
func IsRepo(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil
}

// BareRepo makes a bare repository with one commit at base/owner/name.git
// and returns it as a Remote whose clone URL is that path.
func BareRepo(t *testing.T, base, owner, name string) github.Remote {
	t.Helper()
	work := filepath.Join(base, "work", owner, name)
	bare := filepath.Join(base, "remotes", owner, name+".git")
	for _, d := range []string{work, filepath.Dir(bare)} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	Git(t, work, "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(work, "README"), []byte(name+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	Git(t, work, "add", ".")
	Git(t, work, "commit", "-q", "-m", "first")
	Git(t, base, "clone", "-q", "--bare", work, bare)
	return github.Remote{
		Name: name, FullName: owner + "/" + name, Owner: owner,
		URL: "https://example.test/" + owner + "/" + name, CloneURL: bare,
		DefaultBranch: "main", PushedAt: time.Now().Add(-time.Hour),
	}
}

// Fixture is a set of remotes me/alpha, me/beta, me/gamma and other/delta
// (in Src.Repos, sorted), and a git folder Root holding:
//
//	alpha-renamed  a clone of alpha under another name   → alpha is local
//	beta           a plain folder                        → beta's name is taken
//	notes          a repo with no remote
type Fixture struct {
	Base, Root string
	Src        FakeSource
}

// NewFixture builds a Fixture in a temporary folder.
func NewFixture(t *testing.T) Fixture {
	t.Helper()
	NeedGit(t)
	base := t.TempDir()
	alpha := BareRepo(t, base, "me", "alpha")
	beta := BareRepo(t, base, "me", "beta")
	gamma := BareRepo(t, base, "me", "gamma")
	delta := BareRepo(t, base, "other", "delta")
	root := filepath.Join(base, "git")
	if err := os.MkdirAll(filepath.Join(root, "beta"), 0o755); err != nil {
		t.Fatal(err)
	}
	Git(t, root, "clone", "-q", alpha.CloneURL, "alpha-renamed")
	if err := os.MkdirAll(filepath.Join(root, "notes"), 0o755); err != nil {
		t.Fatal(err)
	}
	Git(t, filepath.Join(root, "notes"), "init", "-q")
	repos := []github.Remote{alpha, beta, gamma, delta}
	github.SortRemotes(repos)
	return Fixture{Base: base, Root: root, Src: FakeSource{Repos: repos}}
}
