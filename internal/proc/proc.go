// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

// Package proc runs the external programs kgl depends on (gh and git) so
// that they can never prompt, never take over the terminal, and can always
// be stopped, together with everything they started.
package proc

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// StopDelay is how long a stopped program gets to clean up before it is
// killed.
const StopDelay = 5 * time.Second

// Run runs a program with a timeout, without a terminal and without any way
// to prompt, and returns its standard output. On failure the error is the
// first line of its standard error. When ctx is cancelled or the timeout
// passes, the program and everything it started are asked to stop (so git
// can remove a half-written clone), and killed StopDelay later.
func Run(ctx context.Context, timeout time.Duration, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0", // git: never ask for a username or password
		"GH_PROMPT_DISABLED=1",  // gh: never ask anything
		"GH_NO_UPDATE_NOTIFIER=1",
	)
	detachFromTerminal(cmd) // ssh opens /dev/tty itself to ask for a passphrase
	cmd.Cancel = func() error { return stopGroup(cmd) }
	cmd.WaitDelay = StopDelay
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return nil, fmt.Errorf("%s timed out after %s", name, timeout)
	case ctx.Err() != nil:
		return nil, errors.New("stopped")
	case errors.Is(err, exec.ErrNotFound):
		return nil, fmt.Errorf("%s is not installed (or not on your PATH)", name)
	case err != nil:
		return nil, errors.New(FirstLine(stderr.String(), err.Error()))
	}
	return out, nil
}

// FirstLine returns the first non-blank line of msg without git's "fatal: "
// or "error: " prefix, or fallback if there is none.
func FirstLine(msg, fallback string) string {
	for _, l := range strings.Split(msg, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			l = strings.TrimPrefix(l, "fatal: ")
			return strings.TrimPrefix(l, "error: ")
		}
	}
	return fallback
}

// Limiter caps how many processes run at once.
type Limiter chan struct{}

// NewLimiter returns a limiter with n slots.
func NewLimiter(n int) Limiter { return make(Limiter, n) }

// NewCPULimiter returns a limiter sized for local work: one slot per CPU,
// and at least four.
func NewCPULimiter() Limiter { return NewLimiter(max(4, runtime.NumCPU())) }

// Do runs fn once a slot is free.
func (l Limiter) Do(fn func()) {
	l <- struct{}{}
	defer func() { <-l }()
	fn()
}
