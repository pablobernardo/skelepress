//go:build !darwin || !arm64 || ios

package cli

import "io"

const nativeRenderAvailable = false

func runRender(args []string, out io.Writer) int {
	return runConfigCheck(renderConfig, args, out)
}
