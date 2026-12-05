// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/colboycolinmeeks/koopergitlocal/internal/local"
	"github.com/colboycolinmeeks/koopergitlocal/internal/testutil"
)

func TestStartupStates(t *testing.T) {
	f := testutil.NewFixture(t)
	m := started(t, f, 300, 30) // wide enough for the title after a long temp path
	want := []string{"me/alpha=local", "me/beta=name taken", "other/delta=not local", "me/gamma=not local"}
	if got := rows(m); !reflect.DeepEqual(got, want) {
		t.Fatalf("rows = %v\nwant   %v", got, want)
	}
	view := ansi.Strip(m.View())
	for _, s := range []string{"4 repos · 1 local · 3 not local", "me/alpha", "alpha-renamed"} {
		if !strings.Contains(view, s) {
			t.Errorf("view lacks %q:\n%s", s, view)
		}
	}
}

// TestStartupNotDroppedAsStale: Init's results use the gens set in
// newModel, so they are shown, not discarded.
func TestStartupNotDroppedAsStale(t *testing.T) {
	f := testutil.NewFixture(t)
	m := started(t, f, 100, 30).(model)
	if m.remoteGot == 0 || m.localGot == 0 || len(m.repos) != 4 {
		t.Errorf("remoteGot=%d localGot=%d repos=%d", m.remoteGot, m.localGot, len(m.repos))
	}
}

func TestFilterSearchSort(t *testing.T) {
	f := testutil.NewFixture(t)
	m := started(t, f, 120, 30)
	m = press(t, m, "f")
	if got := rows(m); len(got) != 3 || strings.Contains(strings.Join(got, " "), "alpha") {
		t.Errorf("not local filter: %v", got)
	}
	m = press(t, m, "f")
	if got := rows(m); !reflect.DeepEqual(got, []string{"me/alpha=local"}) {
		t.Errorf("local filter: %v", got)
	}
	m = press(t, m, "f", "/")
	m = typeIn(t, m, "MMA") // gamma, case-insensitive
	if got := rows(m); !reflect.DeepEqual(got, []string{"me/gamma=not local"}) {
		t.Errorf("search: %v", got)
	}
	m = press(t, m, "q") // a letter while searching, not quit
	if got := m.(model).search; got != "MMAq" {
		t.Errorf("search = %q", got)
	}
	m = press(t, m, "esc")
	m = press(t, m, "S") // by status: taken, then not local, then local
	want := []string{"me/beta=name taken", "other/delta=not local", "me/gamma=not local", "me/alpha=local"}
	if got := rows(m); !reflect.DeepEqual(got, want) {
		t.Errorf("by status: %v", got)
	}
}

// TestMarkAndCloneElsewhere: mark two repos, change the destination in the
// prompt, and both are cloned there and shown as local; a later refresh
// still finds them, since that folder is scanned too.
func TestMarkAndCloneElsewhere(t *testing.T) {
	f := testutil.NewFixture(t)
	m := started(t, f, 120, 30)
	m = selectRepo(t, m, "other/delta")
	m = press(t, m, " ", " ") // marks delta, moves to gamma, marks it
	mm := m.(model)
	if !mm.marked["other/delta"] || !mm.marked["me/gamma"] || len(mm.marked) != 2 {
		t.Fatalf("marked = %v", mm.marked)
	}
	m = press(t, m, "c")
	mm = m.(model)
	if !mm.prompting || mm.promptText != local.TildePath(f.Root) || len(mm.promptFor) != 2 {
		t.Fatalf("prompt: %v %q %v", mm.prompting, mm.promptText, mm.promptFor)
	}
	if v := ansi.Strip(m.View()); !strings.Contains(v, "Clone 2 repos into: ") {
		t.Errorf("prompt not shown:\n%s", v)
	}
	other := filepath.Join(f.Base, "elsewhere", "new")
	m = press(t, m, "ctrl+u")
	m = typeIn(t, m, other)
	m = press(t, m, "enter")

	mm = m.(model)
	for _, name := range []string{"delta", "gamma"} {
		if !testutil.IsRepo(filepath.Join(other, name)) {
			t.Errorf("%s was not cloned into %s", name, other)
		}
	}
	want := []string{"me/alpha=local", "me/beta=not local", "other/delta=local", "me/gamma=local"}
	if got := rows(m); !reflect.DeepEqual(got, want) {
		t.Errorf("after clone: %v", got)
	}
	if mm.dest != other || len(mm.marked) != 0 || len(mm.cloning) != 0 {
		t.Errorf("dest=%q marked=%v cloning=%v", mm.dest, mm.marked, mm.cloning)
	}
	if !strings.Contains(mm.flash, "Cloned 2 repos") {
		t.Errorf("flash = %q", mm.flash)
	}
	// beta's name is free in the new destination, so it is plain "not local".
	m = press(t, m, "r")
	if got := rows(m); !reflect.DeepEqual(got, want) {
		t.Errorf("after refresh: %v", got)
	}
}

func TestEnterClonesIntoRootThenOpensShell(t *testing.T) {
	f := testutil.NewFixture(t)
	m := started(t, f, 120, 30)
	m = selectRepo(t, m, "me/gamma")
	m = press(t, m, "enter", "enter") // open the prompt, accept the default
	if !testutil.IsRepo(filepath.Join(f.Root, "gamma")) {
		t.Fatal("gamma not cloned into the root")
	}
	mm := m.(model)
	if got := mm.flash; !strings.Contains(got, "Cloned me/gamma into") {
		t.Errorf("flash = %q", got)
	}
	// enter on a local repo hands the terminal to a shell
	_, cmd := m.Update(key("enter"))
	if cmd == nil {
		t.Error("enter on a local repo should open a shell")
	}
}

func TestNameTakenNotCloned(t *testing.T) {
	f := testutil.NewFixture(t)
	m := started(t, f, 120, 30)
	m = selectRepo(t, m, "me/beta")
	if v := ansi.Strip(m.View()); !strings.Contains(v, "Something else is already there.") {
		t.Errorf("detail doesn't explain:\n%s", v)
	}
	m = press(t, m, "c", "enter")
	mm := m.(model)
	if r, _ := mm.find("me/beta"); mm.state(r) != stFailed {
		t.Errorf("state = %v", mm.state(r))
	}
	if !mm.flashErr || !strings.Contains(mm.flash, "skipped me/beta (folder already exists)") {
		t.Errorf("flash = %q", mm.flash)
	}
	if testutil.IsRepo(filepath.Join(f.Root, "beta")) {
		t.Error("cloned over an existing folder")
	}
}

func TestCloneFailureReported(t *testing.T) {
	f := testutil.NewFixture(t)
	f.Src.FailClone = map[string]string{"me/gamma": "repository not found"}
	m := started(t, f, 120, 30)
	m = selectRepo(t, m, "me/gamma")
	m = press(t, m, "c", "enter")
	mm := m.(model)
	if r, _ := mm.find("me/gamma"); mm.state(r) != stFailed {
		t.Errorf("state = %v", mm.state(r))
	}
	if mm.flash != "Clone failed: me/gamma: repository not found" || !mm.flashErr {
		t.Errorf("flash = %q", mm.flash)
	}
	if v := ansi.Strip(m.View()); !strings.Contains(v, "Clone failed: repository not found") {
		t.Errorf("detail lacks the error:\n%s", v)
	}
	// it can be tried again
	if !mm.clonable(mm.repos[mm.visible[mm.cursor]]) {
		t.Error("a failed repo should be clonable again")
	}
}

func TestMarkAll(t *testing.T) {
	f := testutil.NewFixture(t)
	m := started(t, f, 120, 30)
	m = press(t, m, "a")
	if got := len(m.(model).marked); got != 3 {
		t.Errorf("marked %d, want 3 (all but the local one)", got)
	}
	m = press(t, m, "a")
	if got := len(m.(model).marked); got != 0 {
		t.Errorf("second a should unmark, %d left", got)
	}
	m = selectRepo(t, m, "me/alpha")
	m = press(t, m, " ")
	if got := len(m.(model).marked); got != 0 {
		t.Error("a local repo was marked")
	}
	m = press(t, m, "a", "esc")
	if got := len(m.(model).marked); got != 0 {
		t.Errorf("esc should clear marks, %d left", got)
	}
}

func TestPromptCancelAndBadFolder(t *testing.T) {
	f := testutil.NewFixture(t)
	m := started(t, f, 120, 30)
	m = selectRepo(t, m, "me/gamma")
	m = press(t, m, "c", "esc")
	if mm := m.(model); mm.prompting || len(mm.cloning) != 0 {
		t.Error("esc should cancel the prompt")
	}
	// a file is not a folder: the prompt stays open with the error
	m = press(t, m, "c", "ctrl+u")
	m = typeIn(t, m, filepath.Join(f.Root, "alpha-renamed", "README"))
	m = press(t, m, "enter")
	mm := m.(model)
	if !mm.prompting || !mm.flashErr || !strings.Contains(mm.flash, "is a file") {
		t.Errorf("prompting=%v flash=%q", mm.prompting, mm.flash)
	}
}

func TestQuitAsksWhileCloning(t *testing.T) {
	f := testutil.NewFixture(t)
	m := started(t, f, 120, 30).(model)
	m.cloning["me/gamma"] = "/x"
	tm, cmd := m.Update(key("q"))
	if cmd != nil {
		t.Fatal("q quit while a clone was running")
	}
	if !strings.Contains(tm.(model).flash, "1 clone still running") {
		t.Errorf("flash = %q", tm.(model).flash)
	}
	_, cmd = tm.Update(key("q"))
	if cmd == nil || cmd() != tea.Quit() {
		t.Error("second q should quit")
	}
	// another key in between disarms it
	tm, _ = m.Update(key("q"))
	tm, _ = tm.Update(key("down"))
	if _, cmd = tm.Update(key("q")); cmd != nil {
		t.Error("q after another key should ask again")
	}
}

func TestListError(t *testing.T) {
	f := testutil.NewFixture(t)
	f.Src.Err = errors.New("gh: not logged in")
	m := started(t, f, 100, 20)
	v := ansi.Strip(m.View())
	for _, s := range []string{"gh: not logged in", "gh auth status"} {
		if !strings.Contains(v, s) {
			t.Errorf("view lacks %q:\n%s", s, v)
		}
	}
}

// TestViewFitsWindow: every line is exactly the window width and there
// are exactly height lines, whatever is on screen.
func TestViewFitsWindow(t *testing.T) {
	f := testutil.NewFixture(t)
	f.Src.Repos[0].Description = strings.Repeat("long description ", 20)
	for _, name := range themeNames() {
		for _, sz := range [][2]int{{140, 40}, {80, 24}, {60, 16}, {44, 10}, {30, 8}, {20, 5}} {
			m := started(t, f, sz[0], sz[1]).(model)
			m.theme = mustTheme(t, name)
			screens := map[string]tea.Model{"list": m}
			screens["prompt"] = press(t, m, "c")
			screens["search"] = press(t, m, "/", "a")
			screens["whatsnew"] = press(t, m, "n")
			screens["whatsnew-end"] = press(t, m, "n", "G")
			sp := newModel(f.Root, "", f.Src, mustTheme(t, name)) // before any result
			sp.width, sp.height = sz[0], sz[1]
			screens["splash"] = sp
			e := m
			e.remoteErr = errors.New(strings.Repeat("error ", 40))
			screens["error"] = e
			for what, s := range screens {
				lines := strings.Split(s.View(), "\n")
				if len(lines) != sz[1] {
					t.Errorf("%s %dx%d %s: %d lines", name, sz[0], sz[1], what, len(lines))
				}
				for i, l := range lines {
					if w := ansi.StringWidth(l); w != sz[0] {
						t.Errorf("%s %dx%d %s: line %d is %d wide: %q", name, sz[0], sz[1], what, i, w, ansi.Strip(l))
						break
					}
				}
			}
		}
	}
}

func TestNarrowKeepsStatus(t *testing.T) {
	f := testutil.NewFixture(t)
	for _, w := range []int{120, 60, 45, 30} {
		v := ansi.Strip(started(t, f, w, 20).View())
		if !strings.Contains(v, "name taken") {
			t.Errorf("width %d: STATUS cut off:\n%s", w, v)
		}
	}
}

func TestNoControlCharsOnScreen(t *testing.T) {
	f := testutil.NewFixture(t)
	f.Src.Repos[0].Description = "evil \x1b]52;c;cGF5bG9hZA==\x07 \x9b2J"
	m := selectRepo(t, started(t, f, 120, 30), "me/alpha")
	v := m.View()
	for _, bad := range []string{"\x07", "\x1b]52", "\x9b"} {
		if strings.Contains(v, bad) {
			t.Errorf("screen contains %q", bad)
		}
	}
	if !strings.Contains(ansi.Strip(v), "evil ?]52;c;") {
		t.Error("description not shown with control characters replaced")
	}
}

// TestBWThemeHasNoColours: the bw theme must use only the terminal's own
// colours, so no text can vanish into the background of a colour scheme
// (ANSI bright black is the background in Solarized Dark, for one). Bars
// must be reverse video so the key bar still reads as a bar.
func TestBWThemeHasNoColours(t *testing.T) {
	th := mustTheme(t, "bw")
	styles := map[string]lipgloss.Style{
		"Body": th.Body, "Bar": th.Bar, "BarAccent": th.BarAccent, "BarDim": th.BarDim,
		"Header": th.Header, "Label": th.Label, "Selected": th.Selected, "Accent": th.Accent,
		"Dim": th.Dim, "Rule": th.Rule, "Message": th.Message, "Error": th.Error,
		"Clean": th.Clean, "Dirty": th.Dirty, "Ahead": th.Ahead, "Behind": th.Behind,
		"Bad": th.Bad, "Muted": th.Muted,
	}
	for name, st := range styles {
		if _, ok := st.GetForeground().(lipgloss.NoColor); !ok {
			t.Errorf("%s sets a foreground colour", name)
		}
		if _, ok := st.GetBackground().(lipgloss.NoColor); !ok {
			t.Errorf("%s sets a background colour", name)
		}
	}
	for name, st := range map[string]lipgloss.Style{"BarAccent": th.BarAccent, "BarDim": th.BarDim} {
		if !st.Inherit(th.Bar).GetReverse() {
			t.Errorf("%s on the bar is not reverse video", name)
		}
	}
	// Every status label must look different from plain text, except local
	// and checking, which are the quiet states.
	for _, k := range []statusKind{kindDirty, kindBehind, kindBad} {
		st := th.status(k)
		if !st.GetBold() && !st.GetReverse() && !st.GetUnderline() {
			t.Errorf("status kind %d is indistinguishable from plain text", k)
		}
	}
}
