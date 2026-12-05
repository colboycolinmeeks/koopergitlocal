// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package version

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestVersionAndReleases(t *testing.T) {
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(Version) {
		t.Fatalf("Version %q is not MAJOR.MINOR.PATCH", Version)
	}
	if len(Releases) == 0 || Releases[0].Version != Version {
		t.Fatal("Releases[0] must describe the current Version")
	}
	seen := map[string]bool{}
	for _, r := range Releases {
		if seen[r.Version] || r.Name == "" || len(r.Notes) == 0 ||
			!regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`).MatchString(r.Date) {
			t.Fatalf("bad release entry %+v", r)
		}
		seen[r.Version] = true
	}
	if got := VersionString(); got != Version+` "`+ReleaseName()+`"` {
		t.Fatalf("VersionString %q", got)
	}
	rep := strings.Join(VersionReport("~/git"), "\n")
	for _, want := range []string{"Kooper Git Local (kgl) " + Version, "Release:     " + ReleaseName(),
		"Released:    " + ReleaseDate(), "Folder:      ~/git", "Commit:", "Built:", "Platform:", "Go:", "Apache License 2.0", RepoURL} {
		if !strings.Contains(rep, want) {
			t.Fatalf("version report lacks %q:\n%s", want, rep)
		}
	}
	if strings.ContainsAny(rep, "{}") {
		t.Fatal("version report contains highlight braces")
	}
}

func TestReadmeMentionsVersion(t *testing.T) {
	data, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Skip("README.md not present")
	}
	if !strings.Contains(string(data), Version) {
		t.Fatalf("README.md does not mention version %s", Version)
	}
}

func TestReleaseNotesMarkdown(t *testing.T) {
	md, err := ReleaseNotesMarkdown("v" + Version)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"**Kooper Git Local " + Version + " — " + ReleaseName() + "**", "\n### Cloning\n", "\n- ", "`kgl --version`"} {
		if !strings.Contains(md, want) {
			t.Fatalf("release notes lack %q:\n%s", want, md)
		}
	}
	if strings.ContainsAny(md, "{}•") {
		t.Fatalf("release notes contain markup:\n%s", md)
	}
	if _, err := ReleaseNotesMarkdown("0.0.1"); err == nil {
		t.Fatal("expected an error for an unknown version")
	}
}
