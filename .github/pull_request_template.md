## What does this change?

<!-- What it does and why. Link the issue it fixes, e.g. "Fixes #12". -->

## How was it tested?

<!-- New or changed tests, and anything you checked by hand (which OS, which terminal). -->

## Checklist

- [ ] `make check` passes (formatting, `go vet`, tests with `-race`)
- [ ] README.md updated for user-visible changes (keys, flags, statuses, environment variables)
- [ ] `make docs` run if dependencies changed
- [ ] Still safe: no writes outside the confirmed clone folder, no prompts, outside text passed through `textfmt.Clean`
- [ ] Release note added to `Releases` in `internal/version/version.go`, if users will notice

By submitting this pull request, I confirm that my contribution is made under the terms of the
[Apache License 2.0](../LICENSE).
