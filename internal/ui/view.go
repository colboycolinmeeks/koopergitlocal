// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"

	"github.com/colboycolinmeeks/koopergitlocal/internal/github"
	"github.com/colboycolinmeeks/koopergitlocal/internal/local"
	"github.com/colboycolinmeeks/koopergitlocal/internal/textfmt"
	"github.com/colboycolinmeeks/koopergitlocal/internal/version"
)

const (
	colType   = 16
	colPushed = 9
	colStatus = 12
	gap       = 2
	prefixW   = 4 // "▶ " and the mark "● "
)

// minNameWidth is the narrowest the REPO column gets before other columns
// are hidden to make room.
const minNameWidth = 12

func (m model) detailRows() int {
	return max(0, min(8, max(4, m.height/3), m.height-7))
}

func (m model) listRows() int {
	// title + blank + column header + separator + detail + message + footer
	return max(1, m.height-6-m.detailRows())
}

// columns reports which optional columns fit. REPO and STATUS are always
// shown; TYPE goes first, then PUSHED.
func (m model) columns() (typ, pushed bool) {
	base := prefixW + minNameWidth + gap + colStatus
	switch {
	case m.width >= base+colType+gap+colPushed+gap:
		return true, true
	case m.width >= base+colPushed+gap:
		return false, true
	}
	return false, false
}

func (m model) nameWidth() int {
	typ, pushed := m.columns()
	fixed := prefixW + gap + colStatus
	if typ {
		fixed += colType + gap
	}
	if pushed {
		fixed += colPushed + gap
	}
	return max(minNameWidth, m.width-fixed)
}

// cells pads each column that fits to its width, in display order.
func (m model) cells(name, typ, pushed, status seg) []seg {
	showType, showPushed := m.columns()
	out := []seg{{textfmt.Pad(name.text, m.nameWidth()), name.style}}
	if showType {
		out = append(out, seg{textfmt.Pad(typ.text, colType), typ.style})
	}
	if showPushed {
		out = append(out, seg{textfmt.Pad(pushed.text, colPushed), pushed.style})
	}
	return append(out, seg{textfmt.Pad(status.text, colStatus), status.style})
}

func joinCells(prefix []seg, cells []seg) []seg {
	out := append([]seg{}, prefix...)
	for i, c := range cells {
		if i > 0 {
			out = append(out, seg{strings.Repeat(" ", gap), lipgloss.NewStyle()})
		}
		out = append(out, c)
	}
	return out
}

// seg is a piece of a line drawn in one style.
type seg struct {
	text  string
	style lipgloss.Style
}

// line draws segs on base, cut or padded to exactly the window width.
func (m model) line(base lipgloss.Style, segs ...seg) string {
	var b strings.Builder
	used := 0
	for _, sg := range segs {
		t := textfmt.Clean(sg.text) // every piece of text on screen passes through here
		if t == "" || used >= m.width {
			continue
		}
		if used+runewidth.StringWidth(t) > m.width {
			t = runewidth.Truncate(t, m.width-used, "…")
		}
		b.WriteString(sg.style.Inherit(base).Render(t))
		used += runewidth.StringWidth(t)
	}
	if used < m.width {
		b.WriteString(base.Render(strings.Repeat(" ", m.width-used)))
	}
	return b.String()
}

func (m model) View() string {
	if m.whatsNew {
		return m.whatsNewView()
	}
	t := m.theme
	plain := lipgloss.NewStyle()
	var lines []string
	add := func(s string) { lines = append(lines, s) }
	body := func(segs ...seg) { add(m.line(t.Body, segs...)) }

	add(m.titleLine())
	body()
	add(m.columnHeader())

	rows := m.listRows()
	var notes [][]seg
	if m.remoteErr != nil {
		notes = append(notes, []seg{{"  ", plain}, {" " + m.remoteErr.Error() + " ", t.Error}})
	}
	if m.localErr != nil {
		notes = append(notes, []seg{{"  ", plain}, {" Reading local folders: " + m.localErr.Error() + " ", t.Error}})
	}
	switch {
	case m.remoteGot == 0:
		// The splash replaces this when there is room for it.
		notes = append(notes, []seg{{"  Kooper Git Local " + version.Version + " · asking GitHub for your repositories…", t.Dim}})
	case m.remoteErr != nil && len(m.repos) == 0:
		if strings.Contains(m.remoteErr.Error(), "gh") {
			notes = append(notes, []seg{{"  kgl lists repos with the GitHub CLI. Check `gh auth status`, then press r.", t.Dim}})
		}
	case len(m.repos) == 0:
		notes = append(notes, []seg{{"  No repositories found for this account.", t.Dim}})
	case len(m.visible) == 0 && m.search != "":
		notes = append(notes, []seg{{"  No repos match \"" + m.search + "\". Press esc to clear the search.", t.Dim}})
	case len(m.visible) == 0:
		notes = append(notes, []seg{{"  Nothing to show with the filter (" + m.filter.String() + "). Press f to change it.", t.Dim}})
	}
	if m.remoteGot == 0 && len(notes) == 1 {
		if sp := m.splash(rows); sp != nil {
			lines = append(lines, sp...)
			rows = 0
		}
	}
	for _, n := range notes {
		if rows > 1 {
			body(n...)
			rows--
		}
	}
	for i := m.offset; i < len(m.visible) && i < m.offset+rows; i++ {
		add(m.row(m.repos[m.visible[i]], i == m.cursor))
	}
	for i := max(0, len(m.visible)-m.offset); i < rows; i++ {
		body()
	}

	body(seg{strings.Repeat(t.RuleChar, max(0, m.width)), t.Rule})
	detail := m.detail()
	for i := 0; i < m.detailRows(); i++ {
		if i < len(detail) {
			body(detail[i]...)
		} else {
			body()
		}
	}
	matches := fmt.Sprintf("  %d of %d", len(m.visible), len(m.repos))
	switch {
	case m.prompting:
		body(seg{fmt.Sprintf(" Clone %s into: ", textfmt.Plural(len(m.promptFor), "repo")), t.Label},
			seg{m.promptText + "▏", t.Message})
	case m.searching:
		body(seg{" /", t.Label}, seg{m.search + "▏", t.Message}, seg{matches, t.Dim})
	case m.flash != "" && m.flashErr:
		body(seg{" ", plain}, seg{" " + m.flash + " ", t.Error})
	case m.flash != "":
		body(seg{" " + m.flash, t.Message})
	case m.search != "":
		body(seg{" Search: ", t.Label}, seg{m.search, t.Message},
			seg{matches + " · / to change · esc to clear", t.Dim})
	default:
		body()
	}
	add(m.footer())
	if len(lines) > m.height {
		// A window too short for the layout: keep the top, and the footer.
		lines = append(lines[:max(0, m.height-1)], lines[len(lines)-1])[:max(0, m.height)]
	}
	return strings.Join(lines, "\n")
}

func (m model) counts() (nLocal, nNotLocal int) {
	for _, r := range m.repos {
		switch m.state(r) {
		case stLocal:
			nLocal++
		case stChecking, stCloning:
		default:
			nNotLocal++
		}
	}
	return
}

func (m model) titleLine() string {
	t := m.theme
	nLocal, nNotLocal := m.counts()
	info := fmt.Sprintf("   %d repos", len(m.repos))
	if m.localGot > 0 {
		info += fmt.Sprintf(" · %d local · %d not local", nLocal, nNotLocal)
	} else {
		info += " · checking local…"
	}
	info += " · showing " + m.filter.String()
	if m.sortBy != sortName {
		info += " · by " + m.sortBy.String()
	}
	if n := len(m.marked); n > 0 {
		info += fmt.Sprintf(" · %d marked", n)
	}
	if n := len(m.cloning); n > 0 {
		info += fmt.Sprintf(" · cloning %d…", n)
	}
	if m.dest != m.root {
		info += " · cloning into " + local.TildePath(m.dest)
	}
	return m.line(t.Bar,
		seg{" Kooper Git Local ", t.BarAccent.Bold(true)},
		seg{" " + local.TildePath(m.root), lipgloss.NewStyle().Bold(true)},
		seg{info, t.BarDim})
}

func (m model) columnHeader() string {
	h := m.theme.Header
	cells := m.cells(seg{"REPO", h}, seg{"TYPE", h}, seg{"PUSHED", h}, seg{"STATUS", h})
	return m.line(m.theme.Body, joinCells([]seg{{strings.Repeat(" ", prefixW), lipgloss.NewStyle()}}, cells)...)
}

// typeText is the TYPE column: visibility, then fork and archived.
func typeText(r github.Remote) string {
	parts := []string{"public"}
	if r.Private {
		parts[0] = "private"
	}
	if r.Fork {
		parts = append(parts, "fork")
	}
	if r.Archived {
		parts = append(parts, "archived")
	}
	return strings.Join(parts, " ")
}

func pushedText(r github.Remote, now time.Time) string {
	if r.PushedAt.IsZero() {
		return ""
	}
	return textfmt.Ago(r.PushedAt, now)
}

func (m model) row(r Repo, sel bool) string {
	t := m.theme
	label, kind := m.state(r).label()
	plain := lipgloss.NewStyle()
	nameStyle := plain
	if r.Archived {
		nameStyle = t.Dim
	}
	mark := "  "
	if m.marked[r.FullName] {
		mark = "● "
	}
	cells := m.cells(seg{m.displayName(r), nameStyle}, seg{typeText(r.Remote), t.Dim},
		seg{pushedText(r.Remote, time.Now()), t.Dim}, seg{label, t.status(kind)})

	// The selected row is one solid bar, without per-cell colours.
	if sel {
		texts := make([]string, len(cells))
		for i, c := range cells {
			texts[i] = c.text
		}
		return m.line(t.Selected, seg{"▶ " + mark + strings.Join(texts, strings.Repeat(" ", gap)), plain})
	}
	return m.line(t.Body, joinCells([]seg{{"  ", plain}, {mark, t.Accent}}, cells)...)
}

// detail returns the lines of the detail pane for the selected repo.
func (m model) detail() [][]seg {
	r, ok := m.selected()
	if !ok {
		return nil
	}
	t := m.theme
	plain := lipgloss.NewStyle()
	out := [][]seg{{{" ", plain}, {r.FullName, t.Accent}, {"  " + r.URL, t.Dim}}}
	if r.Description != "" {
		out = append(out, []seg{{" " + r.Description, plain}})
	}
	info := []seg{{" Type: ", t.Label}, {typeText(r.Remote), plain}}
	if r.DefaultBranch != "" {
		info = append(info, seg{"   Default branch: ", t.Label}, seg{r.DefaultBranch, plain})
	}
	if !r.PushedAt.IsZero() {
		info = append(info, seg{"   Last push: ", t.Label}, seg{textfmt.Ago(r.PushedAt, time.Now()), plain})
	}
	out = append(out, info)

	target := filepath.Join(m.dest, r.Name)
	switch st := m.state(r); st {
	case stLocal:
		for i, p := range r.Local {
			lbl := " Local: "
			if i > 0 {
				lbl = "  also: "
			}
			out = append(out, []seg{{lbl, t.Label}, {local.TildePath(p), plain}})
		}
		out = append(out, []seg{{" enter opens a shell there, t a new terminal window.", t.Dim}})
	case stCloning:
		out = append(out, []seg{{" Cloning into " + local.TildePath(m.cloning[r.FullName]) + "…", t.status(kindAhead)}})
	case stChecking:
		out = append(out, []seg{{" Looking for a local copy…", t.Dim}})
	case stFailed:
		out = append(out, []seg{{" ", plain}, {" Clone failed: " + m.cloneErr[r.FullName] + " ", t.Error}},
			[]seg{{" Press c to try again; you can pick another folder.", t.Dim}})
	case stTaken:
		existing := filepath.Join(m.dest, m.destNames[strings.ToLower(r.Name)])
		why := "Something else is already there."
		for _, l := range m.locals {
			if strings.EqualFold(l.Path, existing) {
				why = "It's a clone of " + l.URL + "."
				if l.URL == "" {
					why = "It's a git repo with no remote."
				}
			}
		}
		// Two lines, so a long path can't push the explanation off screen.
		out = append(out,
			[]seg{{" Not local, and its folder is taken: ", t.status(kindDirty)}, {local.TildePath(existing), plain}},
			[]seg{{" " + why, plain}, {" Press c and enter a different folder to clone it.", t.Dim}})
	default:
		line := []seg{{" Not local. ", t.status(kindDirty)}, {"c or enter clones it into " + local.TildePath(target), plain}}
		if m.marked[r.FullName] {
			line = append(line, seg{"  (marked)", t.Accent})
		}
		out = append(out, line)
	}
	return out
}

func (m model) footer() string {
	type k struct{ k, d string }
	// Most important first: on a narrow terminal the end is cut off.
	keys := []k{
		{"↑↓", "move"}, {"space", "mark"}, {"c", "clone"}, {"enter", "clone/shell"},
		{"/", "search"}, {"f", "filter"}, {"a", "mark all"}, {"S", "sort"},
		{"w", "web"}, {"t", "terminal"}, {"r", "refresh"}, {"q", "quit"}, {"n", "what's new"}, {"T", "colours"},
	}
	switch {
	case m.prompting:
		keys = []k{{"enter", "clone"}, {"esc", "cancel"}, {"^u", "clear"}, {"~", "= home folder"}}
	case m.searching:
		keys = []k{{"type", "to search"}, {"enter", "done"}, {"esc", "clear"}, {"↑↓", "move"}}
	}
	pairs := make([][2]string, len(keys))
	for i, key := range keys {
		pairs[i] = [2]string{key.k, key.d}
	}
	return m.keyBar(pairs)
}

// keyBar draws the bottom bar: pairs of key and what it does.
func (m model) keyBar(keys [][2]string) string {
	t := m.theme
	segs := []seg{{" ", lipgloss.NewStyle()}}
	for i, key := range keys {
		if i > 0 {
			segs = append(segs, seg{"  ", t.BarDim})
		}
		segs = append(segs, seg{key[0], t.BarAccent}, seg{" " + key[1], t.BarDim})
	}
	return m.line(t.Bar, segs...)
}
