package cli

import (
	"fmt"
	"runtime"
	"runtime/debug"
)

// version prints the version, and with -v also what the binary was built from,
// for bug reports.
func (a app) version(args []string) int {
	fmt.Fprintln(a.stdout, "kaamdar", Version)
	if len(args) == 0 || args[0] != "-v" {
		return 0
	}
	fmt.Fprintf(a.stdout, "go        %s %s/%s\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			switch s.Key {
			case "vcs.revision", "vcs.time", "vcs.modified":
				fmt.Fprintf(a.stdout, "%-9s %s\n", s.Key[4:], s.Value)
			}
		}
	}
	return 0
}
