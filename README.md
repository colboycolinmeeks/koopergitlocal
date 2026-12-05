# Kooper Git Local (kgl)

[![CI](https://github.com/colboycolinmeeks/koopergitlocal/actions/workflows/ci.yml/badge.svg)](https://github.com/colboycolinmeeks/koopergitlocal/actions/workflows/ci.yml)
[![License: Apache 2.0](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)

A terminal UI that lists every GitHub repository you have access to, shows
which ones are already cloned in your git folder (`~/git` by default), and
clones the ones you pick.

It's the companion to [Kooper Git Status](https://github.com/colboycolinmeeks/koopergitstatus): Kooper Git
Status shows the state of the repos you have; kgl shows the ones you're
missing. On a new machine, point it at an empty (or not yet existing)
`~/git`, press `a` then `c`, and everything is cloned.

Runs on macOS, Linux, Windows and FreeBSD. Requires `git` and the
[GitHub CLI](https://cli.github.com) (`gh`), logged in (`gh auth login`).

The current release is **1.0.0 "First Release"**; see
[CHANGELOG.md](CHANGELOG.md). For how it works inside, see
[IMPLEMENTATION.md](IMPLEMENTATION.md).

## Install

Download the archive for your platform from the
[releases page](https://github.com/colboycolinmeeks/koopergitlocal/releases),
check it against `SHA256SUMS`, and put `kgl` (`kgl.exe` on Windows) on your
`PATH`. For example, on an Apple Silicon Mac:

```sh
curl -LO https://github.com/colboycolinmeeks/koopergitlocal/releases/download/v1.0.0/kgl-1.0.0-darwin-arm64.tar.gz
curl -LO https://github.com/colboycolinmeeks/koopergitlocal/releases/download/v1.0.0/SHA256SUMS
shasum -a 256 -c SHA256SUMS --ignore-missing   # sha256sum on Linux
tar -xzf kgl-1.0.0-darwin-arm64.tar.gz
sudo install -m 0755 kgl-1.0.0-darwin-arm64/kgl /usr/local/bin/kgl
```

(`darwin-amd64` is for Intel Macs; `linux-amd64` and `linux-arm64` for
Linux.)

**macOS: "kgl cannot be opened" / "Apple could not verify".** The release
binaries aren't signed with an Apple developer certificate, so macOS blocks
them when they were downloaded with a web browser. Check the download against
`SHA256SUMS` first, then remove the quarantine flag:

```sh
xattr -d com.apple.quarantine /usr/local/bin/kgl
```

or run `kgl` once, then choose **System Settings → Privacy & Security →
Open Anyway**. Files downloaded with `curl` (as above), built from source, or
installed with `go install` aren't quarantined, so they don't need this.

**Windows: "Windows protected your PC".** SmartScreen may warn about
`kgl.exe` for the same reason. Check it against `SHA256SUMS`
(`Get-FileHash kgl.exe` in PowerShell), then choose **More info → Run
anyway**, or right-click the downloaded `.zip` → **Properties** → tick
**Unblock** before extracting.

Or, with Go 1.27 or later:

```sh
go install github.com/colboycolinmeeks/koopergitlocal/cmd/kgl@latest
```

Or from source:

```sh
git clone https://github.com/colboycolinmeeks/koopergitlocal.git
cd koopergitlocal
make                 # builds bin/kgl
./bin/kgl            # checks ~/git
make install         # installs to /usr/local/bin (PREFIX=~/.local for your home)
```

Then log in to GitHub once with `gh auth login`, and run `kgl`.

## Usage

```
kgl [flags] [folder]          # folder defaults to $KGL_ROOT, else ~/git
```

| Flag            | Meaning                                                        |
|-----------------|----------------------------------------------------------------|
| `-dest DIR`     | clone into DIR instead of the folder being checked             |
| `-owner a,b`    | only repos owned by these users or organisations               |
| `-depth N`      | look for local repos N folder levels deep (default 1)          |
| `-a`            | also look in hidden folders                                    |
| `-p`            | print the list as a table and exit                             |
| `-json`         | print the list as JSON and exit                                |
| `-theme`        | `blue` (default) or `bw` (monochrome); or set `KGL_THEME`      |
| `-version`      | print the version, release and build information               |

Flags can be written with one dash or two (`-json` or `--json`). The folder
doesn't have to exist yet; it is created on the first clone.

`kgl --version` prints the version, release and build details; please include
it in bug reports:

```
$ kgl --version
Kooper Git Local (kgl) 1.0.0 "First Release"
Lists your GitHub repositories, shows which are cloned locally, and clones the rest.

  Version:     1.0.0
  Release:     First Release
  Released:    2026-12-05
  Commit:      9f16fb580848
  Built:       2026-12-05T12:00:00Z
  Go:          go1.27.4
  Platform:    linux/amd64
  Folder:      ~/git

Copyright 2026 Colin Meeks. Licensed under the Apache License 2.0.
Source, releases and issues: https://github.com/colboycolinmeeks/koopergitlocal
```

## Which repos, and what counts as local

**Available repos** are everything `gh` can see for your account: repos you
own, repos in your organisations, and repos you collaborate on. Use `-owner`
to narrow it down.

**Local** means a repo in the folder has that repository as its `origin`
remote. The match is on the remote URL, not the folder name, so:

- a clone in a folder with a different name still counts as local;
- `https://`, `git@github.com:` and `ssh://` URLs for the same repo all match;
- a fork whose `upstream` remote points at the original counts as a clone of
  the fork only, not of the original as well. When a repo has no `origin`,
  the first of its remotes (in name order) is used.

Each repo gets one of these statuses:

| Status         | Meaning                                                                 |
|----------------|-------------------------------------------------------------------------|
| `local`        | cloned in the folder (the detail pane shows where)                      |
| `not local`    | not cloned; `c` or `enter` clones it                                    |
| `name taken`   | not cloned, and the clone folder already has something with its name: a different repo, or a plain folder. Clone it somewhere else |
| `cloning…`     | a clone is running (up to 4 at once; the rest wait their turn)          |
| `clone failed` | the last clone failed; the detail pane shows git's message              |
| `checking…`    | the local folders are still being scanned                               |

## The screen

```
 Kooper Git Local  ~/git   58 repos · 46 local · 12 not local · showing all repos · 1 marked

    REPO                         TYPE              PUSHED     STATUS
    api-server                   private           12d ago    not local
    blog                         public            2d ago     local
  ● dotfiles                     public fork       3d ago     not local
▶   website                      private           3mo ago    not local
══════════════════════════════════════════════════════════════════════════
 you/website  https://github.com/you/website
 My personal website
 Type: private   Default branch: main   Last push: 3mo ago
 Not local. c or enter clones it into ~/git/website

 ↑↓ move  space mark  c clone  enter clone/shell  / search  f filter  a mark all …
```

While kgl asks GitHub for the list, the list area shows an opening screen
with the version and release name. Once the list is shown, the message line
keeps the version (`Kooper Git Local 1.0.0 "First Release" · n what's new`)
until you press a key.

`n` opens **What's new**: the release notes of every version, newest first.
Scroll with `↑`/`↓` (`j`/`k`), `PgUp`/`PgDn` (`space`/`b`) and
`Home`/`End` (`g`/`G`); `esc`, `q`, `n` or `enter` goes back to the list.
The same notes are in [CHANGELOG.md](CHANGELOG.md).

`●` marks a repo for cloning. When the repos come from more than one owner,
names are shown as `owner/name`.

## Keys

| Key                     | Action                                                         |
|-------------------------|----------------------------------------------------------------|
| `↑`/`↓`, `j`/`k`        | move                                                           |
| `PgUp`/`PgDn`, `ctrl+u`/`ctrl+d` | page up / down                                        |
| `Home`/`End`, `g`/`G`   | top / bottom                                                   |
| `space`                 | mark or unmark the repo for cloning, and move down             |
| `a`                     | mark every repo shown that isn't local (again: unmark them)    |
| `c`                     | clone the marked repos, or the selected one if none are marked |
| `enter`                 | on a local repo: open your shell in it (`exit` returns); otherwise the same as `c` |
| `t` (or `o`)            | open a new terminal window in the local copy                   |
| `w`                     | open the repo's GitHub page in your browser                    |
| `/`                     | search by name                                                 |
| `f`                     | cycle filter: all repos → not local → local                    |
| `S`                     | cycle sort: name → status → last push                          |
| `r`                     | refresh from GitHub and rescan the folder                      |
| `T`                     | switch theme: `blue` (QEdit-style colours) or `bw` (monochrome: your terminal's own colours with bold and reverse video, readable in any colour scheme) |
| `n`                     | what's new: the release notes for this and earlier versions    |
| `esc`                   | clear the search, then the marks (it doesn't quit)             |
| `q`                     | quit (asks again while clones are running)                     |
| `ctrl+c`                | quit at once (running clones are still stopped and cleaned up) |

## Cloning

`c` opens a prompt at the bottom of the screen showing where the clones
will go:

```
 Clone 3 repos into: ~/git▏
```

Press `enter` to clone there, or edit the folder first (`ctrl+u` clears it,
`~` means your home folder). The folder is created if needed. A folder you
type becomes the destination for the rest of the session, and it is also
scanned for local repos, so the repos you cloned there show as `local`.
`-dest` sets it from the start.

Each repo is cloned into `<folder>/<repo name>` with `gh repo clone`, so:

- it uses your `gh` login, which works for private repos over https;
- it uses gh's `git_protocol` setting (`gh config set git_protocol ssh` to
  clone over ssh);
- for a fork, gh also adds the original repo as the `upstream` remote.

Clones run in the background, four at a time, and the title bar counts the
ones running. Nothing ever prompts: a clone that would need a password or
an ssh passphrase fails instead, so use an ssh agent (or https through gh).
A repo whose folder already exists is skipped, never overwritten.

If you press `q` while clones are running, kgl asks you to press `q` again,
then stops them (`ctrl+c` stops them without asking). git removes a half-finished clone when it is stopped.

## Scripting: `-p` and `-json`

```
$ kgl -p
REPO            TYPE              PUSHED     STATUS        LOCAL
you/api-server  private           12d ago    not local
you/blog        public            2d ago     local         /Users/you/git/blog
```

```sh
# names of the repos you don't have
kgl -json | jq -r '.[] | select(.status != "local") | .full_name'
# clone them all, without the UI
kgl -json | jq -r '.[] | select(.status == "not local") | .full_name' |
  while read -r r; do gh repo clone "$r" ~/git/"${r#*/}"; done
```

Each JSON object has the repo's `name`, `full_name`, `owner`,
`description`, `private`, `fork`, `archived`, `url`, `clone_url`,
`ssh_url`, `default_branch`, `pushed_at` (left out if never pushed), plus
`status` (as in the table) and `local_paths`.

## Environment variables

| Variable            | Effect                                                     |
|---------------------|------------------------------------------------------------|
| `KGL_ROOT`          | the folder to check when none is given (default `~/git`)   |
| `KGL_THEME`         | default colour theme                                       |
| `KGL_TERMINAL`      | the terminal opened by `t` (as `GITSTATUS_TERMINAL` in Kooper Git Status) |
| `KGL_SUBSHELL`      | set to `1` inside a shell opened with `enter`              |
| `GH_HOST`           | read by `gh`: use a GitHub Enterprise host                 |

## Safety

- kgl reads your local repos with `git config` only, which runs no
  hooks or helpers, and never changes them.
- It writes only when you clone, only into the folder you confirmed, and
  never into a folder that already exists. Repo names are checked so a
  clone can't be written outside that folder.
- Text from GitHub and from repos (names, descriptions, URLs, error
  messages) has control characters replaced by `?` before it is shown, so
  it can't send escape sequences to your terminal.

## Known limitations

- Only GitHub, through `gh`. Repos on other hosts are not listed (but local
  clones of them don't get in the way).
- A repo renamed on GitHub whose local clone still uses the old URL shows
  as `not local` (GitHub redirects the old URL, but kgl matches on the
  URL itself). Run `git remote set-url origin <new url>` in the clone.
- Repos you only star, or that are public but not yours, aren't listed.

## Building

Requires Go 1.27 or later. Run `make help` for every target.

```sh
make            # build bin/kgl
make run        # build and run against ~/git (make run ARGS=~/src)
make test       # tests
make check      # gofmt, go vet, tests with -race: what CI runs
make install    # install to /usr/local/bin (PREFIX=~/.local to change)
make release    # cross-compile every platform into dist/
make package    # release archives, SHA256SUMS and release notes in dist/
make docs       # regenerate CHANGELOG.md and THIRD_PARTY_LICENSES.md
```

## Contributing

Bug reports, ideas and pull requests are welcome: see
[CONTRIBUTING.md](CONTRIBUTING.md) and the [Code of Conduct](CODE_OF_CONDUCT.md).
Please report security problems privately, as described in
[SECURITY.md](SECURITY.md).

## Licence

Copyright 2026 Colin Meeks. Kooper Git Local is licensed under the
[Apache License 2.0](LICENSE); see also [NOTICE](NOTICE). It is built with
open source modules listed, with their licences, in
[THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md).

GitHub is a trademark of GitHub, Inc. This project is not affiliated with or
endorsed by GitHub.
