# Contributing to Kooper Git Local

Thanks for your interest in Kooper Git Local (kgl)! Bug reports, ideas,
documentation fixes and code are all welcome.

By taking part you agree to follow the [Code of Conduct](CODE_OF_CONDUCT.md).

## Ways to help

- **Report a bug:** open an [issue](https://github.com/colboycolinmeeks/koopergitlocal/issues/new/choose).
  Include the output of `kgl --version` and `gh --version`, your terminal and
  operating system, and the steps that cause it.
- **Suggest a feature:** open an issue describing what you want to do and why.
- **Fix something:** issues labelled `good first issue` are a good start.
  For anything bigger than a small fix, please open an issue first so we can
  agree on the approach before you spend time on it.
- **Security problems:** please **don't** open a public issue; see
  [SECURITY.md](SECURITY.md).

## Development setup

You need Go (see `go.mod`; Go downloads a newer toolchain automatically if
needed), `make`, `git`, and for trying it out the
[GitHub CLI](https://cli.github.com) logged in with `gh auth login`. The tests
don't need `gh` or a network: they use local bare repositories.

```sh
git clone https://github.com/colboycolinmeeks/koopergitlocal.git
cd koopergitlocal
make            # builds ./bin/kgl
make check      # gofmt check, go vet and the tests with -race: what CI runs
./bin/kgl ~/git
```

[IMPLEMENTATION.md](IMPLEMENTATION.md) explains the code layout, how listing,
scanning, matching and cloning fit together, and how the tests work.

## Making a change

1. Fork the repository and create a branch from `main`.
2. Make your change, with tests. The UI tests drive the Bubble Tea model
   directly with key messages, so most behaviour can be tested; see
   [IMPLEMENTATION.md](IMPLEMENTATION.md#tests).
3. Keep the documentation in step:
   - user-visible behaviour (keys, flags, statuses, environment variables):
     [README.md](README.md);
   - how it works inside: [IMPLEMENTATION.md](IMPLEMENTATION.md);
   - a dependency change: run `make docs`, which regenerates
     `THIRD_PARTY_LICENSES.md` and `CHANGELOG.md`.
4. Run `make check`. Tests fail if `CHANGELOG.md` or
   `THIRD_PARTY_LICENSES.md` is out of date, or if a Go file lacks the
   licence header.
5. Open a pull request and fill in the template.

### Code style

- `gofmt -s` formatting (`make fmt`), and `go vet` clean.
- Every Go file starts with the licence header:

  ```go
  // Copyright 2026 Colin Meeks
  // SPDX-License-Identifier: Apache-2.0
  ```

  Keep that header in files you change. You keep the copyright in your own
  contributions; there is no CLA to sign.
- Prefer small, focused pull requests. Commit messages in the style
  `feat: …`, `fix: …`, `docs: …` are appreciated but not required.
- Keep the safety rules in [README.md](README.md#safety): kgl never changes
  an existing repository, never writes outside the folder the user
  confirmed, never lets a subprocess prompt, and passes every piece of
  outside text through `textfmt.Clean` before it reaches the terminal.
- It must keep working on macOS, Linux, Windows and FreeBSD. Code that
  differs by platform goes in files with build tags (`internal/proc/proc_unix.go`,
  `proc_other.go`); keep each package to one job (see
  [IMPLEMENTATION.md](IMPLEMENTATION.md#source-layout)).
- New dependencies need a good reason, and must have a licence compatible
  with Apache 2.0 (MIT, BSD, Apache 2.0 and similar).

### Release notes

If your change is something users will notice, add a line to the notes of
the next release at the top of `Releases` in
[internal/version/version.go](internal/version/version.go), or mention it in the pull request
and the maintainer will. Those notes become `CHANGELOG.md` and the GitHub
release description.

## Releasing (maintainer)

1. Set `Version` in `internal/version/version.go` and add its entry at the top of
   `Releases`; update the version in `README.md`.
2. `make docs`, `make check`, commit.
3. `git tag -a vX.Y.Z -m "Kooper Git Local X.Y.Z" && git push origin vX.Y.Z`.
   The release workflow checks the tag matches `Version`, builds every
   platform and publishes the GitHub release with `SHA256SUMS`.

## Licence

Kooper Git Local is licensed under the [Apache License 2.0](LICENSE). Under
section 5 of that licence, any contribution you intentionally submit for
inclusion (for example as a pull request) is licensed under the same terms,
unless you clearly state otherwise. Only submit work that you wrote or have
the right to submit under this licence.
