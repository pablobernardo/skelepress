//go:build !ios

package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestProjectQualification(t *testing.T) {
	const pdf = "%PDF-1.7\nfake\nstartxref\n9\n%%EOF\n"
	const rejection = "qualification: input, resource, cleanup or publication check failed; no publication\n"
	for _, tc := range []struct {
		mode, stdout, stderr, order string
		code, calls                 int
	}{
		{"natural", "published: thinking-first.pdf and thinking-first.md\n", "", "2,3,10", 0, 4},
		{"explicit", "published: book-second.pdf and book-second.md\n", "", "10,2", 0, 4},
		{"alphabetical", "published: thinking-first.pdf and thinking-first.md\n", "", "10,2,3", 0, 4},
		{"unsupported", "", rejection, "", 1, 0},
		{"resource", "", rejection, "", 1, 0},
		{"traversal", "", rejection, "", 1, 0},
		{"symlink", "", rejection, "", 1, 0},
		{"chapter limit", "", rejection, "", 1, 0},
		{"name", "", rejection, "", 1, 0},
		{"image", "", rejection, "", 1, 0},
		{"case alias", "", "publication: expected a new destination in a private physical directory\n", "", 1, 0},
		{"existing", "", "publication: expected a new destination in a private physical directory\n", "", 1, 0},
		{"archive ancestor alias", "", "payload: unreadable archive or digest mismatch\n", "", 1, 0},
		{"bad archive", "", "payload: unreadable archive or digest mismatch\n", "", 1, 0},
		{"archive limit", "", "payload: unreadable archive or digest mismatch\n", "", 1, 0},
		{"tool failure", "", "render exit 7\nprocess: unsuccessful exit\n", "", 1, 4},
		{"invalid PDF", "", rejection, "", 1, 4},
		{"destination appears", "", rejection, "", 1, 4},
		{"duplicate config", "", "duplicate option: -config\n", "", 2, 0},
		{"duplicate destination", "", "duplicate option: -publish-dir\n", "", 2, 0},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			must := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			base, err := filepath.EvalSymlinks(t.TempDir())
			must(err)
			project, work, publications := filepath.Join(base, "project"), filepath.Join(base, "execution"), filepath.Join(base, "publications")
			for _, dir := range []string{project, filepath.Join(project, "text"), work, publications} {
				must(os.Mkdir(dir, 0700))
			}
			configPath, output := filepath.Join(project, "book.yaml"), filepath.Join(publications, "new")
			write := func(p, body string) {
				t.Helper()
				must(os.WriteFile(p, []byte(body), 0600))
			}
			chapters := map[string]string{}
			for _, n := range []string{"2", "3", "10"} {
				chapters["text/lesson-"+n+".md"] = "# Lección " + n + "\n"
			}
			cfg, err := os.ReadFile("../../../tests/conformance/cases/minimal.yaml")
			must(err)
			body := strings.NewReplacer("chapters_dir: chapters", "chapters_dir: text", "[chapters]", "[text]", "report", "thinking", "recorded", "first", "{title: Conformance}", "{title: Introducción al pensamiento computacional, language: es}").Replace(string(cfg))
			code := "printf '%s' '" + pdf + "' > \"$out\""
			switch tc.mode {
			case "case alias":
				alias := filepath.Join(base, "Execution")
				if _, err := os.Stat(alias); os.IsNotExist(err) {
					t.Skip("requires case-insensitive APFS")
				} else {
					must(err)
				}
				output = filepath.Join(alias, "new")
			case "explicit":
				body = strings.NewReplacer("explicit_files: []", "explicit_files: [lesson-10.md, lesson-2.md]", "thinking", "book", "first", "second", "toc: false", "toc: true", "number_sections: false", "number_sections: true\n  running_headers: true").Replace(body)
			case "alphabetical":
				body = strings.Replace(body, "order: natural", "order: alphabetical", 1)
			case "unsupported":
				body = strings.Replace(body, "metadata_file: ''", "metadata_file: '../outside'", 1)
			case "resource":
				body = strings.Replace(body, "resource_path: [text]", "resource_path: ['../outside']", 1)
			case "traversal":
				write(filepath.Join(project, "outside.md"), "not a chapter")
				body = strings.Replace(body, "explicit_files: []", "explicit_files: [../outside.md]", 1)
			case "symlink":
				outside := filepath.Join(base, "outside.md")
				write(outside, "not a chapter")
				must(os.Symlink(outside, filepath.Join(project, "text/alias.md")))
			case "name":
				body = strings.Replace(body, "suffix: first", "suffix: 'unsafe:name'", 1)
			case "image":
				chapters["text/lesson-3.md"] += "![external][asset]\n\n[asset]: https://example.invalid/a.png\n"
			case "chapter limit":
				chapters["text/lesson-3.md"] = strings.Repeat("a", (1<<20)+1)
			case "existing":
				must(os.Mkdir(output, 0700))
				write(filepath.Join(output, "keep"), "untouched")
			case "destination appears":
				code = fmt.Sprintf("/bin/mkdir '%s'; printf previous-markdown > '%s/thinking-first.md'; printf previous-pdf > '%s/thinking-first.pdf'\n%s", output, output, output, code)
			case "tool failure":
				code = "printf partial > \"$out\"; exit 7"
			case "invalid PDF":
				code = "printf partial > \"$out\""
			}
			for p, chapter := range chapters {
				write(filepath.Join(project, p), chapter)
			}
			write(configPath, body)
			payload := projectArchive(t)
			if tc.mode == "archive limit" {
				payload = make([]byte, (2<<20)+1)
			}
			archive := filepath.Join(base, "toolkit.tar.gz")
			if tc.mode == "bad archive" {
				must(os.Mkdir(archive, 0700))
			} else {
				write(archive, string(payload))
			}
			if tc.mode == "archive ancestor alias" {
				alias := filepath.Join(base, "ancestor")
				must(os.Symlink(base, alias))
				archive = filepath.Join(alias, filepath.Base(archive))
			}
			log := filepath.Join(base, "tool-log")
			pandoc, engine := filepath.Join(base, "pandoc"), filepath.Join(base, "xelatex")
			mark := fmt.Sprintf("printf 'x' >> '%s'\n", log)
			must(os.WriteFile(engine, []byte("#!/bin/sh\n"+mark+"printf 'XeTeX synthetic\\n'\n"), 0700))
			must(os.WriteFile(pandoc, []byte("#!/bin/sh\n"+mark+`case "$1" in --version) printf 'pandoc synthetic\n'; exit 0;; esac
out=; reader=; escape=; engine=
while [ "$#" -gt 0 ]; do
  case "$1" in
    -o) shift; out=$1;;
    --from=markdown-raw_tex-raw_html-raw_attribute-yaml_metadata_block-pandoc_title_block-mmd_title_block-tex_math_dollars-tex_math_single_backslash-tex_math_double_backslash) reader=yes;;
    --pdf-engine-opt=-no-shell-escape) escape=yes;;
    --pdf-engine=*) engine=${1#*=};;
  esac
  shift
done
[ -n "$out" ] || exit 0
[ "$reader$escape" = yesyes ] && [ "$shell_escape" = f ] && [ "$engine" = '`+engine+`' ] || exit 9
`+code+"\n"), 0700))
			args := []string{"-config", configPath, "-workspace", work, "-publish-dir", output, "-archive", archive, "-sha256", fmt.Sprintf("%x", sha256.Sum256(payload)), "-pandoc", pandoc, "-xelatex", engine}
			if tc.mode == "duplicate config" {
				args = append(args, "--config=elsewhere")
			}
			if tc.mode == "duplicate destination" {
				args = append(args, "--publish-dir=elsewhere")
			}
			cmd := exec.Command(os.Args[0], args...)
			cmd.Dir = work // a relative resolution against cwd cannot find any source chapter.
			cmd.Env = []string{"PDFQUAL_TEST_ENTRY=1", "GORACE=atexit_sleep_ms=0"}
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err = cmd.Run()
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != tc.code || stdout.String() != tc.stdout || stderr.String() != tc.stderr {
				t.Fatalf("exit %v stdout %q stderr %q; want %d %q %q", err, stdout.String(), stderr.String(), tc.code, tc.stdout, tc.stderr)
			}
			calls, err := os.ReadFile(log)
			if len(calls) != tc.calls || (tc.calls == 0 && !os.IsNotExist(err)) || (tc.calls != 0 && err != nil) {
				t.Fatalf("tool calls %q: %v", calls, err)
			}
			read := func(path string) string {
				t.Helper()
				b, err := os.ReadFile(path)
				must(err)
				return string(b)
			}
			if read(configPath) != body {
				t.Fatal("config changed")
			}
			for p, chapter := range chapters {
				if read(filepath.Join(project, p)) != chapter {
					t.Fatal("chapter changed:", p)
				}
			}
			entries, err := os.ReadDir(publications)
			must(err)
			switch {
			case tc.code == 0:
				if len(entries) != 1 || entries[0].Name() != "new" {
					t.Fatalf("publication entries: %v", entries)
				}
				pair, err := os.ReadDir(output)
				must(err)
				stem := "thinking-first"
				if tc.mode == "explicit" {
					stem = "book-second"
				}
				if len(pair) != 2 || pair[0].Name() != stem+".md" || pair[1].Name() != stem+".pdf" || read(filepath.Join(output, stem+".pdf")) != pdf {
					t.Fatalf("pair: %v", pair)
				}
				var want string
				for _, n := range strings.Split(tc.order, ",") {
					want += "\n" + chapters["text/lesson-"+n+".md"] + "\n\n"
				}
				if got := read(filepath.Join(output, stem+".md")); got != want {
					t.Errorf("Markdown %q, want %q", got, want)
				}
			case tc.mode == "existing":
				pair, err := os.ReadDir(output)
				must(err)
				if len(entries) != 1 || len(pair) != 1 || read(filepath.Join(output, "keep")) != "untouched" {
					t.Fatal("replaced destination or retained stage")
				}
			case tc.mode == "destination appears":
				pair, err := os.ReadDir(output)
				must(err)
				if len(entries) != 1 || len(pair) != 2 || read(filepath.Join(output, "thinking-first.md")) != "previous-markdown" || read(filepath.Join(output, "thinking-first.pdf")) != "previous-pdf" {
					t.Fatal("replaced destination or retained stage")
				}
			default:
				if len(entries) != 0 {
					t.Fatalf("partial publication: %v", entries)
				}
			}
			entries, err = os.ReadDir(work)
			must(err)
			var workNames []string
			for _, entry := range entries {
				workNames = append(workNames, entry.Name())
			}
			if tc.calls == 0 && len(workNames) != 0 || tc.calls != 0 && !reflect.DeepEqual(workNames, []string{"toolkit"}) {
				t.Fatalf("execution entries: %v", entries)
			}
		})
	}
}

func projectArchive(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	w := tar.NewWriter(z)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"VERSION", "templates/default.tex", "filters/inline-code-breaks.lua", "filters/heading-page-break.lua"} {
		must(w.WriteHeader(&tar.Header{Name: name, Mode: 0644, Typeflag: tar.TypeReg, Size: 1, Format: tar.FormatGNU}))
		_, err := w.Write([]byte("x"))
		must(err)
	}
	must(w.Close())
	must(z.Close())
	return b.Bytes()
}
