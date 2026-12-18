//go:build !windows

package processrunner

import "os"

func outputPipe() (*os.File, *os.File, error) {
	return os.Pipe()
}
