package guard

import "testing"

func must(t *testing.T, what string, cond bool) {
	t.Helper()
	if !cond {
		t.Fatalf("failed: %s", what)
	}
}

func TestCommitAmendValueConsumption(t *testing.T) {
	spec := rules["commit"]
	p := parse([]string{"-mm", "--amend"}, spec)
	must(t, "-mm --amend: amend active (first m consumes rest as message)",
		p.matchLong([]string{"amend"}) == "amend")
	p = parse([]string{"-m", "--amend"}, spec)
	must(t, "-m --amend: amend consumed as message value",
		p.matchLong([]string{"amend"}) == "")
	p = parse([]string{"--mess", "--amend"}, spec)
	must(t, "--mess --amend: amend consumed via abbreviated --message",
		p.matchLong([]string{"amend"}) == "")
}

func TestHelpPresentValueAware(t *testing.T) {
	spec := rules["commit"]
	p := parse([]string{"--amend", "-m", "-h"}, spec)
	must(t, "--amend -m -h is not help", !helpPresent(p))
	p = parse([]string{"-m", "-h"}, spec)
	must(t, "-m -h is not help", !helpPresent(p))
	p = parse([]string{"-h"}, spec)
	must(t, "-h alone is help", helpPresent(p))
}

func TestBranchFormatConsumesHelp(t *testing.T) {
	spec := rules["branch"]
	p := parse([]string{"--format", "-h", "-d", "feature"}, spec)
	must(t, "--format consumes -h (not help)", !helpPresent(p))
	must(t, "-d still detected after --format value",
		p.matchWalk("dDfmM", spec.VShorts) == 'd')
}

func TestCleanExcludeConsumesDryRun(t *testing.T) {
	spec := rules["clean"]
	p := parse([]string{"-f", "-e", "-n"}, spec)
	must(t, "-e consumes -n: not a dry-run waiver",
		p.matchWalk("n", spec.VShorts) == 0)
	must(t, "-e value recorded as -n", len(p.shortVals) == 1 && p.shortVals[0].v == "-n")
	p = parse([]string{"--exclude", "--dry-run"}, spec)
	must(t, "--exclude consumes --dry-run", !p.longActive("dry-run"))
}

func TestCheckoutClusterStops(t *testing.T) {
	spec := rules["checkout"]
	p := parse([]string{"-bnewbranch"}, spec)
	must(t, "-bnew: b consumes value, no needle hit",
		p.matchWalk("fBp23", spec.VShorts) == 0)
	p = parse([]string{"-2q", "main"}, spec)
	must(t, "-2q: digit needle hit", p.matchWalk("fBp23", spec.VShorts) == '2')
	p = parse([]string{"-Bother"}, spec)
	must(t, "-Bother: B needle hit", p.matchWalk("fBp23", spec.VShorts) == 'B')
	p = parse([]string{"-b", "--", "main"}, spec)
	must(t, "-b -- main: -- consumed as branch value, no sawDD", !p.sawDD)
	p = parse([]string{"--", "main"}, spec)
	must(t, "bare -- sets sawDD", p.sawDD)
}
