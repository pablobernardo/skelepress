//go:build !ios

package minimalpdf

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/pablobernardo/skelepress/internal/config"
	"github.com/pablobernardo/skelepress/internal/payloadidentity"
	"golang.org/x/sys/unix"
)

var errRetire = errors.New("consumer state unknown: retire workspace intact")

// Match payloadidentity's compressed input budget before reading the archive.
const maxArchiveBytes = 2 << 20

var errQualification = errors.New("qualification: input, resource, cleanup or publication check failed; no publication")

// The maintainer supplies an exclusive, quiescent private copy, never a project
// directory. Do not borrow existing scratch space or replace an existing output.
func fresh(base string) bool {
	if !privateDirectory(base) {
		return false
	}
	entries, err := os.ReadDir(base)
	if err != nil || len(entries) != 2 || entries[0].Name() != "chapters" || !entries[0].IsDir() || entries[1].Name() != "minimal.yaml" || !entries[1].Type().IsRegular() {
		return false
	}
	files, err := os.ReadDir(filepath.Join(base, "chapters"))
	return err == nil && len(files) == 2 && files[0].Name() == "chapter-10.md" && files[1].Name() == "chapter-2.md" && files[0].Type().IsRegular() && files[1].Type().IsRegular()
}

// Qualify executes only the approved minimal profile. A true return indicates
// a committed pair with a cleanup warning, never a request to render again.
func Qualify(ctx context.Context, base, archive, digest, pandoc, engine string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if !fresh(base) {
		return false, errors.New("workspace: expected a fresh private physical directory with minimal.yaml and chapters")
	}
	// Pin configuration before resolving any configured paths. The controlled
	// chapters can vary for negative TeX qualification.
	data, err := config.ReadBoundedQualifiedFile(ctx, filepath.Join(base, "minimal.yaml"), maxChapterBytes)
	if canceled := ctx.Err(); canceled != nil {
		return false, canceled
	}
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != "17646583dda048ce7eaa5a67310fd0bd3c206dd6f1caa91a440f70b6a6986aff" {
		return false, errors.New("config: expected the approved minimal.yaml")
	}
	j := job{base: base, pandoc: pandoc, engine: engine, run: supervised}
	if err := j.admit(ctx, archive, digest, true); err != nil {
		return false, err
	}
	result, err := j.render(ctx)
	return qualificationResult(ctx, result, err)
}

// QualifyProject renders a controlled local project using an empty private
// execution directory and a separate, nonexistent publication destination.
// A retirement error applies to both workspace and any sibling staging.
func QualifyProject(ctx context.Context, selected, base, destination, archive, digest, pandoc, engine string) (pdf, markdown string, err error) {
	if err := ctx.Err(); err != nil {
		return "", "", err
	}
	if !privateDirectory(base) || !emptyDirectory(base) {
		return "", "", errors.New("workspace: expected an empty private physical directory")
	}
	parent := filepath.Dir(destination)
	if !physicalAbsolute(destination) || !separatePublicationParent(base, parent) {
		return "", "", errors.New("publication: expected a new destination in a private physical directory")
	}
	if _, err := os.Lstat(destination); !os.IsNotExist(err) {
		return "", "", errors.New("publication: expected a new destination in a private physical directory")
	}
	p := projectPDF{selected: selected}
	root := filepath.Join(base, "toolkit")
	plan, data, err := p.load(ctx, root)
	if err != nil {
		_, err = qualificationResult(ctx, publication{}, err)
		return "", "", err
	}
	args, err := p.pandoc(plan, root, filepath.Join(base, "scratch"), engine)
	if err != nil {
		return "", "", errQualification
	}
	j := job{base: base, pandoc: pandoc, engine: engine, destination: destination, run: supervised}
	if err := j.admit(ctx, archive, digest, false); err != nil {
		return "", "", err
	}
	result, err := j.execute(ctx, plan, data, &args)
	if errors.Is(err, errRetire) {
		return "", "", errors.New("consumer state unknown: retire workspace and publication staging intact")
	}
	if _, err = qualificationResult(ctx, result, err); err != nil {
		return "", "", err
	}
	return args.stem + ".pdf", args.stem + ".md", nil
}

func separatePublicationParent(base, parent string) bool {
	if parent == base || strings.HasPrefix(parent, base+"/") || !privateDirectory(parent) {
		return false
	}
	workspace, workspaceErr := os.Stat(base)
	publication, publicationErr := os.Stat(parent)
	return workspaceErr == nil && publicationErr == nil && !os.SameFile(workspace, publication)
}

func privateDirectory(path string) bool {
	if !physicalAbsolute(path) {
		return false
	}
	fd, err := unix.Open(path, publishDirFlags, 0)
	if err != nil {
		return false
	}
	defer unix.Close(fd)
	return payloadidentity.PrivateWorkspaceDir(fd, path)
}

func emptyDirectory(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	names, err := f.Readdirnames(1)
	return len(names) == 0 && errors.Is(err, io.EOF)
}

func (j *job) admit(ctx context.Context, archive, digest string, legacyArchive bool) error {
	if _, err := j.toolSpec(); err != nil {
		return err
	}
	pin, err := hex.DecodeString(digest)
	if err != nil || len(pin) != len(j.pin) || !filepath.IsAbs(archive) || !legacyArchive && !physicalAbsolute(archive) {
		return errors.New("payload: expected absolute archive and trusted SHA-256")
	}
	if legacyArchive {
		// Preserve native traversal of the supplied parent. Resolving the
		// leaf would defeat the qualified read's no-follow requirement.
		last := strings.LastIndexByte(archive, '/')
		leaf := archive[last+1:]
		parent, err := filepath.EvalSymlinks(archive[:last+1])
		if canceled := ctx.Err(); canceled != nil {
			return canceled
		}
		if err != nil || leaf == "" || leaf == "." || leaf == ".." {
			return errors.New("payload: unreadable archive or digest mismatch")
		}
		archive = filepath.Join(parent, leaf)
	}
	archiveSpelling := archive
	if legacyArchive {
		// Only validate the spelling without colons; qualify and read the actual path below.
		archiveSpelling = strings.ReplaceAll(archive, ":", "_")
	}
	if !physicalAbsolute(archiveSpelling) || !config.QualifiedDirectory(filepath.Dir(archive)) {
		return errors.New("payload: unreadable archive or digest mismatch")
	}
	copy(j.pin[:], pin)
	j.archive, err = config.ReadBoundedQualifiedFile(ctx, archive, maxArchiveBytes)
	if canceled := ctx.Err(); canceled != nil {
		return canceled
	}
	if err != nil || sha256.Sum256(j.archive) != j.pin {
		return errors.New("payload: unreadable archive or digest mismatch")
	}
	for _, sub := range []string{"toolkit", "toolkit/templates", "toolkit/filters", "scratch"} {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := os.Mkdir(filepath.Join(j.base, sub), 0700); err != nil {
			return errors.New("workspace: cannot provision; discard unused workspace")
		}
	}
	return nil
}

func qualificationResult(ctx context.Context, result publication, err error) (bool, error) {
	if err != nil {
		if errors.Is(err, errRetire) {
			return false, errRetire
		}
		var failure *ToolError
		if errors.As(err, &failure) {
			return false, failure
		}
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		return false, errQualification
	}
	return result.cleanupWarning != nil, nil
}
