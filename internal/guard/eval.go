package guard

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// scanMerge blocks ours/theirs side-picking. Values come from the walker's
// resolved option values, so attached/separate/abbreviated forms are all
// covered and message values (-m ours, -msours) never masquerade.
func scanMerge(p *Parsed, spec *Spec) *blockErr {
	for _, e := range p.longVals {
		var cands []string
		for _, c := range []string{"strategy", "strategy-option"} {
			if strings.HasPrefix(c, e.k) {
				cands = append(cands, c)
			}
		}
		chosen := ""
		for _, c := range cands {
			if c == e.k {
				chosen = e.k
			}
		}
		if chosen == "" && len(cands) == 1 {
			chosen = cands[0]
		}
		isStrategy := chosen == "strategy" || chosen == "strategy-option" ||
			(chosen == "" && len(cands) > 1) // ambiguous abbrev: git rejects, block anyway if ours/theirs
		if isStrategy && (e.v == "ours" || e.v == "theirs") {
			return makeBlock(spec, "--strategy="+e.v, "side")
		}
	}
	for _, e := range p.shortVals {
		if (e.k == "s" || e.k == "X") && (e.v == "ours" || e.v == "theirs") {
			return makeBlock(spec, "-"+e.k+e.v, "side")
		}
	}
	return nil
}

func unlessOK(spec *Spec, p *Parsed) bool {
	if spec.UnlessLong != "" && p.longActive(spec.UnlessLong) {
		return true
	}
	if spec.UnlessShort != 0 && p.matchWalk(string(spec.UnlessShort), spec.VShorts) != 0 {
		return true
	}
	for _, t := range spec.UnlessToken {
		if slices.Contains(p.tokens, t) {
			return true
		}
	}
	return false
}

// evaluate checks one spec against the parsed args. Destructive fields are
// checked BEFORE the cmd/unless fallback, so a recovery or dry-run token
// can never waive an explicit destructive flag (rebase --exec --abort
// still blocks). Returns nil to pass.
func evaluate(spec *Spec, p *Parsed, rest []string, ctx, whyKey string) *blockErr {
	hit := func(m string) *blockErr { return makeBlock(spec, m, whyKey) }
	if spec.WaiveLong != "" && p.longActive(spec.WaiveLong) {
		return nil
	}
	if spec.AnywhereDD && p.sawDD {
		return hit("-- <path> discards worktree changes")
	}
	for _, t := range spec.Token {
		if p.allTokens[t] {
			return hit(t)
		}
	}
	if m := p.matchLong(spec.Long); m != "" {
		return hit("--" + m)
	}
	if spec.Short != "" {
		if m := p.matchWalk(spec.Short, spec.VShorts); m != 0 {
			return hit("-" + string(m))
		}
	}
	if spec.Value {
		if b := scanMerge(p, spec); b != nil {
			return b
		}
	}
	for _, w := range spec.First {
		if p.first == w {
			return hit(ctx + " " + w)
		}
	}
	if sub, ok := spec.Subs[p.first]; ok {
		subWhy := sub.Why
		if subWhy == "" {
			subWhy = whyKey
		}
		if subWhy == "" {
			subWhy = spec.Why
		}
		if b := evaluate(sub, p, rest, ctx+" "+p.first, subWhy); b != nil {
			return b
		}
	}
	if spec.Refspec != "" {
		for _, a := range p.positionals {
			if a != "" && strings.IndexByte(spec.Refspec, a[0]) >= 0 {
				return hit("refspec " + a)
			}
		}
	}
	if spec.Pos {
		count := p.count
		if spec.PosPre {
			count = p.countPre
		}
		if count > spec.PosGt && (spec.PosUnless == "" || !p.tokPresent(spec.PosUnless)) {
			return hit("positional argument")
		}
	}
	if spec.CheckoutPaths && !p.longActive("no-guess") {
		for _, tok := range p.posPre {
			if strings.ContainsAny(tok, "*?[") || strings.HasPrefix(tok, ":") {
				return hit(tok + " (path form discards worktree changes)")
			}
			path := tok
			if p.Cwd != "" && !filepath.IsAbs(path) {
				path = filepath.Join(p.Cwd, tok)
			}
			if _, err := os.Lstat(path); err == nil {
				return hit(tok + " (path form discards worktree changes)")
			}
		}
	}
	if spec.RequireTok != "" || spec.RequireShort != 0 {
		ok := false
		if spec.RequireTok != "" && p.tokPresent(spec.RequireTok) {
			ok = true
		}
		if spec.RequireShort != 0 && p.matchWalk(string(spec.RequireShort), spec.VShorts) != 0 {
			ok = true
		}
		if !ok {
			return hit("missing --staged")
		}
	}
	if spec.Cmd {
		if unlessOK(spec, p) {
			return nil
		}
		return hit(ctx)
	}
	return nil
}
