//go:build !ios

package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestValidateConfigFileResourcesDarwin(t *testing.T) {
	fixture, err := os.ReadFile("../../tests/fixtures/valid.config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	project := filepath.Join(root, "effective", "project")
	toolkit := filepath.Join(root, "toolkit")
	for _, dir := range []string{
		"effective/project/chapters", "effective/ project ", "physical", "toolkit/templates", "other/child", "other/linked-chapters",
	} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{
		"effective/project/local.tex", "effective/ project / style.css ", "other/meta.yaml",
		"toolkit/templates/book.tex", "toolkit/templates/unlisted.tex",
	} {
		if err := os.WriteFile(filepath.Join(root, file), []byte("fixture\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for name, target := range map[string]string{
		"effective/config.yaml":       "../physical/config.yaml",
		"effective/project/meta-link": "../../other/meta.yaml",
		"effective/project/dir-link":  "chapters",
		"effective/project/dangling":  "missing.yaml",
		"effective/project/jump":      "../../other/child",
		"effective/project/base-link": "../../other/child",
		"effective/project/loop":      "loop",
	} {
		if err := os.Symlink(target, filepath.Join(root, name)); err != nil {
			t.Fatal(err)
		}
	}

	// Each link uses its predecessor twice, but the complete chain resolves
	// to the same directory. Repeated targets must not expand exponentially.
	chain := "."
	for i := 0; i <= 22; i++ {
		target := chain + "/" + chain
		chain = "repeat-" + strconv.Itoa(i)
		if err := os.Symlink(target, filepath.Join(project, chain)); err != nil {
			t.Fatal(err)
		}
	}

	q := strconv.Quote
	metadata := q(filepath.Join(root, "other", "meta.yaml"))
	const literalPathsCase = "effective config parent and literal CSS versus trimmed validation base"
	type fields struct{ base, css, chapters, template, metadata, filters string }
	for _, tc := range []struct {
		name                    string
		fields                  fields
		extra                   []string
		category, keyword, path string
	}{
		{name: literalPathsCase},
		{name: "project template and absolute outside resource", fields: fields{base: q(project), css: "[]", template: q("./local.tex"), metadata: metadata}},
		{name: "physical base before project-relative checks", fields: fields{base: q("project/base-link/.."), css: "[]", chapters: q("linked-chapters"), metadata: q("meta.yaml")}},
		{name: "symlink parent traversal in relative operand", fields: fields{chapters: q("jump/../linked-chapters")}},
		{name: "missing relative component canceled by parent traversal", fields: fields{chapters: q("missing/../chapters")}},
		{name: "relative chapter traversal cancels a cyclic link", fields: fields{chapters: q("loop/../chapters")}},
		{name: "checked base traversal cancels a cyclic link", fields: fields{base: q("project/loop/.."), css: "[]"}},
		{name: "absolute chapter traversal does not cancel a cyclic link", fields: fields{chapters: q(project + "/loop/../chapters")}, category: "invalid_chapters_dir", path: "/*/*"},
		{name: "repeated links resolve to the original project directory", fields: fields{chapters: q(chain + "/chapters")}},
		{name: "optional paths do not require a separate project base stat", fields: fields{base: q("missing"), css: "[]", chapters: q(" "), template: q(" "), metadata: q(""), filters: `["", " "]`}},
		{name: "absolute file operand strips dot and trailing separator like legacy Path", fields: fields{metadata: q(root + "/other/./meta.yaml/./")}},
		{name: "absolute operand retains native parent traversal", fields: fields{metadata: q(root + "/missing/../other/meta.yaml")}, category: "invalid_metadata_file", path: "/*/*"},
		{name: "schema rejection precedes resources", fields: fields{css: `["missing"]`}, extra: []string{"  toc_depth: 2", "  toc_depth: false"}, category: "schema_validation", keyword: "type", path: "/*/*"},
		{name: "literal CSS regular-file check precedes chapters", fields: fields{css: `[" style.css ", "."]`, chapters: q("missing")}, category: "html_custom_css_file", path: "/*/*/*/1"},
		{name: "chapter type takes priority over template", fields: fields{chapters: q("meta-link"), template: q("unlisted")}, category: "invalid_chapters_dir", path: "/*/*"},
		{name: "unlisted bare name rejected before metadata", fields: fields{template: q("unlisted"), metadata: q("missing")}, category: "unknown_template_name", path: "/*/*"},
		{name: "missing shipped template rejected", fields: fields{template: q("book-manual")}, category: "invalid_template", path: "/*/*"},
		{name: "project template must be a regular file", fields: fields{template: q("./chapters")}, category: "invalid_template", path: "/*/*"},
		{name: "dangling metadata symlink rejected before filters", fields: fields{metadata: q("dangling"), filters: `["missing.lua"]`}, category: "invalid_metadata_file", path: "/*/*"},
		{name: "metadata symlink cycle is redacted", fields: fields{metadata: q("loop")}, category: "invalid_metadata_file", path: "/*/*"},
		{name: "blank filters skipped without shifting later index", fields: fields{filters: `["", ` + metadata + `, " chapters ", "missing.lua"]`}, category: "invalid_extra_filter", path: "/*/*/2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			use := func(value, fallback string) string {
				if value == "" {
					return fallback
				}
				return value
			}
			replacements := []string{
				"  base_dir: .", "  base_dir: " + use(tc.fields.base, q(" project ")),
				"output:\n", "output:\n  html:\n    custom_css: " + use(tc.fields.css, `[" style.css "]`) + "\n",
				`  chapters_dir: "chapters"`, "  chapters_dir: " + use(tc.fields.chapters, q("\x1c dir-link \u00a0")),
				`  template: "templates/default.tex"`, "  template: " + use(tc.fields.template, q(" book ")),
				`  metadata_file: "metadata.yaml"`, "  metadata_file: " + use(tc.fields.metadata, q("meta-link")),
				"  extra_lua_filters: []", "  extra_lua_filters: " + use(tc.fields.filters, "["+metadata+"]"),
			}
			contents := strings.NewReplacer(append(replacements, tc.extra...)...).Replace(string(fixture))
			physical := filepath.Join(root, "physical", "config.yaml")
			if err := os.WriteFile(physical, []byte(contents), 0600); err != nil {
				t.Fatal(err)
			}
			value, err := validateConfigFile(root, "effective/config.yaml", toolkit)
			if tc.category != "" {
				expectSchemaDiagnostic(t, err, tc.category, tc.keyword, tc.path)
				if value != nil {
					t.Fatal("rejected configuration returned a partial value")
				}
			} else if err != nil || value["version"] != json.Number("1") {
				t.Fatalf("expected successful validation and exact version token, got error %v and version %v", err, value["version"])
			}
			if tc.name == literalPathsCase {
				project, _ := value["project"].(map[string]any)
				if got := project["base_dir"]; got != " project " {
					t.Errorf("returned project.base_dir = %#v, want %q", got, " project ")
				}
				output, _ := value["output"].(map[string]any)
				html, _ := output["html"].(map[string]any)
				if css, ok := html["custom_css"].([]any); !ok || len(css) != 1 || css[0] != " style.css " {
					t.Errorf("returned output.html.custom_css = %#v, want one string %q", html["custom_css"], " style.css ")
				}
				input, _ := value["input"].(map[string]any)
				if got := input["chapters_dir"]; got != "\x1c dir-link \u00a0" {
					t.Errorf("returned input.chapters_dir = %#v, want %q", got, "\x1c dir-link \u00a0")
				}
			}
			after, err := os.ReadFile(physical)
			if err != nil || string(after) != contents {
				t.Fatalf("validation changed the selected configuration: %v", err)
			}
		})
	}
}

func TestConfigCheckPathGrowingTailAllocationDarwin(t *testing.T) {
	dir := t.TempDir()
	const links, suffix = 96, 32
	name := "missing"
	for i := 0; i < links; i++ {
		target := name + strings.Repeat("/x", suffix)
		name = "tail-" + strconv.Itoa(i)
		if err := os.Symlink(target, filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	want, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	// Cancel the unresolved components and return to the real directory.
	expression := dir + "/" + name + "/" + strings.Repeat("../", links*suffix+1)
	if got, ok := resolveConfigCheckPath(expression); !ok || got != want {
		t.Fatalf("resolution = %q, %t; want %q, true", got, ok, want)
	}
	measured := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			resolveConfigCheckPath(expression)
		}
	})
	// Leave ample room for syscall and map allocations but not one full tail
	// copy per cached link. This checks bytes allocated, not elapsed time.
	if allocated := measured.AllocedBytesPerOp(); allocated > 1<<20 {
		t.Fatalf("one growing-tail resolution allocated %d bytes; want at most 1 MiB", allocated)
	}
}

func TestValidateConfigCaseAliasBudgetDarwin(t *testing.T) {
	fixture, err := os.ReadFile("../../tests/fixtures/valid.config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	contents := strings.NewReplacer(`chapters_dir: "chapters"`, `chapters_dir: "step/chapters"`,
		`template: "templates/default.tex"`, `template: " "`, `metadata_file: "metadata.yaml"`, `metadata_file: ""`).Replace(string(fixture))
	lower := strings.Repeat("d", 48)
	upper := strings.ToUpper(lower)
	for _, tc := range []struct {
		name   string
		depth  int
		reject bool
	}{
		{"aliases within budget", 3, false},
		{"case alias expansion exceeds budget", 11, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for _, name := range []string{"chapters", lower} {
				if err := os.Mkdir(filepath.Join(root, name), 0700); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := os.Stat(filepath.Join(root, upper)); os.IsNotExist(err) {
				t.Skip("requires case-insensitive APFS")
			} else if err != nil {
				t.Fatal(err)
			}
			parent := root
			for range tc.depth {
				// Both branches return to this parent on a case-insensitive volume.
				if err := os.Symlink(lower+"/step/../"+upper+"/step/..", filepath.Join(parent, "step")); err != nil {
					t.Fatal(err)
				}
				parent = filepath.Join(parent, lower)
				if err := os.MkdirAll(parent, 0700); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink(".", filepath.Join(parent, "step")); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "config.yaml"), []byte(contents), 0600); err != nil {
				t.Fatal(err)
			}
			value, err := validateConfigFile(root, "config.yaml", root)
			if tc.reject {
				expectSchemaDiagnostic(t, err, "invalid_chapters_dir", "", "/*/*")
				if value != nil {
					t.Fatal("budget exhaustion returned partial configuration")
				}
			} else if err != nil || value == nil {
				t.Fatalf("within-budget case aliases must work: %v", err)
			}
		})
	}
}

func TestConfigCheckPathLexicalBudgetDarwin(t *testing.T) {
	for _, tc := range []struct{ name, path string }{
		{"component limit", "/" + strings.Repeat("./", 16385)},
		{"path byte limit", "/" + strings.Repeat("/", 1<<20)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if result, ok := resolveConfigCheckPath(tc.path); ok || result != "" {
				t.Fatalf("budget exhaustion returned %q, %t", result, ok)
			}
		})
	}
}

func TestValidateConfigFileDarwinPreservesAdmission(t *testing.T) {
	root := t.TempDir()
	for _, tc := range []struct {
		selection string
		want      error
	}{
		{"", errConfigPathRequired},
		{"absent.yaml", errConfigFileUnavailable},
		{".", errConfigFileUnsupported},
	} {
		t.Run(tc.want.Error(), func(t *testing.T) {
			value, err := validateConfigFile(root, tc.selection, root)
			if value != nil || !errors.Is(err, tc.want) || err.Error() != tc.want.Error() || errors.Unwrap(err) != nil {
				t.Fatalf("value = %v, error = %v; want nil and %v", value, err, tc.want)
			}
		})
	}
}
