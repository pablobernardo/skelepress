// Package cli implements only the experimental machine-readable entrypoint.
package cli

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/pablobernardo/skelepress/internal/buildinfo"
)

// Run does not access the filesystem, network or external processes.
func Run(args []string, out io.Writer) int {
	switch {
	case len(args) == 1 && (args[0] == "version" || args[0] == "--version" || args[0] == "-V"):
		if _, err := fmt.Fprintln(out, buildinfo.Version); err != nil {
			return 1
		}
	case len(args) == 2 && args[0] == "info" && args[1] == "--json":
		if err := json.NewEncoder(out).Encode(buildinfo.Current()); err != nil {
			return 1
		}
	default:
		return 2
	}
	return 0
}
