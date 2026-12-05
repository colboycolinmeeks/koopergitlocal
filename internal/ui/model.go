// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

// Package ui is kgl's interactive screen (a Bubble Tea program) and its
// plain -p and -json output, which share the repo statuses.
package ui

import (
	"slices"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/colboycolinmeeks/koopergitlocal/internal/github"
	"github.com/colboycolinmeeks/koopergitlocal/internal/local"
	"github.com/colboycolinmeeks/koopergitlocal/internal/proc"
)

// Repo is an available repository and where it is cloned locally.
type Repo struct {
	github.Remote
	Local []string // paths of its local clones; usually none or one
}

type remotesMsg struct {
	gen   int
	repos []github.Remote
	err   error
}

type localMsg struct {
	gen       int
	locals    []local.Repo
	destNames map[string]string // lower-cased name → name, of everything in dest
	err       error
}

type cloneDoneMsg struct {
	full, path string
	err        error
}

type shellDoneMsg struct{ err error }

type model struct {
	theme      Theme
	root       string   // where local repos are looked for
	dest       string   // where clones go
	extra      []string // other folders cloned into this session; scanned too
	showHidden bool
	depth      int // levels of folders to look in for repos; see local.Scan
	src        github.Source
	clones     *cloner
	lim        proc.Limiter // limits concurrent git processes when scanning

	filter    filterMode
	sortBy    sortMode
	search    string // only repos whose name contains this are shown
	searching bool   // keys are going to the search box

	remotes   []github.Remote
	remoteErr error
	remoteGen int // bumped on every refresh; older results are dropped
	remoteGot int // gen of the list shown; 0 before the first arrives

	locals    []local.Repo
	localErr  error
	destNames map[string]string // lower-cased name → name, of everything in dest
	localGen  int
	localGot  int

	repos      []Repo
	multiOwner bool  // repos come from more than one owner: show "owner/name"
	visible    []int // indices into repos that pass the filter and search
	cursor     int   // index into visible
	offset     int   // first visible row shown

	marked   map[string]bool   // full names marked for cloning
	cloning  map[string]string // full name → folder being cloned into
	cloneErr map[string]string // full name → why its last clone failed
	batch    cloneProgress

	prompting  bool     // the clone destination prompt is open
	promptText string   // the destination being edited
	promptFor  []string // full names to clone once it is confirmed

	quitArmed bool // q was pressed while clones were running

	whatsNew    bool // the What's new screen is open
	whatsNewTop int  // first line of the notes shown

	width, height int
	flash         string
	flashErr      bool
}

func newModel(root, dest string, src github.Source, theme Theme) model {
	if dest == "" {
		dest = root
	}
	return model{
		theme:     theme,
		root:      root,
		dest:      dest,
		depth:     1,
		src:       src,
		clones:    newCloner(),
		lim:       proc.NewCPULimiter(),
		remoteGen: 1,
		localGen:  1,
		marked:    map[string]bool{},
		cloning:   map[string]string{},
		cloneErr:  map[string]string{},
		destNames: map[string]string{},
		width:     80,
		height:    24,
		flash:     startupMessage(), // the version, until the first key
	}
}

// Init starts both lookups. It must not change the model: Bubble Tea
// discards any change made here, so the commands use the gens set in
// newModel.
func (m model) Init() tea.Cmd { return tea.Batch(m.remoteCmd(), m.localCmd()) }

func (m model) remoteCmd() tea.Cmd {
	gen, src, ctx := m.remoteGen, m.src, m.clones.ctx
	return func() tea.Msg {
		repos, err := src.List(ctx)
		return remotesMsg{gen: gen, repos: repos, err: err}
	}
}

// roots returns the folders to look for local repos in: the root, the
// clone destination, and anywhere else cloned into this session.
func (m model) roots() []string {
	out := []string{m.root}
	for _, d := range append([]string{m.dest}, m.extra...) {
		if !slices.Contains(out, d) {
			out = append(out, d)
		}
	}
	return out
}

func (m model) localCmd() tea.Cmd {
	gen, roots, hidden, depth, dest, lim := m.localGen, m.roots(), m.showHidden, m.depth, m.dest, m.lim
	return func() tea.Msg {
		locals, err := local.Scan(roots, hidden, depth, lim)
		return localMsg{gen: gen, locals: locals, destNames: local.DirNames(dest), err: err}
	}
}

func (m *model) rescanLocal() tea.Cmd {
	m.localGen++
	return m.localCmd()
}

func (m *model) refresh() tea.Cmd {
	m.remoteGen++
	return tea.Batch(m.remoteCmd(), m.rescanLocal())
}

// rematch rebuilds the rows from the remote list and the local scan,
// keeping the same repo selected.
func (m *model) rematch() {
	cur, _ := m.selected()
	var paths [][]string
	if m.localGot > 0 {
		paths = local.Match(m.remotes, m.locals)
	}
	owners := map[string]bool{}
	m.repos = make([]Repo, len(m.remotes))
	for i, r := range m.remotes {
		m.repos[i] = Repo{Remote: r}
		if paths != nil {
			m.repos[i].Local = paths[i]
		}
		owners[strings.ToLower(r.Owner)] = true
	}
	m.multiOwner = len(owners) > 1
	for full := range m.marked {
		if r, ok := m.find(full); !ok || !m.clonable(r) {
			delete(m.marked, full)
		}
	}
	m.visible, m.cursor = nil, 0
	m.refilter()
	m.selectFull(cur.FullName)
	m.clamp()
}

func (m model) find(full string) (Repo, bool) {
	for _, r := range m.repos {
		if r.FullName == full {
			return r, true
		}
	}
	return Repo{}, false
}

// displayName is the name shown in the list: "owner/name" when repos come
// from several owners, else just the name.
func (m model) displayName(r Repo) string {
	if m.multiOwner {
		return r.FullName
	}
	return r.Name
}

// matches reports whether r's name contains the search text, ignoring case.
func (m model) matches(r Repo) bool {
	return m.search == "" || strings.Contains(strings.ToLower(m.displayName(r)), strings.ToLower(m.search))
}

func (m model) selected() (Repo, bool) {
	if m.cursor < 0 || m.cursor >= len(m.visible) {
		return Repo{}, false
	}
	return m.repos[m.visible[m.cursor]], true
}

// refilter rebuilds the visible list (filtered, searched and sorted),
// keeping the same repo selected if it is still shown; if not, the one that
// takes its place is selected, so the cursor stays where the user was.
func (m *model) refilter() {
	cur := -1
	if m.cursor >= 0 && m.cursor < len(m.visible) {
		cur = m.visible[m.cursor]
	}
	m.visible = m.visible[:0]
	for i, r := range m.repos {
		if m.filter.keep(m.state(r)) && m.matches(r) {
			m.visible = append(m.visible, i)
		}
	}
	sort.Slice(m.visible, func(i, j int) bool { return m.less(m.visible[i], m.visible[j]) })
	m.cursor = 0
	if cur >= 0 {
		m.cursor = sort.Search(len(m.visible), func(k int) bool { return !m.less(m.visible[k], cur) })
	}
	m.clamp()
}

func (m *model) selectFull(full string) {
	for vi, ri := range m.visible {
		if m.repos[ri].FullName == full {
			m.cursor = vi
			return
		}
	}
}

func (m *model) clamp() {
	if m.cursor >= len(m.visible) {
		m.cursor = len(m.visible) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	rows := m.listRows()
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+rows {
		m.offset = m.cursor - rows + 1
	}
	if maxOff := len(m.visible) - rows; m.offset > maxOff {
		m.offset = max(0, maxOff)
	}
}

func (m *model) setFlash(msg string, isErr bool) {
	m.flash, m.flashErr = msg, isErr
}
