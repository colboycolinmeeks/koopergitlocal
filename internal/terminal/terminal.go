// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

// Package terminal opens the user's shell in the current terminal, a new
// terminal window, or a web page, without ever putting a folder name where
// a shell or command parser could treat it as code.
package terminal

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/colboycolinmeeks/koopergitlocal/internal/textfmt"
)

// Environment variable that overrides how a new terminal window is opened.
//
//	macOS:   an application name, e.g. KGL_TERMINAL=iTerm
//	others:  a command line; "{dir}" is replaced by the folder path, e.g.
//	         KGL_TERMINAL="kitty --directory {dir}"
//	         If "{dir}" is absent the command is started inside the folder.
//	         That is the safer choice on Windows, where a program that parses
//	         its own command line (cmd.exe, wt.exe) may treat characters in a
//	         folder name as operators.
const terminalEnv = "KGL_TERMINAL"

// OpenWindow opens a new terminal window whose working directory is
// dir. It returns as soon as the terminal has been launched.
func OpenWindow(dir string) error {
	if custom := strings.TrimSpace(os.Getenv(terminalEnv)); custom != "" && runtime.GOOS != "darwin" {
		return startDetached(dir, expandTemplate(custom, dir))
	}
	switch runtime.GOOS {
	case "darwin":
		return startDetached(dir, []string{"open", "-a", macTerminalApp(), dir})
	case "windows":
		return openWindowsTerminal(dir)
	default:
		return openUnixTerminal(dir)
	}
}

// macTerminalApp picks the app to open: the override, else the terminal we
// are running in, else Terminal.app.
func macTerminalApp() string {
	if app := strings.TrimSpace(os.Getenv(terminalEnv)); app != "" {
		return app
	}
	switch os.Getenv("TERM_PROGRAM") {
	case "iTerm.app":
		return "iTerm"
	case "ghostty":
		return "Ghostty"
	case "WezTerm":
		return "WezTerm"
	case "WarpTerminal":
		return "Warp"
	}
	return "Terminal"
}

func openWindowsTerminal(dir string) error {
	_, err := exec.LookPath("wt.exe")
	return startDetached(dir, windowsTerminalCommand(err == nil))
}

// windowsTerminalCommand returns the command that opens a new console
// window. It takes no folder on purpose: startDetached runs it in the
// folder, and both commands open their window in their current directory.
//
// The folder must never be on these command lines. cmd.exe treats & | < >
// and ^ as operators and wt.exe splits its command line at ';', and neither
// follows the quoting rules Go uses for arguments. A folder named "x&calc"
// or "x;calc" would otherwise run calc.
func windowsTerminalCommand(haveWindowsTerminal bool) []string {
	if haveWindowsTerminal {
		return []string{"wt.exe", "-d", "."}
	}
	// `start` is a cmd built-in; the empty string is the window title.
	return []string{"cmd", "/c", "start", "", "cmd"}
}

// openUnixTerminal tries the common Linux/BSD terminals in turn.
func openUnixTerminal(dir string) error {
	candidates := [][]string{
		{"x-terminal-emulator"},
		{"gnome-terminal", "--working-directory={dir}"},
		{"konsole", "--workdir", "{dir}"},
		{"xfce4-terminal", "--working-directory={dir}"},
		{"kitty", "--directory", "{dir}"},
		{"alacritty", "--working-directory", "{dir}"},
		{"wezterm", "start", "--cwd", "{dir}"},
		{"foot", "--working-directory={dir}"},
		{"xterm"},
	}
	for _, c := range candidates {
		if _, err := exec.LookPath(c[0]); err == nil {
			args := make([]string, len(c))
			for i, a := range c {
				args[i] = strings.ReplaceAll(a, "{dir}", dir)
			}
			return startDetached(dir, args)
		}
	}
	return fmt.Errorf("no terminal emulator found; set %s", terminalEnv)
}

func expandTemplate(tmpl, dir string) []string {
	fields := strings.Fields(tmpl)
	for i, f := range fields {
		fields[i] = strings.ReplaceAll(f, "{dir}", dir)
	}
	return fields
}

// startDetached launches args inside dir without waiting for it to exit.
func startDetached(dir string, args []string) error {
	if len(args) == 0 {
		return errors.New("empty terminal command")
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait() // reap the child; we don't care how it exits
	return nil
}

// userShell returns the command for the user's interactive shell.
func userShell() []string {
	if runtime.GOOS == "windows" {
		if _, err := exec.LookPath("pwsh.exe"); err == nil {
			return []string{"pwsh.exe", "-NoLogo"}
		}
		if c := os.Getenv("COMSPEC"); c != "" {
			return []string{c}
		}
		return []string{"cmd.exe"}
	}
	if s := os.Getenv("SHELL"); s != "" {
		return []string{s}
	}
	return []string{"/bin/sh"}
}

// Shell runs the user's shell inside Dir, in the current terminal. It
// implements tea.ExecCommand so Bubble Tea can hand over the terminal and
// take it back when the shell exits.
type Shell struct {
	Dir            string
	stdin          io.Reader
	stdout, stderr io.Writer
}

func (s *Shell) SetStdin(r io.Reader)  { s.stdin = r }
func (s *Shell) SetStdout(w io.Writer) { s.stdout = w }
func (s *Shell) SetStderr(w io.Writer) { s.stderr = w }

func (s *Shell) Run() error {
	args := userShell()
	fmt.Fprintf(s.stdout, "\n  Opening a shell in %s\n  Type 'exit' to return to kgl.\n\n", textfmt.Clean(s.Dir))
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = s.Dir
	cmd.Stdin, cmd.Stdout, cmd.Stderr = s.stdin, s.stdout, s.stderr
	cmd.Env = append(os.Environ(), "KGL_SUBSHELL=1")
	return cmd.Run()
}

// OpenBrowser opens an http(s) URL in the default browser. Only web URLs
// are accepted, so nothing else can be handed to the system's opener.
func OpenBrowser(u string) error {
	if !strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://") {
		return fmt.Errorf("not a web address: %q", u)
	}
	dir, _ := os.Getwd()
	switch runtime.GOOS {
	case "darwin":
		return startDetached(dir, []string{"open", u})
	case "windows":
		return startDetached(dir, []string{"rundll32", "url.dll,FileProtocolHandler", u})
	}
	return startDetached(dir, []string{"xdg-open", u})
}
