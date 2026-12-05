// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

// Package github lists the repositories a user can access on GitHub and
// clones them, through the GitHub CLI (gh), so kgl never handles tokens.
package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/colboycolinmeeks/koopergitlocal/internal/proc"
)

// listTimeout bounds asking GitHub for the list of repositories (every
// page of it).
var listTimeout = 90 * time.Second

// cloneTimeout bounds a single clone. Big repositories over a slow link take
// a while, so it is generous; it only exists so that a hung connection is
// eventually reported.
var cloneTimeout = 30 * time.Minute

// Remote is one repository available on GitHub.
type Remote struct {
	Name          string    `json:"name"`
	FullName      string    `json:"full_name"` // "owner/name"
	Owner         string    `json:"owner"`
	Description   string    `json:"description,omitempty"`
	Private       bool      `json:"private"`
	Fork          bool      `json:"fork"`
	Archived      bool      `json:"archived"`
	URL           string    `json:"url"`       // web page
	CloneURL      string    `json:"clone_url"` // https
	SSHURL        string    `json:"ssh_url,omitempty"`
	DefaultBranch string    `json:"default_branch,omitempty"`
	PushedAt      time.Time `json:"pushed_at"`
}

// Source is where the list of available repositories comes from, and how
// they are cloned. CLI is the real one; tests use their own.
type Source interface {
	List(ctx context.Context) ([]Remote, error)
	Clone(ctx context.Context, r Remote, dest string) error
}

// CLI uses the GitHub CLI, so it has the user's login, works for private
// repos, and honours their git_protocol setting and GH_HOST.
type CLI struct {
	Owners []string // only repos owned by these (case-insensitive); all if empty
}

// List returns every repository the logged-in user can access: their own,
// their organisations', and those they collaborate on.
func (g CLI) List(ctx context.Context) ([]Remote, error) {
	out, err := proc.Run(ctx, listTimeout, "gh", "api", "--paginate",
		"user/repos?per_page=100&affiliation=owner,collaborator,organization_member")
	if err != nil {
		return nil, fmt.Errorf("gh: %w", err)
	}
	repos, err := parseRepos(bytes.NewReader(out))
	if err != nil {
		return nil, fmt.Errorf("reading gh output: %w", err)
	}
	return filterOwners(repos, g.Owners), nil
}

// Clone runs `gh repo clone owner/name dest`. gh picks https or ssh from its
// git_protocol setting, supplies its own credentials for https, and for a
// fork also adds the parent as the "upstream" remote.
func (g CLI) Clone(ctx context.Context, r Remote, dest string) error {
	_, err := proc.Run(ctx, cloneTimeout, "gh", "repo", "clone", r.FullName, dest, "--", "--quiet")
	return err
}

// filterOwners keeps the repos owned by one of owners, or all if it is empty.
func filterOwners(repos []Remote, owners []string) []Remote {
	if len(owners) == 0 {
		return repos
	}
	out := repos[:0]
	for _, r := range repos {
		for _, o := range owners {
			if strings.EqualFold(r.Owner, o) {
				out = append(out, r)
				break
			}
		}
	}
	return out
}

// apiRepo is the part of GitHub's repository object that kgl uses.
type apiRepo struct {
	Name     string                 `json:"name"`
	FullName string                 `json:"full_name"`
	Owner    struct{ Login string } `json:"owner"`
	Desc     *string                `json:"description"`
	Private  bool                   `json:"private"`
	Fork     bool                   `json:"fork"`
	Archived bool                   `json:"archived"`
	HTMLURL  string                 `json:"html_url"`
	CloneURL string                 `json:"clone_url"`
	SSHURL   string                 `json:"ssh_url"`
	Default  string                 `json:"default_branch"`
	PushedAt *time.Time             `json:"pushed_at"`
}

// parseRepos reads `gh api --paginate` output: one JSON array per page,
// one after the other. Repositories are deduplicated by full name (a repo
// can move between pages while they are fetched) and sorted by name.
func parseRepos(r io.Reader) ([]Remote, error) {
	dec := json.NewDecoder(r)
	seen := map[string]bool{}
	var out []Remote
	for {
		var page []apiRepo
		if err := dec.Decode(&page); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, err
		}
		for _, a := range page {
			key := strings.ToLower(a.FullName)
			if a.FullName == "" || seen[key] {
				continue
			}
			seen[key] = true
			rm := Remote{
				Name: a.Name, FullName: a.FullName, Owner: a.Owner.Login,
				Private: a.Private, Fork: a.Fork, Archived: a.Archived,
				URL: a.HTMLURL, CloneURL: a.CloneURL, SSHURL: a.SSHURL,
				DefaultBranch: a.Default,
			}
			if a.Desc != nil {
				rm.Description = *a.Desc
			}
			if a.PushedAt != nil {
				rm.PushedAt = *a.PushedAt
			}
			out = append(out, rm)
		}
	}
	SortRemotes(out)
	return out, nil
}

// SortRemotes orders by name ignoring case, then by owner.
func SortRemotes(rs []Remote) {
	sort.SliceStable(rs, func(i, j int) bool {
		a, b := strings.ToLower(rs[i].Name), strings.ToLower(rs[j].Name)
		if a != b {
			return a < b
		}
		return strings.ToLower(rs[i].Owner) < strings.ToLower(rs[j].Owner)
	})
}
