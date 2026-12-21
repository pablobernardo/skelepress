//go:build arm64 && !ios

package minimalpdf

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/pablobernardo/skelepress/internal/payloadidentity"

	"golang.org/x/sys/unix"
)

const (
	publishMarkdown = "report-recorded.md"
	publishPDF      = "report-recorded.pdf"
	publishDirFlags = unix.O_RDONLY | unix.O_DIRECTORY | unix.O_CLOEXEC | unix.O_NOFOLLOW_ANY
)

// publish requires an isolated, caller-owned fixture and quiescent renderers.
// A directory rename commits the already-verified pair; it is not a guard
// against concurrent changes by the caller or another process with its UID.
// On exchange, the caller owns cleanup of the previous pair now at stage.
func publish(stage, output string, markdown []byte) error {
	parent := filepath.Dir(stage)
	if !filepath.IsAbs(stage) || filepath.Clean(stage) != stage || !filepath.IsAbs(output) ||
		filepath.Clean(output) != output || stage == output || stage == "/" || output == "/" || filepath.Dir(output) != parent {
		return fmt.Errorf("publication requires distinct absolute sibling paths")
	}

	fd, err := unix.Open(parent, publishDirFlags, 0)
	if err != nil {
		return fmt.Errorf("open publication parent: %w", err)
	}
	defer unix.Close(fd)

	uid := uint32(os.Geteuid())
	var root unix.Stat_t
	if err := unix.Fstat(fd, &root); err != nil {
		return fmt.Errorf("stat publication parent: %w", err)
	}
	if !payloadidentity.PrivateWorkspaceDir(fd, parent) {
		return fmt.Errorf("publication parent is not an unambiguous caller-owned directory")
	}

	stageName, outputName := filepath.Base(stage), filepath.Base(output)
	stageFD, err := unix.Openat(fd, stageName, publishDirFlags, 0)
	if err != nil {
		return fmt.Errorf("open staged publication: %w", err)
	}
	staged := os.NewFile(uintptr(stageFD), stage)
	defer staged.Close()
	if err := checkPublishPair(staged, stage, root.Dev, uid); err != nil {
		return fmt.Errorf("verify staged publication: %w", err)
	}

	md, err := unix.Openat(stageFD, publishMarkdown, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return fmt.Errorf("open staged Markdown: %w", err)
	}
	file := os.NewFile(uintptr(md), publishMarkdown)
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, int64(len(markdown))+1))
	if err != nil {
		return fmt.Errorf("read staged Markdown: %w", err)
	}
	if !bytes.Equal(data, markdown) {
		return fmt.Errorf("staged Markdown does not match the assembled document")
	}

	if err := verifyPDF(stageFD); err != nil {
		return err
	}
	flag := uint32(unix.RENAME_EXCL)
	outputFD, err := unix.Openat(fd, outputName, publishDirFlags, 0)
	switch err {
	case nil:
		previous := os.NewFile(uintptr(outputFD), output)
		defer previous.Close()
		if err := checkPublishPair(previous, output, root.Dev, uid); err != nil {
			return fmt.Errorf("verify previous publication: %w", err)
		}
		flag = unix.RENAME_SWAP
	case unix.ENOENT:
		// RENAME_EXCL refuses publication if an output has appeared.
	default:
		return fmt.Errorf("open previous publication: %w", err)
	}

	if err := unix.RenameatxNp(fd, stageName, fd, outputName, flag|unix.RENAME_NOFOLLOW_ANY); err != nil {
		return fmt.Errorf("commit publication: %w", err)
	}
	return nil
}

func checkPublishPair(dir *os.File, path string, dev int32, uid uint32) error {
	fd := int(dir.Fd())
	var id unix.Stat_t
	if err := unix.Fstat(fd, &id); err != nil {
		return err
	}
	if id.Dev != dev || !payloadidentity.PrivateWorkspaceDir(fd, path) {
		return fmt.Errorf("publication directory must be private, caller-owned, physical, and on the parent volume")
	}
	// Use directory entries rather than lookups alone: APFS may fold case.
	names, err := dir.Readdirnames(3)
	if err != nil && err != io.EOF {
		return err
	}
	slices.Sort(names)
	if len(names) != 2 || names[0] != publishMarkdown || names[1] != publishPDF {
		return fmt.Errorf("publication directory must contain exactly the Markdown and PDF pair")
	}
	for _, name := range names {
		var leaf unix.Stat_t
		if err := unix.Fstatat(fd, name, &leaf, unix.AT_SYMLINK_NOFOLLOW); err != nil {
			return err
		}
		if leaf.Dev != dev || leaf.Uid != uid || leaf.Mode&unix.S_IFMT != unix.S_IFREG || leaf.Nlink != 1 {
			return fmt.Errorf("publication artifact %s must be a caller-owned regular file without aliases", name)
		}
		if name == publishPDF && leaf.Size == 0 {
			return fmt.Errorf("publication PDF is empty")
		}
	}
	return nil
}

// Check framing from our trusted renderer without loading the PDF into memory.
func verifyPDF(dir int) error {
	fd, err := unix.Openat(dir, publishPDF, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(fd), publishPDF)
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	var header [5]byte
	if _, err = f.ReadAt(header[:], 0); err != nil || string(header[:]) != "%PDF-" {
		return fmt.Errorf("invalid PDF header")
	}
	tail := make([]byte, min(info.Size(), 1024))
	if _, err = f.ReadAt(tail, info.Size()-int64(len(tail))); err != nil || !bytes.Contains(tail, []byte("startxref")) || !bytes.HasSuffix(bytes.TrimSpace(tail), []byte("%%EOF")) {
		return fmt.Errorf("invalid PDF trailer")
	}
	return nil
}
