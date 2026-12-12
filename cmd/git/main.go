// Command git is a slim guardrail wrapper around the real git.
//
// It blocks plausibly-accidental destructive git invocations with a
// reason on stderr (exit 1) and transparently execs real git for
// everything else. Install by placing the built binary first on PATH
// under the name "git". See README.md and docs/.
package main

import (
	"os"

	"github.com/z-d-g/git-safe/internal/guard"
)

func main() {
	os.Exit(guard.Run(os.Args))
}
