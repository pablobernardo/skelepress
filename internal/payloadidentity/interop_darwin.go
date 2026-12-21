//go:build arm64 && !ios

package payloadidentity

import (
	"bytes"
	"syscall"
	"unsafe"

	"golang.org/x/sys/unix"
)

func toolkitDescriptorPath(fd int) string {
	// F_GETPATH writes at most MAXPATHLEN bytes, including the NUL. Start
	// nonzero so success still requires a terminator written by the kernel.
	var name [1024]byte // Darwin MAXPATHLEN
	for i := range name {
		name[i] = 0xff
	}
	// D01: The direct syscall argument pins the buffer for the synchronous
	// call; the kernel does not retain it. Reject failed or malformed replies.
	result, _, errno := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), syscall.F_GETPATH,
		uintptr(unsafe.Pointer(&name[0])))
	if end := bytes.IndexByte(name[:], 0); errno == 0 && result == 0 && end > 0 {
		return string(name[:end])
	}
	return ""
}

func toolkitAttributes(fd int, request *unix.Attrlist, reply []uint32) bool {
	const reportFullSize = 0x00000004 // FSOPT_REPORT_FULLSIZE
	// These two calls use at most nine Darwin 32-bit words. Bound the
	// multiplication and both buffer indexes before passing any pointers.
	if request == nil || len(reply) == 0 || len(reply) > 9 {
		return false
	}
	clear(reply)
	size := uintptr(len(reply)) * 4
	// D02/D03: Attrlist is Darwin's fixed request layout. The reply is an
	// aligned writable buffer of exactly size bytes. Both pointers stay in
	// the synchronous syscall arguments so Go keeps the objects alive; the
	// kernel retains neither. Full-size reporting exposes truncated replies.
	result, _, errno := syscall.Syscall6(syscall.SYS_FGETATTRLIST, uintptr(fd),
		uintptr(unsafe.Pointer(request)),
		uintptr(unsafe.Pointer(&reply[0])), size, reportFullSize, 0)
	return errno == 0 && result == 0 && uintptr(reply[0]) == size
}
