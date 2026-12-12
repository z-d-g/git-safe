package guard

import (
	"strconv"
	"testing"
)

func TestAliasExhaustionBlocks(t *testing.T) {
	t.Setenv("GIT_CONFIG_COUNT", "13")
	for i := range 12 {
		t.Setenv("GIT_CONFIG_KEY_"+strconv.Itoa(i), "alias.a"+strconv.Itoa(i))
		t.Setenv("GIT_CONFIG_VALUE_"+strconv.Itoa(i), "a"+strconv.Itoa(i+1))
	}
	t.Setenv("GIT_CONFIG_KEY_12", "alias.a12")
	t.Setenv("GIT_CONFIG_VALUE_12", "reset --hard")
	_, _, _, berr := resolveAlias("a0", nil, nil)
	must(t, "12-hop alias chain blocks on exhaustion", berr != nil)
}

func TestStripGlobals(t *testing.T) {
	cases := []struct {
		in   []string
		want int
	}{
		{[]string{"status"}, 0},
		{[]string{"-C", "/tmp", "status"}, 2},
		{[]string{"-C/tmp", "status"}, 1},
		{[]string{"-c", "x=y", "status"}, 2},
		{[]string{"-cx=y", "status"}, 1},
		{[]string{"-pc", "x=y", "status"}, 2},
		{[]string{"--git-dir", "/tmp/r", "status"}, 2},
		{[]string{"--git-dir=/tmp/r", "status"}, 1},
		{[]string{"--attr-source", "HEAD", "status"}, 2},
		{[]string{"--attr-source=HEAD", "status"}, 1},
		{[]string{"--exec-path", "/tmp/x", "status"}, 2},
		{[]string{"-p", "status"}, 1},
		{[]string{"--no-pager", "status"}, 1},
	}
	for _, c := range cases {
		if got := stripGlobals(c.in); got != c.want {
			t.Fatalf("stripGlobals(%v) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestEffectiveCwd(t *testing.T) {
	cases := []struct {
		in   []string
		want string
	}{
		{nil, "/base"},
		{[]string{"-C", "sub"}, "/base/sub"},
		{[]string{"-C", "/abs"}, "/abs"},
		{[]string{"-Csub"}, "/base/sub"},
		{[]string{"-pC", "sub"}, "/base/sub"},
		{[]string{"-pCsub"}, "/base/sub"},
		{[]string{"-C", "a", "-C", "b"}, "/base/a/b"},
		{[]string{"-c", "x=y", "-C", "sub"}, "/base/sub"},
		{[]string{"-cx=y"}, "/base"},
	}
	for _, c := range cases {
		if got := effectiveCwd(c.in, "/base"); got != c.want {
			t.Fatalf("effectiveCwd(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}
