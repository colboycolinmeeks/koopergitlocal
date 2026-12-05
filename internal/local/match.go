// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package local

import (
	"net/url"
	"path/filepath"
	"strings"

	"github.com/colboycolinmeeks/koopergitlocal/internal/github"
)

// RemoteKey normalises a repository URL so that every way of writing the
// same repository gives the same key: "host/owner/name" in lower case, with
// no scheme, user, port or ".git". All of these give "github.com/me/app":
//
//	https://github.com/me/app.git
//	https://user@github.com/me/app
//	git@github.com:me/app.git
//	ssh://git@ssh.github.com:443/me/app.git
//
// A local path gives "file:" and the cleaned path. "" gives "".
func RemoteKey(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	var host, path string
	switch {
	case strings.Contains(s, "://"):
		u, err := url.Parse(s)
		if err != nil {
			return strings.ToLower(s)
		}
		if u.Scheme == "file" {
			return "file:" + trimGit(filepath.Clean(filepath.FromSlash(u.Path)))
		}
		host, path = u.Hostname(), u.Path
	case isSCPLike(s):
		// [user@]host:path, git's short ssh form
		at := strings.LastIndex(s[:strings.Index(s, ":")], "@")
		host, path, _ = strings.Cut(s[at+1:], ":")
	default:
		return "file:" + trimGit(filepath.Clean(s))
	}
	host = strings.ToLower(host)
	switch host {
	case "ssh.github.com", "www.github.com":
		host = "github.com"
	}
	path = strings.Trim(path, "/")
	return strings.ToLower(host + "/" + trimGit(path))
}

// isSCPLike reports whether s is git's "host:path" form: a colon before any
// slash, and not a Windows drive letter ("C:\repo").
func isSCPLike(s string) bool {
	colon := strings.Index(s, ":")
	if colon < 0 {
		return false
	}
	if slash := strings.IndexAny(s, `/\`); slash >= 0 && slash < colon {
		return false
	}
	return colon > 1 // "C:" is a drive
}

func trimGit(p string) string {
	p = strings.TrimRight(p, `/\`)
	return strings.TrimSuffix(p, ".git")
}

// Keys returns the normalised forms of every URL r can be cloned from, for
// matching against local remotes.
func Keys(r github.Remote) []string {
	var out []string
	for _, u := range []string{r.CloneURL, r.SSHURL, r.URL} {
		if k := RemoteKey(u); k != "" {
			out = append(out, k)
		}
	}
	return out
}

// Match pairs repositories with their local clones: a local repo is a
// clone of a remote when its matched remote URL (see readRemote) is one of
// the remote's URLs. It returns, for each remote, the paths of its clones.
func Match(remotes []github.Remote, locals []Repo) [][]string {
	byKey := map[string][]string{}
	for _, l := range locals {
		if l.Key != "" {
			byKey[l.Key] = append(byKey[l.Key], l.Path)
		}
	}
	out := make([][]string, len(remotes))
	for i, r := range remotes {
		seen := map[string]bool{}
		for _, k := range Keys(r) {
			for _, p := range byKey[k] {
				if !seen[p] {
					seen[p] = true
					out[i] = append(out[i], p)
				}
			}
		}
	}
	return out
}
