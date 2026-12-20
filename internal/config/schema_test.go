package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/pablobernardo/skelepress/schemas"
)

func schemaFixture(t *testing.T, name string) map[string]any {
	t.Helper()
	input, err := os.ReadFile(filepath.Join("..", "..", "tests", "fixtures", name))
	if err != nil {
		t.Fatal(err)
	}
	data, err := convertYAML(parseConversionInput(t, string(input)))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func expectSchemaDiagnostic(t *testing.T, err error, category, keyword, path string) {
	t.Helper()
	got, ok := err.(*schemaDiagnostic)
	if !ok || got == nil || *got != (schemaDiagnostic{Category: category, Keyword: keyword, InstancePath: path}) || err.Error() != category || errors.Unwrap(err) != nil {
		t.Fatalf("want only %s, keyword %q, path %q, got %#v", category, keyword, path, err)
	}
}

func TestValidateConfig(t *testing.T) {
	fixture := "valid.config.yaml"
	for _, tc := range []struct {
		name, keyword, path string
		edit                func(map[string]any)
	}{
		{name: "valid fixture"},
		{"root type", "type", "", nil},
		{"required", "required", "", nil},
		{"property type", "type", "/*", func(m map[string]any) { m["version"] = "1" }},
		{"unknown key", "additionalProperties", "", func(m map[string]any) { m["private/key~"] = "secret" }},
		{"items", "type", "/*/*/0", func(m map[string]any) { m["runtime"].(map[string]any)["required_commands"] = []any{true} }},
		{"minItems", "minItems", "/*/*", func(m map[string]any) { m["pandoc"].(map[string]any)["resource_path"] = []any{} }},
		{"minLength", "minLength", "/*/*", func(m map[string]any) { m["document"].(map[string]any)["title"] = "" }},
		{"minimum", "minimum", "/*", func(m map[string]any) { m["version"] = json.Number("0") }},
		{"enum", "enum", "/*/*", func(m map[string]any) { m["input"].(map[string]any)["order"] = "secret" }},
		{"anyOf failure", "anyOf", "/*/*/0", func(m map[string]any) { m["input"].(map[string]any)["explicit_files"] = []any{true} }},
		{"anyOf success", "", "", func(m map[string]any) {
			m["input"].(map[string]any)["explicit_files"] = []any{"a.md", map[string]any{"file": "b.md"}}
		}},
		{"private nested key", "type", "/*/*/*", func(m map[string]any) {
			m["document"].(map[string]any)["metadata"] = map[string]any{"private/key~": false}
		}},
		{"numeric-looking object key", "type", "/*/*/*", func(m map[string]any) {
			m["document"].(map[string]any)["metadata"] = map[string]any{"123": false}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			data := schemaFixture(t, fixture)
			if tc.edit != nil {
				tc.edit(data)
			}
			var value any = data
			switch tc.name {
			case "root type":
				value = []any{}
			case "required":
				value = schemaFixture(t, "invalid-missing-version.yaml")
			}
			before, err := json.Marshal(value)
			if err != nil {
				t.Fatal(err)
			}
			err = validateConfig(value)
			if tc.keyword == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else {
				expectSchemaDiagnostic(t, err, "schema_validation", tc.keyword, tc.path)
			}
			if after, err := json.Marshal(value); err != nil || string(after) != string(before) {
				t.Fatal("validation changed the instance")
			}
		})
	}
}

func snapshotConfig(t *testing.T, value any) any {
	t.Helper()
	switch value := value.(type) {
	case map[string]any:
		copied := make(map[string]any, len(value))
		for k, child := range value {
			copied[k] = snapshotConfig(t, child)
		}
		return copied
	case []any:
		copied := make([]any, len(value))
		for i, child := range value {
			copied[i] = snapshotConfig(t, child)
		}
		return copied
	case nil, string, bool, json.Number:
		return value
	default:
		t.Fatalf("unexpected configuration type %T", value)
		return nil
	}
}

func TestConfigValidationPreservesTypes(t *testing.T) {
	live := schemaFixture(t, "valid.config.yaml")
	live["version"] = json.Number("18446744073709551616")
	live["input"].(map[string]any)["explicit_files"] = []any{"intro.md", map[string]any{"file": "chapter.md"}}

	before := snapshotConfig(t, live)
	if err := validateConfig(live); err != nil || !reflect.DeepEqual(live, before) {
		t.Fatalf("standard validation must accept and preserve the live tree: %v", err)
	}
	if err := validateLegacyConfig(live); err != nil || !reflect.DeepEqual(live, before) {
		t.Fatalf("legacy validation must accept and preserve the live tree: %v", err)
	}

	encodedBefore, err := json.Marshal(before)
	if err != nil {
		t.Fatal(err)
	}
	for _, substitute := range []any{int(2), float64(2)} {
		t.Run(fmt.Sprintf("detect_%T_replacement", substitute), func(t *testing.T) {
			// Replace the entire nested map so a stale pre-validation reference
			// would miss the replacement, even though its JSON is unchanged.
			changed := snapshotConfig(t, live).(map[string]any)
			pandoc := snapshotConfig(t, changed["pandoc"]).(map[string]any)
			pandoc["toc_depth"] = substitute
			changed["pandoc"] = pandoc
			encodedAfter, err := json.Marshal(changed)
			if err != nil || string(encodedAfter) != string(encodedBefore) {
				t.Fatalf("control must retain identical JSON: %v", err)
			}
			if reflect.DeepEqual(changed, before) {
				t.Fatalf("snapshot did not detect json.Number replaced with %T", substitute)
			}
		})
	}
}

func TestLegacyConfigRejectionPreservesTypes(t *testing.T) {
	live := schemaFixture(t, "valid.config.yaml")
	const token = json.Number("2.00")
	live["pandoc"].(map[string]any)["toc_depth"] = token
	live["input"].(map[string]any)["explicit_files"] = []any{"intro.md", map[string]any{"file": "chapter.md"}}
	before := snapshotConfig(t, live)

	if err := validateConfig(live); err != nil || !reflect.DeepEqual(live, before) {
		t.Fatalf("standard validation must accept and preserve the decimal token: %v", err)
	}
	expectSchemaDiagnostic(t, validateLegacyConfig(live), "legacy_integer_token", "type", "/*/*")
	if !reflect.DeepEqual(live, before) {
		t.Fatal("legacy rejection changed the live configuration")
	}
	if got := live["pandoc"].(map[string]any)["toc_depth"]; got != token {
		t.Fatalf("legacy rejection did not preserve the exact decimal token: %#v", got)
	}
}

func TestSchemaExactNumbers(t *testing.T) {
	for _, tc := range []struct{ minimum, smaller string }{
		{"18446744073709551617", "18446744073709551616"},
		{"0.10000000000000000001", "0.10000000000000000000"},
	} {
		s, err := compileConfigSchema(`{"$schema":"` + schemaDraftURL + `","type":"number","minimum":` + tc.minimum + `}`)
		if err != nil || s == nil {
			t.Fatalf("compile exact numeric schema: %v", err)
		}
		if err := validateSchema(s, json.Number(tc.minimum)); err != nil {
			t.Fatal(err)
		}
		expectSchemaDiagnostic(t, validateSchema(s, json.Number(tc.smaller)), "schema_validation", "minimum", "")
	}
}

func TestSchemaExactIntegerConstraint(t *testing.T) {
	data := schemaFixture(t, "valid.config.yaml")
	for _, token := range []json.Number{"1", "1.0"} {
		data["version"] = token
		if err := validateConfig(data); err != nil || data["version"] != token {
			t.Fatalf("Draft 2020-12 must accept and retain %s: %v", token, err)
		}
	}
	data["version"] = json.Number("1.00000000000000000001")
	expectSchemaDiagnostic(t, validateConfig(data), "schema_validation", "type", "/*")
}

func TestSchemaDeniedResources(t *testing.T) {
	for _, ref := range []string{"http://127.0.0.1:0/private", "https://127.0.0.1:0/private", "file:///private-schema-c1.json", "relative-private.json"} {
		s, err := compileConfigSchema(fmt.Sprintf(`{"$schema":%q,"$ref":%q}`, schemaDraftURL, ref))
		if s != nil {
			t.Fatal("unregistered resource compiled")
		}
		expectSchemaDiagnostic(t, err, "schema_resource_denied", "", "")
	}
	for _, source := range []string{`{"$schema":"http://json-schema.org/draft-07/schema#"}`, `{"$schema":`} {
		s, err := compileConfigSchema(source)
		if s != nil {
			t.Fatal("invalid schema compiled")
		}
		expectSchemaDiagnostic(t, err, "schema_compile", "", "")
	}
}

func TestSchemaDeterminismAndDefaults(t *testing.T) {
	s, err := compileConfigSchema(`{"$schema":"` + schemaDraftURL + `","type":"object","properties":{"private-A":{"type":"string"},"private-B":{"minLength":1},"defaulted":{"default":1}}}`)
	if err != nil || s == nil {
		t.Fatalf("compile determinism fixture: %v", err)
	}
	empty := map[string]any{}
	if err := validateSchema(s, empty); err != nil || len(empty) != 0 {
		t.Fatalf("default annotation must not mutate instance: %v", err)
	}
	for range 25 {
		expectSchemaDiagnostic(t, validateSchema(s, map[string]any{"private-A": true, "private-B": ""}), "schema_validation", "minLength", "/*")
	}
}

func TestSchemaDiagnosticPathPrecedesKeyword(t *testing.T) {
	s, err := compileConfigSchema(`{"$schema":"` + schemaDraftURL + `","type":"array","items":{"type":"object","properties":{"private-A":{"type":"string"},"private-B":{"minLength":1}}}}`)
	if err != nil || s == nil {
		t.Fatalf("compile path precedence fixture: %v", err)
	}
	value := []any{map[string]any{}, map[string]any{"private-A": true}, map[string]any{"private-B": ""}}
	// /1/* must win over /2/* even though type sorts after minLength.
	for range 25 {
		expectSchemaDiagnostic(t, validateSchema(s, value), "schema_validation", "type", "/1/*")
	}
}

func TestConfigSchemaKeywordPolicy(t *testing.T) {
	// Keep the authoritative schema compatible with tests/l1/validate.sh.
	var doc any
	if err := json.Unmarshal([]byte(schemas.ConfigJSON()), &doc); err != nil {
		t.Fatal(err)
	}
	var walk func(any)
	walk = func(node any) {
		obj, _ := node.(map[string]any)
		for k, v := range obj {
			switch k {
			case "properties":
				for _, sub := range v.(map[string]any) {
					walk(sub)
				}
			case "items", "additionalProperties":
				walk(v)
			case "anyOf":
				for _, sub := range v.([]any) {
					walk(sub)
				}
			case "type", "required", "minItems", "minLength", "minimum", "enum", "$schema", "$id", "title", "description", "default", "examples":
			default:
				t.Errorf("unsupported schema keyword %q", k)
			}
		}
	}
	walk(doc)
}
