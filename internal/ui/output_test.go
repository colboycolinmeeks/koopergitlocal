// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/colboycolinmeeks/koopergitlocal/internal/github"
)

func mustTime(t *testing.T, s string) time.Time {
	t.Helper()
	tm, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return tm
}

func tableRepos(t *testing.T) []Repo {
	pushed := mustTime(t, "2026-12-01T12:00:00Z")
	return []Repo{
		{Remote: github.Remote{Name: "api", FullName: "me/api", Owner: "me", Private: true, PushedAt: pushed},
			Local: []string{"/home/me/git/api"}},
		{Remote: github.Remote{Name: "docs", FullName: "me/docs", Owner: "me", Fork: true, Archived: true}},
		{Remote: github.Remote{Name: "web", FullName: "org/web", Owner: "org", PushedAt: pushed}},
		{Remote: github.Remote{Name: "an-extremely-long-repository-name-indeed", FullName: "org/an-extremely-long-repository-name-indeed", Owner: "org"},
			Local: []string{"/a", "/b"}},
	}
}

// TestWriteTable pins the -p layout that scripts parse.
func TestWriteTable(t *testing.T) {
	var b bytes.Buffer
	now := mustTime(t, "2026-12-04T12:00:00Z")
	if err := WriteTable(&b, tableRepos(t), map[string]string{"web": "web"}, now); err != nil {
		t.Fatal(err)
	}
	want := `REPO                                      TYPE              PUSHED     STATUS        LOCAL
me/api                                    private           3d ago     local         /home/me/git/api
me/docs                                   public fork arc…             not local
org/web                                   public            3d ago     name taken
org/an-extremely-long-repository-name-i…  public                       local         /a, /b
`
	if b.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", b.String(), want)
	}
}

func TestWriteJSON(t *testing.T) {
	var b bytes.Buffer
	if err := WriteJSON(&b, tableRepos(t)[:2], nil); err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(b.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got[0]["full_name"] != "me/api" || got[0]["status"] != "local" ||
		got[0]["pushed_at"] != "2026-12-01T12:00:00Z" || got[0]["private"] != true {
		t.Errorf("api = %v", got[0])
	}
	if _, ok := got[1]["pushed_at"]; ok {
		t.Error("pushed_at should be left out when never pushed")
	}
	if paths, ok := got[1]["local_paths"].([]any); !ok || len(paths) != 0 {
		t.Errorf("local_paths = %v, want []", got[1]["local_paths"])
	}
}
