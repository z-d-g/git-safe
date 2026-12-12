package guard

import (
	"context"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var valueGlobals = map[string]bool{
	"--git-dir": true, "--work-tree": true, "--namespace": true,
	"--super-prefix": true, "--config-env": true, "--attr-source": true, "--exec-path": true,
}

var reCOnly = regexp.MustCompile(`^-[A-Za-z]*[Cc]$`)
var reCAttach = regexp.MustCompile(`^-[A-Za-z]*[Cc].+`)

// stripGlobals returns the index of the subcommand in a (the leading git
// global options). Real git 2.53 rejects abbreviated top-level options, so
// exact and = forms only need handling.
var reCUpperOnly = regexp.MustCompile(`^-[A-Za-z]*C$`)
var reCUpperAttach = regexp.MustCompile(`^-[A-Za-z]*C(.+)$`)

func joinCwd(cwd, dir string) string {
	if filepath.IsAbs(dir) {
		return dir
	}
	return filepath.Join(cwd, dir)
}

// effectiveCwd applies -C global options (separate, attached, clustered)
// to start, mirroring stripGlobals token consumption.
func effectiveCwd(globals []string, start string) string {
	cwd := start
	i := 0
	for i < len(globals) {
		a := globals[i]
		switch {
		case a == "-C" || reCUpperOnly.MatchString(a):
			if i+1 < len(globals) {
				cwd = joinCwd(cwd, globals[i+1])
				i++
			}
			i++
		case reCUpperAttach.MatchString(a):
			cwd = joinCwd(cwd, reCUpperAttach.FindStringSubmatch(a)[1])
			i++
		case reCOnly.MatchString(a): // -c with separate value: skip both
			i += 2
		default:
			i++
		}
	}
	return cwd
}

func stripGlobals(a []string) int {
	i := 0
	for i < len(a) {
		t := a[i]
		switch {
		case reCOnly.MatchString(t):
			i += 2
		case !strings.HasPrefix(t, "--") && reCAttach.MatchString(t):
			i++
		case valueGlobals[t]:
			i += 2
		case strings.HasPrefix(t, "--git-dir="), strings.HasPrefix(t, "--work-tree="),
			strings.HasPrefix(t, "--namespace="), strings.HasPrefix(t, "--super-prefix="),
			strings.HasPrefix(t, "--config-env="), strings.HasPrefix(t, "--attr-source="), strings.HasPrefix(t, "--exec-path="):
			i++
		case strings.HasPrefix(t, "-") && t != "":
			i++
		default:
			return i
		}
	}
	return i
}

// runReal runs a read-only internal git query (alias lookup). Stdin is
// /dev/null by default in Go exec, so lookup can never consume the caller's
// stdin. A timeout fails closed.
func runReal(a []string) (string, *blockErr) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, realGit, a...)
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return "", &blockErr{reason: "alias lookup timed out (matched alias)"}
	}
	if err != nil {
		return "", nil
	}
	return string(out), nil
}

// resolveAlias expands git aliases (looping, globals re-stripped after each
// expansion) so the spec table sees the real subcommand. Shell aliases and
// over-deep chains fail closed.
func resolveAlias(sub string, rest, globalArgs []string) (string, []string, []string, *blockErr) {
	for depth := 0; ; depth++ {
		if builtins[sub] {
			return sub, rest, globalArgs, nil
		}
		if depth >= 10 {
			return sub, rest, globalArgs, &blockErr{reason: "alias chain too deep / looping (matched alias)"}
		}
		exp, berr := runReal(append(append([]string{}, globalArgs...),
			"config", "--get", "alias."+sub))
		if berr != nil {
			return sub, rest, globalArgs, berr
		}
		exp = strings.TrimSpace(exp)
		if exp == "" {
			return sub, rest, globalArgs, nil
		}
		if strings.HasPrefix(exp, "!") {
			return sub, rest, globalArgs, &blockErr{
				"shell aliases are not inspected further (matched alias)",
				"use a builtin git command"}
		}
		parts, err := splitAlias(exp)
		if err != nil || len(parts) == 0 {
			return sub, rest, globalArgs, nil
		}
		combined := append(parts, rest...)
		gi := stripGlobals(combined)
		globalArgs = append(globalArgs, combined[:gi]...)
		if gi >= len(combined) {
			return "", nil, globalArgs, nil
		}
		sub, rest = combined[gi], combined[gi+1:]
	}
}

// splitAlias does a minimal shell-word split honoring single/double quotes
// and backslash, falling back to whitespace splitting on malformed input.
func splitAlias(s string) ([]string, error) {
	var out []string
	var cur strings.Builder
	inS, inD, esc, has := false, false, false, false
	flush := func() {
		if has {
			out = append(out, cur.String())
			cur.Reset()
			has = false
		}
	}
	for _, r := range s {
		switch {
		case esc:
			cur.WriteRune(r)
			has = true
			esc = false
		case r == '\\' && !inS:
			esc = true
			has = true
		case r == '\'' && !inD:
			inS = !inS
			has = true
		case r == '"' && !inS:
			inD = !inD
			has = true
		case (r == ' ' || r == '\t') && !inS && !inD:
			flush()
		default:
			cur.WriteRune(r)
			has = true
		}
	}
	if inS || inD || esc {
		return strings.Fields(s), nil
	}
	flush()
	return out, nil
}
