//go:build !ios

package minimalpdf

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestRenderProject(t *testing.T) {
	for _, tc := range []struct {
		mode string
		want error
	}{
		{"success and repeat", nil}, {"empty", ErrDestination}, {"partial", ErrDestination},
		{"unrelated", ErrDestination}, {"unmarked pair", ErrDestination}, {"symlink", ErrDestination}, {"late", ErrDestination},
		{"parent mode", ErrParent}, {"missing parent", ErrParent}, {"missing config", ErrConfig},
		{"invalid config", ErrConfig}, {"profile", ErrProfile}, {"missing tools", ErrTools},
		{"missing image", ErrResources}, {"tool output", errQualification}, {"canceled", context.Canceled},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			root, err := filepath.EvalSymlinks(t.TempDir())
			checkJob(t, err)
			project, work, tools := filepath.Join(root, "project"), filepath.Join(root, "work"), filepath.Join(root, "tools")
			for _, path := range []string{project, work, tools} {
				checkJob(t, os.Mkdir(path, 0700))
			}
			t.Setenv("TMPDIR", work)
			t.Setenv("PATH", tools)
			fixtureJob(t, project)
			cfg, err := os.ReadFile(filepath.Join(project, "minimal.yaml"))
			checkJob(t, err)
			parent := filepath.Join(project, "editions")
			dest := filepath.Join(parent, "output")
			selected := filepath.Join(project, "mi-libro.yaml")
			text := strings.Replace(string(cfg), "dir: output", "dir: editions/output", 1)
			mode := os.FileMode(0700)
			pandoc := `#!/bin/sh
case "$1" in
--version) printf 'pandoc synthetic\n'; exit;;
-f)
    for arg; do
        case "$arg" in
        --template=*|--lua-filter=*) [ -s "${arg#*=}" ] || exit 9;;
        esac
    done
    exit;;
--sandbox) printf '%s' '{"pandoc-api-version":[1],"meta":{},"blocks":[{"t":"Image","c":[["",[],[]],[],["missing.png",""]]}]}' > "$7"; exit;;
esac
while [ "$1" != -o ]; do shift; done
out=$2
`
			var leaf string
			switch tc.mode {
			case "parent mode":
				mode = 0755
			case "unmarked pair":
				pandoc += "exit 8\n" // Refusal must precede composition.
			case "late":
				pandoc += `/bin/mkdir "${out%/*}/../output" || exit 8` + "\n"
			case "invalid config":
				text = "document: {title: DO-NOT-LEAK}\n"
			case "profile":
				text = strings.Replace(text, "pdf_engine: xelatex", "pdf_engine: pdflatex", 1)
			case "missing image":
				writePublishFile(t, project, "chapters/chapter-2.md", "![Caption](missing.png)\n")
			case "tool output":
				pandoc += "printf DO-NOT-LEAK >&2; exit 7\n"
			}
			if tc.mode != "missing parent" {
				checkJob(t, os.Mkdir(parent, mode))
				checkJob(t, os.Chmod(parent, mode)) // Set the fixture mode independently of umask.
			}
			switch tc.mode {
			case "empty", "partial", "unrelated":
				checkJob(t, os.Mkdir(dest, 0700))
				if tc.mode != "empty" {
					leaf = map[string]string{"partial": "report-recorded.pdf", "unrelated": "keep.txt"}[tc.mode]
					writePublishFile(t, dest, leaf, "keep")
				}
			case "unmarked pair":
				checkJob(t, os.Mkdir(dest, 0700))
				writePublishFile(t, dest, publishMarkdown, "previous Markdown")
				writePublishFile(t, dest, publishPDF, verifierPDF)
			case "symlink":
				checkJob(t, os.Symlink("missing", dest))
			}
			if tc.mode != "missing config" {
				writePublishFile(t, project, filepath.Base(selected), text)
			}
			if tc.mode != "missing tools" {
				checkJob(t, os.WriteFile(filepath.Join(tools, "xelatex"), []byte("#!/bin/sh\nprintf 'XeTeX synthetic\\n'\n"), 0700))
				checkJob(t, os.WriteFile(filepath.Join(tools, "pandoc"), []byte(pandoc+"printf '%s' '"+verifierPDF+"' > \"$out\"\n"), 0700))
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tc.mode == "canceled" {
				cancel()
			}
			t.Chdir(work)
			pdf, md, err := RenderProject(ctx, "../project/mi-libro.yaml")
			if !errors.Is(err, tc.want) {
				t.Fatalf("render: (%q, %q, %v); want %v", pdf, md, err, tc.want)
			}
			switch tc.mode {
			case "success and repeat":
				if pdf != filepath.Join(dest, publishPDF) || md != filepath.Join(dest, publishMarkdown) {
					t.Fatalf("rendered paths: (%q, %q)", pdf, md)
				}
				var merged string
				for _, name := range []string{"chapter-2.md", "chapter-10.md"} {
					data, err := os.ReadFile(filepath.Join(project, "chapters", name))
					checkJob(t, err)
					merged += "\n" + string(data) + "\n\n"
				}
				newPDF, newMD, err := RenderProject(ctx, selected)
				if newPDF != "" || newMD != "" || !errors.Is(err, ErrDestination) {
					t.Fatalf("repeat: (%q, %q, %v)", newPDF, newMD, err)
				}
				want := fmt.Sprintf("{\"version\":1,\"files\":{\"report-recorded.md\":\"%x\",\"report-recorded.pdf\":\"%x\"}}\n", sha256.Sum256([]byte(merged)), sha256.Sum256([]byte(verifierPDF)))
				assertProjectFiles(t, dest, map[string]string{publishPDF: verifierPDF, publishMarkdown: merged, ".skelepress": want})
			default:
				if pdf != "" || md != "" || strings.Contains(err.Error(), "DO-NOT-LEAK") || strings.Contains(err.Error(), root) {
					t.Fatalf("failed render leaked paths or tool text: (%q, %q, %v)", pdf, md, err)
				}
			}
			switch tc.mode {
			case "partial", "unrelated":
				assertProjectFiles(t, dest, map[string]string{leaf: "keep"})
			case "unmarked pair":
				assertProjectFiles(t, dest, map[string]string{publishMarkdown: "previous Markdown", publishPDF: verifierPDF})
			case "empty", "late":
				assertProjectFiles(t, dest, nil)
			case "symlink":
				link, err := os.Readlink(dest)
				if err != nil || link != "missing" {
					t.Fatalf("destination symlink changed: %q, %v", link, err)
				}
			case "success and repeat":
			default:
				if _, err := os.Lstat(dest); !os.IsNotExist(err) {
					t.Fatalf("unexpected destination: %v", err)
				}
			}
			if info, err := os.Stat(parent); tc.mode != "missing parent" && (err != nil || info.Mode().Perm() != mode) {
				t.Fatalf("publication parent changed: %v, %v", info, err)
			}
			assertProjectFiles(t, work, nil)
			if stages := mustStageGlob(t, parent); len(stages) != 0 {
				t.Fatalf("retained stages: %v", stages)
			}
		})
	}
}

func assertProjectFiles(t *testing.T, dir string, want map[string]string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	checkJob(t, err)
	if len(entries) != len(want) {
		t.Fatalf("unexpected directory entries: %v", entries)
	}
	for _, entry := range entries {
		name := entry.Name()
		text, ok := want[name]
		data, err := os.ReadFile(filepath.Join(dir, name))
		if !ok || err != nil || !slices.Equal(data, []byte(text)) {
			t.Fatalf("unexpected contents for %s: %v", name, err)
		}
	}
}
