package processrunner

import (
	"crypto/rand"
	"os"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

// Only the parent reads asynchronously. The child receives an ordinary
// synchronous write handle, just as it would for an anonymous pipe.
func outputPipe() (*os.File, *os.File, error) {
	name, err := syscall.UTF16PtrFromString(`\\.\pipe\skelepress-` + rand.Text())
	if err != nil {
		return nil, nil, err
	}
	// One local instance, non-inheritable handles. StartProcess duplicates
	// only the selected ends for the child.
	h, err := windows.CreateNamedPipe(
		name,
		windows.PIPE_ACCESS_INBOUND|windows.FILE_FLAG_OVERLAPPED|windows.FILE_FLAG_FIRST_PIPE_INSTANCE,
		windows.PIPE_REJECT_REMOTE_CLIENTS, 1, 0, 4096, 0, nil,
	)
	if err != nil {
		return nil, nil, err
	}
	reader := os.NewFile(uintptr(h), "process output")
	// NewFile can fall back to unpollable I/O. Require the runtime poller
	// so Close interrupts pending reads and rejects late submissions.
	if err := reader.SetReadDeadline(time.Time{}); err != nil {
		reader.Close()
		return nil, nil, err
	}
	writer, err := syscall.CreateFile(name, syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		reader.Close()
		return nil, nil, err
	}
	return reader, os.NewFile(uintptr(writer), "child output"), nil
}
