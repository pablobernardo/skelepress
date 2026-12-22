//go:build !ios

package config

import (
	"context"
	"io"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

// QualifiedDirectory admits a physical directory on local APFS. The caller
// keeps the selected tree and its ancestors stable for the qualification.
func QualifiedDirectory(path string) bool {
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC|unix.O_NOFOLLOW_ANY, 0)
	if err != nil {
		return false
	}
	err = checkDarwinConfigFS(func(stat *syscall.Statfs_t) error { return syscall.Fstatfs(fd, stat) })
	return unix.Close(fd) == nil && err == nil
}

// ReadBoundedQualifiedFile reads a physical local APFS file without following
// aliases or allocating past the caller's budget. Cancellation is checked
// between reads; it cannot interrupt a filesystem syscall already in progress.
func ReadBoundedQualifiedFile(ctx context.Context, path string, limit int64) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if info, err := os.Lstat(path); err != nil || !info.Mode().IsRegular() {
		return nil, errConfigFileUnsupported
	}
	f, info, err := openDarwinLocalAPFS(path, func(path string, flags int, _ os.FileMode) (*os.File, error) {
		return os.OpenFile(path, flags|unix.O_NOFOLLOW_ANY, 0)
	})
	if err != nil {
		return nil, err
	}
	id, ok := info.Sys().(*syscall.Stat_t)
	if !ok || id.Nlink != 1 || info.Size() < 0 || info.Size() > limit {
		_ = f.Close()
		return nil, errConfigFileUnsupported
	}
	data, err := readDarwinChapterBytes(qualifiedRead{ctx: ctx, ReadCloser: f}, info.Size())
	if canceled := ctx.Err(); canceled != nil {
		return nil, canceled
	}
	return data, err
}

type qualifiedRead struct {
	ctx context.Context
	io.ReadCloser
}

func (r qualifiedRead) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.ReadCloser.Read(p)
}
