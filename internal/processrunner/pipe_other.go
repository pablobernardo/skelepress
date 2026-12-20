//go:build !windows

package processrunner

import (
	"os"
	"time"
)

var newPipe = os.Pipe

func outputPipe() (*os.File, *os.File, error) {
	reader, writer, err := newPipe()
	if err != nil {
		return nil, nil, err
	}
	// Close must interrupt pending reads even when descendants keep writing.
	if err := reader.SetReadDeadline(time.Time{}); err != nil {
		reader.Close()
		writer.Close()
		return nil, nil, err
	}
	return reader, writer, nil
}
