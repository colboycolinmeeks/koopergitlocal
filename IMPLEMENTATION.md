# Kooper Git Local (kgl) — implementation notes

How kgl is built. For how to use it see [README.md](README.md). It
follows [Kooper Git Status](https://github.com/colboycolinmeeks/koopergitstatus) closely: same Bubble Tea structure, themes and rendering rules.

## Overview

1. **List**: ask GitHub, through `gh`, for every repository the user can
   access (`Source.List`).
2. **Scan**: find the git repositories in the root folder (and the clone
   destination) and read each one's remote URL (`local.Scan`).
3. **Match**: pair them up by normalised remote URL (`local.Match`).
4. **Present and clone**: the interactive UI, or `-p` / `-json`.

## Source layout

`cmd/kgl` is only the command line; the work is done by packages under
`internal/`, each with one job. Dependencies point one way: `ui` uses
`github`, `local`, `terminal`, `textfmt` and `proc`; `local` uses `github`
(for the `Remote` type) and `proc`; nothing imports `ui` but `main`. The
binary is still called `kgl` (`go install …/cmd/kgl@latest`).

```
cmd/kgl/            main.go: flags, root/dest resolution, exit codes, --version
internal/
  version/          Version, Releases, VersionReport, CHANGELOG/release Markdown
                    (and license_test.go: repo-wide licence checks)
  proc/             Run (no prompts, timeouts, process-group stop), FirstLine,
                    Limiter; proc_unix.go / proc_other.go per platform
  github/           Remote, the Source interface, CLI (list and clone via gh)
  local/            scan.go: Scan, readRemote, DirNames
                    match.go: RemoteKey (URL normalisation), Keys, Match
                    paths.go: ExpandHome, TildePath
  textfmt/          Clean (terminal safety), Pad, Ago, Plural
  terminal/         Shell (enter), OpenWindow (t), OpenBrowser (w)
  ui/               the Bubble Tea program, split by concern:
                      model.go   the model, messages, rematch/refilter
                      status.go  repo states, filters, sorting
                      clone.go   the cloner, the clone prompt and its results
                      update.go  Update and key handling
                      view.go    rendering
                      theme.go   themes, shared with Kooper Git Status
                      whatsnew.go  the opening splash, the startup message and
                                 the What's new screen (n)
                      output.go  Collect, WriteTable (-p), WriteJSON (-json)
                      run.go     Run: start the program, stop clones on exit
  testutil/         the shared test fixture: bare repos, FakeSource, Git
```

## Listing repositories (`internal/github`)

`CLI.List` runs

```sh
gh api --paginate 'user/repos?per_page=100&affiliation=owner,collaborator,organization_member'
```

`--paginate` prints one JSON array per page, back to back, so
`parseRepos` reads them with a `json.Decoder` loop. Repos are deduplicated
by full name (a repo can shift between pages while they are fetched) and
sorted by name, ignoring case, then owner. `-owner` is applied afterwards
by `filterOwners`.

Using `gh` rather than calling the API directly means no token handling in
kgl: gh already has the user's login, honours `GH_HOST` for
Enterprise, and knows the user's preferred clone protocol.

`Source` is an interface so tests can use `testutil.FakeSource` that lists
fixed repos and clones from local bare repositories with plain git.

### `proc.Run`

Every `gh` and clone process goes through `proc.Run(ctx, timeout, name,
args…)`:

- `GIT_TERMINAL_PROMPT=0` and `GH_PROMPT_DISABLED=1`: nothing prompts.
- `detachFromTerminal` (Unix: `Setsid`), so ssh can't open `/dev/tty` to
  ask for a passphrase and take over the full-screen UI.
- On timeout or cancel, `cmd.Cancel` calls `stopGroup`, which sends
  SIGTERM to the whole process group (the new session's group id is the
  child's pid). gh runs git, which runs `git-remote-https` or ssh; all of
  them get it, and git removes the folder it was cloning into. After
  `proc.StopDelay` (5 s) `WaitDelay` gives up on any process still holding the
  pipes. On Windows `stopGroup` kills the process.
- Errors are the first non-blank line of stderr, without `fatal: ` /
  `error: `; a missing executable says "gh is not installed".

Timeouts: listing 90 s, each clone 30 minutes.

### Cloning

`CLI.Clone` runs `gh repo clone owner/name <dest> -- --quiet`. gh
picks https or ssh from its `git_protocol` setting, supplies its own
credentials for https, and adds an `upstream` remote for forks.

## Local repositories (`internal/local`)

`findRepos` walks each root like Kooper Git Status's `ListFolders`: folders whose
names start with `.` are skipped unless `-a`, symlinks are followed, a
folder with a `.git` entry is a repo and is never looked inside, and
`-depth` bounds how far plain folders are searched. A root that doesn't
exist is treated as empty (a new machine); any other error reading a root
is reported.

`readRemote` runs `git -C <repo> config --get-regexp '^remote\..*\.url$'`
(exit status 1 with no output just means no remotes). Unlike `git status`,
`git config` runs no hooks, filters or fsmonitor, so reading unknown repos
is safe. Calls run in parallel under a `limiter` (`max(4, NumCPU)`).

**One remote per repo.** The repo is matched by `origin`, or if there is
none by the first remote in name order. Matching on every remote would
make a fork with an `upstream` remote count as a clone of its parent too.

### `RemoteKey`

Normalises a URL to `host/path`, lower-cased, without scheme, user,
password, port, trailing `/` or `.git`. It understands `scheme://` URLs,
git's scp-like `[user@]host:path` (but not a Windows `C:` drive), and local
paths (`file:` + cleaned path, used by the tests). `ssh.github.com` (ssh
over port 443) and `www.github.com` become `github.com`.

`Remote.keys()` normalises the clone, ssh and web URLs; `Match` maps each
local repo's key to its path and returns, per remote, the paths of the
local repos whose key is one of its keys. Usually zero or one; more is
possible (two clones of the same repo) and all are shown.

## The UI (`internal/ui`)

See Kooper Git Status's implementation notes for Bubble Tea, the line-based layout and the
`textfmt.Clean`/`textfmt.Pad`/`line` rendering rules; they are the same here.

### State

The model keeps the two inputs separately (`remotes`, `locals`) and
rebuilds the rows (`repos`, each a `Remote` plus its local paths) with
`rematch` whenever either changes or a clone finishes. Each input has its
own generation number (`remoteGen`, `localGen`) so a stale result is
dropped without discarding the other; `remoteGot`/`localGot` record which
generation is shown (0: none yet). As in Kooper Git Status, `newModel` starts both
at 1 and `Init` must not change the model.

`marked`, `cloning` and `cloneErr` are keyed by full name, so they survive
refreshes and re-sorting.

### Status

`stateOf` decides a repo's state, first match wins: cloning, local, clone
failed, checking (no local scan yet), name taken, not local. The
`repoState` constants are declared in sort-by-status order (actionable
first). `-p` and `-json` use the same function, so all outputs agree.

**Name taken** uses `destNames`: every entry in the clone destination,
keyed by lower-cased name (macOS and Windows file names ignore case). It is
read with each local scan and updated when a clone finishes.

### Cloning flow

1. `space` / `a` mark repos that are `clonable` (not local, not cloning).
2. `c` (or `enter` on a repo that isn't local) collects `cloneTargets`:
   the marked repos, else the selected one, and opens the prompt with the
   current destination shown as `~/…`.
3. On `enter`, `startClones` expands `~`, rejects a file, creates the
   folder, and if it changed makes it the destination, adds it to `extra`
   (so `roots()` scans it from now on) and rescans. For each target,
   `cloneTarget` refuses a name that isn't a plain folder name, a folder
   that already exists, or a second repo with the same name in the batch;
   those are recorded in `cloneErr` and summarised in the message.
4. Each clone is a command run inside the `cloner`'s limiter (4 slots).
   `cloneDoneMsg` records success (adds a `LocalRepo` so the next
   `rematch` sees it, without waiting for a rescan) or failure. When the
   last clone of a batch finishes, a summary is shown.

### `cloner`

Bubble Tea copies the model on every update, so the state shared with
running clones lives in a `*cloner`: a cancellable context, the limiter
and a `WaitGroup`. The WaitGroup is incremented when the command is
created (in `Update`), not when it runs, so `stop` can't miss one. After
the program exits, `ui.Run` calls `stop`, which cancels the context (every
running clone gets SIGTERM through `proc.Run`) and waits up to
`proc.StopDelay + 1s` for git to clean up.

`q` with clones running only arms a confirmation; the next key decides.

## Tests

`make test` runs `go test ./...`; `make check` (what CI runs) adds `gofmt`,
`go vet` and `-race`. The fixture (`testutil.NewFixture`) builds
real bare repositories as "remotes" (`me/alpha`, `me/beta`, `me/gamma`,
`other/delta`) and a git folder with a clone of alpha under another name, a
plain folder called `beta`, and a repo with no remote. UI tests drive the
model synchronously (`drive`), so clones have finished when a key press
returns.

| Test                              | What it checks                                                |
|-----------------------------------|---------------------------------------------------------------|
| `TestRemoteKey`                   | every URL form of one repo gives the same key; others differ  |
| `TestParseRemotes`                | git config output, dotted remote names, multiple URLs         |
| `TestScanAndMatch`                | renamed clone matches; `upstream` remote doesn't; missing root is empty |
| `TestScanDepthAndHidden`          | `-depth`, hidden folders, repos inside repos                  |
| `TestParseRepos`, `TestFilterOwners` | paginated gh output, nulls, dedup, order; `-owner`         |
| `TestGhSource*`, `TestGhMissing`  | a fake `gh` on `PATH`: exact arguments, errors, not installed |
| `TestRunToolStopsWholeGroup`      | timeout and cancel stop a child holding the pipe, promptly    |
| `TestStartupStates`, `TestStartupNotDroppedAsStale` | the four states and the first results being kept |
| `TestFilterSearchSort`            | filters, search (letters are text), sort by status            |
| `TestMarkAndCloneElsewhere`       | mark two, change folder in the prompt, both cloned and local, still local after refresh |
| `TestEnterClonesIntoRootThenOpensShell` | default destination; `enter` on a local repo opens a shell |
| `TestNameTakenNotCloned`          | an existing folder is explained and never cloned over         |
| `TestCloneFailureReported`        | git's error shown; the repo can be retried                    |
| `TestMarkAll`, `TestPromptCancelAndBadFolder`, `TestQuitAsksWhileCloning` | keys |
| `TestListError`                   | a gh failure is shown with a hint                             |
| `TestViewFitsWindow`, `TestNarrowKeepsStatus` | exact screen size for all themes and screens; STATUS always visible |
| `TestNoControlCharsOnScreen`      | escape sequences in a description don't reach the terminal    |
| `TestWriteTable`, `TestWriteJSON` | the exact `-p` layout; JSON fields                            |
| `TestRunPrintAndJSON`, `TestRunMissingRoot`, `TestRunExitCodes`, `TestRunListError` | `run` end to end |
| `TestVersionAndReleases`, `TestReleaseNotesMarkdown`, `TestReadmeMentionsVersion` | `Version` matches `Releases[0]`; the `--version` report; release notes Markdown; README names the version |
| `TestSourceLicenseHeaders`, `TestLicenseFiles`, `TestChangelogUpToDate` | every Go file has the SPDX header; LICENSE, NOTICE and THIRD_PARTY_LICENSES.md cover go.mod; CHANGELOG.md is regenerated |

## Versions and releases

`Version` in `internal/version/version.go` is the single source of the version: the
Makefile reads it (`make version`), and the release workflow refuses a tag
that doesn't match it. `Releases` holds the notes, newest first; they become
the What's new screen (`WhatsNewLines`, key `n`), `CHANGELOG.md`
(`kgl --changelog`, run by `make docs`) and the GitHub release description (`kgl --release-notes`, run by `make package`). The commit comes
from the build information Go records; the Makefile stamps `BuildDate`.
