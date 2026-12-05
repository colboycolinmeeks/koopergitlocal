// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/colboycolinmeeks/koopergitlocal/internal/local"
	"github.com/colboycolinmeeks/koopergitlocal/internal/terminal"
	"github.com/colboycolinmeeks/koopergitlocal/internal/textfmt"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.clamp()

	case remotesMsg:
		if msg.gen != m.remoteGen {
			return m, nil
		}
		m.remoteGot, m.remoteErr = msg.gen, msg.err
		if msg.err == nil {
			m.remotes = msg.repos
		}
		m.rematch()

	case localMsg:
		if msg.gen != m.localGen {
			return m, nil
		}
		m.localGot, m.localErr = msg.gen, msg.err
		m.locals, m.destNames = msg.locals, msg.destNames
		m.rematch()

	case cloneDoneMsg:
		m.cloneDone(msg)

	case shellDoneMsg:
		if msg.err != nil {
			m.setFlash("shell: "+msg.err.Error(), true)
		}

	case tea.KeyMsg:
		m.flash = ""
		armed := m.quitArmed
		m.quitArmed = false
		return m.handleKey(msg, armed)
	}
	return m, nil
}

// handleTextKey edits s for a key typed into the search box or the prompt.
// It reports whether the key was an edit.
func handleTextKey(s *string, msg tea.KeyMsg) bool {
	switch msg.Type {
	case tea.KeyBackspace:
		if *s != "" {
			r := []rune(*s)
			*s = string(r[:len(r)-1])
		}
	case tea.KeyCtrlU:
		*s = ""
	case tea.KeySpace:
		*s += " "
	case tea.KeyRunes:
		*s += string(msg.Runes)
	default:
		return false
	}
	return true
}

func (m model) handlePromptKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		return m, tea.Quit
	case tea.KeyEsc:
		m.prompting, m.promptFor = false, nil
		m.setFlash("Clone cancelled", false)
	case tea.KeyEnter:
		return m, m.startClones()
	default:
		handleTextKey(&m.promptText, msg)
	}
	return m, nil
}

func (m model) handleSearchKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		return m, tea.Quit
	case tea.KeyEsc:
		m.search, m.searching = "", false
	case tea.KeyEnter:
		m.searching = false // keep the search, go back to normal keys
	case tea.KeyBackspace:
		if m.search == "" {
			m.searching = false
		}
		handleTextKey(&m.search, msg)
	case tea.KeyUp:
		m.cursor--
	case tea.KeyDown:
		m.cursor++
	case tea.KeyPgUp:
		m.cursor -= m.listRows()
	case tea.KeyPgDown:
		m.cursor += m.listRows()
	default:
		handleTextKey(&m.search, msg)
	}
	m.refilter()
	return m, nil
}

func (m model) handleKey(msg tea.KeyMsg, quitArmed bool) (tea.Model, tea.Cmd) {
	if m.prompting {
		return m.handlePromptKey(msg)
	}
	if m.searching {
		return m.handleSearchKey(msg)
	}
	if m.whatsNew {
		return m.handleWhatsNewKey(msg)
	}
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "q":
		if n := len(m.cloning); n > 0 && !quitArmed {
			m.quitArmed = true
			m.setFlash(fmt.Sprintf("%s still running. Press q again to stop and quit.", textfmt.Plural(n, "clone")), true)
			break
		}
		return m, tea.Quit
	case "esc":
		// Clears the search, then the marks. It never quits: pressing it by
		// habit shouldn't lose your place.
		switch {
		case m.search != "":
			m.search = ""
			m.refilter()
		case len(m.marked) > 0:
			m.setFlash("Unmarked "+textfmt.Plural(len(m.marked), "repo"), false)
			clear(m.marked)
		}
	case "/":
		m.searching = true
	case "f":
		m.filter = (m.filter + 1) % filterCount
		m.refilter()
	case "S":
		m.sortBy = (m.sortBy + 1) % sortCount
		m.refilter()
		m.setFlash("Sorted by "+m.sortBy.String(), false)
	case "r":
		m.setFlash("Refreshing…", false)
		return m, m.refresh()
	case "T":
		m.theme = nextTheme(m.theme)
		m.setFlash("Colours: "+m.theme.Name+" (start with -theme "+m.theme.Name+" or set KGL_THEME to keep it)", false)
	case "up", "k":
		m.cursor--
	case "down", "j":
		m.cursor++
	case "pgup", "ctrl+u":
		m.cursor -= m.listRows()
	case "pgdown", "ctrl+d":
		m.cursor += m.listRows()
	case "home", "g":
		m.cursor = 0
	case "end", "G":
		m.cursor = len(m.visible) - 1
	case " ", "space":
		r, ok := m.selected()
		switch {
		case !ok:
		case m.marked[r.FullName]:
			delete(m.marked, r.FullName)
			m.cursor++
		case m.clonable(r):
			m.marked[r.FullName] = true
			m.cursor++
		default:
			label, _ := m.state(r).label()
			m.setFlash(m.displayName(r)+" is "+label+"; only repos that aren't local can be marked", false)
		}
	case "a":
		// Mark every repo shown that isn't local; if they are all marked
		// already, unmark them.
		var shown []string
		all := true
		for _, i := range m.visible {
			if r := m.repos[i]; m.clonable(r) {
				shown = append(shown, r.FullName)
				all = all && m.marked[r.FullName]
			}
		}
		switch {
		case len(shown) == 0:
			m.setFlash("No repos to mark here: they are all local", false)
		case all:
			for _, f := range shown {
				delete(m.marked, f)
			}
			m.setFlash("Unmarked "+textfmt.Plural(len(shown), "repo"), false)
		default:
			for _, f := range shown {
				m.marked[f] = true
			}
			m.setFlash(fmt.Sprintf("Marked %s · c to clone", textfmt.Plural(len(m.marked), "repo")), false)
		}
	case "c":
		if t := m.cloneTargets(); len(t) > 0 {
			m.openPrompt(t)
		} else {
			m.setFlash("Nothing to clone: select a repo that isn't local, or mark some with space", false)
		}
	case "enter":
		r, ok := m.selected()
		switch {
		case !ok:
		case len(r.Local) > 0:
			dir := r.Local[0]
			return m, tea.Exec(&terminal.Shell{Dir: dir}, func(err error) tea.Msg { return shellDoneMsg{err} })
		case len(m.cloneTargets()) > 0:
			m.openPrompt(m.cloneTargets())
		}
	case "t", "o":
		if r, ok := m.selected(); ok {
			if len(r.Local) == 0 {
				m.setFlash(m.displayName(r)+" isn't local; clone it first with c", false)
			} else if err := terminal.OpenWindow(r.Local[0]); err != nil {
				m.setFlash("Could not open terminal: "+err.Error(), true)
			} else {
				m.setFlash("Opened a new terminal in "+local.TildePath(r.Local[0]), false)
			}
		}
	case "n":
		m.whatsNew, m.whatsNewTop = true, 0
	case "w":
		if r, ok := m.selected(); ok {
			if err := terminal.OpenBrowser(r.URL); err != nil {
				m.setFlash("Could not open the browser: "+err.Error(), true)
			} else {
				m.setFlash("Opened "+r.URL, false)
			}
		}
	}
	m.clamp()
	return m, nil
}
