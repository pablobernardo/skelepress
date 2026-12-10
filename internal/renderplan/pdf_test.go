package renderplan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"

	"github.com/pablobernardo/skelepress/internal/config"
)

func pdfFixture(t *testing.T) (map[string]any, string, string, string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("PDF projection is limited to POSIX paths")
	}
	tmp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(tmp, "manual")
	chapters := []any{"01-overview.md", "02-installation.md", "03-operation.md", "04-error-codes.md",
		"05-maintenance.md", "05a-visual-check.md", "06-appendix.md"}
	if err := os.MkdirAll(filepath.Join(base, "chapters"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range chapters {
		if err := os.WriteFile(filepath.Join(base, "chapters", name.(string)), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return map[string]any{
		"version": json.Number("1"),
		"project": map[string]any{"name": "manual", "base_dir": "."},
		"document": map[string]any{
			"title": "The Honest Machine", "subtitle": "Operator's Manual, first edition",
			"author": "The Example Maintainers", "publisher": "Public Domain Press",
			"date": "2026", "rights": "CC0 1.0 Universal — public domain dedication",
			"language": "en", "titlepage": true,
			"metadata": map[string]any{"keywords": "manual, verification, evidence, fictional device", "subject": "Example manual for the skelepress toolkit"},
		},
		"input": map[string]any{"chapters_dir": "chapters", "glob": "*.md", "order": "natural", "explicit_files": chapters},
		"output": map[string]any{
			"formats": []any{"pdf", "epub"}, "dir": "../.output/manual",
			"file_prefix": "honest-machine-manual", "suffix": "${date:YYYYMMDD}", "keep_merged_markdown": false,
		},
		"pandoc": map[string]any{
			"pdf_engine": "xelatex", "toc": true, "toc_depth": json.Number("3"), "number_sections": true,
			"resource_path": []any{"chapters", "media"},
		},
		"filters": map[string]any{
			"emoji":             map[string]any{"enabled": true, "emoji_dir": "../.output/emoji", "include_ballot_icons": true},
			"mermaid":           map[string]any{"enabled": true, "output_dir": "../.output/mermaid", "background": "transparent"},
			"extra_lua_filters": []any{"filters/mark-check.lua"},
		},
		"runtime": map[string]any{"required_commands": []any{"pandoc", "xelatex", "python3", "curl", "mmdc"}, "strict": true},
		"compat":  map[string]any{"legacy_clearpage_between_h1": true},
	}, base, filepath.Join(base, "skelepress.config.yaml"), filepath.Join(tmp, "toolkit assets")
}

func TestPDFInputsManual(t *testing.T) {
	value, base, selected, toolkit := pdfFixture(t)
	out := filepath.Join(filepath.Dir(base), ".output", "manual")
	prefix := filepath.Join(out, "honest-machine-manual-20311009")
	date := time.Date(2031, 10, 9, 23, 45, 0, 0, time.FixedZone("west", -8*60*60))
	got, err := pdfInputs(value, []config.MetadataKey{{Name: "keywords"}, {Name: "subject"}}, selected, toolkit, date)
	if err != nil {
		t.Fatal(err)
	}
	want := PDFInputs{
		Chapters: []string{
			base + "/chapters/01-overview.md", base + "/chapters/02-installation.md",
			base + "/chapters/03-operation.md", base + "/chapters/04-error-codes.md",
			base + "/chapters/05-maintenance.md", base + "/chapters/05a-visual-check.md",
			base + "/chapters/06-appendix.md",
		},
		Argv: []string{
			"pandoc", prefix + ".md", "--pdf-engine=xelatex", "--template=" + toolkit + "/templates/default.tex",
			"--lua-filter=" + toolkit + "/filters/emoji.lua", "--lua-filter=" + toolkit + "/filters/mermaid.lua",
			"--lua-filter=" + toolkit + "/filters/inline-code-breaks.lua", "--lua-filter=" + toolkit + "/filters/heading-page-break.lua",
			"--lua-filter=" + base + "/filters/mark-check.lua", "--toc", "--toc-depth=3", "--number-sections",
			"-V", "fig-pos=!htbp", "--resource-path=" + base + "/chapters:" + base + "/media:" + base,
			"-V", "title=The Honest Machine", "-V", "subtitle=Operator's Manual, first edition", "-V", "publisher=Public Domain Press",
			"-V", "author=The Example Maintainers", "-V", "date=2026", "-V", "rights=CC0 1.0 Universal — public domain dedication",
			"--metadata", "keywords=manual, verification, evidence, fictional device", "--metadata", "subject=Example manual for the skelepress toolkit",
			"-V", "babel-lang=english", "--metadata", "titlepage=true", "-o", prefix + ".pdf",
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("PDF inputs:\n got %+v\nwant %+v", got, want)
	}
	if _, err := os.Stat(filepath.Dir(out)); !os.IsNotExist(err) {
		t.Fatalf("output parent should still be absent, stat error = %v", err)
	}
}

func TestPDFInputsDeclarationAndPathOrder(t *testing.T) {
	value, base, selected, toolkit := pdfFixture(t)
	physical := filepath.Join(filepath.Dir(base), "assets")
	if err := os.MkdirAll(filepath.Join(physical, "subdir"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(physical, "subdir"), base+"/link"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(base+"/chapters/03-operation.md", physical+"/linked.md"); err != nil {
		t.Fatal(err)
	}
	value["input"].(map[string]any)["explicit_files"] = []any{"../link/../linked.md", "01-overview.md"}
	value["document"] = map[string]any{
		"title": "A New _ Manual!", "subtitle": " ", "language": "fr", "titlepage": false,
		"metadata": map[string]any{"first": "literal", "second": " two "},
	}
	value["output"] = map[string]any{"dir": "link/../not-created/../missing/next", "suffix": "rev-${date:YYYYMMDD}-${date:YYYYMMDD}", "keep_merged_markdown": true}
	value["pandoc"] = map[string]any{
		"pdf_engine": "lualatex", "toc": false, "toc_depth": json.Number("3"), "number_sections": false,
		"running_headers": true, "top_level_division": "chapter", "resource_path": []any{"link/..", physical, ".", "media"},
	}
	value["filters"] = map[string]any{
		"emoji": map[string]any{"enabled": false}, "mermaid": map[string]any{"enabled": false},
		"extra_lua_filters": []any{"second.lua", "first.lua"},
	}
	got, err := pdfInputs(value, []config.MetadataKey{{Name: "second"}, {Name: "first"}}, selected, toolkit, time.Date(2032, 1, 2, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	prefix := physical + "/missing/next/a-new-manual-rev-20320102-20320102"
	want := PDFInputs{
		Chapters: []string{base + "/chapters/../link/../linked.md", base + "/chapters/01-overview.md"},
		Argv: []string{
			"pandoc", prefix + ".md", "--pdf-engine=lualatex", "--template=" + toolkit + "/templates/default.tex", "--top-level-division=chapter",
			"--lua-filter=" + toolkit + "/filters/inline-code-breaks.lua", "--lua-filter=" + toolkit + "/filters/heading-page-break.lua",
			"--lua-filter=" + base + "/second.lua", "--lua-filter=" + base + "/first.lua", "-V", "fig-pos=!htbp", "-V", "running-headers=true",
			"--resource-path=" + physical + ":" + base + ":" + base + "/media",
			"-V", "title=A New _ Manual!", "--metadata", "second= two ", "--metadata", "first=literal",
			"-V", "babel-lang=french", "--metadata", "titlepage=false", "-o", prefix + ".pdf",
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("PDF inputs:\n got %+v\nwant %+v", got, want)
	}
	for _, dir := range []string{"missing", "not-created"} {
		if _, err := os.Stat(physical + "/" + dir); !os.IsNotExist(err) {
			t.Fatalf("%s should still be absent, stat error = %v", dir, err)
		}
	}
}

func TestPDFInputsRejectUnsupported(t *testing.T) {
	for _, tt := range []struct {
		name, section, field string
		value                any
		category             string
	}{
		{"glob-only input", "input", "explicit_files", []any{}, "pdf_explicit_chapters_required"},
		{"gated chapter", "input", "explicit_files", []any{map[string]any{"file": "01-overview.md", "formats": []any{"pdf"}}}, "pdf_explicit_chapter_not_string"},
		{"missing chapter", "input", "explicit_files", []any{"missing.md"}, "pdf_explicit_chapter_not_regular"},
		{"output excludes PDF", "output", "formats", []any{"epub"}, "pdf_not_selected"},
		{"non-ASCII slug seed", "output", "file_prefix", "Édition", "pdf_non_ascii_slug_seed"},
		{"nested output name", "output", "suffix", "build/preview", "pdf_unsupported_suffix"},
		{"custom template", "pandoc", "template", "book", "pdf_custom_template_not_supported"},
		{"metadata file", "pandoc", "metadata_file", "cover.yaml", "pdf_metadata_file_not_supported"},
		{"relative cover", "document", "metadata", map[string]any{"keywords": "", "subject": "", "cover-image": "cover.png"}, "pdf_relative_cover_not_supported"},
		{"unrepresentable absolute path", "output", "dir", "//other/root", "pdf_unsupported_path"},
		{"incomplete metadata order", "document", "metadata", map[string]any{"keywords": "", "subject": "", "extra": ""}, "pdf_metadata_order_mismatch"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			value, _, selected, toolkit := pdfFixture(t)
			value[tt.section].(map[string]any)[tt.field] = tt.value
			got, err := pdfInputs(value, []config.MetadataKey{{Name: "keywords"}, {Name: "subject"}}, selected, toolkit, time.Date(2031, 10, 9, 0, 0, 0, 0, time.UTC))
			if err == nil || err.Error() != tt.category || !reflect.DeepEqual(got, PDFInputs{}) {
				t.Fatalf("PDF inputs = %+v, error = %v; want no inputs and %s", got, err, tt.category)
			}
		})
	}
}
