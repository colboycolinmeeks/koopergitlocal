// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

// Package local finds the git repositories in the user's folders, reads
// which remote each one is a clone of, and matches them with the
// repositories on GitHub.
package local

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/colboycolinmeeks/koopergitlocal/internal/proc"
)

// gitTimeout bounds reading one repository's remotes.
var gitTimeout = 15 * time.Second

// Repo is a git repository found under one of the scanned folders.
type Repo struct {
	Path   string
	Remote string // name of the remote it is matched by: origin, else the first one
	URL    string // that remote's URL; "" if the repo has no remotes
	Key    string // RemoteKey(URL)
	Err    string // why its remotes could not be read
}

// Scan finds the git repositories in roots (folders directly inside
// each one; with depth above 1 also inside folders that aren't repos) and
// reads each one's remote. A root that doesn't exist yet has no repos: that
// is the usual state on a new machine. Any other error reading a root is
// returned.
func Scan(roots []string, showHidden bool, depth int, lim proc.Limiter) ([]Repo, error) {
	var paths []string
	seen := map[string]bool{}
	for _, root := range roots {
		found, err := findRepos(root, showHidden, depth)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		for _, p := range found {
			if !seen[p] {
				seen[p] = true
				paths = append(paths, p)
			}
		}
	}
	out := make([]Repo, len(paths))
	var wg sync.WaitGroup
	for i, p := range paths {
		wg.Add(1)
		go func() {
			defer wg.Done()
			lim.Do(func() { out[i] = readRemote(p) })
		}()
	}
	wg.Wait()
	return out, nil
}

// findRepos lists the repositories under root, never looking inside one.
// Symlinks to folders are followed; depth bounds any loop.
func findRepos(root string, showHidden bool, depth int) ([]string, error) {
	var out []string
	var walk func(dir string, level int) error
	walk = func(dir string, level int) error {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, e := range entries {
			name := e.Name()
			if !showHidden && strings.HasPrefix(name, ".") {
				continue
			}
			path := filepath.Join(dir, name)
			if info, err := os.Stat(path); err != nil || !info.IsDir() {
				continue
			}
			if isRepo(path) {
				out = append(out, path)
			} else if level < depth {
				walk(path, level+1) // errors below the top are skipped
			}
		}
		return nil
	}
	if err := walk(root, 1); err != nil {
		return nil, err
	}
	sort.Strings(out)
	return out, nil
}

// isRepo reports whether dir is the top of a git work tree. A `.git` file
// (rather than directory) is used by worktrees and submodules.
func isRepo(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil
}

// readRemote reads the repository's remote URLs and picks the one it is
// matched by: origin if there is one, else the first in name order. Using
// one remote keeps the match one to one: a fork with an "upstream" remote
// counts as a clone of the fork, not of its parent too.
//
// `git config` reads configuration only; it runs no hooks or helpers.
func readRemote(path string) Repo {
	lr := Repo{Path: path}
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "-C", path, "config", "--get-regexp", `^remote\..*\.url$`)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	cmd.WaitDelay = 2 * time.Second
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	var exit *exec.ExitError
	switch {
	case ctx.Err() != nil:
		lr.Err = "git timed out"
		return lr
	case errors.As(err, &exit) && exit.ExitCode() == 1 && stderr.Len() == 0:
		return lr // no remotes: git config exits 1 when nothing matches
	case err != nil:
		lr.Err = proc.FirstLine(stderr.String(), err.Error())
		return lr
	}
	remotes := parseRemotes(out)
	if len(remotes) == 0 {
		return lr
	}
	names := make([]string, 0, len(remotes))
	for n := range remotes {
		names = append(names, n)
	}
	sort.Strings(names)
	lr.Remote = names[0]
	if _, ok := remotes["origin"]; ok {
		lr.Remote = "origin"
	}
	lr.URL = remotes[lr.Remote]
	lr.Key = RemoteKey(lr.URL)
	return lr
}

// parseRemotes parses `git config --get-regexp '^remote\..*\.url$'`:
// "remote.<name>.url <url>" per line. A remote with several URLs keeps the
// first, which is the one git fetches from.
func parseRemotes(out []byte) map[string]string {
	m := map[string]string{}
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		k, v, ok := strings.Cut(sc.Text(), " ")
		if !ok {
			continue
		}
		name, ok := strings.CutPrefix(k, "remote.")
		if !ok {
			continue
		}
		name, ok = strings.CutSuffix(name, ".url")
		if _, dup := m[name]; ok && !dup {
			m[name] = strings.TrimSpace(v)
		}
	}
	return m
}

// DirNames lists everything in dir, keyed by lower-cased name: a clone
// can't go where anything of that name exists, and on macOS and Windows
// names differing only in case are the same file.
func DirNames(dir string) map[string]string {
	out := map[string]string{}
	entries, _ := os.ReadDir(dir) // a folder that doesn't exist yet is empty
	for _, e := range entries {
		out[strings.ToLower(e.Name())] = e.Name()
	}
	return out
}
