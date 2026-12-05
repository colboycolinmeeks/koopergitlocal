// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

//go:build unix

package proc

import (
	"os/exec"
	"syscall"
)

// detachFromTerminal starts cmd in a new session, which has no controlling
// terminal, so neither it nor anything it starts can open /dev/tty.
func detachFromTerminal(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}

// stopGroup asks a command started with detachFromTerminal, and everything
// it started (gh runs git, git runs its helpers), to stop. The new session
// is also a new process group whose id is the command's pid. SIGTERM lets
// git clone remove the folder it was writing.
func stopGroup(cmd *exec.Cmd) error {
	return syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
}
