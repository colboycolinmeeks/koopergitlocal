// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

//go:build !unix

package proc

import "os/exec"

// detachFromTerminal does nothing here: on Windows, programs that prompt
// read from the console, and GIT_TERMINAL_PROMPT=0 already stops git's own
// prompts.
func detachFromTerminal(cmd *exec.Cmd) {}

// stopGroup kills the command. Windows has no signal git could clean up on.
func stopGroup(cmd *exec.Cmd) error { return cmd.Process.Kill() }
