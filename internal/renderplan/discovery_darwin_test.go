//go:build arm64 && !ios

package renderplan

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

const discoveryFixtureCount = 13

func discoveryProject(t *testing.T, root string, extraNames ...string) (string, []byte) {
	t.Helper()
	project := t.TempDir()
	dir := filepath.Join(project, "physical", "chapter files")
	for _, p := range []string{filepath.Join(dir, "dir.md"), filepath.Join(project, "physical", "hop"), filepath.Join(project, "empty")} {
		if err := os.MkdirAll(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, link := range [][2]string{{"physical/hop", filepath.Join(project, "bridge")}, {"missing", filepath.Join(dir, "dangling.md")}, {"chapter-2.md", filepath.Join(dir, "linked.md")}} {
		if err := os.Symlink(link[0], link[1]); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range append([]string{
		"chapter-10.md", "chapter-2.md", "chapter-02.md",
		"chapter-" + strings.Repeat("9", 100) + ".md", "2-start.md",
		".md", ".hidden.md", "skip-café.MD", "dir.md/nested.md", "space [a] \\ mark.md",
		"A2.md", "a10.md",
	}, extraNames...) {
		writeDiscoveryFixture(t, filepath.Join(dir, name), []byte("# Chapter\n"))
	}
	// Use the same schema-valid fixture as the minimal integration project.
	data, err := os.ReadFile(filepath.Join(root, "tests/integration/minimal-project/skelepress.config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := strings.NewReplacer(
		"  explicit_files:\n    - \"01-intro.md\"", "  explicit_files: []",
		"chapters_dir: \"chapters\"", "chapters_dir: \"./bridge//../chapter files\"",
		"dir: \"output\"", "dir: \"uncreated/output\"",
		"${date:YYYYMMDD}", "fixed",
	).Replace(string(data))
	return project, []byte(cfg)
}

// Recorded from bin/skelepress render --dry-run --json --formats pdf at
// a4f03f5cc851eaf76151684322f79bef0dee822b. Substitute only the roots;
// keep the symlink traversal literal and inject the recorded date below.
func discoveryReference(root, project string, names ...string) PDFInputs {
	out := project + "/uncreated/output/ci-minimal-fixed"
	for i, name := range names {
		names[i] = project + "/bridge/../chapter files/" + name
	}
	return PDFInputs{Chapters: names, Argv: []string{
		"pandoc", out + ".md", "--pdf-engine=pdflatex", "--template=" + root + "/templates/default.tex",
		"--lua-filter=" + root + "/filters/inline-code-breaks.lua",
		"--lua-filter=" + root + "/filters/heading-page-break.lua",
		"-V", "fig-pos=!htbp", "--resource-path=" + project + "/chapters:" + project,
		"-V", "title=CI Minimal Render", "-V", "babel-lang=english",
		"--metadata", "titlepage=true", "-o", out + ".pdf",
	}}
}

func manualReference(root string) PDFInputs {
	manual := root + "/examples/manual"
	dir := manual + "/chapters/"
	out := root + "/examples/.output/manual/honest-machine-manual-20270101"
	return PDFInputs{
		Chapters: []string{
			dir + "01-overview.md", dir + "02-installation.md", dir + "03-operation.md",
			dir + "04-error-codes.md", dir + "05-maintenance.md", dir + "05a-visual-check.md", dir + "06-appendix.md",
		},
		Argv: []string{
			"pandoc", out + ".md", "--pdf-engine=xelatex", "--template=" + root + "/templates/default.tex",
			"--lua-filter=" + root + "/filters/emoji.lua", "--lua-filter=" + root + "/filters/mermaid.lua",
			"--lua-filter=" + root + "/filters/inline-code-breaks.lua",
			"--lua-filter=" + root + "/filters/heading-page-break.lua",
			"--lua-filter=" + manual + "/filters/mark-check.lua",
			"--toc", "--toc-depth=3", "--number-sections", "-V", "fig-pos=!htbp",
			"--resource-path=" + manual + "/chapters:" + manual + "/media:" + manual,
			"-V", "title=The Honest Machine", "-V", "subtitle=Operator's Manual, first edition",
			"-V", "publisher=Public Domain Press", "-V", "author=The Example Maintainers",
			"-V", "date=2026", "-V", "rights=CC0 1.0 Universal — public domain dedication",
			"--metadata", "keywords=manual, verification, evidence, fictional device",
			"--metadata", "subject=Example manual for the skelepress toolkit",
			"-V", "babel-lang=english", "--metadata", "titlepage=true", "-o", out + ".pdf",
		},
	}
}

func TestPDFDiscoveryReference(t *testing.T) {
	date := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	long := "chapter-" + strings.Repeat("9", 100) + ".md"
	root := manualRoot(t)
	project, cfg := discoveryProject(t, root)
	mixed, mixedCfg := discoveryProject(t, root, "digit-11.md", garayChapter)
	outside := t.TempDir()
	for _, tc := range []struct {
		name, cwd, config, rejection string
		want                         PDFInputs
		fixture                      []byte
		replace                      [2]string
	}{
		{name: "ASCII natural", cwd: project, config: "natural.yaml", fixture: cfg, want: discoveryReference(root, project,
			"2-start.md", ".hidden.md", ".md", "A2.md", "a10.md", "chapter-2.md", "chapter-02.md",
			"chapter-10.md", long, "dangling.md", "dir.md", "linked.md", "space [a] \\ mark.md")},
		{name: "mixed alphabetical", cwd: mixed, config: "alphabetical.yaml", fixture: mixedCfg, want: discoveryReference(root, mixed,
			".hidden.md", ".md", "2-start.md", "A2.md", "a10.md", "chapter-02.md", "chapter-10.md",
			"chapter-2.md", long, "dangling.md", "digit-11.md", garayChapter, "dir.md", "linked.md", "space [a] \\ mark.md"),
			replace: [2]string{"order: natural", "order: alphabetical"}},
		{name: "natural rejects Garay digit", cwd: mixed, config: "garay.yaml", fixture: mixedCfg,
			rejection: "pdf_non_ascii_natural_chapter"},
		{name: "explicit accepts Garay digit", cwd: mixed, config: "garay-explicit.yaml", fixture: mixedCfg, want: discoveryReference(root, mixed, garayChapter, "digit-11.md"),
			replace: [2]string{"explicit_files: []", `explicit_files: ["` + garayChapter + `", "digit-11.md"]`}},
		{name: "no matches", cwd: project, config: "empty.yaml", fixture: cfg, rejection: "pdf_no_chapters",
			replace: [2]string{"./bridge//../chapter files", "empty"}},
		{name: "unsupported glob", cwd: project, config: "unsupported.yaml", fixture: cfg, rejection: "pdf_unsupported_chapter_glob",
			replace: [2]string{`glob: "*.md"`, `glob: "chapter-*.md"`}},
		{name: "format-selected explicit chapters", cwd: project, config: "mixed-explicit.yaml", fixture: cfg, want: discoveryReference(root, project,
			"chapter-10.md", "chapter-2.md", ".hidden.md", "chapter-10.md"),
			replace: [2]string{"explicit_files: []", `explicit_files: [chapter-10.md, {file: missing.md, formats: [epub]}, {file: chapter-2.md, formats: [epub, pdf]}, {file: .hidden.md}, {file: chapter-10.md, formats: [pdf]}]`}},
		{name: "all explicit chapters excluded", cwd: project, config: "excluded.yaml", fixture: cfg, rejection: "pdf_no_chapters",
			replace: [2]string{"explicit_files: []", `explicit_files: [{file: missing.md, formats: [epub, html]}]`}},
		{name: "explicit manual", cwd: root, config: "examples/manual/skelepress.config.yaml", want: manualReference(root)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			absolute := filepath.Join(tc.cwd, tc.config)
			if tc.fixture != nil {
				data := tc.fixture
				if tc.replace[0] != "" {
					data = bytes.Replace(data, []byte(tc.replace[0]), []byte(tc.replace[1]), 1)
				}
				writeDiscoveryFixture(t, absolute, data)
			}
			want := tc.want
			for i, invocation := range [][2]string{{tc.cwd, tc.config}, {outside, absolute}} {
				t.Run([]string{"relative", "absolute"}[i], func(t *testing.T) {
					t.Chdir(invocation[0])
					got, err := LoadPDF(invocation[1], root, date)
					if tc.rejection != "" {
						if err == nil || err.Error() != tc.rejection || got.Chapters != nil || got.Argv != nil {
							t.Fatalf("native plan = %+v, error = %v; want no plan and %s", got, err, tc.rejection)
						}
					} else if err != nil || !slices.Equal(got.Chapters, want.Chapters) || !slices.Equal(got.Argv, want.Argv) {
						t.Fatalf("native plan:\n got %+v (%v)\nwant %+v", got, err, want)
					}
					if tc.fixture != nil {
						if _, err := os.Stat(filepath.Join(tc.cwd, "uncreated")); !os.IsNotExist(err) {
							t.Fatalf("output directory must remain absent: %v", err)
						}
					}
				})
			}
		})
	}
}

func TestPDFDiscoveryReadOnly(t *testing.T) {
	const guarded = "SKELEPRESS_TEST_GUARDED_DISCOVERY"
	if project := os.Getenv(guarded); project != "" {
		root := os.Getenv(guarded + "_ROOT")
		got, err := LoadPDF(filepath.Join(project, "config.yaml"), root, time.Now())
		if err != nil || len(got.Chapters) != discoveryFixtureCount || len(got.Argv) == 0 {
			t.Fatalf("guarded native plan = %+v, error = %v", got, err)
		}
		markdown, err := LoadPDFMarkdown(filepath.Join(project, "assembly.yaml"), root, time.Now())
		if err != nil || string(markdown) != strings.Repeat("\n# Chapter\n\n\n", 2) {
			t.Fatalf("guarded native Markdown = %q, error = %v", markdown, err)
		}
		return
	}
	if testing.Short() {
		t.Skip("macOS sandbox integration")
	}
	const sandbox = "/usr/bin/sandbox-exec"
	if _, err := os.Stat(sandbox); os.IsNotExist(err) {
		t.Skip("sandbox-exec is unavailable")
	} else if err != nil {
		t.Fatal(err)
	}
	root := manualRoot(t)
	project, cfg := discoveryProject(t, root)
	writeDiscoveryFixture(t, filepath.Join(project, "config.yaml"), cfg)
	explicit := bytes.Replace(cfg, []byte("explicit_files: []"), []byte("explicit_files: [chapter-2.md, linked.md]"), 1)
	writeDiscoveryFixture(t, filepath.Join(project, "assembly.yaml"), explicit)

	// A temporary file that is immediately removed would escape a directory
	// inventory. Kill on creation, fork or exec of any other image instead.
	const profile = `(version 1)
(allow default)
(deny file-write-create process-fork (with send-signal SIGKILL))
(deny process-exec (require-not (literal (param "TARGET"))) (with send-signal SIGKILL))`
	command := func(target string, args ...string) *exec.Cmd {
		return exec.Command(sandbox, append([]string{"-D", "TARGET=" + target, "-p", profile, target}, args...)...)
	}
	for i, script := range []string{"exit 0", `: > "$1"`, "(exit 0); :", "exec /usr/bin/true"} {
		out, err := command("/bin/bash", "--noprofile", "--norc", "-c", script, "control", filepath.Join(project, "forbidden")).CombinedOutput()
		if i == 0 && err == nil {
			continue
		}
		var exit *exec.ExitError
		if i == 0 || !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
			t.Fatalf("sandbox control %q: %v, %s", script, err, out)
		}
	}
	image, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	image, err = filepath.EvalSymlinks(image)
	if err != nil {
		t.Fatal(err)
	}
	cmd := command(image, "-test.run=^TestPDFDiscoveryReadOnly$")
	cmd.Env = append(cmd.Environ(), guarded+"="+project, guarded+"_ROOT="+root)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("guarded test: %v\n%s", err, out)
	}
}
