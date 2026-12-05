// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package proc

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestRunStopsWholeGroup: on timeout or cancel, the program and the
// processes it started are stopped, so the call returns promptly even when
// a child holds the output pipe open.
func TestRunStopsWholeGroup(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script")
	}
	dir := t.TempDir()
	script := filepath.Join(dir, "slow")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nsleep 30 &\nsleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	_, err := Run(context.Background(), 200*time.Millisecond, script)
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Errorf("err = %v", err)
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Errorf("took %v to give up", d)
	}

	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(200*time.Millisecond, cancel)
	start = time.Now()
	if _, err := Run(ctx, time.Minute, script); err == nil || err.Error() != "stopped" {
		t.Errorf("cancelled: err = %v", err)
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Errorf("took %v to stop", d)
	}
}

func TestFirstLine(t *testing.T) {
	for in, want := range map[string]string{
		"fatal: repository 'x' not found\nmore": "repository 'x' not found",
		"\n\nerror: boom":                       "boom",
		"":                                      "fallback",
	} {
		if got := FirstLine(in, "fallback"); got != want {
			t.Errorf("FirstLine(%q) = %q, want %q", in, got, want)
		}
	}
}
