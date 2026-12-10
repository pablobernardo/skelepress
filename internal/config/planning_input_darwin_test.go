//go:build !ios

package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestLoadForPlanning(t *testing.T) {
	fixture, err := os.ReadFile("../../tests/fixtures/valid-missing-template.config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	base := strings.Replace(string(fixture), "output:\n", "output:\n  html:\n    custom_css: [style.css]\n", 1)
	const metadata = `  metadata:
    z-last: "first value"
    "a\u0020key": "second value"
    middle: "third value"
`
	const validCSS = "body { font-family: 'Mañana'; }\n"
	withMetadata := func(block string) string {
		return strings.Replace(base, "document:\n", "document:\n"+block, 1)
	}
	write := func(t *testing.T, path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("ordered admitted metadata and original selection", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, "declared", "child"), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(filepath.Join(dir, "declared", "chapters"), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("declared/child", filepath.Join(dir, "jump")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("../source.yaml", filepath.Join(dir, "declared", "config.yaml")); err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(dir, "source.yaml"), withMetadata(metadata))
		write(t, filepath.Join(dir, "declared", "style.css"), validCSS)
		t.Chdir(dir)
		cwd, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		const relative = "jump/../config.yaml"
		absolute := cwd + "/" + relative
		for _, selected := range []string{relative, absolute} {
			got, failure := LoadForPlanning(selected)
			if !reflect.DeepEqual(failure, ValidationMessage{}) {
				t.Fatalf("LoadForPlanning(%q) failed: %#v", selected, failure)
			}
			if got.SelectedPath != absolute {
				t.Errorf("selected path = %q, want %q", got.SelectedPath, absolute)
			}
			if want := []MetadataKey{{Name: "z-last", Plain: true}, {Name: "a key"}, {Name: "middle", Plain: true}}; !slices.Equal(got.MetadataKeys, want) {
				t.Errorf("metadata order = %v, want %v", got.MetadataKeys, want)
			}
			doc, _ := got.Value["document"].(map[string]any)
			wantMetadata := map[string]any{"z-last": "first value", "a key": "second value", "middle": "third value"}
			if got.Value["version"] != json.Number("1") || !reflect.DeepEqual(doc["metadata"], wantMetadata) {
				t.Errorf("admitted version and metadata = %#v, %#v", got.Value["version"], doc["metadata"])
			}
		}
	})

	for _, tt := range []struct {
		name, config, css string
		want              ValidationMessage
	}{
		{"unavailable", "", validCSS, ValidationMessage{"validate.error.invalid_path", []string{"{field}", "-c", "{detail}", "…"}}},
		{"duplicate metadata key", withMetadata(metadata + "    z-last: duplicate\n"), validCSS,
			ValidationMessage{Key: "validate.error.yaml_invalid_generic"}},
		{"schema rejection before resources", withMetadata("  metadata: {private-key: false}\n"), "\xff",
			ValidationMessage{"validate.error.field_type", []string{"{label}", "document.metadata.…", "{type}", "string"}}},
		{"public semantic rejection", strings.Replace(withMetadata(metadata), "  html:\n", "  html:\n    reader: false\n", 1), validCSS,
			ValidationMessage{"validate.error.html_reader_required", []string{"{option}", "output.html.custom_css", "{value}", "…"}}},
		{"strict public CSS before chapters", withMetadata(metadata), "\xff",
			ValidationMessage{"validate.error.html_custom_css_file", []string{"{index}", "0", "{path}", "…"}}},
		{"missing chapters", withMetadata(metadata), validCSS,
			ValidationMessage{"validate.error.invalid_chapters_dir", []string{"{path}", "…"}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			selected := filepath.Join(dir, "config.yaml")
			write(t, filepath.Join(dir, "style.css"), tt.css)
			if tt.config != "" {
				write(t, selected, tt.config)
			}
			project := os.DirFS(dir)
			before := configFixtureInventory(t, project)
			got, failure := LoadForPlanning(selected)
			if !reflect.DeepEqual(got, PlanningInput{}) {
				t.Errorf("rejection returned partial input: %#v", got)
			}
			if !reflect.DeepEqual(failure, tt.want) {
				t.Errorf("planning diagnostic = %#v, want %#v", failure, tt.want)
			}
			if validation := ValidateFile(selected); !reflect.DeepEqual(validation, tt.want) {
				t.Errorf("validation diagnostic = %#v, want %#v", validation, tt.want)
			}
			if after := configFixtureInventory(t, project); !reflect.DeepEqual(after, before) {
				t.Error("rejection changed the project inventory")
			}
			if tt.name == "strict public CSS before chapters" {
				value, err := validateConfigFile(dir, "config.yaml", dir)
				expectSchemaDiagnostic(t, err, "invalid_chapters_dir", "", "/*/*")
				if value != nil {
					t.Error("internal rejection returned a partial value")
				}
			}
		})
	}
}
