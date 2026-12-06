package config

import (
	"encoding/json"
	"testing"
)

func checkLegacyWithoutMutation(t *testing.T, data map[string]any) error {
	t.Helper()
	before, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	validation := validateLegacyConfig(data)
	if after, err := json.Marshal(data); err != nil || string(after) != string(before) {
		t.Fatal("legacy validation changed the instance")
	}
	return validation
}

func TestLegacyIntegerTokens(t *testing.T) {
	for _, field := range []struct {
		section, key, path string
		bounded            bool
	}{
		{"", "version", "/*", false},
		{"pandoc", "toc_depth", "/*/*", false},
		{"compat", "clearpage_between_heading_level", "/*/*", true},
	} {
		t.Run(field.key, func(t *testing.T) {
			for _, tc := range []struct {
				name              string
				token             json.Number
				category, keyword string
			}{
				{"integer", "1", "", ""},
				{"integral decimal", "1.0", "legacy_integer_token", "type"},
				{"decimal with exponent", "1.0e+0", "legacy_integer_token", "type"},
				{"exponent without decimal point", "1E+0", "legacy_integer_token", "type"},
				{"fractional", "1.5", "schema_validation", "type"},
				{"beyond uint64", "18446744073709551617", "", ""},
			} {
				t.Run(tc.name, func(t *testing.T) {
					data := schemaFixture(t, "valid.config.yaml")
					data["compat"] = map[string]any{"legacy_clearpage_between_h1": false}
					parent := data
					if field.section != "" {
						parent = data[field.section].(map[string]any)
					}
					parent[field.key] = tc.token
					category, keyword := tc.category, tc.keyword
					if field.bounded && tc.name == "beyond uint64" {
						category, keyword = "schema_validation", "enum"
					}
					err := checkLegacyWithoutMutation(t, data)
					if category != "" {
						expectSchemaDiagnostic(t, err, category, keyword, field.path)
					} else if err != nil {
						t.Fatal(err)
					}
					if parent[field.key] != tc.token {
						t.Fatal("validation changed the exact numeric token")
					}
				})
			}
		})
	}
}

func TestLegacyIntegerDiagnosticPrecedence(t *testing.T) {
	for _, tc := range []struct {
		name, category, keyword, path string
		edit                          func(map[string]any)
	}{
		{"absent optional section", "", "", "", func(data map[string]any) { delete(data, "compat") }},
		{"absent optional heading level", "", "", "", func(data map[string]any) {
			data["compat"] = map[string]any{"legacy_clearpage_between_h1": false}
		}},
		{"missing required version", "schema_validation", "required", "", func(data map[string]any) { delete(data, "version") }},
		{"schema error wins", "schema_validation", "minimum", "/*/*", func(data map[string]any) {
			data["version"] = json.Number("1.0")
			data["pandoc"].(map[string]any)["toc_depth"] = json.Number("0.0")
		}},
		{"version token failure wins", "legacy_integer_token", "type", "/*", func(data map[string]any) {
			data["version"] = json.Number("1.0")
			data["pandoc"].(map[string]any)["toc_depth"] = json.Number("2.0")
			data["compat"] = map[string]any{"legacy_clearpage_between_h1": false, "clearpage_between_heading_level": json.Number("3.0")}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := schemaFixture(t, "valid.config.yaml")
			tc.edit(data)
			err := checkLegacyWithoutMutation(t, data)
			if tc.category != "" {
				expectSchemaDiagnostic(t, err, tc.category, tc.keyword, tc.path)
			} else if err != nil {
				t.Fatal(err)
			}
		})
	}
}
