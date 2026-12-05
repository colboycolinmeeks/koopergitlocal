// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/colboycolinmeeks/koopergitlocal/internal/github"
	"github.com/colboycolinmeeks/koopergitlocal/internal/local"
	"github.com/colboycolinmeeks/koopergitlocal/internal/proc"
	"github.com/colboycolinmeeks/koopergitlocal/internal/textfmt"
)

// cloner runs clones. It outlives any one model value (Bubble Tea copies
// the model on every update), and main uses it to stop clones still
// running when the program exits.
type cloner struct {
	ctx    context.Context
	cancel context.CancelFunc
	lim    proc.Limiter
	wg     sync.WaitGroup
}

// maxClones is how many clones run at once; the rest wait their turn.
const maxClones = 4

func newCloner() *cloner {
	ctx, cancel := context.WithCancel(context.Background())
	return &cloner{ctx: ctx, cancel: cancel, lim: proc.NewLimiter(maxClones)}
}

// stop cancels the clones still running and waits up to wait for them to
// clean up (git removes a folder it was cloning into when stopped). It
// reports whether they all finished in time.
func (c *cloner) stop(wait time.Duration) bool {
	c.cancel()
	done := make(chan struct{})
	go func() { c.wg.Wait(); close(done) }()
	select {
	case <-done:
		return true
	case <-time.After(wait):
		return false
	}
}

type cloneProgress struct {
	total, done, failed int
	firstErr            string // "name: message"
	lastPath            string // where the last successful clone went
}

// cloneTargets returns what c (or enter) clones: the marked repos in list
// order, or else the selected one.
func (m model) cloneTargets() []string {
	var out []string
	for _, r := range m.repos {
		if m.marked[r.FullName] {
			out = append(out, r.FullName)
		}
	}
	if len(out) == 0 {
		if r, ok := m.selected(); ok && m.clonable(r) {
			out = append(out, r.FullName)
		}
	}
	return out
}

// openPrompt asks where to clone targets, starting from the current
// destination.
func (m *model) openPrompt(targets []string) {
	m.prompting = true
	m.promptFor = targets
	m.promptText = local.TildePath(m.dest)
}

// startClones clones the prompted repos into the folder typed in the
// prompt, which becomes the destination for the rest of the session.
func (m *model) startClones() tea.Cmd {
	dest, err := local.ExpandHome(m.promptText)
	if err == nil {
		if info, serr := os.Stat(dest); serr == nil && !info.IsDir() {
			err = fmt.Errorf("%s is a file, not a folder", local.TildePath(dest))
		} else {
			err = os.MkdirAll(dest, 0o755)
		}
	}
	if err != nil {
		m.setFlash("Can't clone there: "+err.Error(), true)
		return nil // the prompt stays open to fix it
	}
	m.prompting = false

	var cmds []tea.Cmd
	if dest != m.dest {
		m.dest = dest
		if dest != m.root && !slices.Contains(m.extra, dest) {
			m.extra = append(m.extra, dest)
		}
		m.destNames = local.DirNames(dest)
		cmds = append(cmds, m.rescanLocal()) // repos already cloned there count as local
	}

	started, skipped := 0, []string{}
	batchNames := map[string]bool{}
	for _, full := range m.promptFor {
		r, ok := m.find(full)
		if !ok || !m.clonable(r) {
			continue
		}
		delete(m.marked, full)
		target, why := m.cloneTarget(r, batchNames)
		if why != "" {
			m.cloneErr[full] = why
			skipped = append(skipped, m.displayName(r))
			continue
		}
		batchNames[strings.ToLower(r.Name)] = true
		delete(m.cloneErr, full)
		m.cloning[full] = target
		cmds = append(cmds, m.cloneCmd(r.Remote, target))
		started++
	}
	m.promptFor = nil
	m.batch.total += started

	switch {
	case started == 0 && len(skipped) == 0:
		m.setFlash("Nothing to clone", false)
	case len(skipped) > 0:
		m.setFlash(fmt.Sprintf("Cloning %s into %s; skipped %s (folder already exists)",
			textfmt.Plural(started, "repo"), local.TildePath(dest), strings.Join(skipped, ", ")), true)
	default:
		m.setFlash(fmt.Sprintf("Cloning %s into %s…", textfmt.Plural(started, "repo"), local.TildePath(dest)), false)
	}
	m.refilter()
	return tea.Batch(cmds...)
}

// cloneTarget returns the folder to clone r into, or why it can't be.
func (m model) cloneTarget(r Repo, batchNames map[string]bool) (string, string) {
	// Names come from the server; never let one climb out of dest.
	if r.Name == "" || r.Name == "." || r.Name == ".." || strings.ContainsAny(r.Name, `/\`) {
		return "", fmt.Sprintf("unusable folder name %q", r.Name)
	}
	target := filepath.Join(m.dest, r.Name)
	if batchNames[strings.ToLower(r.Name)] {
		return "", "another repo with the same name is being cloned to " + local.TildePath(target)
	}
	if _, err := os.Lstat(target); err == nil {
		return "", local.TildePath(target) + " already exists"
	}
	if other, ok := m.destNames[strings.ToLower(r.Name)]; ok {
		return "", local.TildePath(filepath.Join(m.dest, other)) + " already exists"
	}
	return target, ""
}

func (m model) cloneCmd(r github.Remote, path string) tea.Cmd {
	src, c := m.src, m.clones
	// Counted now, not when the command runs, so stop never misses one.
	// If the program quits before it runs, stop's time limit covers it.
	c.wg.Add(1)
	return func() tea.Msg {
		defer c.wg.Done()
		var err error
		c.lim.Do(func() {
			if c.ctx.Err() != nil {
				err = errors.New("stopped")
				return
			}
			err = src.Clone(c.ctx, r, path)
		})
		return cloneDoneMsg{full: r.FullName, path: path, err: err}
	}
}

func (m *model) cloneDone(msg cloneDoneMsg) {
	delete(m.cloning, msg.full)
	r, _ := m.find(msg.full)
	name := m.displayName(r)
	if name == "" {
		name = msg.full
	}
	b := &m.batch
	b.done++
	if msg.err != nil {
		m.cloneErr[msg.full] = msg.err.Error()
		b.failed++
		if b.firstErr == "" {
			b.firstErr = name + ": " + msg.err.Error()
		}
	} else {
		delete(m.cloneErr, msg.full)
		b.lastPath = msg.path
		m.locals = append(m.locals, local.Repo{Path: msg.path, Remote: "origin", URL: r.CloneURL, Key: local.RemoteKey(r.CloneURL)})
		if filepath.Dir(msg.path) == m.dest {
			base := filepath.Base(msg.path)
			m.destNames[strings.ToLower(base)] = base
		}
	}
	if b.done >= b.total {
		switch {
		case b.failed == 0 && b.total == 1:
			m.setFlash("Cloned "+name+" into "+local.TildePath(b.lastPath), false)
		case b.failed == 0:
			m.setFlash(fmt.Sprintf("Cloned %s", textfmt.Plural(b.total, "repo")), false)
		case b.total == 1:
			m.setFlash("Clone failed: "+b.firstErr, true)
		default:
			m.setFlash(fmt.Sprintf("Cloned %d of %d repos; %d failed (%s)",
				b.total-b.failed, b.total, b.failed, b.firstErr), true)
		}
		m.batch = cloneProgress{}
	}
	m.rematch()
}
