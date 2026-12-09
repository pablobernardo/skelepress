//go:build !ios

package config

import (
	"bufio"
	"errors"
	"io"
	"os"
	"syscall"
	"unicode/utf8"
)

// MNT_LOCAL from Darwin's <sys/mount.h>; not exported by syscall.
const darwinLocalMount = 0x00001000

var (
	errConfigFileUnavailable = errors.New("config_file_unavailable")
	errConfigFileUnsupported = errors.New("config_file_unsupported")
	errConfigFileChanged     = errors.New("config_file_changed")
	errConfigFSUnsupported   = errors.New("config_filesystem_unsupported")
)

func readConfigPath(path string) ([]byte, error) {
	return readDarwinConfig(path, os.OpenFile)
}

func readDarwinConfig(path string, open func(string, int, os.FileMode) (*os.File, error)) ([]byte, error) {
	before, err := os.Stat(path)
	if err != nil {
		return nil, errConfigFileUnavailable
	}
	if !before.Mode().IsRegular() {
		return nil, errConfigFileUnsupported
	}
	if err := checkDarwinConfigFS(func(stat *syscall.Statfs_t) error { return syscall.Statfs(path, stat) }); err != nil {
		return nil, err
	}

	// Preflight is not atomic; these flags mitigate FIFO and terminal hazards,
	// but cannot prevent all open-time effects after a path replacement.
	handle, err := open(path, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOCTTY, 0)
	if err != nil {
		return nil, errConfigFileUnavailable
	}
	reject := func(err error) ([]byte, error) {
		_ = handle.Close()
		return nil, err
	}
	opened, err := handle.Stat()
	if err != nil {
		return reject(errConfigFileUnavailable)
	}
	if !opened.Mode().IsRegular() {
		return reject(errConfigFileUnsupported)
	}
	if !os.SameFile(before, opened) {
		return reject(errConfigFileChanged)
	}
	if err := checkDarwinConfigFS(func(stat *syscall.Statfs_t) error { return syscall.Fstatfs(int(handle.Fd()), stat) }); err != nil {
		return reject(err)
	}
	return readConfigBytes(handle, opened.Size())
}

// Read only the same regular resource that passed preflight. Stream the UTF-8
// check without retaining the stylesheet or changing the configuration size cap.
func readableUTF8Stylesheet(path string) bool {
	before, err := os.Stat(path)
	if err != nil || !before.Mode().IsRegular() {
		return false
	}
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOCTTY, 0)
	if err != nil {
		return false
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(before, opened) {
		return false
	}
	reader := bufio.NewReader(file)
	for {
		r, size, err := reader.ReadRune()
		if err != nil {
			return err == io.EOF
		}
		if r == utf8.RuneError && size == 1 {
			return false
		}
	}
}

func checkDarwinConfigFS(query func(*syscall.Statfs_t) error) error {
	var stat syscall.Statfs_t
	if err := query(&stat); err != nil {
		return errConfigFileUnavailable
	}
	if stat.Flags&darwinLocalMount == 0 || stat.Fstypename != [16]int8{'a', 'p', 'f', 's'} {
		return errConfigFSUnsupported
	}
	return nil
}
