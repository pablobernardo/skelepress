//go:build !ios

package config

import (
	"bufio"
	"errors"
	"io"
	"os"
	"runtime"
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
	handle, opened, err := openDarwinLocalAPFS(path, open)
	if err != nil {
		return nil, err
	}
	return readConfigBytes(handle, opened.Size())
}

var errChapterReadFailed = errors.New("pdf_chapter_read_failed")

// ReadQualifiedChapter returns raw bytes from an admitted local APFS regular file
// on macOS ARM64. The path expression is passed through to native traversal.
func ReadQualifiedChapter(path string) ([]byte, error) {
	if runtime.GOARCH != "arm64" {
		return nil, errors.New("pdf_chapter_platform_unsupported")
	}
	handle, opened, err := openDarwinLocalAPFS(path, os.OpenFile)
	if err != nil {
		return nil, errChapterReadFailed
	}
	return readDarwinChapterBytes(handle, opened.Size())
}

func readDarwinChapterBytes(handle io.ReadCloser, size int64) ([]byte, error) {
	// Bound reads to the descriptor's observed size, but allocate as bytes
	// arrive rather than trusting that size. This is not a content snapshot.
	bounded := &io.LimitedReader{R: handle, N: size}
	data, err := io.ReadAll(bounded)
	if closeErr := handle.Close(); err != nil || bounded.N != 0 || closeErr != nil {
		return nil, errChapterReadFailed
	}
	return data, nil
}

func openDarwinLocalAPFS(path string, open func(string, int, os.FileMode) (*os.File, error)) (*os.File, os.FileInfo, error) {
	before, err := os.Stat(path)
	if err != nil {
		return nil, nil, errConfigFileUnavailable
	}
	if !before.Mode().IsRegular() {
		return nil, nil, errConfigFileUnsupported
	}
	if err := checkDarwinConfigFS(func(stat *syscall.Statfs_t) error { return syscall.Statfs(path, stat) }); err != nil {
		return nil, nil, err
	}

	// Preflight is not atomic; these flags mitigate FIFO and terminal hazards,
	// but cannot prevent all open-time effects after a path replacement.
	handle, err := open(path, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOCTTY, 0)
	if err != nil {
		return nil, nil, errConfigFileUnavailable
	}
	reject := func(err error) (*os.File, os.FileInfo, error) {
		_ = handle.Close()
		return nil, nil, err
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
	return handle, opened, nil
}

// Admit each path and descriptor before reading; aliases to an already checked
// file reuse the result only while its observed metadata still matches.
func (budget *stylesheetReadBudget) readableUTF8Stylesheet(path string) bool {
	before, err := os.Stat(path)
	if err != nil || !before.Mode().IsRegular() {
		return false
	}
	if err := checkDarwinConfigFS(func(stat *syscall.Statfs_t) error { return syscall.Statfs(path, stat) }); err != nil {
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
	if err := checkDarwinConfigFS(func(stat *syscall.Statfs_t) error { return syscall.Fstatfs(int(file.Fd()), stat) }); err != nil {
		return false
	}
	stat, ok := opened.Sys().(*syscall.Stat_t)
	if !ok {
		return false
	}
	id := stylesheetIdentity{device: uint64(stat.Dev), inode: stat.Ino}
	if previous, ok := budget.checked[id]; ok {
		return sameStylesheetSnapshot(previous, opened)
	}
	size := opened.Size()
	if size < 0 || size > maxStylesheetBytes || size > budget.remaining || !readUTF8StylesheetSnapshot(file, opened) {
		return false
	}
	budget.remaining -= size
	if budget.checked == nil {
		budget.checked = make(map[stylesheetIdentity]os.FileInfo)
	}
	budget.checked[id] = opened
	return true
}

// Do not follow a growing file past the length observed on its descriptor.
// A short read or detected metadata change invalidates this bounded read.
func readUTF8StylesheetSnapshot(file *os.File, opened os.FileInfo) bool {
	bounded := &io.LimitedReader{R: file, N: opened.Size()}
	reader := bufio.NewReader(bounded)
	for {
		r, size, err := reader.ReadRune()
		if err == io.EOF {
			break
		}
		if err != nil || r == utf8.RuneError && size == 1 {
			return false
		}
	}
	if bounded.N != 0 {
		return false
	}
	after, err := file.Stat()
	return err == nil && sameStylesheetSnapshot(opened, after)
}

func sameStylesheetSnapshot(before, after os.FileInfo) bool {
	a, aOK := before.Sys().(*syscall.Stat_t)
	b, bOK := after.Sys().(*syscall.Stat_t)
	return aOK && bOK && os.SameFile(before, after) && before.Size() == after.Size() &&
		before.ModTime().Equal(after.ModTime()) && a.Ctimespec == b.Ctimespec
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
