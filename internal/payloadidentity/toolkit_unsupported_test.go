//go:build !darwin || !arm64 || ios

package payloadidentity

import (
	"archive/tar"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestToolkitUnsupported(t *testing.T) {
	rootPath := t.TempDir()
	for _, name := range []string{"templates", "filters"} {
		if err := os.Mkdir(filepath.Join(rootPath, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	data := compressed(t, plain(t, version,
		member{"templates/default.tex", tar.TypeReg, "template"},
		member{"filters/inline-code-breaks.lua", tar.TypeReg, "inline"},
		member{"filters/heading-page-break.lua", tar.TypeReg, "heading"},
	))
	view, release, err := QualifyToolkitResources(rootPath, data, sha256.Sum256(data))
	root, rootErr := view.Root()
	if !errors.Is(err, errToolkitUnsupported) || release != nil || root != "" || !errors.Is(rootErr, errToolkitExpired) {
		t.Fatalf("unsupported: root=%q, errors=%v, %v, release=%t", root, err, rootErr, release != nil)
	}
	for dir, count := range map[string]int{".": 2, "templates": 0, "filters": 0} {
		if entries, err := os.ReadDir(filepath.Join(rootPath, dir)); err != nil || len(entries) != count {
			t.Errorf("unsupported target changed %s: %v, %v", dir, entries, err)
		}
	}
}
