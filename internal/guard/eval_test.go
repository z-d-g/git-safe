package guard

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMergeStrategyScan(t *testing.T) {
	spec := rules["merge"]
	blocked := func(argv ...string) bool {
		return scanMerge(parse(argv, spec), spec) != nil
	}
	must(t, "-s ours blocks", blocked("-s", "ours", "x"))
	must(t, "-sours blocks", blocked("-sours", "x"))
	must(t, "--strategy=theirs blocks", blocked("--strategy=theirs", "x"))
	must(t, "--strat=ours (ambiguous) blocks", blocked("--strat=ours", "x"))
	must(t, "-X ours blocks", blocked("-X", "ours", "x"))
	must(t, "--strategy-option=ours blocks", blocked("--strategy-option=ours", "x"))
	must(t, "--strategy-o ours blocks", blocked("--strategy-o", "ours", "x"))
	must(t, "-m ours is a message, passes", !blocked("-m", "ours", "x"))
	must(t, "-msours is a message, passes", !blocked("-msours", "x"))
}

func TestPushClusterAndRefspec(t *testing.T) {
	spec := rules["push"]
	p := parse([]string{"-vf", "origin", "main"}, spec)
	must(t, "-vf: f detected despite v", p.matchWalk("f", spec.VShorts) == 'f')
	p = parse([]string{"origin", "--", ":main"}, spec)
	must(t, "refspec after -- is positional", len(p.positionals) == 2 && p.positionals[1] == ":main")
	must(t, "push evaluate blocks :main refspec",
		evaluate(spec, p, []string{"origin", "--", ":main"}, "push", "") != nil)
	fs := rules["fetch"]
	p = parse([]string{"origin", "-t", "+main:refs/remotes/origin/main"}, fs)
	must(t, "fetch -t does not consume +refspec",
		evaluate(fs, p, []string{"origin", "-t", "+main:refs/remotes/origin/main"}, "fetch", "") != nil)
}

func TestDryRunFalseNotWaiver(t *testing.T) {
	p := parse([]string{"--dry-run=false"}, gcSpec)
	must(t, "--dry-run=false not active", !p.longActive("dry-run"))
	must(t, "gc --dry-run=false blocks",
		evaluate(gcSpec, p, []string{"--dry-run=false"}, "gc", "") != nil)
	p = parse([]string{"--dry-run"}, gcSpec)
	must(t, "gc --dry-run passes", evaluate(gcSpec, p, []string{"--dry-run"}, "gc", "") == nil)
	p = parse([]string{"-n"}, gcSpec)
	must(t, "gc -n passes", evaluate(gcSpec, p, []string{"-n"}, "gc", "") == nil)
}

func TestResetPositionalPreDoubleDash(t *testing.T) {
	spec := rules["reset"]
	p := parse([]string{"--", "f.txt"}, spec)
	must(t, "reset -- f: pre count 0, all count 1", p.countPre == 0 && p.count == 1)
	must(t, "reset -- f passes (bare-reset equivalent)",
		evaluate(spec, p, []string{"--", "f.txt"}, "reset", "") == nil)
	p = parse([]string{"HEAD~1"}, spec)
	must(t, "reset HEAD~1 blocks", evaluate(spec, p, []string{"HEAD~1"}, "reset", "") != nil)
}

func TestCheckoutPaths(t *testing.T) {
	spec := rules["checkout"]
	p := parse([]string{"*.txt"}, spec)
	must(t, "checkout glob blocks", evaluate(spec, p, []string{"*.txt"}, "checkout", "") != nil)
	p = parse([]string{":/f.txt"}, spec)
	must(t, "checkout pathspec-magic blocks", evaluate(spec, p, []string{":/f.txt"}, "checkout", "") != nil)

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "feat"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	p = parse([]string{"feat"}, spec)
	must(t, "checkout existing path blocks", evaluate(spec, p, []string{"feat"}, "checkout", "") != nil)
	p = parse([]string{"--no-guess", "feat"}, spec)
	must(t, "checkout --no-guess feat passes (branch wins)",
		evaluate(spec, p, []string{"--no-guess", "feat"}, "checkout", "") == nil)
	p = parse([]string{"somebranch"}, spec)
	must(t, "checkout nonexistent branch passes",
		evaluate(spec, p, []string{"somebranch"}, "checkout", "") == nil)
}
