// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

// Package version holds kgl's version and release notes, the --version
// report, and the Markdown for CHANGELOG.md and GitHub releases.
package version

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
)

// Version is the kgl release number (semantic versioning). Bump it, and add
// an entry at the top of Releases, for every release. The Makefile reads it
// from this file.
const Version = "1.0.0"

// RepoURL is the project's home on GitHub.
const RepoURL = "https://github.com/colboycolinmeeks/koopergitlocal"

// BuildDate is set at build time by the Makefile
// (-ldflags "-X github.com/colboycolinmeeks/koopergitlocal/internal/version.BuildDate=...").
var BuildDate = ""

// Release describes one version for the What's new screen, CHANGELOG.md
// and the GitHub release.
type Release struct {
	Version string
	Name    string
	Date    string
	Notes   []string // {braces} become `code` in Markdown
}

// Releases lists every release, newest first. Releases[0] must be Version.
var Releases = []Release{
	{
		Version: "1.0.0",
		Name:    "First Release",
		Date:    "2026-12-05",
		Notes: []string{
			"The first public release of Kooper Git Local.",
			"",
			"── Listing ──",
			"  • Lists every GitHub repository you can access (owned, organisation and collaborator) through the GitHub CLI.",
			"  • Shows which are already cloned in your git folder ({~/git}, {$KGL_ROOT} or a folder you name), matched by remote URL.",
			"  • Filter (all, not local, local), sort (name, status, last push) and search by name.",
			"  • {-owner} limits the list to some users or organisations; {-depth} and {-a} control how folders are scanned.",
			"",
			"── Cloning ──",
			"  • Mark repos with {space} (or all of them with {a}) and clone them with {c}, four at a time, in the background.",
			"  • Pick the destination folder when you clone; existing folders are never overwritten.",
			"  • Clones never prompt; stopped clones are cleaned up by git.",
			"",
			"── Also ──",
			"  • Open a shell ({enter}) or a new terminal window ({t}) in a local clone, or the repo's GitHub page ({w}).",
			"  • {-p} and {-json} print the list for scripts.",
			"  • Two themes: blue (QEdit style) and bw, a monochrome theme that is readable in any terminal colour scheme.",
			"  • The version is shown on the opening screen; {n} shows these release notes.",
			"  • {kgl --version} prints the version, release and build information.",
		},
	},
}

// ReleaseName is the name of the current release, e.g. "First Release".
func ReleaseName() string {
	for _, r := range Releases {
		if r.Version == Version {
			return r.Name
		}
	}
	return ""
}

// ReleaseDate is the date of the current release (YYYY-MM-DD).
func ReleaseDate() string {
	for _, r := range Releases {
		if r.Version == Version {
			return r.Date
		}
	}
	return ""
}

// VersionString is the one-line version, e.g. `1.0.0 "First Release"`.
func VersionString() string {
	if n := ReleaseName(); n != "" {
		return fmt.Sprintf("%s %q", Version, n)
	}
	return Version
}

// BuildInfo describes the binary: the git commit it was built from (when
// Go recorded it), the build date, the Go version and the platform.
type BuildInfo struct {
	Commit    string // short commit hash, "" if unknown
	Dirty     bool   // built from a working tree with uncommitted changes
	BuildDate string
	GoVersion string
	Platform  string
}

// GetBuildInfo collects the build information for this binary.
func GetBuildInfo() BuildInfo {
	bi := BuildInfo{BuildDate: BuildDate, GoVersion: runtime.Version(), Platform: runtime.GOOS + "/" + runtime.GOARCH}
	if info, ok := debug.ReadBuildInfo(); ok {
		// `go install …@version` records the module version but no git
		// details; a pseudo-version such as v1.0.1-0.2026…-abcdef123456
		// still names the commit.
		if v := info.Main.Version; v != "" && v != "(devel)" {
			bi.Commit = v + " (go install)"
		}
		for _, s := range info.Settings {
			switch s.Key {
			case "vcs.revision":
				bi.Commit = s.Value
				if len(bi.Commit) > 12 {
					bi.Commit = bi.Commit[:12]
				}
			case "vcs.modified":
				bi.Dirty = s.Value == "true"
			case "vcs.time":
				if bi.BuildDate == "" {
					bi.BuildDate = s.Value + " (commit time)"
				}
			}
		}
	}
	return bi
}

// VersionReport is the multi-line text printed by `kgl --version`. folder
// is the folder kgl checks by default, as shown to the user.
func VersionReport(folder string) []string {
	bi := GetBuildInfo()
	unknown := func(s string) string {
		if s == "" {
			return "unknown"
		}
		return s
	}
	commit := unknown(bi.Commit)
	if bi.Dirty {
		commit += " (modified)"
	}
	return []string{
		"Kooper Git Local (kgl) " + VersionString(),
		"Lists your GitHub repositories, shows which are cloned locally, and clones the rest.",
		"",
		"  Version:     " + Version,
		"  Release:     " + unknown(ReleaseName()),
		"  Released:    " + unknown(ReleaseDate()),
		"  Commit:      " + commit,
		"  Built:       " + unknown(bi.BuildDate),
		"  Go:          " + bi.GoVersion,
		"  Platform:    " + bi.Platform,
		"  Folder:      " + folder,
		"",
		"Copyright 2026 Colin Meeks. Licensed under the Apache License 2.0.",
		"Source, releases and issues: " + RepoURL,
	}
}

// ReleaseNotesMarkdown renders the notes for version (the current Version
// if empty) as Markdown, for the GitHub release page.
func ReleaseNotesMarkdown(version string) (string, error) {
	if version == "" {
		version = Version
	}
	version = strings.TrimPrefix(version, "v")
	for _, r := range Releases {
		if r.Version == version {
			return fmt.Sprintf("**Kooper Git Local %s — %s** (%s)\n\n", r.Version, r.Name, r.Date) +
				notesMarkdown(r.Notes, "###"), nil
		}
	}
	return "", fmt.Errorf("no release notes for version %q in internal/version/version.go", version)
}

// ChangelogMarkdown renders every release as CHANGELOG.md (`make docs`).
func ChangelogMarkdown() string {
	var sb strings.Builder
	sb.WriteString("# Changelog\n\n")
	sb.WriteString("<!-- Generated by `make docs` (kgl --changelog) from Releases in internal/version/version.go. Do not edit by hand. -->\n\n")
	sb.WriteString("All notable changes to Kooper Git Local are listed here, newest first.\n")
	sb.WriteString("Versions follow [semantic versioning](https://semver.org); downloads are\n")
	sb.WriteString("on the [releases page](" + RepoURL + "/releases).\n")
	for _, r := range Releases {
		fmt.Fprintf(&sb, "\n## [%s](%s/releases/tag/v%s) — %s (%s)\n\n", r.Version, RepoURL, r.Version, r.Name, r.Date)
		sb.WriteString(notesMarkdown(r.Notes, "###"))
	}
	return sb.String()
}

// WhatsNewLines renders every release, newest first, for the What's new
// screen: a heading per release, then its notes. {braces} mark text to
// highlight.
func WhatsNewLines() []string {
	var out []string
	for i, r := range Releases {
		if i > 0 {
			out = append(out, "")
		}
		title := fmt.Sprintf("Version %s — %s (%s)", r.Version, r.Name, r.Date)
		out = append(out, "{"+title+"}", strings.Repeat("═", len([]rune(title))), "")
		out = append(out, r.Notes...)
	}
	return out
}

// notesMarkdown converts release notes to Markdown: "── Title ──" lines
// become headings, "•" bullets become list items, and {braces} become code.
func notesMarkdown(notes []string, heading string) string {
	var sb strings.Builder
	for _, n := range notes {
		n = strings.NewReplacer("{", "`", "}", "`").Replace(n)
		t := strings.TrimSpace(n)
		switch {
		case strings.HasPrefix(t, "──"):
			fmt.Fprintf(&sb, "\n%s %s\n\n", heading, strings.TrimSpace(strings.Trim(t, "─ ")))
		case strings.HasPrefix(t, "•"):
			fmt.Fprintf(&sb, "- %s\n", strings.TrimSpace(strings.TrimPrefix(t, "•")))
		case t == "":
		default:
			fmt.Fprintf(&sb, "%s\n", t)
		}
	}
	return sb.String()
}
