//go:build !ios

package config

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// TestValidateConfigFileLegacyFixturesDarwin checks the native half of the
// fixture comparison. The legacy exit status and streams are separate evidence;
// validateConfigFile is an internal function, not a CLI.
func TestValidateConfigFileLegacyFixturesDarwin(t *testing.T) {
	toolkit, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	fixtureDir := filepath.Join(toolkit, "tests", "fixtures")
	for _, tc := range []struct {
		name, fixture           string
		category, keyword, path string
	}{
		{name: "valid", fixture: "valid.config.yaml"},
		{name: "valid missing template", fixture: "valid-missing-template.config.yaml"},
		{"missing version", "invalid-missing-version.yaml", "schema_validation", "required", ""},
		{"wrong type", "invalid-type-runtime-strict.yaml", "schema_validation", "type", "/*/*"},
		{"extra key", "invalid-extra-root-field.yaml", "schema_validation", "additionalProperties", ""},
		{"missing chapters", "invalid-missing-chapters-dir.yaml", "invalid_chapters_dir", "", "/*/*"},
		{"missing template", "invalid-missing-template-path.yaml", "invalid_template", "", "/*/*"},
		{"missing metadata", "invalid-missing-metadata-file.yaml", "invalid_metadata_file", "", "/*/*"},
		{"missing filter", "invalid-missing-extra-filter-path.yaml", "invalid_extra_filter", "", "/*/*/0"},
		{"missing chapters and template", "invalid-missing-template-path.yaml", "invalid_chapters_dir", "", "/*/*"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project := t.TempDir()
			for _, dir := range []string{"chapters", "templates"} {
				if err := os.CopyFS(filepath.Join(project, dir), os.DirFS(filepath.Join(fixtureDir, dir))); err != nil {
					t.Fatal(err)
				}
			}
			for _, name := range []string{"metadata.yaml", tc.fixture} {
				data, err := os.ReadFile(filepath.Join(fixtureDir, name))
				if err != nil {
					t.Fatal(err)
				}
				if name == tc.fixture {
					if tc.name == "missing chapters and template" {
						old := []byte(`chapters_dir: "chapters"`)
						if bytes.Count(data, old) != 1 {
							t.Fatal("expected exactly one chapter operand in the fixture")
						}
						data = bytes.ReplaceAll(data, old, []byte(`chapters_dir: "missing-chapters"`))
					}
					name = "fixture.yaml"
				}
				if err := os.WriteFile(filepath.Join(project, name), data, 0600); err != nil {
					t.Fatal(err)
				}
			}

			projectFS := os.DirFS(project)
			before := configFixtureInventory(t, projectFS)
			value, err := validateConfigFile(project, "fixture.yaml", toolkit)
			if tc.category == "" {
				if err != nil {
					t.Fatal(err)
				}
				runtime, _ := value["runtime"].(map[string]any)
				if value["version"] != json.Number("1") || runtime["strict"] != true {
					t.Fatalf("expected number version 1 and boolean runtime.strict, got %#v and %#v", value["version"], runtime["strict"])
				}
			} else {
				expectSchemaDiagnostic(t, err, tc.category, tc.keyword, tc.path)
				if value != nil {
					t.Error("rejected configuration returned a partial value")
				}
			}
			if after := configFixtureInventory(t, projectFS); !reflect.DeepEqual(before, after) {
				t.Error("validation added, removed, or changed project files or directories")
			}
		})
	}
}

func configFixtureInventory(t *testing.T, project fs.FS) map[string][]byte {
	t.Helper()
	entries := make(map[string][]byte)
	err := fs.WalkDir(project, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			entries[name] = nil
			return nil
		}
		if !entry.Type().IsRegular() {
			t.Fatalf("unexpected project file type at %q: %v", name, entry.Type())
		}
		data, err := fs.ReadFile(project, name)
		entries[name] = data
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return entries
}
