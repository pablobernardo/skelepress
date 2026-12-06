package config

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestValidateSemanticConfig(t *testing.T) {
	for _, tc := range []struct {
		name, base, category, path string
		html                       map[string]any
	}{
		{name: "HTML omitted", base: "."},
		{name: "HTML settings omitted", base: " . ", html: map[string]any{}},
		{name: "reader off with settings omitted", base: ".", html: map[string]any{"reader": false}},
		{name: "reader off with explicit defaults", base: ".", html: map[string]any{"reader": false, "theme": "default", "custom_css": []any{}}},
		{name: "omitted reader allows preset and opaque CSS path", base: ".", html: map[string]any{"theme": "technical-compact", "custom_css": []any{"no-such-style.css"}}},
		{name: "reader on with comfortable preset", base: ".", html: map[string]any{"reader": true, "theme": "reading-comfortable"}},
		{name: "reader on with field guide preset", base: ".", html: map[string]any{"reader": true, "theme": "field-guide"}},
		{name: "explicit reader on with CSS and no theme", base: ".", html: map[string]any{"reader": true, "custom_css": []any{" reader.css "}}},
		{name: "only ASCII and Unicode whitespace in base", base: " \t\r\n\u00a0\u2003", category: "blank_project_base", path: "/*/*"},
		{name: "legacy whitespace separators in base", base: "\x1c\x1d\x1e\x1f", category: "blank_project_base", path: "/*/*"},
		{name: "blank base wins over reader dependency", base: "\t", html: map[string]any{"reader": false, "theme": "technical-compact"}, category: "blank_project_base", path: "/*/*"},
		{name: "blank base wins over unsupported theme with reader omitted", base: "\t", html: map[string]any{"theme": "private-theme"}, category: "blank_project_base", path: "/*/*"},
		{name: "reader required for preset even for PDF", base: ".", html: map[string]any{"reader": false, "theme": "technical-compact"}, category: "html_reader_required", path: "/*/*/*"},
		{name: "reader required for nonempty CSS", base: ".", html: map[string]any{"reader": false, "custom_css": []any{"private-style.css"}}, category: "html_reader_required", path: "/*/*/*"},
		{name: "reader dependency wins over unknown theme and CSS", base: ".", html: map[string]any{"reader": false, "theme": "private-theme", "custom_css": []any{"private-style.css"}}, category: "html_reader_required", path: "/*/*/*"},
		{name: "unsupported theme even for PDF", base: ".", html: map[string]any{"theme": "private-theme"}, category: "html_theme_not_supported", path: "/*/*/*"},
		{name: "empty theme is not omitted", base: ".", html: map[string]any{"theme": ""}, category: "html_theme_not_supported", path: "/*/*/*"},
		{name: "theme is not trimmed or folded", base: ".", html: map[string]any{"theme": " Default "}, category: "html_theme_not_supported", path: "/*/*/*"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			live := schemaFixture(t, "valid.config.yaml")
			live["project"].(map[string]any)["base_dir"] = tc.base
			live["version"] = json.Number("18446744073709551616")
			output := live["output"].(map[string]any)
			output["formats"] = []any{"pdf"}
			if tc.html == nil {
				delete(output, "html")
			} else {
				output["html"] = tc.html
			}
			before := snapshotConfig(t, live)
			err := validateSemanticConfig(live)
			if tc.category != "" {
				expectSchemaDiagnostic(t, err, tc.category, "", tc.path)
			} else if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(live, before) {
				t.Fatal("semantic validation changed the live configuration")
			}
		})
	}
}

func TestSemanticConfigPreservesPriorRejections(t *testing.T) {
	live := schemaFixture(t, "valid.config.yaml")
	live["project"].(map[string]any)["base_dir"] = "\t"
	live["version"] = json.Number("1.0")
	live["output"].(map[string]any)["html"] = map[string]any{"reader": "false"}
	before := snapshotConfig(t, live)
	expectSchemaDiagnostic(t, validateSemanticConfig(live), "schema_validation", "type", "/*/*/*")
	if !reflect.DeepEqual(live, before) {
		t.Fatal("schema rejection changed the live configuration")
	}
	live["output"].(map[string]any)["html"].(map[string]any)["reader"] = false
	before = snapshotConfig(t, live)
	expectSchemaDiagnostic(t, validateSemanticConfig(live), "legacy_integer_token", "type", "/*")
	if !reflect.DeepEqual(live, before) {
		t.Fatal("legacy token rejection changed the live configuration")
	}
}
