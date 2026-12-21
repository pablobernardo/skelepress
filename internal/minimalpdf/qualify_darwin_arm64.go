//go:build !ios

package minimalpdf

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pablobernardo/skelepress/internal/config"
	"github.com/pablobernardo/skelepress/internal/payloadidentity"
)

var errRetire = errors.New("consumer state unknown: retire workspace intact")

// The maintainer supplies an exclusive, quiescent private copy, never a project
// directory. Do not borrow existing scratch space or replace an existing output.
func fresh(base string) bool {
	if !filepath.IsAbs(base) || filepath.Clean(base) != base || strings.ContainsAny(base, ":\r\n") {
		return false
	}
	dir, err := os.Open(base)
	if err != nil {
		return false
	}
	defer dir.Close()
	if !payloadidentity.PrivateWorkspaceDir(int(dir.Fd()), base) {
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
	if !fresh(base) {
		return false, errors.New("workspace: expected a fresh private physical directory with minimal.yaml and chapters")
	}
	// Pin configuration before resolving any configured paths. The controlled
	// chapters can vary for negative TeX qualification.
	data, err := config.ReadQualifiedChapter(filepath.Join(base, "minimal.yaml"))
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != "17646583dda048ce7eaa5a67310fd0bd3c206dd6f1caa91a440f70b6a6986aff" {
		return false, errors.New("config: expected the approved minimal.yaml")
	}
	for _, tool := range [][2]string{{pandoc, "pandoc"}, {engine, "xelatex"}} {
		if err := selected(tool[0], tool[1]); err != nil {
			return false, err
		}
	}
	j := job{base: base, pandoc: pandoc, engine: engine, run: supervised}
	pin, err := hex.DecodeString(digest)
	if err != nil || len(pin) != len(j.pin) || !filepath.IsAbs(archive) {
		return false, errors.New("payload: expected absolute archive and trusted SHA-256")
	}
	copy(j.pin[:], pin)
	j.archive, err = os.ReadFile(archive)
	if err != nil || sha256.Sum256(j.archive) != j.pin {
		return false, errors.New("payload: unreadable archive or digest mismatch")
	}
	for _, sub := range []string{"toolkit", "toolkit/templates", "toolkit/filters", "scratch"} {
		if err := os.Mkdir(filepath.Join(base, sub), 0700); err != nil {
			return false, errors.New("workspace: cannot provision; discard unused workspace")
		}
	}
	result, err := j.render(ctx)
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
		return false, errors.New("qualification: input, resource, cleanup or publication check failed; no publication")
	}
	return result.cleanupWarning != nil, nil
}
