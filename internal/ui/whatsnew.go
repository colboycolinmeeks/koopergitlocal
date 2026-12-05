// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"

	"github.com/colboycolinmeeks/koopergitlocal/internal/version"
)

// startupMessage is shown in the message line until the first key press,
// so the version is on the opening screen even once the list has loaded.
func startupMessage() string {
	return "Kooper Git Local " + version.VersionString() + " · n what's new"
}

// ---------------------------------------------------------------- splash

// splash returns the lines of the opening screen, shown in the list area
// while GitHub is being asked for the repositories: the name, version and
// release, centred. It returns nil if they don't fit in rows lines, and the
// caller shows a one-line note instead.
func (m model) splash(rows int) []string {
	t := m.theme
	plain := lipgloss.NewStyle()
	items := []seg{
		{"K o o p e r   G i t   L o c a l", t.Accent},
		{"", plain},
		{"Version " + version.Version + " · " + version.ReleaseName(), t.Header},
		{"", plain},
		{"Lists your GitHub repositories and clones the ones you don't have", plain},
		{"", plain},
		{"Asking GitHub for your repositories…", t.Dim},
		{"n what's new · q quit", t.Dim},
	}
	widest := 0
	for _, it := range items {
		widest = max(widest, runewidth.StringWidth(it.text))
	}
	if len(items) > rows || widest > m.width {
		return nil
	}
	var out []string
	for i := 0; i < (rows-len(items))/2; i++ {
		out = append(out, m.line(t.Body))
	}
	for _, it := range items {
		left := (m.width - runewidth.StringWidth(it.text)) / 2
		out = append(out, m.line(t.Body, seg{strings.Repeat(" ", left), plain}, it))
	}
	for len(out) < rows {
		out = append(out, m.line(t.Body))
	}
	return out
}

// ---------------------------------------------------------------- what's new

// whatsNewRows is how many lines of notes fit: everything but the title
// bar, the heading line and the footer.
func (m model) whatsNewRows() int { return max(1, m.height-3) }

// whatsNewText is the release notes wrapped to the window, as segments with
// {highlighted} text in the accent style.
func (m model) whatsNewText() [][]seg {
	var out [][]seg
	for _, l := range version.WhatsNewLines() {
		out = append(out, wrapMarked(l, max(10, m.width-2), m.theme.Body, m.theme.Accent)...)
	}
	return out
}

// maxWhatsNewTop is the furthest the notes can scroll.
func (m model) maxWhatsNewTop() int {
	return max(0, len(m.whatsNewText())-m.whatsNewRows())
}

func (m model) handleWhatsNewKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc", "q", "n", "enter":
		m.whatsNew = false
	case "up", "k":
		m.whatsNewTop--
	case "down", "j":
		m.whatsNewTop++
	case "pgup", "ctrl+u", "b":
		m.whatsNewTop -= m.whatsNewRows()
	case "pgdown", "ctrl+d", " ", "space":
		m.whatsNewTop += m.whatsNewRows()
	case "home", "g":
		m.whatsNewTop = 0
	case "end", "G":
		m.whatsNewTop = m.maxWhatsNewTop()
	}
	m.whatsNewTop = max(0, min(m.whatsNewTop, m.maxWhatsNewTop()))
	return m, nil
}

// whatsNewView draws the What's new screen in place of the list.
func (m model) whatsNewView() string {
	t := m.theme
	plain := lipgloss.NewStyle()
	lines := []string{
		m.titleLine(),
		m.line(t.Body, seg{" What's new in Kooper Git Local " + version.VersionString(), t.Header}),
	}
	text := m.whatsNewText()
	rows := m.whatsNewRows()
	for i := 0; i < rows; i++ {
		if j := m.whatsNewTop + i; j < len(text) {
			lines = append(lines, m.line(t.Body, append([]seg{{" ", plain}}, text[j]...)...))
		} else {
			lines = append(lines, m.line(t.Body))
		}
	}
	where := "all"
	if len(text) > rows {
		where = textPercent(m.whatsNewTop, m.maxWhatsNewTop())
	}
	lines = append(lines, m.keyBar([][2]string{
		{"↑↓", "scroll"}, {"PgUp/PgDn", "page"}, {"esc", "back to the list"}, {"", where},
	}))
	if len(lines) > m.height {
		lines = append(lines[:max(0, m.height-1)], lines[len(lines)-1])[:max(0, m.height)]
	}
	return strings.Join(lines, "\n")
}

// textPercent describes a scroll position: "top", "end" or "40%".
func textPercent(top, maxTop int) string {
	switch {
	case top <= 0:
		return "top"
	case top >= maxTop:
		return "end"
	}
	return strconv.Itoa(top*100/maxTop) + "%"
}

// wrapMarked word-wraps one line of release notes to width cells. Text in
// {braces} is drawn in hl, the rest in base. Continuation lines of a
// "  • bullet" are indented to line up under its text.
func wrapMarked(s string, width int, base, hl lipgloss.Style) [][]seg {
	if strings.TrimSpace(s) == "" {
		return [][]seg{nil}
	}
	indent := len(s) - len(strings.TrimLeft(s, " "))
	hang := indent
	if strings.HasPrefix(strings.TrimLeft(s, " "), "• ") {
		hang += 2
	}
	type word struct {
		text string
		hl   bool
	}
	// Split into words, each split further where the highlighting changes.
	var words [][]word
	on := false
	for _, w := range strings.Fields(s) {
		var parts []word
		var cur strings.Builder
		flush := func() {
			if cur.Len() > 0 {
				parts = append(parts, word{cur.String(), on})
				cur.Reset()
			}
		}
		for _, r := range w {
			switch r {
			case '{':
				flush()
				on = true
			case '}':
				flush()
				on = false
			default:
				cur.WriteRune(r)
			}
		}
		flush()
		if len(parts) > 0 {
			words = append(words, parts)
		}
	}
	var out [][]seg
	var line []seg
	used := 0
	newLine := func(pad int) {
		line = []seg{{strings.Repeat(" ", pad), base}}
		used = pad
	}
	newLine(indent)
	first, lastHL := true, false
	for _, w := range words {
		ww := 0
		for _, p := range w {
			ww += runewidth.StringWidth(p.text)
		}
		if !first && used+1+ww > width {
			out = append(out, line)
			newLine(hang)
			first = true
		}
		if !first {
			// A space between two highlighted words is highlighted too, so
			// "{kgl --version}" reads as one piece.
			st := base
			if lastHL && w[0].hl {
				st = hl
			}
			line = append(line, seg{" ", st})
			used++
		}
		for _, p := range w {
			st := base
			if p.hl {
				st = hl
			}
			line = append(line, seg{p.text, st})
			used += runewidth.StringWidth(p.text)
		}
		lastHL = w[len(w)-1].hl
		first = false
	}
	return append(out, line)
}
