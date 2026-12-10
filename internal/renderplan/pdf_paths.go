package renderplan

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const pdfPathLimit = 4096

func pdfChild(base, name string) string {
	if base == "" {
		return name
	}
	return strings.TrimSuffix(base, "/") + "/" + name
}

// Like pathlib.Path construction, remove empty and dot components, but
// retain '..': both the spelling and its later filesystem traversal matter.
func joinPDFPath(base, name string) (string, error) {
	if !path.IsAbs(name) {
		name = pdfChild(base, name)
	}
	if len(name) > pdfPathLimit || strings.ContainsRune(name, 0) || strings.HasPrefix(name, "//") {
		return "", errors.New("pdf_unsupported_path")
	}
	parts := strings.FieldsFunc(name, func(r rune) bool { return r == '/' })
	kept := parts[:0]
	for _, part := range parts {
		if part != "." {
			kept = append(kept, part)
		}
	}
	joined := strings.Join(kept, "/")
	if path.IsAbs(name) {
		return "/" + joined, nil
	}
	if joined == "" {
		return ".", nil
	}
	return joined, nil
}

// resolvePDFPath takes a physical absolute base and follows visible symlinks
// before processing later '..'. Missing components may be retained or canceled
// without creating directories. Dangling links and other failed probes are out
// of scope; treating them as ordinary missing components could change the path.
func resolvePDFPath(base, name string) (string, error) {
	name, err := joinPDFPath("", name)
	if err != nil {
		return "", err
	}
	if path.IsAbs(name) {
		base = "/"
	}
	for _, part := range strings.Split(name, "/") {
		switch part {
		case "", ".":
			continue
		case "..":
			base = path.Dir(base)
			continue
		}
		next := pdfChild(base, part)
		if len(next) > pdfPathLimit {
			return "", errors.New("pdf_unsupported_path")
		}
		info, err := os.Lstat(next)
		if err != nil && !os.IsNotExist(err) {
			return "", errors.New("pdf_path_resolution_failed")
		}
		if err == nil && info.Mode()&os.ModeSymlink != 0 {
			next, err = filepath.EvalSymlinks(next)
			if err != nil || len(next) > pdfPathLimit {
				return "", errors.New("pdf_path_resolution_failed")
			}
		}
		base = next
	}
	return base, nil
}

// Absolute resource/filter arguments keep their declaration spelling, unlike
// relative arguments which 3.x resolves against the physical project base.
func pdfArgumentPath(base, name string) (string, error) {
	if path.IsAbs(name) {
		return joinPDFPath("", name)
	}
	return resolvePDFPath(base, name)
}
