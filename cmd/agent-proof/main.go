// Command agent-proof decides from the base branch's policy whether a pull
// request may be merged, and gives agents fast local checks of the same
// rules. See docs/design/0001-agent-proof.md.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

// Set at release with -ldflags "-X main.version=... -X main.commit=...".
// Without them the version comes from the VERSION file and the commit from
// the Go build information.
var (
	version string
	commit  string
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], env{stdout: os.Stdout, stderr: os.Stderr, getenv: os.Getenv})
	stop()
	os.Exit(code)
}
