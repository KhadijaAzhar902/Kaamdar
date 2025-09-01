// Package cli implements the kaamdar command.
package cli

import (
	"context"
	"fmt"
	"io"
)

// Version is the version of this build.
const Version = "0.0.0-dev"

const usage = `usage: kaamdar <command>

commands:
  version   print the version
`

// Run executes one command and returns the exit code of the process.
func Run(_ context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "version":
		fmt.Fprintln(stdout, "kaamdar", Version)
		return 0
	default:
		fmt.Fprintf(stderr, "kaamdar: unknown command %q\n%s", args[0], usage)
		return 2
	}
}
