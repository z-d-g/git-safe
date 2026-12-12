# git-safe

![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go&logoColor=white)
![CI](https://github.com/z-d-g/git-safe/actions/workflows/ci.yml/badge.svg)
[![Release](https://img.shields.io/github/v/release/z-d-g/git-safe?style=flat-square)](https://github.com/z-d-g/git-safe/releases/latest)
[![License](https://img.shields.io/badge/License-MIT-blue?style=flat-square)](LICENSE)

A slim guardrail wrapper for `git`. It sits first on `PATH` under the name
`git`, blocks plausibly-accidental destructive invocations with a reason on
stderr, and transparently execs the real git for everything else.

```text
$ git reset --hard
blocked destructive: git reset --hard — rewrites the index destructively (matched --hard). use git restore --staged <path> to unstage
$ echo $?
1
$ git status
On branch main
... (real git, unchanged)
```

## Threat model

The agent (or script) using git is **trusted but fallible**: the goal is to
stop accidental destruction — discards of uncommitted work, ref/history
rewrites, force-updates — not to sandbox an adversary.

- **Advisory only.** The real git (default `/usr/bin/git`) stays
  directly callable. Anyone who can run shell commands can bypass this
  wrapper by using the absolute path.
- It is not a sandbox, not authentication, and not a substitute for backups,
  reflogs, or remote branch protection.

See [docs/design.md](docs/design.md) for architecture decisions and
[docs/policy.md](docs/policy.md) for the full rule catalog and the deliberate
allowances/residuals.

## Install

Linux or macOS. Build requires Go 1.27+ (see `go.mod`); the resulting
binary has no runtime dependencies beyond the real git itself. The shim
resolves the real git as: `$GIT_SAFE_REAL_GIT` if set, else the first
executable of `/run/current-system/sw/bin/git` (NixOS), `/usr/bin/git`,
`/usr/local/bin/git`, `/opt/homebrew/bin/git`, `/opt/local/bin/git`,
else a `git` found on `PATH` that is not the shim itself.

```sh
make build        # produces ./git
make install      # installs to ~/.local/bin/git by default
```

`PREFIX` (default `~/.local`) and `DESTDIR` (staged installs) are
overridable, e.g. `make install PREFIX=/usr/local`. Prebuilt Linux/macOS
archives are attached to GitHub Releases; extract one and place its
`git` binary as below.

Verify PATH precedence — the shim must win over the real git, so its
directory must come before the real git's directory on `PATH`:

```sh
command -v git    # should print ~/.local/bin/git (your install dir + /git)
git --version     # real git version, via pass-through
```

Uninstall: `make uninstall` (removes `$(PREFIX)/bin/git`).

## Behavior

1. Strip top-level git globals (`-C`, `-c`, `--git-dir`, …) and resolve
   aliases (looping, globals re-stripped after expansion; shell aliases and
   over-deep chains fail closed).
2. Parse the remaining args with one value-aware walker: consumed option
   values never masquerade as flags, waivers, help text, or positionals.
3. Match the subcommand against a declarative spec table
   (`internal/guard/spec.go`). On a hit: one line on stderr naming the rule matched
   and, where one exists, a safe alternative, exit `1`, nothing on stdout.
4. Otherwise `exec` the real git with the **original argv** — same pid,
   file descriptors, exit code, signals, tty/pager behavior. Dashed forms
   (`git-branch`, `git-log`, …) are supported via argv0.

Exit codes: pass-through uses real git's code; blocked = `1`; exec failure
(real git missing) = `127`.

## Policy summary

Blocked (see [docs/policy.md](docs/policy.md) for the full catalog):

- Worktree/index discards: `reset` modes/positionals, `restore` without
  `--staged`, `checkout --`/force/path forms, `switch -f/-C`, `clean`
  without dry-run, `rm -f`, `apply -R`, `read-tree`, path-removing
  `update-index` forms.
- History/ref rewrites: `commit --amend`, merge side-picking
  (`-s/-X ours|theirs`), `rebase` (recovery tokens exempt),
  branch/tag delete-move-force, `update-ref` and history-rewriting
  plumbing (`filter-branch`, `fast-import`, …), `symbolic-ref`/`replace`
  rewrites, reflog expiry.
- Remote rewrites: force push/fetch/pull forms, `+`/`:` refspecs,
  prune/refetch — while `--dry-run` previews pass.
- Object deletion without preview: `gc`/`prune`/`repack` (dry-run exempt),
  stash `pop/drop/clear`, notes removal, `worktree remove/prune`.

Deliberately allowed (trusted-agent usability): branch creation, safe
operations such as `checkout <branch>`, `stash push/apply`, fast-forward
push/fetch, `pull --rebase`, `submodule foreach`, arbitrary `config`
writes, external subcommands (`git lfs …`), and dry-run previews.

## Development

Full `make check` also needs `python3`, `shellcheck`, and `shfmt`.

```sh
make build      # CGO_ENABLED=0 go build -trimpath -o git ./cmd/git
make test       # unit tests (internal/guard)
make battery    # end-to-end battery (needs python3 for the BUILTINS sync check)
make check      # full CI gate: fmt-check + vet + test + battery + shell-lint
make dist       # cross-platform archives (linux/darwin) into dist/
make fmt        # gofmt -w cmd internal
```

The battery's BUILTINS sync check warns on drift against the installed
git by default; set `GIT_SAFE_STRICT_BUILTINS=1` to make it fail.

Layout:

```text
cmd/git/            thin entrypoint (os.Exit(guard.Run(os.Args)))
internal/guard/     spec table, argv walker, evaluator, alias resolution
  spec.go           block categories + per-subcommand specs (the policy)
  parse.go          one-pass value-aware argv walker
  eval.go           rule evaluation, merge-strategy scan
  alias.go          global stripping, alias resolution
  guard.go          Run flow, exec pass-through, block printing
tests/battery.sh    end-to-end decision + throwaway-repo semantics battery
docs/               design decisions and full policy catalog
```

Adding a rule: add one entry to `rules` in `internal/guard/spec.go`, add
battery cases (`t B`/`t P` lines in `tests/battery.sh`), and run
`make check`. A new rule should pass the accident test: plausibly
accidental shape, hard-to-undo effect, parser-local implementation.

Unit tests cover walker internals directly (`internal/guard/*_test.go`);
the battery covers end-to-end decisions and real-repo semantics, including
a sync check that the hardcoded builtin list matches the installed git
(`git --list-cmds=main,others`).

## Limitations

- Advisory PATH shim: the absolute real-git path bypasses it by design.
- Parser residuals are accepted under the trusted-agent model: value-taking
  options not listed per command can still masquerade (fail-closed direction
  for most shapes), and exotic alias/global compositions are best-effort.
- `checkout` path detection is a filesystem heuristic: a branch sharing a
  name with an existing file is blocked without `--no-guess`; deleted-file
  path forms are not detected.
- The builtin list is synced to git 2.53.x. The battery's sync check
  reports drift against the installed git as a warning (enforce with
  `GIT_SAFE_STRICT_BUILTINS=1`); regenerate the list from
  `git --list-cmds=main,others` after a git upgrade.

## License

MIT — see [LICENSE](LICENSE).
