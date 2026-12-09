//go:build !ios

package cli

import (
	"runtime"
	"syscall"
	"testing"
)

func qualifiedValidationProject(t *testing.T) string {
	t.Helper()
	if runtime.GOARCH != "arm64" {
		t.Skip("requires qualified macOS ARM64 file admission")
	}
	project := t.TempDir()
	var fs syscall.Statfs_t
	if err := syscall.Statfs(project, &fs); err != nil {
		t.Fatalf("inspect test volume: %v", err)
	}
	const localMount = 0x00001000
	if fs.Flags&localMount == 0 || fs.Fstypename != [16]int8{'a', 'p', 'f', 's'} {
		t.Skip("requires the test temporary directory on local APFS")
	}
	return project
}
