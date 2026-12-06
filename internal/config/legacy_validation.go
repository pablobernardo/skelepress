package config

import (
	"encoding/json"
	"strings"
)

// validateLegacyConfig accepts the converter's exact JSON-compatible values.
// Return the standard validator's redacted error unchanged before applying
// legacy token checks to a schema-valid document.
func validateLegacyConfig(value any) error {
	if err := validateConfig(value); err != nil {
		return err
	}

	root, _ := value.(map[string]any)
	pandoc, _ := root["pandoc"].(map[string]any)
	compat, _ := root["compat"].(map[string]any)
	// Use a fixed order and structural paths. Missing optional fields have no
	// token, and integral decimal and exponent tokens retain their float kind.
	for _, field := range []struct {
		value any
		path  string
	}{
		{root["version"], "/*"},
		{pandoc["toc_depth"], "/*/*"},
		{compat["clearpage_between_heading_level"], "/*/*"},
	} {
		if token, ok := field.value.(json.Number); ok && strings.ContainsAny(token.String(), ".eE") {
			return &schemaDiagnostic{Category: "legacy_integer_token", Keyword: "type", InstancePath: field.path}
		}
	}
	return nil
}
