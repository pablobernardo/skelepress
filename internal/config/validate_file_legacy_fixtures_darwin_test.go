//go:build !ios

package config

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unicode/utf16"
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

// TestValidateConfigFileYAMLAcceptanceDarwin pairs the parser and scalar policy
// regressions with the internal file boundary on the exact legacy witnesses.
// See odd/tasks/v4-007-config-differential-acceptance.md for legacy CLI evidence.
func TestValidateConfigFileYAMLAcceptanceDarwin(t *testing.T) {
	toolkit, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	fixtureDir := filepath.Join(toolkit, "tests", "fixtures")
	data, err := os.ReadFile(filepath.Join(fixtureDir, "valid.config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	base := string(data)
	replace := func(input, old, updated string) string {
		t.Helper()
		if strings.Count(input, old) != 1 {
			t.Fatalf("expected one fixture operand %q", old)
		}
		return strings.Replace(input, old, updated, 1)
	}
	withVersion := func(value string) string { return replace(base, "version: 1", "version: "+value) }
	withName := func(value string) string { return replace(base, "name: test-project", "name: "+value) }
	utf16Fixture := []byte{0xff, 0xfe}
	for _, unit := range utf16.Encode([]rune(base)) {
		utf16Fixture = binary.LittleEndian.AppendUint16(utf16Fixture, unit)
	}

	for _, tc := range []struct {
		name, input, diagnostic, projectName string
	}{
		{"malformed", base + "broken: [value\n", "malformed_yaml", ""},
		{"duplicate-version", "version: 0\n" + base, "duplicate_key", ""},
		{"multiple-documents", base + "---\nversion: 0\n", "additional_document", ""},
		{"alias", replace(replace(base, "toc: true", "toc: &switch true"), "strict: true", "strict: *switch"), "alias_reference", ""},
		{"merge", replace(base, "strict: true", "<<: {strict: true}"), "merge_key", ""},
		{"standard-tag", withVersion(`!!int "01"`), "explicit_tag_not_allowed", ""},
		{"scalar-mixed-bool", withName("YeS"), "", "YeS"},
		{"scalar-mixed-null", withName("nUlL"), "", "nUlL"},
		{"scalar-short-float", withName("-.5"), "", "-.5"},
		{"scalar-sexagesimal", withName("1:30"), "unsupported_sexagesimal", ""},
		{"scalar-short-date", withName("2026-3-1"), "unsupported_timestamp", ""},
		{"scalar-fractional-underscore", withName("1.2_3"), "ambiguous_number", ""},
		{"octal-integer", withVersion("01"), "", "test-project"},
		{"decimal-in-integer-field", withVersion("1.0"), "legacy_integer_token", ""},
		{"numeric-digit-limit", withVersion(strings.Repeat("9", 129)), "numeric_limit", ""},
		{"byte-limit", base + "#" + strings.Repeat("x", (1<<20)-len(base)), "config_file_too_large", ""},
		{"depth-limit", replace(base, "- pandoc", "- "+strings.Repeat("[", 64)+"pandoc"+strings.Repeat("]", 64)), "nesting_depth", ""},
		{"node-limit", replace(base, "required_commands:\n    - pandoc", "required_commands: ["+strings.Repeat("pandoc,", 50_000)+"]"), "node_count", ""},
		{"invalid-utf8", withName("\xff"), "invalid_utf8", ""},
		{"utf16-bom", string(utf16Fixture), "invalid_utf8", ""},
		{"empty-document", "---\n", "empty_document", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project := t.TempDir()
			for _, dir := range []string{"chapters", "templates"} {
				if err := os.CopyFS(filepath.Join(project, dir), os.DirFS(filepath.Join(fixtureDir, dir))); err != nil {
					t.Fatal(err)
				}
			}
			metadata, err := os.ReadFile(filepath.Join(fixtureDir, "metadata.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(project, "metadata.yaml"), metadata, 0600); err != nil {
				t.Fatal(err)
			}
			input := []byte(tc.input)
			if err := os.WriteFile(filepath.Join(project, "fixture.yaml"), input, 0600); err != nil {
				t.Fatal(err)
			}
			t.Logf("fixture sha256=%x", sha256.Sum256(input))
			projectFS := os.DirFS(project)
			before := configFixtureInventory(t, projectFS)
			value, err := validateConfigFile(project, "fixture.yaml", toolkit)
			if after := configFixtureInventory(t, projectFS); !reflect.DeepEqual(before, after) {
				t.Error("validation added, removed, or changed project files or directories")
			}
			if tc.diagnostic == "" {
				if err != nil {
					t.Fatal(err)
				}
				projectValue, _ := value["project"].(map[string]any)
				runtime, _ := value["runtime"].(map[string]any)
				if value["version"] != json.Number("1") || projectValue["name"] != tc.projectName || runtime["strict"] != true {
					t.Errorf("unexpected typed values: version=%#v name=%#v strict=%#v", value["version"], projectValue["name"], runtime["strict"])
				}
				return
			}
			if value != nil {
				t.Error("rejected configuration returned a partial value")
			}
			switch tc.diagnostic {
			case "legacy_integer_token":
				expectSchemaDiagnostic(t, err, tc.diagnostic, "type", "/*")
			case "config_file_too_large":
				if err != errConfigFileTooLarge || err.Error() != tc.diagnostic {
					t.Errorf("want %s, got %v", tc.diagnostic, err)
				}
			default:
				var problem *parseError
				if !errors.As(err, &problem) || problem.category != tc.diagnostic || errors.Unwrap(err) != nil {
					t.Errorf("want unwrapped %s diagnostic, got %v", tc.diagnostic, err)
				}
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
