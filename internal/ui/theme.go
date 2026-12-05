// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Theme holds every style used on screen. Styles applied to a piece of a
// line only need a foreground: the background comes from the line's base
// style (Body, Bar or Selected).
type Theme struct {
	Name string

	Body      lipgloss.Style // list and detail lines
	Bar       lipgloss.Style // title bar and footer bar
	BarAccent lipgloss.Style // program name in the title, hot keys in the footer
	BarDim    lipgloss.Style // secondary text in the bars
	Header    lipgloss.Style // column headings
	Label     lipgloss.Style // "Type:", "Last push:" in the detail pane
	Selected  lipgloss.Style // the whole current row
	Accent    lipgloss.Style // repo name in the detail pane, the mark
	Dim       lipgloss.Style // URLs, hints, archived repos
	Rule      lipgloss.Style // line between the list and the detail pane
	RuleChar  string
	Message   lipgloss.Style // flash messages
	Error     lipgloss.Style // errors

	// Status labels.
	Clean, Dirty, Ahead, Behind, Bad, Muted lipgloss.Style
}

// statusKind is what a status label means, so each theme can colour it.
type statusKind int

const (
	kindMuted statusKind = iota
	kindClean
	kindDirty
	kindAhead
	kindBehind
	kindBad
)

func (t Theme) status(k statusKind) lipgloss.Style {
	return [...]lipgloss.Style{t.Muted, t.Clean, t.Dirty, t.Ahead, t.Behind, t.Bad}[k]
}

const DefaultTheme = "blue"

var themes = map[string]func() Theme{
	"blue": blueTheme,
	"bw":   bwTheme,
}

func themeNames() []string {
	var names []string
	for n := range themes {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func LookupTheme(name string) (Theme, error) {
	if name == "" {
		name = DefaultTheme
	}
	f, ok := themes[strings.ToLower(name)]
	if !ok {
		return Theme{}, fmt.Errorf("unknown theme %q (have: %s)", name, strings.Join(themeNames(), ", "))
	}
	return f(), nil
}

// nextTheme returns the theme after t, in name order.
func nextTheme(t Theme) Theme {
	names := themeNames()
	for i, n := range names {
		if n == t.Name {
			return themes[names[(i+1)%len(names)]]()
		}
	}
	return themes[DefaultTheme]()
}

// blueTheme uses kooperedit's palette, after QEdit's classic DOS look:
// white on blue, black-on-cyan bars, white-on-green selection, yellow
// titles. Colours come from the fixed part of the 256-colour palette
// (16-255), which terminal colour schemes don't remap.
func blueTheme() Theme {
	c := func(n int) lipgloss.Color { return lipgloss.Color(fmt.Sprint(n)) }
	var (
		black     = c(16)
		white     = c(231)
		blue      = c(21)
		green     = c(28)
		cyan      = c(30)
		lightcyan = c(123)
		maroon    = c(88)
		yellow    = c(227)
		silver    = c(250)
		lime      = c(46)
		orange    = c(215) // 208 is only 3.6:1 on blue; 215 is 4.7:1
	)
	fg := func(col lipgloss.Color) lipgloss.Style { return lipgloss.NewStyle().Foreground(col) }
	alert := lipgloss.NewStyle().Foreground(white).Background(maroon).Bold(true)
	return Theme{
		Name:      "blue",
		Body:      lipgloss.NewStyle().Foreground(white).Background(blue),
		Bar:       lipgloss.NewStyle().Foreground(black).Background(cyan),
		BarAccent: fg(black).Bold(true), // maroon on cyan was 2.4:1; bold black is 4.8:1
		BarDim:    fg(black),
		Header:    fg(yellow).Bold(true),
		Label:     fg(yellow).Bold(true),
		Selected:  lipgloss.NewStyle().Foreground(white).Background(green).Bold(true),
		Accent:    fg(yellow).Bold(true),
		Dim:       fg(silver),
		Rule:      fg(white),
		RuleChar:  "═",
		Message:   fg(white).Bold(true),
		Error:     alert,
		Clean:     fg(lime),
		Dirty:     fg(yellow).Bold(true),
		Ahead:     fg(lightcyan),
		Behind:    fg(orange),
		Bad:       alert,
		Muted:     fg(silver),
	}
}

// bwTheme is monochrome: it uses only the terminal's own foreground and
// background colours, and shows differences with bold, underline and
// reverse video. No colour is set, so nothing can disappear into the
// background whatever the terminal's colour scheme, light or dark. (ANSI
// "bright black", the usual "dim" colour, is the background colour in some
// schemes, such as Solarized Dark.) TestBWThemeHasNoColours keeps it so.
func bwTheme() Theme {
	plain := lipgloss.NewStyle()
	bold := plain.Bold(true)
	reverse := plain.Reverse(true)
	return Theme{
		Name:      "bw",
		Body:      plain,
		Bar:       reverse, // title and key bars: solid, full-width bars
		BarAccent: bold,    // inherits the bar's reverse video
		BarDim:    plain,
		Header:    bold.Underline(true),
		Label:     bold,
		Selected:  reverse.Bold(true),
		Accent:    bold,
		Dim:       plain,
		Rule:      plain,
		RuleChar:  "─",
		Message:   bold,
		Error:     reverse.Bold(true),
		Clean:     plain,              // local
		Dirty:     bold,               // not local: what you can act on
		Ahead:     plain.Italic(true), // cloning… (plain where italic isn't supported)
		Behind:    bold,               // name taken: needs another folder
		Bad:       reverse.Bold(true), // clone failed
		Muted:     plain,              // checking…
	}
}
