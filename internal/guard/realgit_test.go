package guard

import (
	"errors"
	"testing"
)

func TestPickRealGit(t *testing.T) {
	none := func(string) bool { return false }
	all := func(string) bool { return true }
	only := func(paths ...string) func(string) bool {
		return func(p string) bool {
			for _, x := range paths {
				if p == x {
					return true
				}
			}
			return false
		}
	}
	noLook := func(string) (string, error) { return "", errors.New("not found") }
	look := func(p string) func(string) (string, error) {
		return func(string) (string, error) { return p, nil }
	}
	tests := []struct {
		name   string
		env    string
		exists func(string) bool
		look   func(string) (string, error)
		self   string
		want   string
	}{
		{"env override wins", "/custom/git", all, noLook, "/shim/git", "/custom/git"},
		{"nix candidate first", "", only("/run/current-system/sw/bin/git", "/usr/bin/git"), noLook, "/shim/git", "/run/current-system/sw/bin/git"},
		{"usr bin before brew", "", only("/usr/bin/git", "/opt/homebrew/bin/git"), noLook, "/shim/git", "/usr/bin/git"},
		{"usr local before brew", "", only("/usr/local/bin/git", "/opt/homebrew/bin/git"), noLook, "/shim/git", "/usr/local/bin/git"},
		{"brew fallback", "", only("/opt/homebrew/bin/git"), noLook, "/shim/git", "/opt/homebrew/bin/git"},
		{"path fallback", "", none, look("/somewhere/git"), "/shim/git", "/somewhere/git"},
		{"path self skipped", "", none, look("/shim/git"), "/shim/git", "/usr/bin/git"},
		{"candidate self skipped", "", only("/usr/bin/git", "/usr/local/bin/git"), noLook, "/usr/bin/git", "/usr/local/bin/git"},
		{"default last resort", "", none, noLook, "/shim/git", "/usr/bin/git"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := pickRealGit(tc.env, tc.exists, tc.look, tc.self); got != tc.want {
				t.Errorf("pickRealGit() = %q, want %q", got, tc.want)
			}
		})
	}
}
