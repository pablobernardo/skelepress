// Package payloadidentity inspects the bounded, single-gzip tar profile used by
// release packages and qualifies controlled minimal PDF toolkit resources.
// Digest agreement identifies bytes, not their publisher or an installed instance.
package payloadidentity

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxCompressedBytes = 2 << 20
	maxExpandedBytes   = 4 << 20 // includes headers, member and end padding
	maxEntryBytes      = 512 << 10
	maxEntries         = 512
	block              = 512
	versionName        = "VERSION"
	helperName         = "scripts/runtime/prepare-emojis.py"
)

var (
	invalid  = errors.New("payload_invalid")
	limit    = errors.New("payload_limit")
	mismatch = errors.New("payload_digest_mismatch")
)

// Identity is meaningful only on success. A false EmojiHelper then denotes
// verified absence, not an unavailable or uninspected toolkit.
type Identity struct {
	Digest      [sha256.Size]byte
	Version     string
	EmojiHelper bool
}

// Inspect validates the whole archive against an independently trusted digest.
// On every error it returns a zero Identity and a content-free diagnostic. It
// does not extract members or resolve any paths on the host.
func Inspect(archive []byte, expected [sha256.Size]byte) (Identity, error) {
	return inspect(archive, expected, nil)
}

// collect, when supplied, observes validated regular members in memory only.
// Its caller must discard everything collected if inspection later fails.
func inspect(archive []byte, expected [sha256.Size]byte, collect func(string, []byte)) (Identity, error) {
	if len(archive) > maxCompressedBytes {
		return Identity{}, limit
	}
	sum := sha256.Sum256(archive)
	if sum != expected {
		return Identity{}, mismatch
	}
	if len(archive) < 10 || archive[3]&0xe0 != 0 { // reserved gzip flags
		return Identity{}, invalid
	}
	input := bytes.NewReader(archive)
	gz, err := gzip.NewReader(input)
	if err != nil {
		return Identity{}, invalid
	}
	defer gz.Close()
	if !validExtra(gz.Extra) {
		return Identity{}, invalid
	}
	gz.Multistream(false)
	raw, err := io.ReadAll(io.LimitReader(gz, maxExpandedBytes+1))
	if len(raw) > maxExpandedBytes {
		return Identity{}, limit
	}
	if err != nil || input.Len() != 0 || len(raw)%block != 0 {
		return Identity{}, invalid
	}
	return inspectTar(raw, sum, collect)
}

// gzip.Reader validates the outer length but exposes opaque Extra bytes.
// Each RFC 1952 subfield has a two-byte ID and little-endian data length.
func validExtra(extra []byte) bool {
	for len(extra) != 0 {
		if len(extra) < 4 {
			return false
		}
		end := 4 + int(binary.LittleEndian.Uint16(extra[2:4]))
		if end > len(extra) {
			return false
		}
		extra = extra[end:]
	}
	return true
}

func inspectTar(raw []byte, sum [sha256.Size]byte, collect func(string, []byte)) (Identity, error) {
	// Inspect physical records, not only logical Next results: tar.Reader skips
	// extension records and accepts a missing end marker at a header boundary.
	names := make(map[string]entry)
	result := Identity{Digest: sum}
	hasVersion := false
	for count := 0; len(raw) >= block; count++ {
		header := raw[:block]
		if allZero(header) {
			if len(raw) < 2*block || !allZero(raw) || !hasVersion {
				return Identity{}, invalid
			}
			return result, nil
		}
		if count >= maxEntries {
			return Identity{}, limit
		}
		h, err := packageHeader(header)
		if err != nil {
			return Identity{}, err
		}
		size := int(h.Size)
		padded := (size + block - 1) / block * block
		raw = raw[block:]
		if padded > len(raw) || !allZero(raw[size:padded]) {
			return Identity{}, invalid
		}
		data := raw[:size]
		raw = raw[padded:]
		name := h.Name
		dir := h.Typeflag == tar.TypeDir
		if dir {
			name = strings.TrimSuffix(name, "/")
		}
		if !record(names, name, dir) {
			return Identity{}, invalid
		}
		switch name {
		case versionName:
			if !utf8.Valid(data) {
				return Identity{}, invalid
			}
			s := strings.ReplaceAll(string(data), "\r\n", "\n")
			result.Version = strings.TrimFunc(strings.ReplaceAll(s, "\r", "\n"), func(r rune) bool { return unicode.IsSpace(r) || r >= 0x1c && r <= 0x1f })
			hasVersion = true
		case helperName:
			result.EmojiHelper = true
		}
		if collect != nil && !dir {
			collect(name, data[:len(data):len(data)])
		}
	}
	return Identity{}, invalid
}

func packageHeader(header []byte) (*tar.Header, error) {
	kind := header[156]
	if kind != tar.TypeReg && kind != tar.TypeDir {
		return nil, invalid
	}
	if !packageFields(header) {
		return nil, invalid
	}
	h, err := tar.NewReader(bytes.NewReader(header)).Next()
	if err != nil || (h.Format != tar.FormatGNU && h.Format != tar.FormatUSTAR) || h.Linkname != "" {
		return nil, invalid
	}
	// The writer uses the short name field; reject extended/hidden names, not
	// just the prefix before a NUL that a permissive tar reader would expose.
	if !bytes.Equal(bytes.TrimRight(header[:100], "\x00"), []byte(h.Name)) || !allZero(header[157:257]) || !allZero(header[345:]) {
		return nil, invalid
	}
	if h.Size > maxEntryBytes {
		return nil, limit
	}
	if h.Size < 0 || kind == tar.TypeDir && h.Size != 0 {
		return nil, invalid
	}
	return h, nil
}

// Restrict numeric fields to the packager's octal encoding. archive/tar
// also permits binary numbers and ignores suffixes after a NUL in octal.
func packageFields(h []byte) bool {
	// Mode, uid, gid, size, mtime and checksum must all encode a value.
	for _, field := range [][]byte{h[100:108], h[108:116], h[116:124], h[124:136], h[136:148], h[148:156]} {
		if !terminatedOctal(field) {
			return false
		}
	}
	// The packager may leave unused device fields NUL-filled.
	for _, field := range [][]byte{h[329:337], h[337:345]} {
		if !allZero(field) && !terminatedOctal(field) {
			return false
		}
	}
	// A full-width owner name is valid; after a NUL only padding is valid.
	for _, field := range [][]byte{h[265:297], h[297:329]} {
		if i := bytes.IndexByte(field, 0); i >= 0 && !allZero(field[i:]) {
			return false
		}
	}
	magic := string(h[257:265])
	return magic == "ustar  \x00" || magic == "ustar\x0000"
}

func terminatedOctal(field []byte) bool {
	digits := bytes.TrimRight(field, "\x00 ")
	if len(digits) == 0 || len(digits) == len(field) {
		return false
	}
	for _, c := range digits {
		if c < '0' || c > '7' {
			return false
		}
	}
	return true
}

func allZero(b []byte) bool { return len(bytes.Trim(b, "\x00")) == 0 }

type entry struct {
	spelling      string
	dir, explicit bool
}

// Track implicit parents as well as explicit entries, so conflicts are
// rejected in either order. The payload uses portable ASCII components.
func record(names map[string]entry, name string, dir bool) bool {
	parts := strings.Split(name, "/")
	prefix := ""
	for i, part := range parts {
		if !portable(part) {
			return false
		}
		if i > 0 {
			prefix += "/"
		}
		prefix += part
		leaf := i == len(parts)-1
		isDir := !leaf || dir
		key := strings.ToLower(prefix)
		// These two resource names have a single exact spelling and file type.
		if (key == "version" && (prefix != versionName || isDir)) || (key == helperName && (prefix != helperName || isDir)) {
			return false
		}
		old, ok := names[key]
		if ok && (old.spelling != prefix || old.dir != isDir || leaf && old.explicit) {
			return false
		}
		names[key] = entry{prefix, isDir, leaf || old.explicit}
	}
	return true
}
func portable(s string) bool {
	if s == "" || strings.HasSuffix(s, ".") {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.') {
			return false
		}
	}
	stem, _, _ := strings.Cut(strings.ToUpper(s), ".")
	switch stem {
	case "CON", "PRN", "AUX", "NUL":
		return false
	}
	return !(len(stem) == 4 && (strings.HasPrefix(stem, "COM") || strings.HasPrefix(stem, "LPT")) && stem[3] >= '1' && stem[3] <= '9')
}
