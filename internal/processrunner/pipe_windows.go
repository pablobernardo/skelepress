package processrunner

import (
	"crypto/rand"
	"os"
	"syscall"
	"time"
	"unsafe"
)

var createNamedPipe = syscall.NewLazyDLL("kernel32.dll").NewProc("CreateNamedPipeW")

// Only the parent reads asynchronously. The child receives an ordinary
// synchronous write handle, just as it would for an anonymous pipe.
func outputPipe() (*os.File, *os.File, error) {
	const (
		inbound             = 0x00000001
		firstInstance       = 0x00080000
		rejectRemoteClients = 0x00000008
	)
	name, err := syscall.UTF16PtrFromString(`\\.\pipe\skelepress-` + rand.Text())
	if err != nil {
		return nil, nil, err
	}
	// One local instance, non-inheritable handles. StartProcess duplicates
	// only the selected ends for the child.
	h, _, callErr := createNamedPipe.Call(
		uintptr(unsafe.Pointer(name)),
		inbound|firstInstance|syscall.FILE_FLAG_OVERLAPPED,
		rejectRemoteClients, 1, 0, 4096, 0, 0,
	)
	if syscall.Handle(h) == syscall.InvalidHandle {
		return nil, nil, callErr
	}
	reader := os.NewFile(h, "process output")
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
