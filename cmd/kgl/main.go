// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

// kgl (Kooper Git Local) lists every repository available to you on GitHub,
// shows which ones are already cloned in your git folder (~/git by default),
// and clones the ones you pick.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/colboycolinmeeks/koopergitlocal/internal/github"
	"github.com/colboycolinmeeks/koopergitlocal/internal/local"
	"github.com/colboycolinmeeks/koopergitlocal/internal/ui"
	"github.com/colboycolinmeeks/koopergitlocal/internal/version"
)

const (
	rootEnv  = "KGL_ROOT"
	themeEnv = "KGL_THEME"
)

// newSource is how run gets the repository list; tests replace it.
var newSource = func(owners []string) github.Source { return github.CLI{Owners: owners} }

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	// Maintainer commands used by the Makefile; not shown in the usage.
	if len(args) > 0 {
		switch args[0] {
		case "--release-notes", "-release-notes": // make release-notes: kgl --release-notes [VERSION]
			v := ""
			if len(args) > 1 {
				v = args[1]
			}
			notes, err := version.ReleaseNotesMarkdown(v)
			if err != nil {
				fmt.Fprintln(stderr, "kgl:", err)
				return 1
			}
			fmt.Fprint(stdout, notes)
			return 0
		case "--changelog", "-changelog": // make docs
			fmt.Fprint(stdout, version.ChangelogMarkdown())
			return 0
		}
	}
	fs := flag.NewFlagSet("kgl", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintf(stderr, "Kooper Git Local (kgl) %s\n\nUsage: kgl [flags] [folder]\n\n"+
			"Lists the GitHub repositories you can access and shows which are cloned in\n"+
			"folder (default $%s, else ~/git). Pick the ones that aren't and clone them.\n\n"+
			"Flags (-flag and --flag both work):\n", version.VersionString(), rootEnv)
		fs.PrintDefaults()
	}
	dest := fs.String("dest", "", "clone into this folder (default: the folder being checked)")
	owner := fs.String("owner", "", "only repos owned by these users or orgs (comma-separated)")
	depth := fs.Int("depth", 1, "look for local repos this many folder levels deep")
	hidden := fs.Bool("a", false, "also look in hidden folders (names starting with .)")
	printMode := fs.Bool("p", false, "print the list as a table and exit")
	jsonMode := fs.Bool("json", false, "print the list as JSON and exit")
	themeName := fs.String("theme", os.Getenv(themeEnv), "colour theme: blue or bw (or set "+themeEnv+")")
	showVersion := fs.Bool("version", false, "show the version, release and build information")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *showVersion {
		fmt.Fprintln(stdout, strings.Join(version.VersionReport(defaultRootText()), "\n"))
		return 0
	}
	if fs.NArg() > 1 || *depth < 1 {
		fs.Usage()
		return 2
	}
	theme, err := ui.LookupTheme(*themeName)
	if err != nil {
		fmt.Fprintln(stderr, "kgl:", err)
		return 2
	}

	rootArg := fs.Arg(0)
	if rootArg == "" {
		rootArg = os.Getenv(rootEnv)
	}
	if rootArg == "" {
		rootArg = "~/git"
	}
	root, err := folderArg(rootArg)
	if err != nil {
		fmt.Fprintln(stderr, "kgl:", err)
		return 1
	}
	destDir := root
	if *dest != "" {
		if destDir, err = folderArg(*dest); err != nil {
			fmt.Fprintln(stderr, "kgl:", err)
			return 1
		}
	}
	var owners []string
	for _, o := range strings.Split(*owner, ",") {
		if o = strings.TrimSpace(o); o != "" {
			owners = append(owners, o)
		}
	}
	src := newSource(owners)

	if *printMode || *jsonMode {
		repos, err := ui.Collect(src, []string{root, destDir}, *hidden, *depth)
		if err != nil {
			fmt.Fprintln(stderr, "kgl:", err)
			return 1
		}
		taken := local.DirNames(destDir)
		if *jsonMode {
			err = ui.WriteJSON(stdout, repos, taken)
		} else {
			err = ui.WriteTable(stdout, repos, taken, time.Now())
		}
		if err != nil {
			fmt.Fprintln(stderr, "kgl:", err)
			return 1
		}
		return 0
	}

	clean, err := ui.Run(ui.Options{Root: root, Dest: destDir, Source: src, Theme: theme,
		ShowHidden: *hidden, Depth: *depth})
	if !clean {
		fmt.Fprintln(stderr, "kgl: some clones were still stopping; check your clone folder for incomplete clones")
	}
	if err != nil {
		fmt.Fprintln(stderr, "kgl:", err)
		return 1
	}
	return 0
}

// defaultRootText is the folder kgl checks when none is given, for
// --version.
func defaultRootText() string {
	if r := os.Getenv(rootEnv); r != "" {
		return r + " (from $" + rootEnv + ")"
	}
	return "~/git"
}

// folderArg expands a folder given on the command line. It need not exist
// yet (on a new machine ~/git may not), but if it does it must be a folder.
func folderArg(p string) (string, error) {
	abs, err := local.ExpandHome(p)
	if err != nil {
		return "", err
	}
	if info, err := os.Stat(abs); err == nil && !info.IsDir() {
		return "", fmt.Errorf("%s is not a folder", abs)
	}
	return abs, nil
}
