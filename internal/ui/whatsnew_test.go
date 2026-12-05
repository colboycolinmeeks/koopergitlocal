// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/colboycolinmeeks/koopergitlocal/internal/testutil"
	"github.com/colboycolinmeeks/koopergitlocal/internal/version"
)

// TestSplashShowsVersion: before GitHub answers, the opening screen shows
// the name, version and release; a window too small for it still shows
// the version.
func TestSplashShowsVersion(t *testing.T) {
	m := newModel(t.TempDir(), "", testutil.FakeSource{}, mustTheme(t, "blue"))
	m.width, m.height = 100, 30
	v := ansi.Strip(m.View())
	for _, want := range []string{"K o o p e r   G i t   L o c a l",
		"Version " + version.Version + " · " + version.ReleaseName(),
		"Asking GitHub for your repositories…", "n what's new"} {
		if !strings.Contains(v, want) {
			t.Errorf("splash lacks %q:\n%s", want, v)
		}
	}
	m.width, m.height = 40, 12
	if v := ansi.Strip(m.View()); !strings.Contains(v, "Kooper Git Local "+version.Version) {
		t.Errorf("small window lacks the version:\n%s", v)
	}
}

// TestStartupMessage: once the list is shown, the message line keeps the
// version until a key is pressed.
func TestStartupMessage(t *testing.T) {
	f := testutil.NewFixture(t)
	m := started(t, f, 120, 30)
	want := "Kooper Git Local " + version.VersionString() + " · n what's new"
	if v := ansi.Strip(m.View()); !strings.Contains(v, want) {
		t.Errorf("view lacks %q:\n%s", want, v)
	}
	m = press(t, m, "down")
	if v := ansi.Strip(m.View()); strings.Contains(v, want) {
		t.Error("startup message still shown after a key")
	}
}

func TestWhatsNewScreen(t *testing.T) {
	f := testutil.NewFixture(t)
	m := started(t, f, 80, 12)
	if v := ansi.Strip(m.View()); !strings.Contains(v, "n what's new") {
		t.Errorf("footer lacks the n key:\n%s", v)
	}
	m = press(t, m, "n")
	v := ansi.Strip(m.View())
	for _, want := range []string{"What's new in Kooper Git Local " + version.VersionString(),
		"Version " + version.Version + " — " + version.ReleaseName(), "esc back to the list", "top"} {
		if !strings.Contains(v, want) {
			t.Errorf("what's new lacks %q:\n%s", want, v)
		}
	}
	if strings.ContainsAny(v, "{}") {
		t.Errorf("highlight braces shown:\n%s", v)
	}

	// Scrolling stops at the end, and the last note can be reached.
	m = press(t, m, "G")
	mm := m.(model)
	if mm.whatsNewTop == 0 || mm.whatsNewTop != mm.maxWhatsNewTop() {
		t.Fatalf("G: top %d, max %d", mm.whatsNewTop, mm.maxWhatsNewTop())
	}
	m = press(t, m, "down", "down")
	if got := m.(model).whatsNewTop; got != mm.whatsNewTop {
		t.Errorf("scrolled past the end: %d", got)
	}
	notes := version.Releases[len(version.Releases)-1].Notes
	last := strings.NewReplacer("{", "", "}", "").Replace(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(notes[len(notes)-1]), "•")))
	if v := strings.Join(strings.Fields(ansi.Strip(m.View())), " "); !strings.Contains(v, last) {
		t.Errorf("end lacks the last note %q:\n%s", last, v)
	}
	if v := ansi.Strip(m.View()); !strings.Contains(v, "end") {
		t.Errorf("position not shown as end:\n%s", v)
	}

	// q closes the screen instead of quitting; list keys don't act meanwhile.
	m = press(t, m, "g", "c")
	if mm := m.(model); mm.prompting || mm.whatsNewTop != 0 {
		t.Errorf("c acted behind the screen or g didn't go to the top: prompting=%v top=%d", mm.prompting, mm.whatsNewTop)
	}
	var cmd tea.Cmd
	m, cmd = m.Update(key("q"))
	if cmd != nil || m.(model).whatsNew {
		t.Error("q should close what's new, not quit")
	}
	if v := ansi.Strip(m.View()); !strings.Contains(v, "REPO") {
		t.Errorf("not back on the list:\n%s", v)
	}
}

func TestWrapMarked(t *testing.T) {
	th := mustTheme(t, "blue")
	text := func(l []seg) string {
		var b strings.Builder
		for _, s := range l {
			b.WriteString(s.text)
		}
		return b.String()
	}
	lines := wrapMarked("  • Open a shell ({enter}) or a new terminal window ({t}) in a local clone.", 30, th.Body, th.Accent)
	if len(lines) < 2 {
		t.Fatalf("not wrapped: %d lines", len(lines))
	}
	for i, l := range lines {
		s := text(l)
		if w := len([]rune(s)); w > 30 {
			t.Errorf("line %d is %d wide: %q", i, w, s)
		}
		if strings.ContainsAny(s, "{}") {
			t.Errorf("braces in %q", s)
		}
		if i > 0 && !strings.HasPrefix(s, "    ") {
			t.Errorf("continuation %q not indented under the bullet text", s)
		}
	}
	if !strings.HasPrefix(text(lines[0]), "  • Open") {
		t.Errorf("first line %q", text(lines[0]))
	}
	var hl []string
	for _, l := range lines {
		for _, s := range l {
			if s.style.GetForeground() == th.Accent.GetForeground() && strings.TrimSpace(s.text) != "" {
				hl = append(hl, s.text)
			}
		}
	}
	if strings.Join(hl, ",") != "enter,t" {
		t.Errorf("highlighted %v, want enter and t", hl)
	}
	if got := wrapMarked("{kgl --version} prints", 80, th.Body, th.Accent); len(got) != 1 || text(got[0]) != "kgl --version prints" {
		t.Errorf("multi-word highlight: %q", text(got[0]))
	}
	if got := wrapMarked("", 20, th.Body, th.Accent); len(got) != 1 || len(got[0]) != 0 {
		t.Errorf("blank line: %v", got)
	}
}
