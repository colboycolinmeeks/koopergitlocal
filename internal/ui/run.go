// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/colboycolinmeeks/koopergitlocal/internal/github"
	"github.com/colboycolinmeeks/koopergitlocal/internal/proc"
)

// Options configure the interactive screen.
type Options struct {
	Root       string // folder checked for local repos
	Dest       string // folder clones go into; Root if empty
	Source     github.Source
	Theme      Theme
	ShowHidden bool // also look in hidden folders
	Depth      int  // folder levels to look in for repos (at least 1)
}

// Run shows the screen until the user quits, then stops any clone still
// running and gives git time to remove what it had written, so no
// half-cloned folder is left behind. stoppedCleanly is false if some clones
// were still stopping when it gave up waiting.
func Run(o Options) (stoppedCleanly bool, err error) {
	m := newModel(o.Root, o.Dest, o.Source, o.Theme)
	m.showHidden = o.ShowHidden
	if o.Depth > 0 {
		m.depth = o.Depth
	}
	_, err = tea.NewProgram(m, tea.WithAltScreen()).Run()
	stoppedCleanly = m.clones.stop(proc.StopDelay + time.Second)
	return stoppedCleanly, err
}
