// Package guard implements a slim, accident-focused guardrail wrapper
// for git.
//
// Trust model: the agent is trusted but fallible. Block shapes that are
// plausibly accidental and hard to undo; pass everything else
// transparently (exec replaces this process, so pid/fds/exit code/signals
// are real git's). Exotic/parser-differential shapes are accepted
// residuals, not chased.
//
// Advisory only: the real git stays directly callable; this is not a
// sandbox.
package guard

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// realGitCandidates are well-known install locations for the real git,
// in preference order. /usr/bin/git is the default on Debian/Ubuntu and
// ships with the Xcode Command Line Tools on macOS. Set
// GIT_SAFE_REAL_GIT to override (e.g. NixOS or a custom prefix).
var realGitCandidates = []string{
	"/run/current-system/sw/bin/git",
	"/usr/bin/git",
	"/usr/local/bin/git",
	"/opt/homebrew/bin/git",
	"/opt/local/bin/git",
}

// realGit is the resolved path of the real git binary, resolved once
// at startup. PATH lookup is a last resort and never resolves to this
// shim itself.
var realGit = resolveRealGit()

func resolveRealGit() string {
	self := ""
	if exe, err := os.Executable(); err == nil {
		self = exe
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			self = resolved
		}
	}
	return pickRealGit(os.Getenv("GIT_SAFE_REAL_GIT"), isExecutableFile, exec.LookPath, self)
}

func isExecutableFile(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir() && st.Mode()&0o111 != 0
}

func samePath(a, b string) bool {
	if a == b {
		return true
	}
	ra, ea := filepath.EvalSymlinks(a)
	rb, eb := filepath.EvalSymlinks(b)
	return ea == nil && eb == nil && ra == rb
}

func pickRealGit(envOverride string, exists func(string) bool, lookPath func(string) (string, error), self string) string {
	if envOverride != "" {
		return envOverride
	}
	for _, c := range realGitCandidates {
		if exists(c) && !samePath(c, self) {
			return c
		}
	}
	if p, err := lookPath("git"); err == nil && p != "" {
		if resolved, err := filepath.EvalSymlinks(p); err == nil {
			p = resolved
		}
		if !samePath(p, self) {
			return p
		}
	}
	return "/usr/bin/git"
}

func sanitize(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, s)
	if r := []rune(s); len(r) > 300 {
		s = string(r[:300])
	}
	return s
}

func printBlock(display string, b *blockErr) {
	msg := fmt.Sprintf("blocked destructive: git %s \u2014 %s", display, sanitize(b.reason))
	if b.instead != "" {
		msg += ". " + b.instead
	}
	fmt.Fprintln(os.Stderr, msg)
}

// execReal replaces this process with real git and the original argv.
// It returns only on exec failure (127); on success it never returns.
func execReal(execName string, args []string) int {
	if err := syscall.Exec(realGit, append([]string{execName}, args...), os.Environ()); err != nil {
		fmt.Fprintf(os.Stderr, "git guard: cannot exec %s: %v\n", realGit, err)
		return 127
	}
	return 0
}

// Run is the shim entry point: argv is os.Args. It returns the process
// exit code for blocked/failed invocations; on pass it execs real git
// and never returns.
func Run(argv []string) (exitCode int) {
	var args []string
	if len(argv) > 1 {
		args = argv[1:]
	}
	argv0 := "git"
	if len(argv) > 0 {
		argv0 = filepath.Base(argv[0])
	}
	dashedSub := ""
	if strings.HasPrefix(argv0, "git-") && len(argv0) > 4 {
		dashedSub = argv0[4:]
	}
	display := sanitize(strings.Join(args, " "))
	defer func() {
		if r := recover(); r != nil {
			printBlock(display, &blockErr{reason: fmt.Sprintf("guard internal error: %v", r)})
			exitCode = 1
		}
	}()

	var globalArgs, rest []string
	var sub string
	if dashedSub != "" {
		sub, rest = dashedSub, args
	} else {
		gi := stripGlobals(args)
		if gi >= len(args) {
			return execReal("git", args)
		}
		for _, t := range args[:gi] {
			if t == "-h" || t == "--help" || t == "--version" || t == "-v" {
				return execReal("git", args)
			}
			if strings.HasPrefix(t, "--") {
				name := strings.SplitN(t[2:], "=", 2)[0]
				if strings.HasPrefix("help", name) || strings.HasPrefix("version", name) {
					return execReal("git", args)
				}
			}
		}
		globalArgs, sub, rest = args[:gi], args[gi], args[gi+1:]
	}
	if dashedSub == "" {
		var berr *blockErr
		sub, rest, globalArgs, berr = resolveAlias(sub, rest, globalArgs)
		if berr != nil {
			printBlock(display, berr)
			return 1
		}
	}
	spec := rules[sub]
	if spec == nil && strings.HasPrefix(sub, "credential-") {
		spec = rules["credential"]
	}
	p := parse(rest, spec)
	wd, err := os.Getwd()
	if err != nil {
		wd = "."
	}
	p.Cwd = effectiveCwd(globalArgs, wd)
	execName := "git"
	if dashedSub != "" {
		execName = argv0
	}
	if helpPresent(p) {
		return execReal(execName, args)
	}
	if spec != nil {
		if b := evaluate(spec, p, rest, sub, ""); b != nil {
			printBlock(display, b)
			return 1
		}
	}
	return execReal(execName, args)
}
