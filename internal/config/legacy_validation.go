package config

import (
	"encoding/json"
	"strings"
)

// validateLegacyConfig accepts the converter's exact JSON-compatible values.
// Return the standard validator's redacted error unchanged before applying
// legacy token checks to a schema-valid document.
func validateLegacyConfig(value any, public ...*ValidationMessage) error {
	if err := validateConfig(value, public...); err != nil {
		return err
	}

	for _, field := range legacyIntegerFields {
		if hasLegacyDecimalToken(value, field) {
			if len(public) != 0 {
				*public[0] = legacyIntegerTypeMessage(strings.Join(field, "."))
			}
			return &schemaDiagnostic{Category: "legacy_integer_token", Keyword: "type", InstancePath: strings.Repeat("/*", len(field))}
		}
	}
	return nil
}

var legacyIntegerFields = [][]string{
	{"version"}, {"pandoc", "toc_depth"}, {"compat", "clearpage_between_heading_level"},
}

func hasLegacyDecimalToken(value any, field []string) bool {
	for _, token := range field {
		object, _ := value.(map[string]any)
		value = object[token]
	}
	number, ok := value.(json.Number)
	return ok && strings.ContainsAny(number.String(), ".eE")
}

func legacyIntegerTypeMessage(label string) ValidationMessage {
	return validationMessage("validate.error.field_type", "{label}", label, "{type}", "integer")
}
