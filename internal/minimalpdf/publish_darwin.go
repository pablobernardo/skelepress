//go:build arm64 && !ios

package minimalpdf

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/pablobernardo/skelepress/internal/payloadidentity"

	"golang.org/x/sys/unix"
)

const (
	publishMarkdown   = "report-recorded.md"
	publishPDF        = "report-recorded.pdf"
	publicationMarker = ".skelepress"
	publishDirFlags   = unix.O_RDONLY | unix.O_DIRECTORY | unix.O_CLOEXEC | unix.O_NOFOLLOW_ANY
)

// publish requires an isolated, caller-owned fixture and quiescent renderers.
// A directory rename commits the already-verified pair; it is not a guard
// against concurrent changes by the caller or another process with its UID.
// On exchange, the caller owns cleanup of the previous pair now at stage.
func publish(stage, output string, markdown []byte) error {
	return publishPair(context.Background(), stage, output, markdown, fixturePair, true, false)
}

type pairNames struct{ markdown, pdf string }

var fixturePair = pairNames{markdown: publishMarkdown, pdf: publishPDF}

func publishPair(ctx context.Context, stage, output string, markdown []byte, names pairNames, replace, identify bool) error {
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
	if err := checkPublishPair(staged, stage, root.Dev, uid, names, false); err != nil {
		return fmt.Errorf("verify staged publication: %w", err)
	}

	md, err := unix.Openat(stageFD, names.markdown, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return fmt.Errorf("open staged Markdown: %w", err)
	}
	file := os.NewFile(uintptr(md), names.markdown)
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, int64(len(markdown))+1))
	if err != nil {
		return fmt.Errorf("read staged Markdown: %w", err)
	}
	if !bytes.Equal(data, markdown) {
		return fmt.Errorf("staged Markdown does not match the assembled document")
	}

	if err := verifyPDF(stageFD, names.pdf); err != nil {
		return err
	}
	flag := uint32(unix.RENAME_EXCL)
	if replace {
		outputFD, err := unix.Openat(fd, outputName, publishDirFlags, 0)
		switch err {
		case nil:
			previous := os.NewFile(uintptr(outputFD), output)
			defer previous.Close()
			if err := checkPublishPair(previous, output, root.Dev, uid, names, false); err != nil {
				return fmt.Errorf("verify previous publication: %w", err)
			}
			flag = unix.RENAME_SWAP
		case unix.ENOENT:
			// RENAME_EXCL refuses publication if an output has appeared.
		default:
			return fmt.Errorf("open previous publication: %w", err)
		}
	} else if identify {
		if err := markPublication(staged, root.Dev, uid, names); err != nil {
			return fmt.Errorf("verify publication identity: %w", err)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := unix.RenameatxNp(fd, stageName, fd, outputName, flag|unix.RENAME_NOFOLLOW_ANY); err != nil {
		if identify && errors.Is(err, os.ErrExist) {
			return ErrDestination
		}
		return fmt.Errorf("commit publication: %w", err)
	}
	return nil
}

func checkPublishPair(dir *os.File, path string, dev int32, uid uint32, pair pairNames, marked bool) error {
	fd := int(dir.Fd())
	var id unix.Stat_t
	if err := unix.Fstat(fd, &id); err != nil {
		return err
	}
	if id.Dev != dev || !payloadidentity.PrivateWorkspaceDir(fd, path) {
		return fmt.Errorf("publication directory must be private, caller-owned, physical, and on the parent volume")
	}
	// Use directory entries rather than lookups alone: APFS may fold case.
	want := []string{pair.markdown, pair.pdf}
	if marked {
		want = append([]string{publicationMarker}, want...)
	}
	names, err := dir.Readdirnames(len(want) + 1)
	if err != nil && err != io.EOF {
		return err
	}
	slices.Sort(names)
	if !slices.Equal(names, want) {
		if marked {
			return errors.New("publication directory must contain exactly the marker and result pair")
		}
		return fmt.Errorf("publication directory must contain exactly the Markdown and PDF pair")
	}
	for _, name := range names {
		var leaf unix.Stat_t
		if err := unix.Fstatat(fd, name, &leaf, unix.AT_SYMLINK_NOFOLLOW); err != nil {
			return err
		}
		if !publicationArtifact(leaf, dev, uid) {
			return fmt.Errorf("publication artifact %s must be a caller-owned regular file without aliases", name)
		}
		if name == pair.pdf && leaf.Size == 0 {
			return fmt.Errorf("publication PDF is empty")
		}
	}
	return nil
}

func publicationArtifact(id unix.Stat_t, dev int32, uid uint32) bool {
	return id.Dev == dev && id.Uid == uid && id.Mode&unix.S_IFMT == unix.S_IFREG && id.Nlink == 1
}

func markPublication(stage *os.File, dev int32, uid uint32, names pairNames) error {
	fd := int(stage.Fd())
	expected, err := publicationIdentity(fd, dev, uid, names)
	if err != nil {
		return err
	}
	markerFD, err := unix.Openat(fd, publicationMarker, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0600)
	if err != nil {
		return err
	}
	marker := os.NewFile(uintptr(markerFD), publicationMarker)
	_, err = marker.Write(expected)
	if err := errors.Join(err, marker.Close()); err != nil {
		return err
	}
	return verifyPublicationIdentity(stage, dev, uid, names, expected)
}

func verifyPublicationIdentity(stage *os.File, dev int32, uid uint32, names pairNames, expected []byte) error {
	// Use a fresh directory cursor to enumerate the final entries on the same stage.
	fd, err := unix.Openat(int(stage.Fd()), ".", publishDirFlags, 0)
	if err != nil {
		return err
	}
	dir := os.NewFile(uintptr(fd), stage.Name())
	defer dir.Close()
	if err := checkPublishPair(dir, stage.Name(), dev, uid, names, true); err != nil {
		return err
	}
	marker, id, err := openIdentityArtifact(fd, publicationMarker, dev, uid)
	if err != nil {
		return err
	}
	defer marker.Close()
	if id.Mode != unix.S_IFREG|0600 || id.Size != int64(len(expected)) {
		return errors.New("unexpected publication marker metadata")
	}
	data, err := io.ReadAll(io.LimitReader(marker, int64(len(expected))+1))
	if err != nil {
		return err
	}
	actual, err := publicationIdentity(fd, dev, uid, names)
	if err != nil {
		return err
	}
	if !bytes.Equal(data, expected) || !bytes.Equal(data, actual) {
		return errors.New("publication marker does not match the staged results")
	}
	return nil
}

func publicationIdentity(fd int, dev int32, uid uint32, names pairNames) ([]byte, error) {
	stem, ok := strings.CutSuffix(names.markdown, ".md")
	if !ok || !projectStem.MatchString(stem) || names.pdf != stem+".pdf" {
		return nil, errors.New("invalid publication result names")
	}
	identity := struct {
		Version int               `json:"version"`
		Files   map[string]string `json:"files"`
	}{Version: 1, Files: make(map[string]string, 2)}
	for _, name := range []string{names.markdown, names.pdf} {
		file, _, err := openIdentityArtifact(fd, name, dev, uid)
		if err != nil {
			return nil, err
		}
		digest := sha256.New()
		_, err = io.Copy(digest, file)
		if err := errors.Join(err, file.Close()); err != nil {
			return nil, err
		}
		identity.Files[name] = hex.EncodeToString(digest.Sum(nil))
	}
	data, err := json.Marshal(identity)
	return append(data, '\n'), err
}

func openIdentityArtifact(dir int, name string, dev int32, uid uint32) (*os.File, unix.Stat_t, error) {
	var id unix.Stat_t
	fd, err := unix.Openat(dir, name, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_NOCTTY, 0)
	if err != nil {
		return nil, id, err
	}
	if err := unix.Fstat(fd, &id); err != nil || !publicationArtifact(id, dev, uid) {
		unix.Close(fd)
		return nil, id, errors.New("invalid publication artifact descriptor")
	}
	return os.NewFile(uintptr(fd), name), id, nil
}

// Check framing from our trusted renderer without loading the PDF into memory.
func verifyPDF(dir int, pdf string) error {
	fd, err := unix.Openat(dir, pdf, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(fd), pdf)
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
