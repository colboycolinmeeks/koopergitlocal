// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package local

import "testing"

func TestRemoteKey(t *testing.T) {
	const want = "github.com/me/app"
	for _, u := range []string{
		"https://github.com/me/app.git",
		"https://github.com/me/app",
		"https://github.com/Me/App/",
		"https://user:token@github.com/me/app.git",
		"http://github.com/me/app",
		"git@github.com:me/app.git",
		"git@github.com:me/app",
		"github.com:me/app.git",
		"ssh://git@github.com/me/app.git",
		"ssh://git@ssh.github.com:443/me/app.git",
		"git://github.com/me/app.git",
		"  https://www.github.com/me/app.git\n",
	} {
		if got := RemoteKey(u); got != want {
			t.Errorf("RemoteKey(%q) = %q, want %q", u, got, want)
		}
	}
	for u, want := range map[string]string{
		"":                                  "",
		"https://gitlab.com/group/sub/app":  "gitlab.com/group/sub/app",
		"/srv/git/app.git":                  "file:/srv/git/app",
		"/srv/git/app/":                     "file:/srv/git/app",
		"file:///srv/git/app.git":           "file:/srv/git/app",
		"../app.git":                        "file:../app",
		"https://github.com/me/app-two.git": "github.com/me/app-two",
	} {
		if got := RemoteKey(u); got != want {
			t.Errorf("RemoteKey(%q) = %q, want %q", u, got, want)
		}
	}
	if RemoteKey("https://github.com/me/app") == RemoteKey("https://github.com/you/app") {
		t.Error("different owners gave the same key")
	}
}
