package payloadidentity

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

type member struct {
	name string
	kind byte
	data string
}

const helper = "scripts/runtime/prepare-emojis.py"

var version = member{"VERSION", tar.TypeReg, " \x1c3.12\r\nline\rnext\u0085"}

func plain(t *testing.T, entries ...member) []byte {
	t.Helper()
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	for _, e := range entries {
		h := &tar.Header{Name: e.name, Mode: 0644, Typeflag: e.kind, Size: int64(len(e.data)), Format: tar.FormatGNU}
		if e.kind == tar.TypeLink || e.kind == tar.TypeSymlink {
			h.Linkname = "some-file"
		}
		if err := w.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if len(e.data) > 0 {
			if _, err := w.Write([]byte(e.data)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func compressed(t *testing.T, data []byte) []byte {
	t.Helper()
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	if _, err := w.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func reject(t *testing.T, data []byte, diagnostic string) {
	t.Helper()
	got, err := Inspect(data, sha256.Sum256(data))
	if got != (Identity{}) || err == nil || err.Error() != diagnostic {
		t.Fatalf("want zero identity, %s; got %#v, %v", diagnostic, got, err)
	}
}

func TestIdentity(t *testing.T) {
	for _, present := range []bool{false, true} {
		entries := []member{version, {"scripts/", tar.TypeDir, ""}}
		if present {
			entries = append(entries, member{helper, tar.TypeReg, ""})
		}
		b := compressed(t, plain(t, entries...))
		sum := sha256.Sum256(b)
		want := Identity{Digest: sum, Version: "3.12\nline\nnext", EmojiHelper: present}
		for i := 0; i < 2; i++ {
			if got, err := Inspect(b, sum); got != want || err != nil {
				t.Fatalf("got %#v, %v", got, err)
			}
		}
		sum[0] ^= 1
		if got, err := Inspect(b, sum); got != (Identity{}) || err == nil || err.Error() != "payload_digest_mismatch" {
			t.Fatalf("mismatch: %#v %v", got, err)
		}
	}
}

func TestInvalidMembers(t *testing.T) {
	r := func(n string) member { return member{n, tar.TypeReg, ""} }
	d := func(n string) member { return member{n, tar.TypeDir, ""} }
	for _, tc := range []struct {
		name    string
		entries []member
	}{
		{"missing version", []member{r(helper)}},
		{"version directory", []member{d("VERSION/")}},
		{"duplicate version", []member{version, version}},
		{"invalid UTF8", []member{{"VERSION", tar.TypeReg, "\xff"}}},
		{"helper directory", []member{version, d(helper + "/")}},
		{"helper as parent", []member{version, r(helper + "/child")}},
		{"late duplicate helper", []member{version, r(helper), r("z"), r(helper)}},
		{"duplicate unrelated", []member{version, r("z"), r("z")}},
		{"file then child", []member{version, r("a"), r("a/b")}},
		{"child then file", []member{version, r("a/b"), r("a")}},
		{"case alias", []member{version, r("Version")}},
		{"parent case alias", []member{version, r("src/x"), r("Src/y")}},
		{"absolute", []member{version, r("/z")}},
		{"parent", []member{version, r("x/../z")}},
		{"backslash", []member{version, r("x\\z")}},
		{"dot", []member{version, r("./z")}},
		{"empty component", []member{version, r("x//z")}},
		{"drive", []member{version, r("C:/z")}},
		{"directory twice", []member{version, d("a/"), d("a/")}},
		{"symlink", []member{version, {"z", tar.TypeSymlink, ""}}},
		{"hardlink", []member{version, {"z", tar.TypeLink, ""}}},
		{"fifo", []member{version, {"z", tar.TypeFifo, ""}}},
		{"device", []member{version, {"z", tar.TypeChar, ""}}},
	} {
		t.Run(tc.name, func(t *testing.T) { reject(t, compressed(t, plain(t, tc.entries...)), "payload_invalid") })
	}
}

func TestIncompleteStreams(t *testing.T) {
	raw := plain(t, version)
	full := compressed(t, raw)
	reserved := bytes.Clone(full)
	reserved[3] |= 0x80
	// A permissive numeric decoder may ignore data after the first NUL.
	badMode := bytes.Clone(raw)
	copy(badMode[100:108], "000\x00junk")
	checksumHeader(badMode)
	badCRC := bytes.Clone(full)
	badCRC[len(badCRC)-8] ^= 0x40
	badHeader := bytes.Clone(raw)
	badHeader[0] ^= 1
	badPad := bytes.Clone(raw)
	badPad[512+len(version.data)] = 1
	for _, tc := range []struct {
		name string
		data []byte
	}{
		{"reserved gzip flag", reserved},
		{"ambiguous numeric field", compressed(t, badMode)},
		{"short header", compressed(t, raw[:511])},
		{"short body", compressed(t, raw[:514])},
		{"no end", compressed(t, raw[:1024])},
		{"half end", compressed(t, raw[:1536])},
		{"partial block after end", compressed(t, append(bytes.Clone(raw), make([]byte, 511)...))},
		{"second tar", compressed(t, append(bytes.Clone(raw), raw...))},
		{"bad member checksum", compressed(t, badHeader)},
		{"member padding", compressed(t, badPad)},
		{"gzip truncated", full[:len(full)-1]},
		{"gzip checksum", badCRC},
		{"second gzip", append(bytes.Clone(full), full...)},
		{"trailing compressed bytes", append(bytes.Clone(full), 0)},
	} {
		t.Run(tc.name, func(t *testing.T) { reject(t, tc.data, "payload_invalid") })
	}
}

func checksumHeader(header []byte) {
	copy(header[148:156], "        ")
	var sum int
	for _, v := range header[:512] {
		sum += int(v)
	}
	copy(header[148:156], fmt.Sprintf("%06o\x00 ", sum))
}

func TestPackageFraming(t *testing.T) {
	for _, tc := range []struct {
		name, extra, size string
		valid             bool
	}{
		{"multiple subfields including empty", "AA\x00\x00BB\x02\x00ok", "", true},
		{"short subfield header", "A", "", false},
		{"subfield overrun", "AB\x04\x00z", "", false},
		{"trailing partial subfield", "AB\x01\x00xCD\x00", "", false},
		{"explicit size zero", "", "00000000000\x00", true},
		{"space terminated zero", "", "00000000000 ", true},
		{"missing size", "", strings.Repeat("\x00", 12), false},
		{"space only size", "", strings.Repeat(" ", 12), false},
		{"invalid octal size", "", "00000000008\x00", false},
		{"unterminated size", "", "000000000000", false},
	} {
		for _, present := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/present=%t", tc.name, present), func(t *testing.T) {
				name := "other"
				if present {
					name = helper
				}
				raw := plain(t, member{name, tar.TypeReg, ""}, version)
				if tc.size != "" {
					copy(raw[124:136], tc.size)
					checksumHeader(raw)
				}
				var b bytes.Buffer
				w := gzip.NewWriter(&b)
				w.Extra = []byte(tc.extra)
				if _, err := w.Write(raw); err != nil {
					t.Fatal(err)
				}
				if err := w.Close(); err != nil {
					t.Fatal(err)
				}
				if !tc.valid {
					reject(t, b.Bytes(), "payload_invalid")
					return
				}
				sum := sha256.Sum256(b.Bytes())
				got, err := Inspect(b.Bytes(), sum)
				if err != nil || got != (Identity{sum, "3.12\nline\nnext", present}) {
					t.Fatalf("unexpected identity: %#v, %v", got, err)
				}
			})
		}
	}
}

// Exercise a later header after VERSION, using the digest of each fixture.
func TestPackageHeaderFields(t *testing.T) {
	base := plain(t, version, member{helper, tar.TypeReg, ""})
	check := func(t *testing.T, off int, value string, valid bool) {
		t.Helper()
		raw := bytes.Clone(base)
		h := raw[len(raw)-3*512:][:512] // empty helper followed by the two end blocks
		copy(h[off:], value)
		if off != 148 {
			checksumHeader(h)
		}
		b := compressed(t, raw)
		if !valid {
			reject(t, b, "payload_invalid")
			return
		}
		sum := sha256.Sum256(b)
		if got, err := Inspect(b, sum); err != nil || got != (Identity{sum, "3.12\nline\nnext", true}) {
			t.Fatalf("unexpected result: %#v, %v", got, err)
		}
	}
	for _, f := range []struct {
		name       string
		off, width int
		unused     bool
	}{
		{"mode", 100, 8, false}, {"uid", 108, 8, false}, {"gid", 116, 8, false},
		{"size", 124, 12, false}, {"mtime", 136, 12, false}, {"checksum", 148, 8, false},
		{"devmajor", 329, 8, true}, {"devminor", 337, 8, true},
	} {
		digits := "0"
		if f.off == 148 {
			digits = string(bytes.TrimRight(base[len(base)-3*512+148:len(base)-3*512+156], "\x00 "))
		}
		padded := func(n int) string { return strings.Repeat("0", n-len(digits)) + digits }
		for _, tc := range []struct {
			name, value string
			valid       bool
		}{
			{"nul-terminated", padded(f.width-1) + "\x00", true},
			{"space-terminated", padded(f.width-1) + " ", true},
			{"unterminated", padded(f.width), false},
			{"unset", strings.Repeat("\x00", f.width), f.unused},
			{"padding-only", strings.Repeat(" ", f.width), false},
			{"non-octal", strings.Repeat("8", f.width-1) + "\x00", false},
			{"embedded-padding", "0\x00" + strings.Repeat("1", f.width-3) + "\x00", false},
		} {
			t.Run(f.name+"/"+tc.name, func(t *testing.T) { check(t, f.off, tc.value, tc.valid) })
		}
	}
	for _, f := range []struct {
		name string
		off  int
	}{{"uname", 265}, {"gname", 297}} {
		for _, tc := range []struct {
			name, value string
			valid       bool
		}{
			{"padded", "staff" + strings.Repeat("\x00", 27), true},
			{"full-width", strings.Repeat("a", 32), true},
			{"hidden-suffix", "a\x00b" + strings.Repeat("\x00", 29), false},
		} {
			t.Run(f.name+"/"+tc.name, func(t *testing.T) { check(t, f.off, tc.value, tc.valid) })
		}
	}
}

func TestLimits(t *testing.T) {
	// The size limits apply to unrelated data and trailing padding as well.
	base := plain(t, version)
	over := strings.Repeat("a", maxEntryBytes+1)
	reject(t, compressed(t, plain(t, version, member{"other", tar.TypeReg, over})), "payload_limit")
	reject(t, make([]byte, maxCompressedBytes+1), "payload_limit")
	reject(t, compressed(t, append(base, make([]byte, maxExpandedBytes-len(base)+1)...)), "payload_limit")
	es := []member{version}
	for i := 1; i < maxEntries; i++ {
		es = append(es, member{fmt.Sprintf("asset%d", i), tar.TypeReg, ""})
	}
	for _, raw := range [][]byte{plain(t, es...), plain(t, version, member{"other", tar.TypeReg, over[:maxEntryBytes]}), append(bytes.Clone(base), make([]byte, maxExpandedBytes-len(base))...)} {
		b := compressed(t, raw)
		if _, err := Inspect(b, sha256.Sum256(b)); err != nil {
			t.Fatal(err)
		}
	}
	es = append(es, member{"last", tar.TypeReg, ""})
	reject(t, compressed(t, plain(t, es...)), "payload_limit")
}
