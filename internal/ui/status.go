// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"strings"
)

// repoState is what the STATUS column says about a repo.
type repoState int

// In the order sort-by-status shows them: what can be acted on first.
const (
	stFailed   repoState = iota // the last clone attempt failed
	stTaken                     // not local, and its folder name is used in the clone destination
	stNotLocal                  // not local
	stCloning                   // a clone is running or queued
	stChecking                  // the local folders haven't been scanned yet
	stLocal                     // cloned
)

func (s repoState) label() (string, statusKind) {
	switch s {
	case stFailed:
		return "clone failed", kindBad
	case stTaken:
		return "name taken", kindBehind
	case stNotLocal:
		return "not local", kindDirty
	case stCloning:
		return "cloning…", kindAhead
	case stChecking:
		return "checking…", kindMuted
	}
	return "local", kindClean
}

// stateOf decides a repo's state. checked: the local folders have been
// scanned. taken: something called r.Name already exists in the clone
// destination.
func stateOf(r Repo, checked, taken, cloning bool, cloneErr string) repoState {
	switch {
	case cloning:
		return stCloning
	case len(r.Local) > 0:
		return stLocal
	case cloneErr != "":
		return stFailed
	case !checked:
		return stChecking
	case taken:
		return stTaken
	}
	return stNotLocal
}

func (m model) state(r Repo) repoState {
	_, cloning := m.cloning[r.FullName]
	_, taken := m.destNames[strings.ToLower(r.Name)]
	return stateOf(r, m.localGot > 0, taken, cloning, m.cloneErr[r.FullName])
}

// clonable reports whether r can be marked or cloned now.
func (m model) clonable(r Repo) bool {
	s := m.state(r)
	return s == stNotLocal || s == stFailed || s == stTaken
}

// ---------------------------------------------------------------- filters

type filterMode int

const (
	filterAll filterMode = iota
	filterNotLocal
	filterLocal
	filterCount
)

func (f filterMode) String() string {
	return [...]string{"all repos", "not local", "local"}[f]
}

func (f filterMode) keep(s repoState) bool {
	switch f {
	case filterNotLocal:
		return s != stLocal // repos still being checked stay, so rows don't flicker
	case filterLocal:
		return s == stLocal || s == stChecking
	}
	return true
}

// ---------------------------------------------------------------- sorting

type sortMode int

const (
	sortName   sortMode = iota
	sortStatus          // not local first
	sortPushed          // most recently pushed first
	sortCount
)

func (s sortMode) String() string {
	return [...]string{"name", "status", "last push"}[s]
}

// less orders two repos (indices into m.repos) for display. Ties fall back
// to index order, which is name order, so this is a strict total order and
// refilter can binary-search it.
func (m model) less(a, b int) bool {
	ra, rb := m.repos[a], m.repos[b]
	switch m.sortBy {
	case sortStatus:
		if sa, sb := m.state(ra), m.state(rb); sa != sb {
			return sa < sb
		}
	case sortPushed:
		if ta, tb := ra.PushedAt, rb.PushedAt; !ta.Equal(tb) {
			return ta.After(tb)
		}
	}
	return a < b
}
