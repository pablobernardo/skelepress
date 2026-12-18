//go:build !ios

package config

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"testing/iotest"
)

func TestReadConfigPathDarwin(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "selected.yaml")
	if err := os.WriteFile(file, []byte("selected"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "target", "child"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "target", "selected.yaml"), []byte("physical parent"), 0600); err != nil {
		t.Fatal(err)
	}
	for link, target := range map[string]string{"file-link": "selected.yaml", "dir-link": "target/child", "dangling": "absent"} {
		if err := os.Symlink(target, filepath.Join(dir, link)); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir) // This test and its subtests are serial.
	for _, tc := range []struct{ name, path, text, diagnostic string }{
		{"absolute", file, "selected", ""},
		{"relative", "./selected.yaml", "selected", ""},
		{"file symlink", "file-link", "selected", ""},
		{"native parent traversal", "dir-link/../selected.yaml", "physical parent", ""},
		{"dangling", "dangling", "", "config_file_unavailable"},
		{"directory", dir, "", "config_file_unsupported"},
		{"file with trailing separator", file + "/", "", "config_file_unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := readConfigPath(tc.path)
			checkConfigRead(t, data, err, tc.text, tc.diagnostic)
		})
	}
	t.Run("permission denied on ordinary file", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root can bypass the fixture's mode bits")
		}
		denied := filepath.Join(dir, "denied.yaml")
		if err := os.WriteFile(denied, []byte("not readable"), 0); err != nil {
			t.Fatal(err)
		}
		data, err := readConfigPath(denied)
		checkConfigRead(t, data, err, "", "config_file_unavailable")
	})
}

func TestOpenDarwinConfigAdmission(t *testing.T) {
	dir := t.TempDir()
	path, replacement, fifo := filepath.Join(dir, "selected"), filepath.Join(dir, "replacement"), filepath.Join(dir, "fifo")
	for _, p := range []string{path, replacement} {
		if err := os.WriteFile(p, []byte("synthetic"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := syscall.Mkfifo(fifo, 0600); err != nil {
		t.Fatal(err)
	}
	called := false
	data, err := readDarwinConfig(fifo, func(string, int, os.FileMode) (*os.File, error) {
		called = true // Never actually open the FIFO, even if admission regresses.
		return nil, syscall.EPERM
	})
	if called {
		t.Fatal("FIFO reached the data opener")
	}
	checkConfigRead(t, data, err, "", "config_file_unsupported")

	var opened *os.File
	data, err = readDarwinConfig(path, func(p string, flags int, perm os.FileMode) (*os.File, error) {
		if p != path || flags != os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOCTTY || perm != 0 {
			t.Fatal("selected path or read-only opening flags changed")
		}
		if err := os.Rename(replacement, p); err != nil {
			t.Fatal(err)
		}
		var err error
		opened, err = os.OpenFile(p, flags, perm)
		return opened, err
	})
	checkConfigRead(t, data, err, "", "config_file_changed")
	if _, err := opened.Stat(); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("replacement descriptor was not closed: %v", err)
	}
}

func TestDarwinConfigFilesystemPolicy(t *testing.T) {
	for _, tc := range []struct {
		name, fs, want string
		local          bool
		fail           bool
	}{
		{"local APFS", "apfs", "", true, false},
		{"nonlocal APFS", "apfs", "config_filesystem_unsupported", false, false},
		{"other local type", "devfs", "config_filesystem_unsupported", true, false},
		{"metadata denied", "apfs", "config_file_unavailable", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := checkDarwinConfigFS(func(stat *syscall.Statfs_t) error {
				for i, c := range tc.fs {
					stat.Fstypename[i] = int8(c)
				}
				if tc.local {
					stat.Flags = 0x1000
				}
				if tc.fail {
					return syscall.EACCES
				}
				return nil
			})
			checkConfigRead(t, nil, err, "", tc.want)
		})
	}
}

func TestReadDarwinChapterBytes(t *testing.T) {
	for _, tc := range []struct {
		name, input, want, diagnostic string
		size                          int64
		wantBytes                     int
		readErr, closeErr             error
	}{
		{name: "returns raw bytes", input: "\xff\r\n", want: "\xff\r\n", size: 3, wantBytes: 3},
		{name: "empty descriptor"},
		{name: "does not read beyond descriptor size", input: "chapter plus growth", want: "chapter", size: 7, wantBytes: 7},
		{name: "short read with huge reported size", input: "short", size: 1 << 60, wantBytes: 5, diagnostic: "pdf_chapter_read_failed"},
		{name: "read error after prefix", input: "short", size: 6, wantBytes: 5, readErr: syscall.EIO, diagnostic: "pdf_chapter_read_failed"},
		{name: "close error", input: "chapter", size: 7, wantBytes: 7, closeErr: syscall.EIO, diagnostic: "pdf_chapter_read_failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := &configTestHandle{Reader: strings.NewReader(tc.input), closeErr: tc.closeErr}
			if tc.readErr != nil {
				h.Reader = io.MultiReader(h.Reader, iotest.ErrReader(tc.readErr))
			}
			got, err := readDarwinChapterBytes(h, tc.size)
			checkConfigRead(t, got, err, tc.want, tc.diagnostic)
			if h.closes != 1 || h.bytes != tc.wantBytes {
				t.Fatalf("read %d bytes; closed %d times", h.bytes, h.closes)
			}
		})
	}
}

func TestStylesheetSnapshotRejectsChangedLength(t *testing.T) {
	for _, tc := range []struct {
		name string
		size int64
	}{
		{"grew after size check", 12},
		{"shrank after size check", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "style.css")
			const before = "/*ok*/"
			if err := os.WriteFile(path, []byte(before), 0600); err != nil {
				t.Fatal(err)
			}
			file, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			opened, err := file.Stat()
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Truncate(path, tc.size); err != nil {
				t.Fatal(err)
			}
			if readUTF8StylesheetSnapshot(file, opened) {
				t.Fatal("accepted a stylesheet that changed after its size check")
			}
			want := min(int64(len(before)), tc.size)
			if position, err := file.Seek(0, io.SeekCurrent); err != nil || position != want {
				t.Fatalf("read %d bytes, want %d (seek error: %v)", position, want, err)
			}
		})
	}
}

func TestLoadSelectedConfigDarwin(t *testing.T) {
	fixture, err := os.ReadFile("../../tests/fixtures/valid.config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "skelepress.config.yaml")
	if err := os.WriteFile(path, fixture, 0600); err != nil {
		t.Fatal(err)
	}
	selected, err := selectConfigPath(path, true)
	if err != nil {
		t.Fatal(err)
	}
	data, err := readConfigPath(selected)
	if err != nil {
		t.Fatal(err)
	}
	root, err := parseYAML(data)
	if err != nil {
		t.Fatal(err)
	}
	value, err := convertYAML(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := validateSemanticConfig(value); err != nil {
		t.Fatal(err)
	}
	if value["version"] != json.Number("1") {
		t.Fatal("load lost the exact integer token")
	}
}
