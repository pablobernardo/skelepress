package renderplan

import (
	"cmp"
	"errors"
	"io"
	"os"
	"slices"
	"strings"
	"unicode/utf8"
)

func discoverPDFChapters(dir string, natural bool, maxEntries int) ([]string, error) {
	// Keep the directory requirement at open even if the earlier stat races
	// with a replacement by a file or FIFO.
	handle, err := os.Open(strings.TrimRight(dir, "/") + "/")
	if err != nil {
		return nil, errors.New("pdf_chapters_directory_unavailable")
	}
	// File.ReadDir retains directory order; os.ReadDir would pre-sort ties.
	count := -1
	if maxEntries > 0 {
		count = maxEntries + 1
	}
	entries, readErr := handle.ReadDir(count)
	if closeErr := handle.Close(); (readErr != nil && readErr != io.EOF) || closeErr != nil {
		return nil, errors.New("pdf_chapters_directory_unavailable")
	}
	if maxEntries > 0 && len(entries) > maxEntries {
		return nil, errors.New("pdf_chapters_directory_limit")
	}
	type match struct {
		path string
		key  []string
	}
	var matches []match
	for _, entry := range entries {
		// Like pathlib.glob, match names without filtering by entry type.
		name := entry.Name()
		if !strings.HasSuffix(name, ".md") {
			continue
		}
		var key []string
		if natural {
			// Legacy Unicode case and decimal digit tables vary with the Python
			// version. ASCII is the version-stable natural ordering subset.
			if strings.IndexFunc(name, func(r rune) bool { return r >= utf8.RuneSelf }) != -1 {
				return nil, errors.New("pdf_non_ascii_natural_chapter")
			}
			key = pdfNaturalKey(strings.ToLower(name))
		} else if !utf8.ValidString(name) {
			return nil, errors.New("pdf_unsupported_path")
		}
		file, err := joinPDFPath(dir, name)
		if err != nil {
			return nil, err
		}
		matches = append(matches, match{path: file, key: key})
	}
	if len(matches) == 0 {
		return nil, errors.New("pdf_no_chapters")
	}
	slices.SortStableFunc(matches, func(a, b match) int {
		if natural {
			return comparePDFNaturalKeys(a.key, b.key)
		}
		// All matches share a directory prefix. UTF-8 byte order preserves
		// legacy code point order without case folding or normalization.
		return strings.Compare(a.path, b.path)
	})
	chapters := make([]string, len(matches))
	for i, m := range matches {
		chapters[i] = m.path
	}
	return chapters, nil
}

// Like re.split(r"(\d+)", name) for ASCII: even parts are text (possibly
// empty); odd parts are digit runs.
func pdfNaturalKey(name string) []string {
	var key []string
	start := 0
	for i := 0; i < len(name); {
		if !pdfASCIIDigit(name[i]) {
			i++
			continue
		}
		end := i + 1
		for end < len(name) && pdfASCIIDigit(name[end]) {
			end++
		}
		key = append(key, name[start:i], name[i:end])
		start, i = end, end
	}
	return append(key, name[start:])
}

func pdfASCIIDigit(c byte) bool { return c >= '0' && c <= '9' }

func comparePDFNaturalKeys(a, b []string) int {
	for i := 0; i < min(len(a), len(b)); i++ {
		if i%2 == 1 && len(a[i]) != len(b[i]) {
			return cmp.Compare(len(a[i]), len(b[i]))
		}
		if order := strings.Compare(a[i], b[i]); order != 0 {
			return order
		}
	}
	return cmp.Compare(len(a), len(b))
}
