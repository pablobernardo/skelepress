//go:build !ios

package config

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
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
		name, input, diagnostic, projectName, digest string
	}{
		{"malformed", base + "broken: [value\n", "malformed_yaml", "", "2d6e7c9a6a6704ed0cff53b2c69111ae325fa930a207811e7d5f218ad93c9d04"},
		{"duplicate-version", "version: 0\n" + base, "duplicate_key", "", "55d02eeb78ad0b6dab1cbf4236f29557d9588671604f044cdf914fc530cc6582"},
		{"multiple-documents", base + "---\nversion: 0\n", "additional_document", "", "24cc117f651f581495747dc13b6f99bca2f084fe245b5122f36eb6f53723471d"},
		{"alias", replace(replace(base, "toc: true", "toc: &switch true"), "strict: true", "strict: *switch"), "alias_reference", "", "563edaee4d800fdde2c3ae3b70d583882f221633d14270564037579a235e61e3"},
		{"merge", replace(base, "strict: true", "<<: {strict: true}"), "merge_key", "", "fc0205b85a17fb4a3ca0dee9a2f098e45effde8ebd2b8366464797c3d3ea705d"},
		{"standard-tag", withVersion(`!!int "01"`), "explicit_tag_not_allowed", "", "95a497fb9b5ffe61031982c6de7ee8a858ff5f0c6dc4542f33490bf1c2e35d6d"},
		{"scalar-mixed-bool", withName("YeS"), "", "YeS", "1dfc2f00e0eba1f073f796d825ee034e26f063276776645f571dfcf8fad260e1"},
		{"scalar-mixed-null", withName("nUlL"), "", "nUlL", "9e94bc6b2667b6ec4f0bb030bb280e7fdd0b2b2e3bb4c70af26df6c5e5ce19d7"},
		{"scalar-short-float", withName("-.5"), "", "-.5", "dc64b035a6f7c543bb86e354f5e0bfcc5c87c242becbf520923a4e6d3aa7472f"},
		{"scalar-sexagesimal", withName("1:30"), "unsupported_sexagesimal", "", "2a0f91775677b14ec4b4a2f3dffacde46428db9af5d0d2275bd0a7473fc52407"},
		{"scalar-short-date", withName("2026-3-1"), "unsupported_timestamp", "", "0ec57a86dd17597ef887e7719841f8e3d2e58a56dc9560464ca172d9c5fc25fd"},
		{"scalar-fractional-underscore", withName("1.2_3"), "ambiguous_number", "", "e2df93230fd2b24933935c3bac41e9c68c096432ba6e6f9f5f11d5e8ad5bc6fa"},
		{"octal-integer", withVersion("01"), "", "test-project", "34f61d00a2b7e8251375bb8c4f447d73741e7dd462f20626bae4ad371ff10854"},
		{"decimal-in-integer-field", withVersion("1.0"), "legacy_integer_token", "", "1ccd7d0797c4dbabf8ed52f63d40e3c92095769683b2c619afb82d839fef3e9c"},
		{"numeric-digit-limit", withVersion(strings.Repeat("9", 129)), "numeric_limit", "", "9b91f502c3453d07f82741dacf8a1a9baa051d615719b3b331acbbf95ed28138"},
		{"byte-limit", base + "#" + strings.Repeat("x", (1<<20)-len(base)), "config_file_too_large", "", "16161f93880264050d226cffbb16388597bafb101169121853741065a9c0ad1f"},
		{"depth-limit", replace(base, "- pandoc", "- "+strings.Repeat("[", 64)+"pandoc"+strings.Repeat("]", 64)), "nesting_depth", "", "b150baea38bce199e438d7726f7d38db88a75f647fcc622e30dcd57404df9373"},
		{"node-limit", replace(base, "required_commands:\n    - pandoc", "required_commands: ["+strings.Repeat("pandoc,", 50_000)+"]"), "node_count", "", "b7186ff34a6ddd558fc9ce6d034500faf019a2bd777df2119f51e2e7ef4173da"},
		{"invalid-utf8", withName("\xff"), "invalid_utf8", "", "82c0e11398d453584ac810bada1971cc3f3eb627ac5deae07aac1b51ebcbc280"},
		{"utf16-bom", string(utf16Fixture), "invalid_utf8", "", "7096bb76d200767e3c850fe8a8d6a1c29a91768a28527bbdbf88bdebdaf4a944"},
		{"empty-document", "---\n", "empty_document", "", "f52d711103d50a437830c6fbcd04fb4bab49a0f82f6d26d1c791c6e8488dd090"},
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
			if got := fmt.Sprintf("%x", sha256.Sum256(input)); got != tc.digest {
				t.Fatalf("fixture SHA-256 = %s; want %s from the paired legacy captures", got, tc.digest)
			}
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
				problem, ok := err.(*parseError)
				if !ok || problem == nil || problem.category != tc.diagnostic {
					t.Fatalf("want direct %s diagnostic, got %T: %v", tc.diagnostic, err, err)
				}
				want := tc.diagnostic
				if problem.line > 0 {
					want = fmt.Sprintf("%s at %d:%d", want, problem.line, problem.column)
				}
				if got := err.Error(); got != want {
					t.Errorf("diagnostic = %q; want only %q", got, want)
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
