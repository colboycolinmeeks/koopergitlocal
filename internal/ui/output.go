// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/colboycolinmeeks/koopergitlocal/internal/github"
	"github.com/colboycolinmeeks/koopergitlocal/internal/local"
	"github.com/colboycolinmeeks/koopergitlocal/internal/proc"
	"github.com/colboycolinmeeks/koopergitlocal/internal/textfmt"
)

// Collect lists the available repos and matches them with the local ones.
func Collect(src github.Source, roots []string, hidden bool, depth int) ([]Repo, error) {
	remotes, err := src.List(context.Background())
	if err != nil {
		return nil, err
	}
	locals, err := local.Scan(roots, hidden, depth, proc.NewCPULimiter())
	if err != nil {
		return nil, err
	}
	paths := local.Match(remotes, locals)
	repos := make([]Repo, len(remotes))
	for i, r := range remotes {
		repos[i] = Repo{Remote: r, Local: paths[i]}
	}
	return repos, nil
}

func printState(r Repo, taken map[string]string) repoState {
	_, t := taken[strings.ToLower(r.Name)]
	return stateOf(r, true, t, false, "")
}

// WriteTable prints the list without colours: REPO (owner/name), TYPE,
// PUSHED, STATUS and LOCAL (where it is cloned).
func WriteTable(w io.Writer, repos []Repo, taken map[string]string, now time.Time) error {
	bw := bufio.NewWriter(w)
	nameW := len("REPO")
	for _, r := range repos {
		nameW = max(nameW, min(40, len(r.FullName)))
	}
	line := func(cols ...string) {
		s := textfmt.Pad(cols[0], nameW) + "  " + textfmt.Pad(cols[1], colType) + "  " +
			textfmt.Pad(cols[2], colPushed) + "  " + textfmt.Pad(cols[3], colStatus) + "  " + textfmt.Clean(cols[4])
		fmt.Fprintln(bw, strings.TrimRight(s, " "))
	}
	line("REPO", "TYPE", "PUSHED", "STATUS", "LOCAL")
	for _, r := range repos {
		label, _ := printState(r, taken).label()
		line(r.FullName, typeText(r.Remote), pushedText(r.Remote, now), label, strings.Join(r.Local, ", "))
	}
	return bw.Flush()
}

// JSONRepo is one object of the -json output.
type JSONRepo struct {
	github.Remote
	PushedAt   *time.Time `json:"pushed_at,omitempty"` // left out if never pushed
	Status     string     `json:"status"`
	LocalPaths []string   `json:"local_paths"`
}

// WriteJSON prints the list as a JSON array, one object per repo.
func WriteJSON(w io.Writer, repos []Repo, taken map[string]string) error {
	out := make([]JSONRepo, len(repos))
	for i, r := range repos {
		label, _ := printState(r, taken).label()
		out[i] = JSONRepo{Remote: r.Remote, Status: label, LocalPaths: r.Local}
		if !r.PushedAt.IsZero() {
			p := r.PushedAt.UTC()
			out[i].PushedAt = &p
		}
		if out[i].LocalPaths == nil {
			out[i].LocalPaths = []string{}
		}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(out)
}
