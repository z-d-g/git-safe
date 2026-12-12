# Design

## Layers considered

Four enforcement layers exist for this problem class; git-safe uses the
first and treats the others as optional complements:

1. **PATH shim (chosen).** Intercepts every `git` invocation from any
   caller (agent, script, hook, subagent), preserves real git exactly via
   `exec`, and sees full argv intent. Costs: argv-parser fidelity burden,
   bypassable via absolute path.
2. **Git hooks.** `reference-transaction` can veto ref deletions/non-FF
   updates outcome-wise, but coverage is refs-only: no hook exists for
   worktree/index destruction, explicit `gc/prune`, or config writes.
   Hooks are per-repo (`core.hooksPath` is re-pointable, `--no-verify`
   bypasses `pre-push`). Useful as a future backstop, insufficient alone.
3. **Agent-harness hooks** (e.g. PreToolUse). See the full shell command
   before bash parses it and can close the absolute-path bypass, but shell
   parsing (quotes, subshells, scripts on disk) is strictly harder than
   argv parsing, and coverage stops at that harness's tool calls.
4. **Server-side protection** (`receive.denyNonFastForwards`, branch
   protection). Protects shared remote history regardless of local
   bypasses; zero local-worktree protection. Enable on remotes you control
   as a bottom layer.

Rejected as primaries: Git-compatible VCS replacements (jj/Sapling —
recovery via op-log rather than prevention, and real git stays armed in a
colocated repo) and library reimplementations (libgit2/go-git/Dulwich —
no full porcelain parity; replacing git loses the exact semantics the
pass-through exists to preserve).

## Architecture

```text
argv ──► strip globals ──► resolve aliases ──► parse (walker) ──► evaluate spec ──► exec / block
              │                    │                                  │
              └─ -C/-c/--git-dir   └─ config --get alias.* (loop,     └─ spec.go RULES table
                 --attr-source…      globals re-stripped, ≤10 hops)
```

### Walker (`parse.go`)

One pass over the args after the subcommand assigns each token a role:
active option, consumed option value, or positional. Knowledge comes from
the spec (`VShorts` stop cluster walks; `VLongs` override the generic
required-value long list). Consequences:

- `--amend` inside `-m --amend` is a message value, not a flag.
- `-bnewbranch` consumes `newbranch`; `-2q` still hits the `2` needle.
- Waivers (`--dry-run`, `--staged`) only count in option position, and
  `=false` values don't count (`longActive`).
- Tokens after `--` are positionals (counted for `symbolic-ref`/`replace`;
  `reset` deliberately counts only pre-`--` via `PosPre`, since
  `reset -- <path>` equals bare `reset`).

Git accepts unique abbreviations of long options (but rejects abbreviated
top-level globals on 2.53); matching is prefix-based accordingly.

### Spec table (`spec.go`)

One declarative entry per subcommand. Optional fields express the recurring
shapes: whole-command block (`Cmd`, waivable via `Unless*`), flag needles
(`Long`, `Short`), exact tokens, first-positional sets, one-level subspecs,
positional-count rules, refspec prefixes, `--` anywhere, staged
requirements, dry-run waivers (`WaiveLong` short-circuits the whole spec;
applies only where the waiver makes the operation a simulation).
`Why` selects a message category; `Instead` overrides the category's
suggested alternative.

### Evaluation order (`eval.go`)

`WaiveLong` (dry-run specs only) → anywhere-`--` → token → long → short →
merge-strategy scan → first-positional → subspecs → refspec → positional
count → checkout paths → require-staged → cmd/unless fallback. Destructive
fields are checked before the cmd/unless fallback, so
`rebase --exec=… --abort` still blocks. Evaluation depends only on
`Parsed` plus filesystem existence checks for the checkout-path heuristic;
subspec `why` wins over the parent category.

### Alias resolution (`alias.go`)

Non-builtin names are looked up via real `git config --get alias.<name>`
(builtins are hardcoded, synced against the installed git by the battery).
Expansion loops with globals re-stripped after each hop (aliases may start
with `-p`, `-c`, …), depth-capped at 10 with fail-closed blocking, shell
aliases (`!…`) blocked. Lookup runs with `stdin` from `/dev/null` and a
10s timeout that fails closed.

### Pass-through (`guard.go`)

On pass, `syscall.Exec` replaces the process with the resolved real git
(`$GIT_SAFE_REAL_GIT` if set, else a known install location; default
`/usr/bin/git`) and the
original argv (argv0 preserved for dashed forms). Exit code, signals,
fds, tty/pager detection are therefore real git's. On block: one stderr
line (`blocked destructive: git <argv> — <why> (matched <x>). <instead>`),
exit 1, stdout untouched. Unexpected panics are recovered at `Run`'s
boundary and reported as internal errors (fail closed, exit 1).

## Why Go

- Compiled single binary, stdlib only: ~4ms per invocation vs ~40ms for
  Python (interpreter startup) — matters because agents invoke git in
  loops.
- No interpreter environment surface (`PYTHONPATH` etc. cannot hijack or
  break the shim) and byte-native argv handling.
- Typed spec structs: field-shape typos are compile errors; rule keys and
  category names are plain strings, kept honest by per-rule battery cases.
- `syscall.Exec` gives true process replacement; Go's signal handling
  resets on exec to defaults, matching direct invocation for the common
  cases.

## Testing strategy

- **Unit tests** (`internal/guard/*_test.go`): walker internals — value
  consumption, cluster stops, waiver falsiness, merge-strategy values,
  checkout path heuristic (incl. `--no-guess`), alias exhaustion.
- **Battery** (`tests/battery.sh`): end-to-end decision probes
  (blocked = stable stderr prefix in a non-repo; passed = real git
  reached), alias/global shapes, dashed argv0, env isolation, throwaway-
  repo semantics (dirty files and refs survive blocked commands; allowed
  commands succeed through the shim), pass-through exit-code fidelity.
- **Sync check**: hardcoded builtin list vs `git --list-cmds` of the
  installed git — reports drift as a warning (enforce with
  `GIT_SAFE_STRICT_BUILTINS=1`) so other git versions do not fail
  the battery.

## Extending

1. Add/adjust the spec entry in `spec.go`.
2. Add battery cases for the new shape (blocked and the nearest allowed
   neighbor).
3. `make check` (vet + unit + battery). If the walker needs a new
   value-option, add a unit test in `parse_test.go` first.

Intentionally not pursued: per-command option-arity completeness audits,
dangerous-config key lists (false-positive history: `gh` sets contextual
credential helpers via `-c`), and subprocess-based ref/path disambiguation.
Each was removed after review for breaking legitimate workflows or chasing
adversarial shapes outside the trusted-agent model.
