#!/bin/bash
# Test battery for the git guard shim (project binary ./git by default).
# Non-repo probes discriminate by stderr prefix: blocked prints
# "blocked destructive:", passed reaches real git and errors harmlessly
# in /tmp with a nonexistent operand. Repo section uses a throwaway repo.
# Usage: ./tests/battery.sh   (exit 0 = all pass; GIT_SAFE_BIN overrides binary)
set -uo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
W="${GIT_SAFE_BIN:-$ROOT/git}"
RG="${GIT_SAFE_REAL_GIT:-/usr/bin/git}"
fail=0
n=0
t() { # t B|P args...
  exp=$1
  shift
  n=$((n + 1))
  out=$("$W" "$@" 2>&1 | head -1)
  if [ "$exp" = B ]; then
    case "$out" in "blocked destructive:"*) ;; *)
      echo "FAIL(expected block) git $* -> $out"
      fail=$((fail + 1))
      ;;
    esac
  else
    case "$out" in "blocked destructive:"*)
      echo "FAIL(expected pass) git $* -> $out"
      fail=$((fail + 1))
      ;;
    esac
  fi
}

t B -C /tmp branch -d probe
t B -C /tmp branch -D probe
t B -C /tmp branch --delete probe
t B -C /tmp branch -m a b
t B -C /tmp branch -M a b
t P -C /tmp branch --list
t P -C /tmp branch newbr
t P -C /tmp branch -c a b
t B -C /tmp tag -d probe
t B -C /tmp tag --delete probe
t P -C /tmp tag -l
t B -C /tmp apply -R /nope.patch
t B -C /tmp apply --reverse /nope.patch
t B -C /tmp apply --rev /nope.patch
t P -C /tmp apply /nope.patch
t P -C /tmp apply --no-reverse /nope.patch
t B -C /tmp merge --strat=ours probe
t B -C /tmp merge --strat theirs probe
t B -C /tmp merge --strategy theirs probe
t B -C /tmp merge --strategy=ours probe
t B -C /tmp merge -s ours probe
t B -C /tmp merge -sours probe
t B -C /tmp merge --strategy-option=ours probe
t B -C /tmp merge --strategy-o ours probe
t P -C /tmp merge -s recursive probe
t B -C /tmp reset --hard
t B -C /tmp reset HEAD~1
t P -C /tmp reset --staged probe
t P -C /tmp reset
t B -C /tmp restore probe.txt
t B -C /tmp restore -2 probe.txt
t B -C /tmp restore -s HEAD probe.txt
t B -C /tmp restore -p probe.txt
t P -C /tmp restore --staged probe.txt
t P -C /tmp restore -S probe.txt
t B -C /tmp checkout -- probe.txt
t B -C /tmp checkout -f main
t B -C /tmp checkout -Bnewbr
t B -C /tmp checkout -p
t P -C /tmp checkout main
t P -C /tmp checkout -b newbr
t P -C /tmp checkout -bnewbr
t B -C /tmp switch -C newbr
t P -C /tmp switch -c newbr
t P -C /tmp switch main
t B -C /tmp clean -fd
t P -C /tmp clean -n
t P -C /tmp clean -ndx
t B -C /tmp rm -f probe
t P -C /tmp rm --cached probe
t B -C /tmp gc
t P -C /tmp gc --dry-run
t B -C /tmp repack -a -d
t P -C /tmp repack -n
t B -C /tmp read-tree -m HEAD
t B -C /tmp read-tree --reset HEAD
t P -C /tmp read-tree -n HEAD
t B -C /tmp update-index --force-remove probe
t B -C /tmp update-index --remove probe
t B -C /tmp update-index --index-info
t P -C /tmp update-index --refresh
t B -C /tmp notes add -f -m x probe
t B -C /tmp notes remove probe
t P -C /tmp notes list
t B -C /tmp sparse-checkout set x
t B -C /tmp sparse-checkout disable
t P -C /tmp sparse-checkout list
t B -C /tmp submodule deinit
t B -C /tmp submodule update -f
t P -C /tmp submodule update
t P -C /tmp submodule update --checkout
t B -C /tmp fetch -f origin
t B -C /tmp fetch -p origin
t B -C /tmp fetch +main:refs/remotes/o/main origin
t P -C /tmp fetch origin main
t B -C /tmp push --force origin main
t B -C /tmp push origin :main
t B -C /tmp push origin +main:main
t P -C /tmp push origin main
t B -C /tmp commit --amend
t B -C /tmp commit --am -m x
t P -C /tmp commit -m x
t P -C /tmp commit -am x
t B -C /tmp rebase main
t P -C /tmp rebase --abort
t B -C /tmp stash pop
t B -C /tmp stash drop
t P -C /tmp stash list
t P -C /tmp stash push -m drop
t B -C /tmp update-ref refs/heads/x HEAD
t B -C /tmp config --unset foo.bar
t P -C /tmp config --get foo.bar
t B -C /tmp reflog expire --all
t P -C /tmp lfs migrate import
t P -C /tmp lfs prune
t P -C /tmp lfs version
t B -C /tmp filter-branch HEAD
t P -C /tmp status
t P -C /tmp log --oneline -3

# review fixes: globals audit, consumed -h, refspec after --, clusters,
# pull strategy, --staged abbreviation, rebase --exec precedence
t B --attr-source HEAD branch -d probe
t B --attr-source=HEAD branch -d probe
t B --namespace ns branch -d probe
t B --super-prefix x/ branch -d probe
t B --config-env a=b branch -d probe
t B --work-tree /tmp branch -d probe
t B -C /tmp commit --amend -m -h
t P -C /tmp commit -m -h
t B -C /tmp push origin -- :main
t B -C /tmp fetch origin -- +main:dst
t P -C /tmp push origin -- main
t B -C /tmp notes add --force -m x probe
t B -C /tmp notes add --for -m x probe
t B -C /tmp notes add -fm x probe
t P -C /tmp notes add -mf probe
t P -C /tmp notes add -m f probe
t B -C /tmp apply -qR /nope.patch
t B -C /tmp checkout -2q main
t B -C /tmp restore -2q probe.txt
t P -C /tmp checkout -b2
t B -C /tmp pull -s ours origin main
t B -C /tmp pull --strategy=theirs origin main
t P -C /tmp pull -s recursive origin main
t P -C /tmp reset --stag probe
t P -C /tmp restore --stag probe.txt
t B -C /tmp rebase --exec=echo --abort
t B -C /tmp update-index --unmerge probe
t B -C /tmp rerere forget
t B -C /tmp worktree add -f wt
t B -C /tmp remote prune origin
t P -C /tmp remote prune --dry-run origin
t B -C /tmp refs migrate
t B -C /tmp tag -f v1
t B -C /tmp config --unset-all foo.bar
t B -C /tmp branch --unset-upstream
t B -C /tmp notes merge probe
t B -C /tmp remote set-head -d origin
t P --help reset --hard
t P --version
t P -C /tmp checkout -b -- main
t B -C /tmp checkout '*.txt'
t B -C /tmp checkout ':/f.txt'
t P -C /tmp reset -- probe
# round-2 review fixes: cluster evasion, abbrev positionals, waiver values,
# merge cluster guard, untested-rule coverage
t B -C /tmp push -vf origin main
t B -C /tmp push -qf origin main
t B -C /tmp fetch -fq origin main
t B -C /tmp fetch -f4 origin main
t B -C /tmp checkout -fd side
t B -C /tmp checkout -qfd side
t B -C /tmp clean -en
t P -C /tmp clean -n -e probe
t B -C /tmp submodule update -fj2
t P -C /tmp tag -mf
t B -C /tmp merge -qsours probe
t P -C /tmp merge -msours probe
t B -C /tmp notes --r refs/notes/commits remove probe
t B -C /tmp gc --dry-run=false
t B -C /tmp clean --dry-run=false
t P -C /tmp commit --mess --amend
t B -C /tmp commit --amend --mess -h
t B -C /tmp rebase --exec -h main
t B -C /tmp symbolic-ref -d HEAD
t B -C /tmp symbolic-ref HEAD refs/heads/x
t P -C /tmp symbolic-ref HEAD
t B -C /tmp replace -d probe
t B -C /tmp replace probe1 probe2
t B -C /tmp worktree remove probe
t B -C /tmp remote remove probe
t B -C /tmp checkout-index -f probe
t B -C /tmp mv -f a b
t B -C /tmp rerere clear
t B -C /tmp maintenance run
t B -C /tmp replay --advance probe
t B -C /tmp multi-pack-index expire
t B -C /tmp bundle unbundle probe
t B -C /tmp credential erase
t B -C /tmp alias delete probe
# extensive-review fixes: waiver tokens as values, -h as value, refspec
# false-skip, amend cluster skip, switch --force-create, post--- positionals
t B -C /tmp clean -f -e -n
t B -C /tmp clean -f --exclude --dry-run
t B -C /tmp read-tree --prefix --dry-run HEAD
t B -C /tmp clean -f --exclude -h
t B -C /tmp branch --format -h -d feature
t B -C /tmp push origin --se :deletable
t B -C /tmp fetch origin -t +main:refs/remotes/origin/main
t B -C /tmp commit -mm --amend
t B -C /tmp commit -Fm --amend
t B -C /tmp switch --force-create feature
t B -C /tmp switch --force-c feature
t B -C /tmp symbolic-ref -- HEAD refs/heads/side
t B -C /tmp replace -- probe1 probe2
t B -C /tmp remote update -p origin
t P -C /tmp prune -n
t P -C /tmp prune-packed -n
# policy: checkout paths, config/exec vectors, worktree/notes/merge-file/
# sparse/pull/submodule/stash/remote, waivers
t B -C /tmp checkout --pathspec-from-file=/tmp/paths.txt
# slim policy: dangerous-config/exec vectors intentionally allowed (trusted agent)
t P -C /tmp clone -u /tmp/evil.sh /tmp/src
t P -C /tmp clone --config=core.hooksPath=/tmp/x /tmp/src
t P -C /tmp clone /tmp/src dst
t P -C /tmp fetch --upload-pack=/tmp/evil origin
t P -C /tmp push --receive-pack=/tmp/evil origin main
t P --exec-path=/tmp/evil lfs version
t P -c core.hooksPath=/tmp/x -C /tmp commit -m x
t P -C /tmp config alias.x y
t P -C /tmp config credential.helper store
t P -C /tmp config user.name Test
t B -C /tmp worktree add -B feature wt
t B -C /tmp notes edit HEAD
t B -C /tmp merge-file cur base other
t P -C /tmp merge-file -p cur base other
t B -C /tmp sparse-checkout init --cone
t P -C /tmp pull --rebase origin main     # slim: legitimate agent operation
t P -C /tmp submodule foreach "echo hi"   # slim: legitimate agent operation
t P -C /tmp stash branch feat             # slim: legitimate agent operation
t P -C /tmp remote rename origin upstream # slim: legitimate agent operation
t P -C /tmp reset --mixed
t P -C /tmp fetch -f --dry-run origin
t P -C /tmp push --force --dry-run origin main
t B -C /tmp notes prune
t P -C /tmp notes prune --dry-run
t B -C /tmp reflog expire --all
t P -C /tmp reflog expire --dry-run --all
t B -C /tmp worktree prune
t P -C /tmp worktree prune -n
# untested rule names (bare cmd blocks)
t B -C /tmp prune-packed
t B -C /tmp fetch-pack -f x
t B -C /tmp send-pack --force x
t B -C /tmp filter-repo
t B -C /tmp fast-import
t B -C /tmp mergetool
t B -C /tmp for-each-repo x
t B -C /tmp submodule--helper x
t B -C /tmp merge-ours x
t B -C /tmp merge-recursive-ours x
t B -C /tmp merge-recursive-theirs x
# high-risk leaf values
t B -C /tmp reset --soft HEAD
t B -C /tmp reset --keep HEAD
t B -C /tmp push --force-with-lease origin main
t B -C /tmp push --mirror origin
t B -C /tmp config --remove-section foo
t B -C /tmp replay --contained probe
t B -C /tmp update-index --cacheinfo 100644,abc,path
t B -C /tmp notes copy -f a b
t B -C /tmp sparse-checkout reapply
t P -C /tmp rebase --quit
t P -C /tmp rebase --continue
t P -C /tmp rebase --skip

# alias cases (quoting-sensitive, explicit)
chk() {
  n=$((n + 1))
  desc=$1
  exp=$2
  out=$3
  case "$out" in "blocked destructive:"*) got=B ;; *) got=P ;; esac
  [ "$got" != "$exp" ] && {
    echo "FAIL($desc) expected=$exp -> $out"
    fail=$((fail + 1))
  }
}
chk "alias chain destructive" B "$("$W" -C /tmp -c alias.a=b -c 'alias.b=branch -d probe' a 2>&1 | head -1)"
chk "alias 1lvl reset" B "$("$W" -C /tmp -c 'alias.x=reset --hard' x 2>&1 | head -1)"
chk "shell alias" B "$("$W" -C /tmp -c 'alias.x=!echo hi' x 2>&1 | head -1)"
chk "alias chain safe" P "$("$W" -C /tmp -c alias.a=b -c alias.b=status a 2>&1 | head -1)"
chk "--git-dir= branch -d" B "$("$W" --git-dir=/tmp branch -d probe 2>&1 | head -1)"
chk "commit -h help" P "$("$W" -C /tmp commit -h 2>&1 | head -1)"
n=$((n + 1))
out=$("$W" -C /tmp -c alias.x='commit --amend -m' x -h 2>&1 | head -1)
case "$out" in "blocked destructive:"*) ;; *)
  echo "FAIL(alias consumed -h) -> $out"
  fail=$((fail + 1))
  ;;
esac
n=$((n + 1))
_ac=()
for _i in $(seq 0 11); do _ac+=(-c "alias.a$_i=a$((_i + 1))"); done
_ac+=(-c "alias.a12=reset --hard")
out=$(timeout 30 "$W" -C /tmp "${_ac[@]}" a0 2>&1 | head -1)
case "$out" in "blocked destructive:"*) ;; *)
  echo "FAIL(alias 12-hop exhaustion) -> $out"
  fail=$((fail + 1))
  ;;
esac
n=$((n + 1))
out=$("$W" -C /tmp config --unset foo.bar 2>&1 | head -1)
case "$out" in *"deletes configuration"*) ;; *)
  echo "FAIL(config why) -> $out"
  fail=$((fail + 1))
  ;;
esac
n=$((n + 1))
out=$("$W" -C /tmp -c alias.x='-p branch -d probe' x 2>&1 | head -1)
case "$out" in "blocked destructive:"*) ;; *)
  echo "FAIL(alias global -p) -> $out"
  fail=$((fail + 1))
  ;;
esac

# pass-through fidelity: exit code and clean stdout on block
"$W" -C /tmp status >/dev/null 2>&1
rc=$?
n=$((n + 1))
[ "$rc" = 128 ] || {
  echo "FAIL(passthrough exit) rc=$rc"
  fail=$((fail + 1))
}
"$W" -C /tmp reset --hard >/tmp/gg.out 2>/tmp/gg.err
rc=$?
n=$((n + 1))
{ [ "$rc" = 1 ] && [ ! -s /tmp/gg.out ]; } || {
  echo "FAIL(block exit/stdout) rc=$rc stdout=$(wc -c </tmp/gg.out)"
  fail=$((fail + 1))
}

echo "== dashed argv0 and env isolation =="
n=$((n + 1))
ln -sf "$W" /tmp/git-branch
out=$(/tmp/git-branch -d probe 2>&1 | head -1)
case "$out" in "blocked destructive:"*) ;; *)
  echo "FAIL(dashed git-branch) -> $out"
  fail=$((fail + 1))
  ;;
esac
n=$((n + 1))
ln -sf "$W" /tmp/git-log
out=$(/tmp/git-log --oneline -1 2>&1 | head -1)
case "$out" in "blocked destructive:"*)
  echo "FAIL(dashed git-log blocked) -> $out"
  fail=$((fail + 1))
  ;;
esac
rm -f /tmp/git-branch /tmp/git-log
n=$((n + 1))
ED=$(mktemp -d)
printf 'raise RuntimeError("evil")\n' >"$ED/re.py"
out=$(PYTHONPATH="$ED" "$W" --version 2>&1 | head -1)
case "$out" in "git version"*) ;; *)
  echo "FAIL(PYTHONPATH isolation) -> $out"
  fail=$((fail + 1))
  ;;
esac
rm -r "$ED"

echo "== BUILTINS sync with installed git =="
n=$((n + 1))
_bout_file=$(mktemp)
python3 - "$ROOT/internal/guard/spec.go" <<'PYEOF' >"$_bout_file"
import os, re, subprocess, sys
data = open(sys.argv[1]).read()
m = re.search(r'builtinsStr = "([^"]+)"', data)
listed = set(m.group(1).split()) if m else set()
real_git = os.environ.get("GIT_SAFE_REAL_GIT", "/usr/bin/git")
env = {"PATH": os.path.dirname(real_git) + ":/usr/bin:/bin"}  # clean PATH: --list-cmds=others scans PATH for git-* externals
real = set(subprocess.run([real_git, "--list-cmds=main,others"], capture_output=True, text=True, cwd="/tmp", env=env).stdout.split())
diff = listed.symmetric_difference(real)
print("OK" if not diff else "DIFF " + ",".join(sorted(diff)))
PYEOF
bout=$(cat "$_bout_file")
rm -f "$_bout_file"
if [ "$bout" != OK ]; then
  if [ "${GIT_SAFE_STRICT_BUILTINS:-0}" = 1 ]; then
    echo "FAIL(BUILTINS drift) $bout"
    fail=$((fail + 1))
  else
    echo "WARN(BUILTINS drift, advisory; set GIT_SAFE_STRICT_BUILTINS=1 to enforce) $bout"
  fi
fi

echo "== throwaway repo semantics =="
D=$(mktemp -d)
trap 'cd /; rm -r "$D"' EXIT
cd "$D" || exit 1
$RG init -q -b main . 2>/dev/null
$RG config user.email a@b.c
$RG config user.name T
printf 'v1\n' >f.txt
$RG add .
$RG commit -qm base
$RG branch feature
$RG tag v1
printf 'dirty\n' >f.txt
rk() {
  n=$((n + 1))
  desc=$1
  shift
  out=$("$W" "$@" 2>&1)
  rc=$?
  case "$out" in "blocked destructive:"*) [ "$rc" = 1 ] || {
    echo "FAIL($desc rc=$rc)"
    fail=$((fail + 1))
  } ;;
  *)
    echo "FAIL($desc not blocked) -> $out"
    fail=$((fail + 1))
    ;;
  esac
}
rk "restore dirty" restore f.txt
grep -qx dirty f.txt || {
  echo "FAIL(dirty lost after restore block)"
  fail=$((fail + 1))
}
rk "reset --hard" reset --hard
grep -qx dirty f.txt || {
  echo "FAIL(dirty lost after reset block)"
  fail=$((fail + 1))
}
rk "branch -d feature" branch -d feature
grep -q feature < <($RG branch --list feature) || {
  echo "FAIL(feature deleted)"
  fail=$((fail + 1))
}
rk "tag -d v1" tag -d v1
grep -q v1 < <($RG tag -l v1) || {
  echo "FAIL(v1 deleted)"
  fail=$((fail + 1))
}
$RG notes add -m orig HEAD
rk "notes add --force" notes add --force -m new HEAD
[ "$($RG notes show HEAD)" = orig ] || {
  echo "FAIL(note overwritten)"
  fail=$((fail + 1))
}
rk "checkout path f.txt" checkout f.txt
grep -qx dirty f.txt || {
  echo "FAIL(dirty lost after checkout path block)"
  fail=$((fail + 1))
}
rk "checkout HEAD f.txt" checkout HEAD f.txt
out=$(cd /tmp && "$W" -C "$D" checkout f.txt 2>&1)
rc=$?
n=$((n + 1))
case "$out" in "blocked destructive:"*) ;; *)
  echo "FAIL(checkout -C foreign cwd) rc=$rc -> $out"
  fail=$((fail + 1))
  ;;
esac
grep -qx dirty f.txt || {
  echo "FAIL(dirty lost after -C checkout block)"
  fail=$((fail + 1))
}
grep -qx dirty f.txt || {
  echo "FAIL(dirty lost after checkout HEAD path block)"
  fail=$((fail + 1))
}
"$W" checkout -q feature
rc=$?
n=$((n + 1))
[ "$rc" = 0 ] || {
  echo "FAIL(shim checkout branch) rc=$rc"
  fail=$((fail + 1))
}
"$W" checkout -q main
rc=$?
n=$((n + 1))
[ "$rc" = 0 ] || {
  echo "FAIL(shim checkout main) rc=$rc"
  fail=$((fail + 1))
}
$RG branch -f featx HEAD
printf 'x\n' >featx
"$W" checkout -q --no-guess featx
rc=$?
n=$((n + 1))
[ "$rc" = 0 ] || {
  echo "FAIL(checkout --no-guess branch==file) rc=$rc"
  fail=$((fail + 1))
}
"$W" checkout -q main
rc=$?
n=$((n + 1))
[ "$rc" = 0 ] || {
  echo "FAIL(checkout main after no-guess) rc=$rc"
  fail=$((fail + 1))
}
rm -f featx
rk "checkout -- f.txt" checkout -- f.txt
grep -qx dirty f.txt || {
  echo "FAIL(dirty lost after checkout block)"
  fail=$((fail + 1))
}
$RG checkout -q -b side
printf 'side\n' >side.txt
$RG add .
$RG commit -qm sidec
$RG checkout -q main
printf 'main\n' >main.txt
$RG add .
$RG commit -qm mainc
rk "merge --strategy=ours" merge --strategy=ours side
out=$("$W" merge -q side 2>&1)
rc=$?
n=$((n + 1))
{ [ "$rc" = 0 ] && [ "$($RG log -1 --format=%s)" = "Merge branch 'side'" ]; } || {
  echo "FAIL(normal merge) rc=$rc out=$out"
  fail=$((fail + 1))
}
n=$((n + 1))
out=$("$W" -c alias.a=b -c 'alias.b=branch -d feature' a 2>&1 | head -1)
case "$out" in "blocked destructive:"*) ;; *)
  echo "FAIL(alias chain repo) -> $out"
  fail=$((fail + 1))
  ;;
esac
grep -q feature < <($RG branch --list feature) || {
  echo "FAIL(feature deleted via alias)"
  fail=$((fail + 1))
}
printf 'v2\n' >>f.txt
"$W" add f.txt && "$W" commit -qm second
rc=$?
n=$((n + 1))
{ [ "$rc" = 0 ] && [ "$($RG log -1 --format=%s)" = second ]; } || {
  echo "FAIL(allowed commit) rc=$rc"
  fail=$((fail + 1))
}
"$W" status --porcelain >/dev/null
rc=$?
n=$((n + 1))
[ "$rc" = 0 ] || {
  echo "FAIL(allowed status) rc=$rc"
  fail=$((fail + 1))
}

echo "cases=$n failures=$fail"
[ "$fail" = 0 ]
