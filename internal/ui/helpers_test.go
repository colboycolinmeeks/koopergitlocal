// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/colboycolinmeeks/koopergitlocal/internal/testutil"
)

// drive runs cmd and feeds its message back into the model until no
// command is left, expanding batches. Commands run synchronously, so a
// clone has finished when drive returns.
func drive(t *testing.T, m tea.Model, cmd tea.Cmd) tea.Model {
	t.Helper()
	if cmd == nil {
		return m
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		for _, c := range batch {
			m = drive(t, m, c)
		}
		return m
	}
	if _, ok := msg.(tea.QuitMsg); ok {
		return m
	}
	m, next := m.Update(msg)
	return drive(t, m, next)
}

func key(s string) tea.KeyMsg {
	switch s {
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "backspace":
		return tea.KeyMsg{Type: tea.KeyBackspace}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "up":
		return tea.KeyMsg{Type: tea.KeyUp}
	case "ctrl+u":
		return tea.KeyMsg{Type: tea.KeyCtrlU}
	case "ctrl+c":
		return tea.KeyMsg{Type: tea.KeyCtrlC}
	case " ":
		return tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

// press sends keys one by one, running whatever each one starts.
func press(t *testing.T, m tea.Model, keys ...string) tea.Model {
	t.Helper()
	for _, k := range keys {
		var cmd tea.Cmd
		m, cmd = m.Update(key(k))
		m = drive(t, m, cmd)
	}
	return m
}

// typeIn sends s as one run of typed characters.
func typeIn(t *testing.T, m tea.Model, s string) tea.Model {
	t.Helper()
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)})
	return drive(t, m, cmd)
}

// started returns a model for the fixture after the first lookups.
func started(t *testing.T, f testutil.Fixture, width, height int) tea.Model {
	t.Helper()
	m := newModel(f.Root, "", f.Src, mustTheme(t, "blue"))
	var tm tea.Model = m
	tm, _ = tm.Update(tea.WindowSizeMsg{Width: width, Height: height})
	return drive(t, tm, m.Init())
}

func mustTheme(t *testing.T, name string) Theme {
	t.Helper()
	th, err := LookupTheme(name)
	if err != nil {
		t.Fatal(err)
	}
	return th
}

// rows returns "name=status" for each visible row.
func rows(m tea.Model) []string {
	mm := m.(model)
	var out []string
	for _, i := range mm.visible {
		r := mm.repos[i]
		label, _ := mm.state(r).label()
		out = append(out, mm.displayName(r)+"="+label)
	}
	return out
}

func selectRepo(t *testing.T, m tea.Model, display string) tea.Model {
	t.Helper()
	mm := m.(model)
	for vi, i := range mm.visible {
		if mm.displayName(mm.repos[i]) == display {
			mm.cursor = vi
			return mm
		}
	}
	t.Fatalf("%s not visible in %v", display, rows(m))
	return nil
}
