package guard

import (
	"regexp"
	"strings"
)

// Generic required-value longs (git abbreviations accepted). Per-command
// VShorts override the generic short set for walker stops. Unlisted value
// options are an accepted residual under the trusted-agent model.
var valueLongs = []string{
	"message", "file", "reuse-message", "author", "date", "template", "trailer",
	"fixup", "squash", "cleanup", "pathspec-from-file", "exec", "repo",
	"receive-pack", "upload-pack", "depth", "jobs", "negotiation-tip", "filter",
	"proxy", "format", "exclude", "source", "conflict", "inter-hunk-context",
	"ref", "separator", "strategy", "strategy-option", "into-name", "onto",
	"reference", "name", "reason", "expire", "prefix", "index-output",
	"cacheinfo", "marker-size",
}

const genericVShorts = "mFstUjo"

var clusterRe = regexp.MustCompile(`^-[A-Za-z0-9]+$`)

type longOpt struct {
	name, val string
	hasEq     bool
}

type kv struct{ k, v string }

// Parsed is the result of one value-aware walk over the args after the
// subcommand. Consumed option values never appear as longs, clusters, or
// positionals; tokens after -- are positionals.
type Parsed struct {
	tokens      []string // active option tokens
	allTokens   map[string]bool
	longs       []longOpt
	longVals    []kv
	shortVals   []kv
	clusters    []string
	positionals []string
	posPre      []string
	first       string
	count       int
	countPre    int
	Cwd         string // effective cwd after -C globals (set by Run)
	sawDD       bool   // a bare -- appeared in option position (not consumed as a value)
}

func parse(rest []string, spec *Spec) *Parsed {
	p := &Parsed{allTokens: map[string]bool{}}
	for _, a := range rest {
		p.allTokens[a] = true
	}
	vshorts := genericVShorts
	vlongs := valueLongs
	if spec != nil {
		vshorts = spec.VShorts
		if spec.VLongs != nil {
			vlongs = spec.VLongs
		}
	}
	afterDD := false
	i := 0
	for i < len(rest) {
		a := rest[i]
		i++
		if afterDD {
			p.positionals = append(p.positionals, a)
			continue
		}
		if a == "--" {
			afterDD = true
			p.sawDD = true
			continue
		}
		if strings.HasPrefix(a, "--") && len(a) > 2 {
			p.tokens = append(p.tokens, a)
			name, eq, val := a[2:], strings.Contains(a, "="), ""
			if eq {
				name, val = a[2:strings.Index(a, "=")], a[strings.Index(a, "=")+1:]
			}
			p.longs = append(p.longs, longOpt{name: name, val: val, hasEq: eq})
			if eq {
				p.longVals = append(p.longVals, kv{name, val})
			} else if name != "" && i < len(rest) {
				for _, c := range vlongs {
					if strings.HasPrefix(c, name) {
						p.longVals = append(p.longVals, kv{name, rest[i]})
						i++
						break
					}
				}
			}
			continue
		}
		if clusterRe.MatchString(a) {
			p.tokens = append(p.tokens, a)
			body := a[1:]
			var seq []byte
			for j := 0; j < len(body); j++ {
				ch := body[j]
				seq = append(seq, ch)
				if strings.IndexByte(vshorts, ch) >= 0 {
					if j < len(body)-1 {
						p.shortVals = append(p.shortVals, kv{string(ch), body[j+1:]})
					} else if i < len(rest) {
						p.shortVals = append(p.shortVals, kv{string(ch), rest[i]})
						i++
					}
					break
				}
			}
			p.clusters = append(p.clusters, string(seq))
			continue
		}
		if strings.HasPrefix(a, "-") && a != "-" {
			p.tokens = append(p.tokens, a)
			continue
		}
		p.positionals = append(p.positionals, a)
		p.posPre = append(p.posPre, a)
	}
	p.count = len(p.positionals)
	p.countPre = len(p.posPre)
	if len(p.positionals) > 0 {
		p.first = p.positionals[0]
	}
	return p
}

func (p *Parsed) matchLong(names []string) string {
	for _, l := range p.longs {
		if l.name == "" {
			continue
		}
		for _, n := range names {
			if strings.HasPrefix(n, l.name) {
				return l.name
			}
		}
	}
	return ""
}

func falsey(v string) bool {
	switch strings.ToLower(v) {
	case "", "false", "no", "0", "off":
		return true
	}
	return false
}

func (p *Parsed) longActive(canonical string) bool {
	for _, l := range p.longs {
		if l.name != "" && strings.HasPrefix(canonical, l.name) && !(l.hasEq && falsey(l.val)) {
			return true
		}
	}
	return false
}

func (p *Parsed) hasTok(tok string) bool {
	for _, a := range p.tokens {
		if a == tok || strings.HasPrefix(a, tok+"=") {
			return true
		}
	}
	return false
}

func (p *Parsed) tokPresent(tok string) bool {
	if strings.HasPrefix(tok, "--") {
		return p.longActive(tok[2:])
	}
	return p.hasTok(tok)
}

func (p *Parsed) matchWalk(needles, stops string) byte {
	for _, cl := range p.clusters {
		for j := 0; j < len(cl); j++ {
			ch := cl[j]
			if strings.IndexByte(needles, ch) >= 0 {
				return ch
			}
			if strings.IndexByte(stops, ch) >= 0 {
				break
			}
		}
	}
	return 0
}

func helpPresent(p *Parsed) bool {
	for _, t := range p.tokens {
		if t == "-h" || t == "--help" {
			return true
		}
	}
	for _, cl := range p.clusters {
		if strings.Contains(cl, "h") {
			return true
		}
	}
	for _, l := range p.longs {
		if l.name != "" && strings.HasPrefix("help", l.name) {
			return true
		}
	}
	return false
}
