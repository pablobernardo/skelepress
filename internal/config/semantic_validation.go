package config

import (
	"strings"
	"unicode"
)

// validateSemanticConfig adds the pure legacy configuration checks after shape
// and token validation. It neither supplies defaults nor resolves any paths.
func validateSemanticConfig(value any, public ...*ValidationMessage) error {
	if err := validateLegacyConfig(value, public...); err != nil {
		return err
	}

	root := value.(map[string]any)
	page, _ := root["page"].(map[string]any)
	size, _ := page["size"].(string)
	sheet, _ := SheetSize(size) // The schema admits exactly the supported sheets.
	if _, msg := ParsePageMargins(page, sheet); msg.Key != "" {
		if len(public) != 0 {
			*public[0] = msg
		}
		return &schemaDiagnostic{Category: "page_margins", InstancePath: "/*/*"}
	}
	base := root["project"].(map[string]any)["base_dir"].(string)
	if stripLegacyWhitespace(base) == "" {
		return &schemaDiagnostic{Category: "blank_project_base", InstancePath: "/*/*"}
	}

	output := root["output"].(map[string]any)
	html, _ := output["html"].(map[string]any)
	reader, hasReader := html["reader"].(bool)
	theme, hasTheme := html["theme"].(string)
	css, _ := html["custom_css"].([]any)
	const defaultTheme = "default"
	const settingPath = "/*/*/*"
	if hasReader && !reader && ((hasTheme && theme != defaultTheme) || len(css) != 0) {
		if len(public) != 0 {
			option := "output.html.custom_css"
			if hasTheme && theme != defaultTheme {
				option = "output.html.theme"
			}
			*public[0] = validationMessage("validate.error.html_reader_required", "{option}", option, "{value}", omitted)
		}
		return &schemaDiagnostic{Category: "html_reader_required", InstancePath: settingPath}
	}
	if !hasTheme {
		return nil
	}
	switch theme {
	case defaultTheme, "technical-compact", "reading-comfortable", "field-guide":
		return nil
	default:
		return &schemaDiagnostic{Category: "html_theme_not_supported", InstancePath: settingPath}
	}
}

func stripLegacyWhitespace(value string) string {
	return strings.TrimFunc(value, func(r rune) bool {
		// Python str.strip also treats U+001C through U+001F as whitespace.
		return unicode.IsSpace(r) || (r >= '\u001c' && r <= '\u001f')
	})
}
