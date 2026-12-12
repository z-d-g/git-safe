# Policy catalog

What is blocked, grouped by harm. The executable source of truth is the
`rules` table in `internal/guard/spec.go`; this document explains intent.
A rule earns its place only if the shape is plausibly accidental and the
effect is hard to undo.

## Worktree / index discards

| Commands | Blocked shape |
|---|---|
| `reset` | `--hard/--soft/--merge/--keep/--patch`, `-p`, any positional ref (bare `reset` and `--mixed` allowed; `-- <path>` counts as bare) |
| `restore` | without `--staged`/`-S`; `--patch/--source/--worktree/--ours/--theirs`, `-p`, `-2`, `-3`, `-s` |
| `checkout` | any `--`, `-f`, `-B`, `-p`, `-2/-3`, `--ours/--theirs`, `--discard-changes`, `--overlay`, `--pathspec-from-file`, path-form positionals (existing path, glob, `:`-magic; `--no-guess` exempt) |
| `switch` | `-f`, `-C`, `--force`, `--force-create`, `--discard-changes` |
| `clean` | everything except dry-run (`-n`/`--dry-run` active, values respected) |
| `rm`, `mv` | `-f` / `--force` |
| `apply` | `-R` / `--reverse` |
| `checkout-index` | `-f` / `--force` |
| `read-tree` | whole command unless dry-run |
| `update-index` | `--force-remove`, `--remove`, `--replace`, `--index-info`, `--cacheinfo`, `--unmerge` |
| `merge-file` | bare in-place form (stdout `-p`/`--stdout` allowed) |

## History / ref rewrites

| Commands | Blocked shape |
|---|---|
| `commit` | `--amend` (message values consumed by the walker don't count) |
| `merge`, `pull` | side-picking: `--strategy/-s/-X/--strategy-option` with value `ours`/`theirs`, incl. abbreviations and attached forms |
| `rebase` | whole command, except recovery tokens (`--abort/--continue/--skip/--quit/--edit-todo/--show-current-patch`); `--exec` always blocks |
| `branch` | delete/move/rename/force forms (`-d -D -f -m -M`, `--delete/--move/--force/--unset-upstream`) |
| `tag` | `-d/-f`, `--delete/--force` |
| `update-ref` | whole command |
| `symbolic-ref` | `-d/-m`, `--delete/--message`, >1 positional (incl. after `--`) |
| `replace` | `-d/-e/-f`, `--delete/--edit/--force/--graft/--convert-graft-file`, >1 positional |
| `notes` | `remove`, `merge`, `edit`; `prune` unless `--dry-run`; `add/copy` with force |
| `reflog` | `delete`; `expire` unless `--dry-run` |
| `refs` | `migrate`, `optimize` |
| `replay` | `--advance`, `--contained` |
| `bundle` | `unbundle` |
| `filter-branch`, `filter-repo`, `fast-import`, `mergetool`, `for-each-repo`, `submodule--helper`, `merge-ours`, `merge-recursive-ours`, `merge-recursive-theirs` | whole command |

## Remote rewrites

| Commands | Blocked shape |
|---|---|
| `push`, `send-pack` | `-f`, `--force*`, `--mirror`, `--delete`, `--prune`; refspecs starting `:` (delete) or `+` (force), incl. after `--`. `--dry-run` waives all. |
| `fetch`, `fetch-pack`, `pull` | `-f`, `-p`, `--force/--prune/--prune-tags/--refetch`; `+` refspecs. `--dry-run` waives all. |

## Object / recovery-state deletion

| Commands | Blocked shape |
|---|---|
| `gc`, `prune`, `prune-packed`, `repack` | whole command unless `-n`/`--dry-run` active (`=false` does not waive) |
| `stash` | `drop`, `clear`, `pop` (`push`/`apply`/`store`/`branch` allowed) |
| `rerere` | `gc`, `clear`, `forget` |
| `multi-pack-index` | `expire` |
| `maintenance` | `run`, `unregister`, `gc` |

## Admin commands with destructive first-argument forms

| Commands | Blocked shape |
|---|---|
| `worktree` | `remove`; `prune` unless dry-run; `add -B/-f` (resets/duplicates an existing branch) |
| `submodule` | `deinit`; `update -f/--force` |
| `sparse-checkout` | `disable`, `set`, `reapply`, `clean`; `init --cone` |
| `remote` | `remove`/`rm`; `prune` unless `--dry-run`; `update -p/--prune`; `set-head -d/--delete` |
| `config` | `--unset/--unset-all/--remove-section/--rename-section` (sets and gets pass) |
| `credential*` | `erase` |
| `alias` | `delete/remove/unset` |

## Deliberate allowances (trusted-agent usability)

Recovery forms (`merge --abort`, `cherry-pick --skip`, `bisect reset`,
rebase recovery tokens), branch/tag creation, fast-forward push/fetch,
`pull --rebase`, `stash push/apply/branch`, `submodule foreach`,
`remote rename/set-url`, `merge-file -p`, dry-run previews, arbitrary
`config` writes, `clone` options, `lfs`, and external subcommands
(`git-foo`) pass unchecked. Shell aliases expanding to any of the above
are still resolved and blocked by the expanded command's rules.

## Known residuals

- Absolute real-git path (default `/usr/bin/git`) bypasses the shim
  (advisory by design).
- Value-taking options not listed per command can masquerade (walker
  defaults are generic; most shapes fail closed, waivers are the sensitive
  direction and are covered for known commands).
- `checkout` of a deleted tracked file without `--` is not detected
  (filesystem heuristic); a branch sharing a name with an existing file is
  blocked without `--no-guess`.
- Config-driven execution (`core.hooksPath`, credential helpers, pager,
  fsmonitor) is not policed. Layering `reference-transaction` hooks or
  server-side `receive.denyNonFastForwards` on top is compatible and
  recommended for shared remotes.
