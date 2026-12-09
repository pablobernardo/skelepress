//go:build arm64 && !ios

package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Expected tuples come from the two fixed legacy readers, with only the
// approved omissions applied. See the V4-007 public differential record.
func TestValidateConfigPublicSchemaKeywords(t *testing.T) {
	t.Setenv("SKELEPRESS_LANG", "en")
	fixtureDir := "../../tests/fixtures"
	original, err := os.ReadFile(filepath.Join(fixtureDir, "valid.config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	base := string(original)
	for _, tc := range []struct {
		name, before, after, out string
		code                     int
	}{
		{"required", "version: 1\n", "", "❌ In 'root' required fields are missing: version\n", 1},
		{"additionalProperties false", "version: 1", "version: 1\nprivate-key-marker: private-value-marker", "❌ In 'root' there are disallowed fields: …\n", 1},
		{"properties and type", "strict: true", "strict: private-boolean-marker", "❌ 'runtime.strict' must be of type boolean\n", 1},
		{"items", "    - pandoc", "    - 14", "❌ 'runtime.required_commands.[0]' must be of type string\n", 1},
		{"minItems", "  resource_path:\n    - \"chapters\"", "  resource_path: []", "❌ 'pandoc.resource_path' must have at least 1 item(s)\n", 1},
		{"minLength", `title: "Test Document"`, `title: ""`, "❌ 'document.title' cannot be empty\n", 1},
		{"minimum", "version: 1", "version: 0", "❌ 'version' must be >= 1\n", 1},
		{"enum", "order: natural", "order: private-order-marker", "❌ 'input.order' must be one of: natural, alphabetical (got '…')\n", 1},
		{"numeric enum", "legacy_clearpage_between_h1: true", "legacy_clearpage_between_h1: true\n  clearpage_between_heading_level: 23", "❌ 'compat.clearpage_between_heading_level' must be one of: 1, 2, 3, 4, 5, 6 (got '…')\n", 1},
		{"anyOf both allowed shapes", "explicit_files: []", "explicit_files: [chapter.md, {file: second.md}]", "✅ Config valid\n", 0},
		{"anyOf no match", "explicit_files: []", "explicit_files: [false]", "❌ 'input.explicit_files.[0]' does not match any allowed shape\n", 1},
		{"additionalProperties schema", `title: "Test Document"`, "title: \"Test Document\"\n  metadata: {private-metadata-marker: false}", "❌ 'document.metadata.…' must be of type string\n", 1},
		{"schema property precedence", "order: natural", "order: private-order-marker", "❌ 'input.order' must be one of: natural, alphabetical (got '…')\n", 1},
		{"schema declaration order", "name: test-project", "name: false", "❌ 'project.name' must be of type string\n", 1},
		{"integer token precedence", "version: 1", "version: 1.0", "❌ 'version' must be of type integer\n", 1},
		{"HTML type precheck precedence", "output:\n", "output:\n  html: {theme: false}\n", "❌ 'output.html.theme' must be of type string (got …)\n", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if strings.Count(base, tc.before) != 1 {
				t.Fatalf("expected one fixture occurrence of %q", tc.before)
			}
			data := strings.Replace(base, tc.before, tc.after, 1)
			switch tc.name {
			case "schema property precedence", "integer token precedence":
				if strings.Count(data, "strict: true") != 1 {
					t.Fatal("expected one runtime.strict value")
				}
				data = strings.Replace(data, "strict: true", "strict: 14", 1)
			case "schema declaration order":
				if strings.Count(data, `title: "Test Document"`) != 1 {
					t.Fatal("expected one document.title value")
				}
				data = strings.Replace(data, `title: "Test Document"`, "title: false", 1)
			case "HTML type precheck precedence":
				data = strings.Replace(data, "version: 1", "version: 0", 1)
			}
			project := qualifiedValidationProject(t)
			for _, dir := range []string{"chapters", "templates"} {
				if err := os.CopyFS(filepath.Join(project, dir), os.DirFS(filepath.Join(fixtureDir, dir))); err != nil {
					t.Fatal(err)
				}
			}
			metadata, err := os.ReadFile(filepath.Join(fixtureDir, "metadata.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			writeValidationFile(t, filepath.Join(project, "metadata.yaml"), metadata, 0600)
			writeValidationFile(t, filepath.Join(project, "config.yaml"), []byte(data), 0600)
			assertValidationCommand(t, "", project, tc.code, tc.out, "validate-config", "-c", "config.yaml")
			if tc.name == "anyOf no match" {
				t.Setenv("SKELEPRESS_LANG", "es")
				assertValidationCommand(t, "", project, 1, "❌ 'input.explicit_files.[0]' no coincide con ninguna estructura permitida\n", "validate-config", "-c", "config.yaml")
			}
		})
	}
}
