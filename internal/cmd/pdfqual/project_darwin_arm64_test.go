//go:build !ios

package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestProjectQualification(t *testing.T) {
	const pdf = "%PDF-1.7\nfake\nstartxref\n9\n%%EOF\n"
	const rejection = "qualification: input, resource, cleanup or publication check failed; no publication\n"
	const publicationRejection = "publication: expected a new destination in a private physical directory\n"
	const payloadRejection = "payload: expected absolute archive and trusted SHA-256\n"
	for _, tc := range []struct {
		mode, stdout, stderr, order string
		code, calls                 int
	}{
		{"natural", "published: thinking-first.pdf and thinking-first.md\n", "", "2,3,10", 0, 4},
		{"managed", "published: thinking-first.pdf and thinking-first.md\n", "", "2,3,10", 0, 4},
		{"embedded relative", "published: thinking-first.pdf and thinking-first.md\n", "", "2,3,10", 0, 4},
		{"embedded config traversal", "", rejection, "", 1, 0},
		{"embedded public-only covers", "", rejection, "", 1, 0},
		{"embedded publication normalization", "", publicationRejection, "", 1, 0},
		{"embedded publication symlink", "", publicationRejection, "", 1, 0},
		{"external relative config", "", rejection, "", 1, 0},
		{"external relative publication", "", publicationRejection, "", 1, 0},
		{"external archive only", "", usage + projectUsage, "", 2, 0},
		{"external digest only", "", usage + projectUsage, "", 2, 0},
		{"external empty pair", "", payloadRejection, "", 1, 0},
		{"external duplicate archive", "", "duplicate option: -archive\n", "", 2, 0},
		{"external duplicate digest", "", "duplicate option: -sha256\n", "", 2, 0},
		{"managed auto both", "published: thinking-first.pdf and thinking-first.md\n", "", "2,3,10", 0, 4},
		{"auto pandoc through dot dot", "published: thinking-first.pdf and thinking-first.md\n", "", "2,3,10", 0, 4},
		{"auto xelatex link", "published: thinking-first.pdf and thinking-first.md\n", "", "2,3,10", 0, 4},
		{"auto missing", "", "unavailable: pandoc\n", "", 1, 0},
		{"managed auto project path", "", "unavailable: pandoc\n", "", 1, 0},
		{"auto project case alias", "", "unavailable: pandoc\n", "", 1, 0},
		{"auto project Unicode alias", "", "unavailable: pandoc\n", "", 1, 0},
		{"auto project symlink directory", "", "unavailable: pandoc\n", "", 1, 0},
		{"auto project symlink target", "", "unavailable: xelatex\n", "", 1, 0},
		{"auto project symlink hop", "", "unavailable: xelatex\n", "", 1, 0},
		{"auto cwd alias", "", "unavailable: pandoc\n", "", 1, 0},
		{"auto cwd direct", "", "unavailable: pandoc\n", "", 1, 0},
		{"auto cwd child", "", "unavailable: pandoc\n", "", 1, 0},
		{"auto cwd deep", "", "unavailable: xelatex\n", "", 1, 0},
		{"auto cwd alias child", "", "unavailable: pandoc\n", "", 1, 0},
		{"auto cwd executable alias", "", "unavailable: xelatex\n", "", 1, 0},
		{"auto cwd outward", "", "unavailable: pandoc\n", "", 1, 0},
		{"auto cwd prefix sibling", "published: thinking-first.pdf and thinking-first.md\n", "", "2,3,10", 0, 4},
		{"auto dangling link", "", "unavailable: pandoc\n", "", 1, 0},
		{"auto not executable", "", "unavailable: pandoc\n", "", 1, 0},
		{"auto directory", "", "unavailable: pandoc\n", "", 1, 0},
		{"auto unsupported config", "", rejection, "", 1, 0},
		{"empty explicit xelatex", "", "unavailable: xelatex\n", "", 1, 0},
		{"invalid explicit pandoc", "", "unavailable: pandoc\n", "", 1, 0},
		{"duplicate pandoc", "", "duplicate option: -pandoc\n", "", 2, 0},
		{"duplicate xelatex", "", "duplicate option: -xelatex\n", "", 2, 0},
		{"managed invalid temp", "", "workspace: cannot provision managed private directory\n", "", 1, 0},
		{"managed existing", "", "publication: expected a new destination in a private physical directory\n", "", 1, 0},
		{"managed empty destination appears", "", rejection, "", 1, 4},
		{"managed bad digest", "", "payload: unreadable archive or digest mismatch\n", "", 1, 0},
		{"managed invalid toolkit", "", rejection, "", 1, 0},
		{"managed tool failure", "", "render exit 7\nprocess: unsuccessful exit\n", "", 1, 4},
		{"empty workspace", "", "workspace: expected an empty private physical directory\n", "", 1, 0},
		{"explicit", "published: book-second.pdf and book-second.md\n", "", "10,2", 0, 4},
		{"alphabetical", "published: thinking-first.pdf and thinking-first.md\n", "", "10,2,3", 0, 4},
		{"unsupported", "", rejection, "", 1, 0},
		{"resource", "", rejection, "", 1, 0},
		{"traversal", "", rejection, "", 1, 0},
		{"symlink", "", rejection, "", 1, 0},
		{"chapter limit", "", rejection, "", 1, 0},
		{"name", "", rejection, "", 1, 0},
		{"illustrated", "published: thinking-first.pdf and thinking-first.md\n", "", "2,3,10", 0, 5},
		{"literal image code", "published: thinking-first.pdf and thinking-first.md\n", "", "2,3,10", 0, 5},
		{"remote image", "", rejection, "", 1, 4},
		{"data image", "", rejection, "", 1, 4},
		{"missing image", "", rejection, "", 1, 4},
		{"traversing image", "", rejection, "", 1, 4},
		{"absolute image", "", rejection, "", 1, 4},
		{"symlink image", "", rejection, "", 1, 4},
		{"symlink image directory", "", rejection, "", 1, 4},
		{"image outside chapters", "", rejection, "", 1, 4},
		{"FIFO image", "", rejection, "", 1, 4},
		{"corrupt image", "", rejection, "", 1, 4},
		{"truncated image", "", rejection, "", 1, 4},
		{"mismatched image", "", rejection, "", 1, 4},
		{"unsupported image extension", "", rejection, "", 1, 4},
		{"image file limit", "", rejection, "", 1, 4},
		{"image pixel limit", "", rejection, "", 1, 4},
		{"image count limit", "", rejection, "", 1, 4},
		{"image total bytes limit", "", rejection, "", 1, 4},
		{"image total pixel limit", "", rejection, "", 1, 4},
		{"overwide image", "", rejection, "", 1, 4},
		{"zero width image", "", rejection, "", 1, 4},
		{"non-percent width", "", rejection, "", 1, 4},
		{"image height", "", rejection, "", 1, 4},
		{"invalid analysis", "", rejection, "", 1, 4},
		{"analysis file limit", "", rejection, "", 1, 4},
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
			embedded := strings.HasPrefix(tc.mode, "embedded ")
			if embedded {
				publications = filepath.Join(project, "publicaciones")
			}
			if tc.mode == "auto project Unicode alias" {
				project = filepath.Join(base, "café")
			}
			for _, dir := range []string{project, filepath.Join(project, "text"), work, publications} {
				must(os.Mkdir(dir, 0700))
			}
			managed := embedded || strings.HasPrefix(tc.mode, "managed")
			temp := filepath.Join(base, "temp")
			must(os.Mkdir(temp, 0700))
			tempAlias := filepath.Join(base, "temp alias")
			must(os.Symlink(temp, tempAlias))
			leaf := "new"
			configPath := filepath.Join(project, "book.yaml")
			if embedded {
				leaf, configPath = "edicion-01", filepath.Join(project, "skelepress.config.yaml")
			}
			output := filepath.Join(publications, leaf)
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
			if embedded {
				body = strings.Replace(body, "dir: output\n", "dir: publicaciones\n", 1)
			}
			code := "printf '%s' '" + pdf + "' > \"$out\""
			analysis, checkRender, assets := configureProjectImages(t, tc.mode, base, project, chapters)
			renderReader := "markdown-raw_tex-raw_html-raw_attribute-yaml_metadata_block-pandoc_title_block-mmd_title_block-tex_math_dollars-tex_math_single_backslash-tex_math_double_backslash"
			if analysis != "" {
				renderReader = "json"
			}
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
			case "unsupported", "auto unsupported config":
				body = strings.Replace(body, "metadata_file: ''", "metadata_file: '../outside'", 1)
			case "embedded public-only covers":
				body = strings.Replace(body, "language: es}", "language: es, metadata: {cover-image: front.png, back-cover-image: back.jpg}}", 1)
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
			case "chapter limit":
				chapters["text/lesson-3.md"] = strings.Repeat("a", (1<<20)+1)
			case "existing", "managed existing":
				must(os.Mkdir(output, 0700))
				write(filepath.Join(output, "keep"), "untouched")
			case "destination appears":
				code = fmt.Sprintf("/bin/mkdir '%s'; printf previous-markdown > '%s/thinking-first.md'; printf previous-pdf > '%s/thinking-first.pdf'\n%s", output, output, output, code)
			case "managed empty destination appears":
				code = fmt.Sprintf("/bin/mkdir '%s' && %s", output, code)
			case "tool failure", "managed tool failure":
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
			if tc.mode == "managed invalid toolkit" {
				payload = []byte("not a toolkit archive")
			}
			archive := filepath.Join(base, "toolkit.tar.gz")
			if tc.mode == "bad archive" {
				must(os.Mkdir(archive, 0700))
			} else if !embedded {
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
			if managed {
				mark += fmt.Sprintf(`case "$PWD" in '%s'/*) ;; *) exit 21;; esac
[ "$(/usr/bin/stat -f %%Lp "$PWD")" = 700 ] && [ "$HOME" = "$PWD/scratch" ] && [ "$TMPDIR" = "$HOME" ] || exit 22
`, temp)
			}
			if embedded {
				mark += `for item in templates/default.tex filters/inline-code-breaks.lua filters/heading-page-break.lua; do
  [ -s "$PWD/toolkit/$item" ] || exit 24
done
`
			}
			must(os.WriteFile(engine, []byte("#!/bin/sh\n"+mark+`[ "${0##*/}" = xelatex ] || exit 23
printf 'XeTeX synthetic\n'
`), 0700))
			must(os.WriteFile(pandoc, []byte("#!/bin/sh\n"+mark+`case "$1" in --version) printf 'pandoc synthetic\n'; exit 0;; esac
out=; reader=; escape=; engine=; writer=; sandbox=; input=; resource=
while [ "$#" -gt 0 ]; do
  case "$1" in
    -o) shift; out=$1;;
    -f) shift; reader=$1;;
    -t) shift; writer=$1;;
    --sandbox) sandbox=yes;;
    --from=*) reader=${1#*=};;
    --resource-path=*) resource=${1#*=};;
    --pdf-engine-opt=-no-shell-escape) escape=yes;;
    --pdf-engine=*) engine=${1#*=};;
    /*) input=$1;;
  esac
  shift
done
[ -n "$out" ] || exit 0
if [ "$writer" = json ]; then
  [ "$sandbox" = yes ] && [ "$reader" = markdown-raw_tex-raw_html-raw_attribute-yaml_metadata_block-pandoc_title_block-mmd_title_block-tex_math_dollars-tex_math_single_backslash-tex_math_double_backslash ] && [ -z "$engine" ] || exit 18
  case "$out" in "$TMPDIR"/*.json) ;; *) exit 19;; esac
  case "$input" in "$TMPDIR"/*.md) [ -f "$input" ] || exit 20;; *) exit 20;; esac
  `+analysis+`
  exit
fi
[ "$reader" = '`+renderReader+`' ] && [ "$escape" = yes ] && [ "$shell_escape" = f ] && [ "$engine" = '`+engine+`' ] || exit 9
`+checkRender+code+"\n"), 0700))
			pin := sha256.Sum256(payload)
			if tc.mode == "managed bad digest" {
				pin[0] ^= 1
			}
			args := []string{"-config", configPath, "-publish-dir", output, "-archive", archive, "-sha256", fmt.Sprintf("%x", pin)}
			cwd, path := work, ""
			pandocFlag, engineFlag := "-pandoc="+pandoc, "-xelatex="+engine
			if embedded {
				args = []string{"-config", "skelepress.config.yaml", "-publish-dir", "publicaciones/edicion-01"}
				cwd, path, pandocFlag, engineFlag = project, base, "", ""
			}
			switch tc.mode {
			case "embedded config traversal":
				args[1] = "../project/" + args[1]
			case "embedded publication normalization":
				args[3] = "./" + args[3]
			case "embedded publication symlink":
				must(os.Symlink(publications, filepath.Join(project, "alias")))
				args[3] = "alias/edicion-01"
			case "external relative config":
				cwd, args[1] = project, filepath.Base(configPath)
			case "external relative publication":
				cwd, args[3] = publications, leaf
			case "external archive only":
				args = args[:6]
			case "external digest only":
				args = append(args[:4], args[6:]...)
			case "external empty pair":
				args[5], args[7] = "", ""
			case "external duplicate archive":
				args = append(args, "--archive=")
			case "external duplicate digest":
				args = append(args, "--sha256=")
			}
			if strings.Contains(tc.mode, "auto ") {
				cwd = filepath.Join(base, "cwd")
				must(os.Mkdir(cwd, 0700))
				shadow := func(path string) {
					t.Helper()
					must(os.WriteFile(path, []byte("#!/bin/sh\n"+mark+"exit 99\n"), 0700))
				}
				pandocFlag = ""
				path = base
				switch tc.mode {
				case "managed auto both", "auto missing":
					relative := filepath.Join(cwd, "relative")
					must(os.Mkdir(relative, 0700))
					shadow(filepath.Join(cwd, "pandoc"))
					shadow(filepath.Join(relative, "pandoc"))
					path = ":.:relative"
					if tc.mode == "managed auto both" {
						engineFlag = ""
						path += ":" + base + ":" + project
						shadow(filepath.Join(project, "pandoc"))
					}
				case "auto pandoc through dot dot":
					install, links := filepath.Join(base, "install"), filepath.Join(base, "links")
					must(os.MkdirAll(filepath.Join(install, "subdir"), 0700))
					must(os.Mkdir(links, 0700))
					must(os.Symlink(filepath.Join(install, "subdir"), filepath.Join(links, "bin")))
					must(os.Symlink(pandoc, filepath.Join(install, "pandoc")))
					shadow(filepath.Join(links, "pandoc"))
					path = links + "/bin/.."
				case "auto xelatex link":
					pandocFlag, engineFlag = "-pandoc="+pandoc, ""
					target := filepath.Join(base, "xetex")
					must(os.Rename(engine, target))
					must(os.Symlink("xetex", engine))
					earlier := filepath.Join(base, "earlier")
					must(os.Mkdir(earlier, 0700))
					shadow(filepath.Join(earlier, "pandoc"))
					path = earlier + ":" + base
				case "managed auto project path":
					must(os.Symlink(pandoc, filepath.Join(project, "pandoc")))
					path = project + ":" + base
				case "auto project case alias", "auto project Unicode alias", "auto project symlink directory":
					dir := filepath.Join(project, "text")
					shadow(filepath.Join(dir, "pandoc"))
					alias := filepath.Join(base, "PROJECT", "text")
					switch tc.mode {
					case "auto project Unicode alias":
						alias = filepath.Join(base, "cafe\u0301", "text")
					case "auto project symlink directory":
						alias = filepath.Join(base, "directory-link")
						must(os.Symlink(dir, alias))
					}
					if _, err := os.Stat(alias); os.IsNotExist(err) && tc.mode != "auto project symlink directory" {
						t.Skip("filesystem does not resolve this spelling alias")
					} else {
						must(err)
					}
					path = alias + ":" + base
				case "auto project symlink target", "auto project symlink hop":
					pandocFlag, engineFlag = "-pandoc="+pandoc, ""
					target := filepath.Join(project, "text", "xetex")
					if tc.mode == "auto project symlink hop" {
						must(os.Symlink(engine, target))
					} else {
						shadow(target)
					}
					links := filepath.Join(base, "links")
					must(os.Mkdir(links, 0700))
					must(os.Symlink(target, filepath.Join(links, "xelatex")))
					path = links + ":" + base
				case "auto cwd direct", "auto cwd child", "auto cwd deep", "auto cwd alias child", "auto cwd executable alias", "auto cwd outward", "auto cwd prefix sibling":
					dir, name := cwd, "pandoc"
					switch tc.mode {
					case "auto cwd child", "auto cwd alias child":
						dir = filepath.Join(cwd, "bin")
					case "auto cwd deep", "auto cwd executable alias":
						dir, name = filepath.Join(cwd, "nested", "bin"), "xelatex"
						pandocFlag, engineFlag = "-pandoc="+pandoc, ""
					case "auto cwd outward", "auto cwd prefix sibling":
						dir = cwd + "-tools"
					}
					must(os.MkdirAll(dir, 0700))
					if tc.mode == "auto cwd prefix sibling" {
						must(os.Symlink(pandoc, filepath.Join(dir, name)))
						path = dir
						break
					}
					shadow(filepath.Join(dir, name))
					earlier := filepath.Join(base, "earlier")
					switch tc.mode {
					case "auto cwd alias child":
						must(os.Symlink(cwd, earlier))
						dir = filepath.Join(earlier, "bin")
					case "auto cwd executable alias":
						must(os.Mkdir(earlier, 0700))
						must(os.Symlink(filepath.Join(dir, name), filepath.Join(earlier, name)))
						dir = earlier
					case "auto cwd outward":
						link := filepath.Join(cwd, "outward")
						must(os.Symlink(dir, link))
						dir = link
					}
					path = dir + ":" + base
				case "auto cwd alias", "auto dangling link", "auto not executable", "auto directory":
					earlier := filepath.Join(base, "earlier")
					if tc.mode == "auto cwd alias" {
						shadow(filepath.Join(cwd, "pandoc"))
						must(os.Symlink(cwd, earlier))
					} else {
						must(os.Mkdir(earlier, 0700))
						candidate := filepath.Join(earlier, "pandoc")
						switch tc.mode {
						case "auto dangling link":
							must(os.Symlink("missing", candidate))
						case "auto not executable":
							write(candidate, "not executable")
						case "auto directory":
							must(os.Mkdir(candidate, 0700))
						}
					}
					path = earlier + ":" + base
				case "auto unsupported config":
					path = ""
				}
			}
			switch tc.mode {
			case "empty explicit xelatex":
				pandocFlag, engineFlag, path = "", "-xelatex=", base
			case "invalid explicit pandoc":
				pandocFlag, path = "-pandoc=pandoc", base
			}
			for _, flag := range []string{pandocFlag, engineFlag} {
				if flag != "" {
					args = append(args, flag)
				}
			}
			if !managed {
				workspace := work
				if tc.mode == "empty workspace" {
					workspace = ""
				}
				args = append(args, "-workspace="+workspace)
			}
			if tc.mode == "duplicate config" {
				args = append(args, "--config=elsewhere")
			}
			if tc.mode == "duplicate destination" {
				args = append(args, "--publish-dir=elsewhere")
			}
			if tc.mode == "duplicate pandoc" {
				args = append(args, "--pandoc=")
			}
			if tc.mode == "duplicate xelatex" {
				args = append(args, "--xelatex=")
			}
			cmd := exec.Command(os.Args[0], args...)
			cmd.Dir = cwd
			if tc.mode == "managed invalid temp" {
				tempAlias = filepath.Join(temp, "missing")
			}
			cmd.Env = []string{"PDFQUAL_TEST_ENTRY=1", "GORACE=atexit_sleep_ms=0", "TMPDIR=" + tempAlias, "PATH=" + path}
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
			for path, want := range assets {
				got, err := os.ReadFile(path)
				must(err)
				if !bytes.Equal(got, want) {
					t.Fatalf("image changed: %s", path)
				}
			}
			entries, err := os.ReadDir(publications)
			must(err)
			switch {
			case tc.code == 0:
				if len(entries) != 1 || entries[0].Name() != leaf {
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
			case tc.mode == "existing" || tc.mode == "managed existing":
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
			case tc.mode == "managed empty destination appears":
				pair, err := os.ReadDir(output)
				must(err)
				if len(entries) != 1 || len(pair) != 0 {
					t.Fatal("replaced the empty destination or retained stage")
				}
			default:
				if len(entries) != 0 {
					t.Fatalf("partial publication: %v", entries)
				}
			}
			entries, err = os.ReadDir(temp)
			must(err)
			if len(entries) != 0 {
				t.Fatalf("temporary root retained entries: %v", entries)
			}
			entries, err = os.ReadDir(work)
			must(err)
			var workNames []string
			for _, entry := range entries {
				workNames = append(workNames, entry.Name())
			}
			if (managed || tc.calls == 0) && len(workNames) != 0 || !managed && tc.calls != 0 && !reflect.DeepEqual(workNames, []string{"toolkit"}) {
				t.Fatalf("execution entries: %v", entries)
			}
		})
	}
}

func configureProjectImages(t *testing.T, mode, base, project string, chapters map[string]string) (analysis, checkRender string, assets map[string][]byte) {
	t.Helper()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	write := func(path, body string) {
		t.Helper()
		must(os.WriteFile(path, []byte(body), 0600))
	}
	assets = make(map[string][]byte)
	illustration := func(target, source string, nodes ...map[string]any) {
		if source == "" {
			source = "![Caption](" + target + ")\n"
		}
		chapters["text/lesson-3.md"] += "\n" + source
		if len(nodes) == 0 {
			nodes = []map[string]any{imageAST(target, "", "", "")}
		}
		data, err := json.Marshal(map[string]any{
			"pandoc-api-version": []int{1, 23, 1},
			"meta":               map[string]any{},
			"blocks":             nodes,
		})
		must(err)
		write(filepath.Join(base, "analysis-fixture"), string(data))
		analysis = fmt.Sprintf("/bin/cp '%s' \"$out\"", filepath.Join(base, "analysis-fixture"))
	}
	storeImage := func(name string, data []byte) {
		t.Helper()
		path := filepath.Join(project, name)
		write(path, string(data))
		assets[path] = data
	}
	switch mode {
	case "illustrated":
		must(os.Mkdir(filepath.Join(project, "text/figures"), 0700))
		storeImage("text/figures/gráfico azul.PNG", qualificationImage(t, false, 8, 3))
		storeImage("text/portrait.jpeg", qualificationImage(t, true, 3, 8))
		storeImage("text/landscape.jpg", qualificationImage(t, true, 8, 3))
		illustration("", "![Caption](<figures/gráfico azul.PNG>){width=37.5%}\n\n![Caption][portrait]\n\n![Caption](figures/gráfico%20azul.PNG)\n\n![Caption](landscape.jpg){width=100%}\n\n![Caption](portrait.jpeg){width=100%}\n\n[portrait]: portrait.jpeg\n",
			imageAST("figures/gráfico%20azul.PNG", "width", "37.5%", "fig:"),
			imageAST("portrait.jpeg", "", "", "fig:"),
			imageAST("figures/gráfico%20azul.PNG", "", "", "fig:"),
			imageAST("landscape.jpg", "width", "100%", "fig:"),
			imageAST("portrait.jpeg", "width", "100%", "fig:"))
		checkRender = fmt.Sprintf(`
[ "$resource" = "$TMPDIR" ] || exit 10
set -- "$TMPDIR"/image-*
[ "$#" = 3 ] || exit 11
/bin/test -f "$TMPDIR/image-1.png" && /usr/bin/cmp -s "$TMPDIR/image-1.png" '%s' || exit 12
/usr/bin/cmp -s "$TMPDIR/image-2.jpeg" '%s' || exit 13
/usr/bin/cmp -s "$TMPDIR/image-3.jpg" '%s' || exit 14
ast=$(/bin/cat "$input")
caption='[{"c":"Caption","t":"Str"}]'
case "$ast" in
  *'["",[],[["width","37.5%%"],["height","75%%"]]],'"$caption"',["image-1.png","fig:"]'*\
'["",[],[]],'"$caption"',["image-2.jpeg","fig:"]'*\
'["",[],[]],'"$caption"',["image-1.png","fig:"]'*\
'["",[],[["width","100%%"],["height","75%%"]]],'"$caption"',["image-3.jpg","fig:"]'*\
'["",[],[["width","100%%"],["height","75%%"]]],'"$caption"',["image-2.jpeg","fig:"]'*) ;;
  *) exit 16;;
esac
`, filepath.Join(project, "text/figures/gráfico azul.PNG"), filepath.Join(project, "text/portrait.jpeg"), filepath.Join(project, "text/landscape.jpg"))
	case "literal image code":
		literal := "![not a resource](https://example.invalid/a.png)"
		illustration("", "```markdown\n"+literal+"\n```\n\n`"+literal+"`\n",
			map[string]any{"t": "CodeBlock", "c": []any{[]any{"", []string{"markdown"}, []string{}}, literal}},
			map[string]any{"t": "Para", "c": []any{map[string]any{"t": "Code", "c": []any{[]any{"", []string{}, []string{}}, literal}}}})
		checkRender = fmt.Sprintf(`
ast=$(/bin/cat "$input")
case "$ast" in *'"%s"'*'"CodeBlock"'*'"%s"'*'"Code"'*) ;; *) exit 17;; esac
`, literal, literal)
	case "remote image":
		illustration("https://example.invalid/a.png", "![Caption][asset]\n\n[asset]: https://example.invalid/a.png\n")
	case "data image":
		illustration("data:image/png;base64,AAAA", "")
	case "missing image":
		illustration("missing.png", "")
	case "traversing image":
		storeImage("escape.png", qualificationImage(t, false, 1, 1))
		illustration("%2e%2e/escape.png", "")
	case "absolute image":
		storeImage("escape.png", qualificationImage(t, false, 1, 1))
		illustration(filepath.Join(project, "escape.png"), "")
	case "image outside chapters":
		storeImage("root-only.png", qualificationImage(t, false, 1, 1))
		illustration("root-only.png", "")
	case "symlink image":
		storeImage("escape.png", qualificationImage(t, false, 1, 1))
		must(os.Symlink("../escape.png", filepath.Join(project, "text/alias.png")))
		illustration("alias.png", "")
	case "symlink image directory":
		must(os.Mkdir(filepath.Join(project, "external"), 0700))
		storeImage("external/escape.png", qualificationImage(t, false, 1, 1))
		must(os.Symlink("../external", filepath.Join(project, "text/alias")))
		illustration("alias/escape.png", "")
	case "FIFO image":
		must(unix.Mkfifo(filepath.Join(project, "text/pipe.png"), 0600))
		illustration("pipe.png", "")
	case "corrupt image", "truncated image", "mismatched image", "unsupported image extension":
		data, name := qualificationImage(t, false, 1, 1), "asset.png"
		switch mode {
		case "corrupt image":
			data = []byte("not an image")
		case "truncated image":
			data = data[:len(data)-12]
		case "mismatched image":
			name = "asset.jpeg"
		case "unsupported image extension":
			name = "asset.gif"
		}
		storeImage("text/"+name, data)
		illustration(name, "")
	case "image file limit", "image pixel limit":
		w, h := 1, 1
		if mode == "image pixel limit" {
			w, h = 6000, 4001
		}
		path := filepath.Join(project, "text/large.png")
		storeImage("text/large.png", qualificationImage(t, false, w, h))
		if mode == "image file limit" {
			must(os.Truncate(path, 20<<20+1))
			data, err := os.ReadFile(path)
			must(err)
			assets[path] = data
		}
		illustration("large.png", "")
	case "image total bytes limit", "image total pixel limit", "image count limit":
		w, h, count := 1, 1, 129
		if mode == "image total bytes limit" {
			count = 7
		} else if mode == "image total pixel limit" {
			w, h, count = 6000, 4000, 5
		}
		data := qualificationImage(t, false, w, h)
		if mode == "image total bytes limit" {
			// A valid ancillary PNG chunk makes seven distinct files
			// each fit the 20 MiB ceiling but exceed 128 MiB together.
			chunk := make([]byte, (19<<20)+12)
			binary.BigEndian.PutUint32(chunk, 19<<20)
			copy(chunk[4:], "ruSt")
			binary.BigEndian.PutUint32(chunk[len(chunk)-4:], crc32.ChecksumIEEE(chunk[4:len(chunk)-4]))
			end := bytes.Clone(data[len(data)-12:])
			data = append(append(data[:len(data)-12], chunk...), end...)
		}
		var source strings.Builder
		var nodes []map[string]any
		for i := range count {
			name := fmt.Sprintf("asset-%d.png", i)
			storeImage("text/"+name, data)
			fmt.Fprintf(&source, "![Caption](%s)\n\n", name)
			nodes = append(nodes, imageAST(name, "", "", ""))
		}
		illustration("", source.String(), nodes...)
	case "overwide image", "zero width image", "non-percent width", "image height":
		key, value := "width", "100.01%"
		switch mode {
		case "zero width image":
			value = "0%"
		case "non-percent width":
			value = "50px"
		case "image height":
			key, value = "height", "50%"
		}
		storeImage("text/asset.png", qualificationImage(t, false, 1, 1))
		illustration("asset.png", "![Caption](asset.png){"+key+"="+value+"}\n", imageAST("asset.png", key, value, ""))
	case "invalid analysis", "analysis file limit":
		illustration("asset.png", "")
		file := filepath.Join(base, "analysis-fixture")
		if mode == "analysis file limit" {
			analysis = `/bin/dd if=/dev/zero of="$out" bs=1048576 count=33 2>/dev/null
[ "$(/usr/bin/stat -f %z "$out")" -le 33554432 ] || exit 21
`
		} else {
			write(file, `{"blocks":[`)
		}
	}
	return analysis, checkRender, assets
}

func qualificationImage(t *testing.T, isJPEG bool, w, h int) []byte {
	t.Helper()
	pixels := image.NewGray(image.Rect(0, 0, w, h))
	var data bytes.Buffer
	var err error
	if isJPEG {
		err = jpeg.Encode(&data, pixels, nil)
	} else {
		err = png.Encode(&data, pixels)
	}
	if err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

func imageAST(target, key, value, title string) map[string]any {
	options := [][]string{}
	if key != "" {
		options = append(options, []string{key, value})
	}
	return map[string]any{"t": "Para", "c": []any{map[string]any{
		"t": "Image", "c": []any{
			[]any{"", []string{}, options},
			[]any{map[string]any{"t": "Str", "c": "Caption"}},
			[]string{target, title},
		},
	}}}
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
