//go:build arm64 && !ios

package renderplan

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestAssemblePlainMarkdownReference(t *testing.T) {
	root := manualRoot(t)
	cases := filepath.Join(root, "tests/conformance/cases")
	// Exact UTF-8 bytes from merged_markdown(chapters, False) for minimal.yaml
	// at a4f03f5cc851eaf76151684322f79bef0dee822b, including all separators.
	want := []byte("\n# Introduction\n\nA neutral chapter for the render-plan contract.\n\n\n" +
		"\n# Details\n\nA second chapter makes ordering observable.\n\n\n")
	for _, tc := range []struct{ name, cwd, selected string }{
		{"relative from fixture", cases, "minimal.yaml"},
		{"absolute from elsewhere", t.TempDir(), filepath.Join(cases, "minimal.yaml")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(tc.cwd)
			got, err := LoadPDFMarkdown(tc.selected, root, time.Time{})
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("got %q, %v; want %q", got, err, want)
			}
		})
	}
}

func TestLoadPDFMarkdownQualifiedChapters(t *testing.T) {
	root := manualRoot(t)
	project, cfg := discoveryProject(t, root)
	dir := filepath.Join(project, "physical", "chapter files")
	writeDiscoveryFixture(t, filepath.Join(dir, "chapter-2.md"), []byte("first\r\xff\nline\rend"))
	// Resolve the absolute '..' through the symlink, not by lexical cleaning.
	absolute := project + "/bridge/../large.md"
	large := bytes.Repeat([]byte("x"), (8<<20)+1) // exceeds the config and stylesheet limits
	writeDiscoveryFixture(t, filepath.Join(project, "physical", "large.md"), large)
	selected := filepath.Join(project, "explicit.yaml")
	data := strings.Replace(string(cfg), "explicit_files: []", "explicit_files: [linked.md, "+strconv.Quote(absolute)+"]", 1)
	writeDiscoveryFixture(t, selected, []byte(data))

	got, err := LoadPDFMarkdown(selected, root, time.Time{})
	const prefix = "\nfirst\nline\nend\n\n\n"
	const suffix = "\n\n"
	if err != nil || len(got) != len(prefix)+len(large)+len(suffix) ||
		!bytes.HasPrefix(got, []byte(prefix)) || !bytes.HasSuffix(got, []byte(suffix)) ||
		!bytes.Equal(got[len(prefix):len(got)-len(suffix)], large) {
		t.Fatalf("assembled %d bytes; want %d exact bytes, error = %v", len(got), len(prefix)+len(large)+len(suffix), err)
	}
}

func TestLoadPDFMarkdownRejectsChapters(t *testing.T) {
	root := manualRoot(t)
	cfg, err := os.ReadFile(filepath.Join(root, "tests/conformance/cases/minimal.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		setup func(*testing.T, string) error
	}{
		{"missing target", func(_ *testing.T, path string) error { return os.Symlink("missing", path) }},
		{"permission denied", func(t *testing.T, path string) error {
			if os.Geteuid() == 0 {
				t.Skip("root can bypass the fixture's mode bits")
			}
			return os.WriteFile(path, []byte("unreadable"), 0)
		}},
		{"directory", func(_ *testing.T, path string) error { return os.Mkdir(path, 0700) }},
		{"FIFO", func(_ *testing.T, path string) error { return syscall.Mkfifo(path, 0600) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project := t.TempDir()
			dir := filepath.Join(project, "chapters")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			selected := filepath.Join(project, "minimal.yaml")
			writeDiscoveryFixture(t, selected, cfg)
			writeDiscoveryFixture(t, filepath.Join(dir, "chapter-1.md"), []byte("must not be returned"))
			if err := tc.setup(t, filepath.Join(dir, "chapter-2.md")); err != nil {
				t.Fatal(err)
			}
			got, err := LoadPDFMarkdown(selected, root, time.Time{})
			if got != nil || err == nil || err.Error() != "pdf_chapter_read_failed" {
				t.Fatalf("got %q, %v; want no Markdown and pdf_chapter_read_failed", got, err)
			}
		})
	}
}
