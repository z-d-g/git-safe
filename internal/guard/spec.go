package guard

import (
	"fmt"
	"strings"
)

// Synced against git 2.53.0 --list-cmds=main,others (battery enforces).
const builtinsStr = "add am annotate apply archive backfill bisect blame branch bugreport bundle cat-file check-attr check-ignore check-mailmap check-ref-format checkout checkout--worker checkout-index cherry cherry-pick clean clone column commit commit-graph commit-tree config count-objects credential credential-cache credential-cache--daemon credential-store daemon describe diagnose diff diff-files diff-index diff-pairs diff-tree difftool difftool--helper fast-export fast-import fetch fetch-pack filter-branch fmt-merge-msg for-each-ref for-each-repo format-patch fsck fsck-objects fsmonitor--daemon gc get-tar-commit-id grep hash-object help hook http-backend http-fetch http-push imap-send index-pack init init-db instaweb interpret-trailers last-modified log ls-files ls-remote ls-tree mailinfo mailsplit maintenance merge merge-base merge-file merge-index merge-octopus merge-one-file merge-ours merge-recursive merge-recursive-ours merge-recursive-theirs merge-resolve merge-subtree merge-tree mergetool mktag mktree multi-pack-index mv name-rev notes pack-objects pack-redundant pack-refs patch-id pickaxe prune prune-packed pull push quiltimport range-diff read-tree rebase receive-pack reflog refs remote remote-ext remote-fd remote-ftp remote-ftps remote-http remote-https repack replace replay repo request-pull rerere reset restore rev-list rev-parse revert rm send-pack sh-i18n--envsubst shell shortlog show show-branch show-index show-ref sparse-checkout stage stash status stripspace submodule submodule--helper subtree switch symbolic-ref tag unpack-file unpack-objects update-index update-ref update-server-info upload-archive upload-archive--writer upload-pack var verify-commit verify-pack verify-tag version web--browse whatchanged worktree write-tree filter-repo lfs"

var builtins = func() map[string]bool {
	m := map[string]bool{}
	for s := range strings.FieldsSeq(builtinsStr) {
		m[s] = true
	}
	return m
}()

type blockErr struct {
	reason, instead string
}

type cat struct{ text, instead string }

var cats = map[string]cat{
	"worktree":  {"discards worktree changes", "commit or stash first"},
	"index":     {"rewrites the index destructively", "use git restore --staged <path> to unstage"},
	"refs":      {"rewrites or deletes refs", "deletion/rewriting needs a human decision"},
	"history":   {"rewrites history", "merge or make a new commit instead"},
	"objects":   {"deletes objects or reflog entries", "preview with --dry-run first"},
	"remote":    {"rewrites or deletes remote refs", "push/fetch fast-forward only"},
	"config":    {"deletes configuration", ""},
	"creds":     {"deletes stored credentials", ""},
	"patch":     {"un-applies a patch", "apply patches forward only"},
	"view":      {"alters the view of history", ""},
	"stash":     {"discards stashed changes", "use git stash apply to keep the entry"},
	"side":      {"discards one side's changes", "merge normally and resolve conflicts"},
	"treeset":   {"rewrites the worktree file set", "inspect with git sparse-checkout list first"},
	"linktree":  {"deletes a linked working tree", ""},
	"submodule": {"endangers submodule worktrees", ""},
	"plumbing":  {"plumbing command rewrites repo state unchecked", "use porcelain commands instead"},
}

func makeBlock(spec *Spec, matched, whyKey string) *blockErr {
	key := whyKey
	if key == "" {
		key = spec.Why
	}
	if key == "" {
		key = "plumbing"
	}
	c := cats[key]
	instead := spec.Instead
	if instead == "" {
		instead = c.instead
	}
	return &blockErr{fmt.Sprintf("%s (matched %s)", c.text, matched), instead}
}

// Spec is one subcommand's guard rule. Short: needle letters walked
// left-to-right over clusters; the spec's VShorts stop the walk (rest of
// cluster is that option's value).
type Spec struct {
	Cmd           bool
	Long          []string
	Short         string
	Token         []string
	First         []string
	Subs          map[string]*Spec
	Pos           bool
	PosGt         int
	PosPre        bool
	PosUnless     string
	Refspec       string
	AnywhereDD    bool
	RequireTok    string
	RequireShort  byte
	UnlessLong    string
	UnlessShort   byte
	UnlessToken   []string
	WaiveLong     string
	CheckoutPaths bool
	VLongs        []string // required-value longs; nil = generic list
	Value         bool     // merge strategy scan
	Why           string
	Instead       string
	VShorts       string
}

var histSpec = &Spec{Cmd: true, Why: "history"}
var gcSpec = &Spec{Cmd: true, UnlessLong: "dry-run", UnlessShort: 'n', Why: "objects"}
var notesF = &Spec{Short: "f", Long: []string{"force"}}
var fetchSpec = &Spec{Short: "fp", Refspec: "+", WaiveLong: "dry-run",
	Long: []string{"force", "prune", "prune-tags", "refetch"},
	Why:  "remote", VShorts: "oj",
	VLongs: []string{"depth", "jobs", "negotiation-tip", "filter", "upload-pack", "proxy"}}
var pullSpec = &Spec{Short: "fp", Refspec: "+", WaiveLong: "dry-run", Value: true,
	Long: []string{"force", "prune", "prune-tags", "refetch"},
	Why:  "remote", VShorts: "ojmFsX",
	VLongs: []string{"depth", "jobs", "negotiation-tip", "filter", "upload-pack", "proxy", "message", "strategy", "strategy-option", "into-name"}}
var pushSpec = &Spec{Short: "f", Refspec: ":+", WaiveLong: "dry-run",
	Long: []string{"force", "force-with-lease", "force-if-includes", "mirror", "delete", "prune"},
	Why:  "remote", VShorts: "o",
	VLongs: []string{"receive-pack", "repo", "push-option", "exec"}}

var rules = map[string]*Spec{
	"reset":        {Long: []string{"hard", "soft", "merge", "keep", "patch"}, Short: "p", Pos: true, PosPre: true, PosUnless: "--staged", Why: "index"},
	"restore":      {Long: []string{"patch", "source", "worktree", "ours", "theirs"}, Short: "p23s", RequireTok: "--staged", RequireShort: 'S', Why: "worktree", VShorts: "sU"},
	"checkout":     {AnywhereDD: true, Short: "fBp23", CheckoutPaths: true, Long: []string{"force", "discard-changes", "ours", "theirs", "overlay", "pathspec-from-file"}, Why: "worktree", VShorts: "bBt"},
	"switch":       {Short: "fC", Long: []string{"force", "force-create", "discard-changes"}, Why: "worktree", VShorts: "cCt"},
	"clean":        {Cmd: true, UnlessLong: "dry-run", UnlessShort: 'n', Why: "worktree", Instead: "preview with git clean -n first", VShorts: "e"},
	"rm":           {Short: "f", Long: []string{"force"}, Why: "worktree", Instead: "plain git rm refuses dirty files itself"},
	"mv":           {Short: "f", Long: []string{"force"}, Why: "worktree"},
	"branch":       {Short: "dDfmM", Long: []string{"delete", "move", "force", "unset-upstream"}, Why: "refs", VShorts: "u"},
	"tag":          {Short: "df", Long: []string{"delete", "force"}, Why: "refs", VShorts: "mFu"},
	"commit":       {Long: []string{"amend"}, Why: "history", VShorts: "mFCt"},
	"merge":        {Value: true, Why: "side", VShorts: "mFsX"},
	"rebase":       {Cmd: true, Long: []string{"exec"}, UnlessToken: []string{"--abort", "--continue", "--skip", "--quit", "--edit-todo", "--show-current-patch"}, Why: "history", VShorts: "sX"},
	"update-ref":   {Cmd: true, Why: "refs"},
	"symbolic-ref": {Short: "dm", Long: []string{"delete", "message"}, Pos: true, PosGt: 1, Why: "refs", VShorts: "m"},
	"replace":      {Short: "def", Long: []string{"delete", "edit", "force", "graft", "convert-graft-file"}, Pos: true, PosGt: 1, Why: "view"},
	"notes":        {Subs: map[string]*Spec{"remove": {Cmd: true}, "merge": {Cmd: true}, "prune": {Cmd: true, UnlessLong: "dry-run"}, "edit": {Cmd: true}, "add": notesF, "copy": notesF}, Why: "refs", VShorts: "mFCc"},
	"stash":        {First: []string{"drop", "clear", "pop"}, Why: "stash", VShorts: "m"},
	"worktree":     {Subs: map[string]*Spec{"remove": {Cmd: true}, "prune": {Cmd: true, UnlessLong: "dry-run", UnlessShort: 'n'}, "add": {Short: "Bf"}}, Why: "linktree", VShorts: "bB"},
	// foreach intentionally allowed: deliberate per-submodule shell tool (same trust as bash)
	"submodule":        {Subs: map[string]*Spec{"deinit": {Cmd: true}, "update": {Short: "f", Long: []string{"force"}}}, Why: "submodule", VShorts: "bj"},
	"sparse-checkout":  {First: []string{"disable", "set", "reapply", "clean"}, Subs: map[string]*Spec{"init": {Long: []string{"cone"}}}, Why: "treeset"},
	"remote":           {First: []string{"remove", "rm"}, Subs: map[string]*Spec{"update": {Long: []string{"prune"}, Short: "p"}, "set-head": {Short: "d", Long: []string{"delete"}}, "prune": {Cmd: true, UnlessLong: "dry-run"}}, Why: "remote", VShorts: "tm"},
	"config":           {Long: []string{"unset", "unset-all", "remove-section", "rename-section"}, First: []string{"unset", "unset-all", "remove-section", "rename-section"}, Why: "config"},
	"credential":       {Token: []string{"erase"}, Long: []string{"erase"}, Why: "creds"},
	"gc":               gcSpec,
	"prune":            gcSpec,
	"prune-packed":     gcSpec,
	"repack":           {Cmd: true, UnlessLong: "dry-run", UnlessShort: 'n', Why: "objects", Instead: "preview with git repack -n"},
	"reflog":           {Subs: map[string]*Spec{"delete": {Cmd: true}, "expire": {Cmd: true, UnlessLong: "dry-run"}}, Why: "objects"},
	"rerere":           {First: []string{"gc", "clear", "forget"}, Why: "objects"},
	"multi-pack-index": {First: []string{"expire"}, Why: "objects"},
	"maintenance":      {First: []string{"run", "unregister", "gc"}, Why: "objects"},
	"refs":             {First: []string{"migrate", "optimize"}, Why: "refs"},
	"alias":            {First: []string{"delete", "remove", "unset"}, Why: "config"},
	"replay":           {Long: []string{"advance", "contained"}, Why: "history"},
	"fetch":            fetchSpec,
	"pull":             pullSpec,
	"fetch-pack":       fetchSpec,
	"push":             pushSpec,
	"send-pack":        pushSpec,
	"apply":            {Short: "R", Long: []string{"reverse"}, Why: "patch", VShorts: "p"},
	"checkout-index":   {Short: "f", Long: []string{"force"}, Why: "worktree"},
	"read-tree":        {Cmd: true, UnlessLong: "dry-run", UnlessShort: 'n', Why: "plumbing"},
	"update-index":     {Long: []string{"force-remove", "remove", "replace", "index-info", "cacheinfo", "unmerge"}, Why: "index"},
	"bundle":           {First: []string{"unbundle"}, Why: "plumbing"},
	"merge-file":       {Cmd: true, UnlessLong: "stdout", UnlessShort: 'p', Why: "worktree", VShorts: "L"},
}

func init() {
	for _, n := range []string{"filter-branch", "filter-repo", "fast-import", "mergetool",
		"for-each-repo", "submodule--helper", "merge-ours", "merge-recursive-ours",
		"merge-recursive-theirs"} {
		rules[n] = histSpec
	}
}
