# Contributing

Thanks for your interest in improving git-safe.

## Quick start

```bash
git clone https://github.com/z-d-g/git-safe.git
cd git-safe
make check   # full CI gate (fmt, vet, tests, battery, shell lint)
make build   # build to ./git
make dist    # linux/darwin archives in dist/
```

Requires Go 1.27 or newer, Linux or macOS, and a real git at a known
location (default `/usr/bin/git`; set `GIT_SAFE_REAL_GIT` to override).
`make check` also needs `python3`, `shellcheck`, and `shfmt`.

## What to work on

- Check [issues](https://github.com/z-d-g/git-safe/issues) — bugs and feature requests are tracked there
- Good first issues are labeled `good-first-issue`

## Pull requests

1. Fork, branch, make changes
2. `make check` — all tests must pass
3. Open a PR against `main`

Keep PRs small and focused. One change per PR. A new rule should pass
the accident test in `README.md`: plausibly accidental shape,
hard-to-undo effect, parser-local implementation.

## Code style

- Go standard formatting (`gofmt`); shell scripts formatted with `shfmt`
- Self-documenting names; comments explain *why*, never *what*
- DRY / KISS / UNIX philosophy

Read `README.md`, `docs/design.md`, and `docs/policy.md` before changing
the parser or the policy.
