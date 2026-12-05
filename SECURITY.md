# Security policy

## Supported versions

Security fixes are made for the latest release. Please upgrade to it before
reporting a problem.

| Version | Supported |
|---|---|
| 1.0.x (latest) | Yes |
| Earlier development builds | No |

## Reporting a vulnerability

Please **do not report security problems in public issues**. Instead, report
them privately, either way:

- with GitHub's **[Report a vulnerability](https://github.com/colboycolinmeeks/koopergitlocal/security/advisories/new)**
  form (the repository's **Security** tab), or
- by email to [support@colinmeeks.com](mailto:support@colinmeeks.com), with
  "Kooper Git Local security" in the subject.

Please include:

- the version (`kgl --version`) and operating system;
- what the problem is and what an attacker could do with it;
- steps that reproduce it.

Kooper Git Local is maintained by one person in their own time, so there is
no guaranteed response time. You should hear back within a week. Once the
problem is confirmed, a fix will be released as soon as practical, and you
will be credited in the release notes unless you would rather not be.

## What counts as a vulnerability

kgl handles text it doesn't control: repository names, descriptions and URLs
from GitHub, and the configuration of repositories already on disk. Examples
of things to report privately:

- a repository name, description or remote URL that makes kgl write outside
  the clone folder you confirmed, overwrite an existing folder, or change an
  existing repository;
- text from GitHub or a local repository that reaches the terminal as an
  escape sequence;
- scanning a folder (without pressing any key) causing a program, hook or
  credential helper to run;
- a folder name that becomes part of a command line where it could run
  something (for example when opening a terminal window on Windows);
- release downloads that don't match `SHA256SUMS`.

### By design

- kgl uses your `gh` login and your git and ssh configuration. A clone runs
  git with **your** permissions, including whatever your git configuration
  runs (credential helpers, `core.sshCommand` and so on).
- `KGL_TERMINAL` is a command you choose; it runs as given.
- A repository you clone is code from its owner. Cloning does not run it, but
  what you do with it afterwards is up to you.
