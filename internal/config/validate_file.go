package config

import (
	"os"
	"strconv"
	"strings"
)

// validateConfigFile loads and checks a selected configuration before returning
// its typed value. The invocation directory and toolkit root are caller-owned
// absolute paths. File admission remains the responsibility of readConfigPath.
func validateConfigFile(invocationDir, explicit, toolkitRoot string) (map[string]any, error) {
	selected, err := selectConfigPath(explicit, true)
	if err != nil {
		return nil, err
	}
	data, err := readConfigPath(anchorPOSIXPath(invocationDir, selected))
	if err != nil {
		return nil, err
	}
	root, err := parseYAML(data)
	if err != nil {
		return nil, err
	}
	value, err := convertYAML(root)
	if err != nil {
		return nil, err
	}
	origins, err := validatePOSIXPathOrigins(invocationDir, selected, value)
	if err != nil {
		return nil, err
	}
	if err := validateConfigResources(value, origins, toolkitRoot); err != nil {
		return nil, err
	}
	return value, nil
}

// validateConfigResources accepts only schema- and semantic-checked values.
// This is the legacy resource order, restricted to existence and type checks.
func validateConfigResources(value map[string]any, origins posixPathOrigins, toolkitRoot string) error {
	base, ok := resolveConfigCheckPath(origins.checkedBase)
	if !ok {
		return &schemaDiagnostic{Category: "invalid_project_base", InstancePath: "/*/*"}
	}

	html, _ := value["output"].(map[string]any)["html"].(map[string]any)
	styles, _ := html["custom_css"].([]any)
	for i, style := range styles {
		// Use the literal base and CSS value. Contents and CSS assets are not
		// checked here, so success does not imply full CSS validation.
		if !configResourceIs(origins.declaredBase, style.(string), 0) {
			return &schemaDiagnostic{Category: "html_custom_css_file", InstancePath: "/*/*/*/" + strconv.Itoa(i)}
		}
	}

	check := func(raw string, kind os.FileMode) bool {
		name := stripLegacyWhitespace(raw)
		return name == "" || configResourceIs(base, name, kind)
	}
	input := value["input"].(map[string]any)
	if !check(input["chapters_dir"].(string), os.ModeDir) {
		return &schemaDiagnostic{Category: "invalid_chapters_dir", InstancePath: "/*/*"}
	}

	pandoc := value["pandoc"].(map[string]any)
	template, _ := pandoc["template"].(string)
	template = stripLegacyWhitespace(template)
	if template != "" {
		templateBase := base
		if !strings.ContainsAny(template, `/\.`) {
			// Maintain the named-template catalog from template_runtime.py;
			// discovering arbitrary files in templates/ would expand it.
			switch template {
			case "book", "book-kdp-5x8", "book-kdp-6x9", "book-kdp-7x10",
				"book-kdp-digest", "book-kdp-square", "book-manual", "book-novel":
				templateBase, template = "", anchorPOSIXPath(toolkitRoot, "templates/"+template+".tex")
			default:
				return &schemaDiagnostic{Category: "unknown_template_name", InstancePath: "/*/*"}
			}
		}
		if !configResourceIs(templateBase, template, 0) {
			return &schemaDiagnostic{Category: "invalid_template", InstancePath: "/*/*"}
		}
	}

	metadata, _ := pandoc["metadata_file"].(string)
	if !check(metadata, 0) {
		return &schemaDiagnostic{Category: "invalid_metadata_file", InstancePath: "/*/*"}
	}
	for i, filter := range value["filters"].(map[string]any)["extra_lua_filters"].([]any) {
		if !check(filter.(string), 0) {
			return &schemaDiagnostic{Category: "invalid_extra_filter", InstancePath: "/*/*/" + strconv.Itoa(i)}
		}
	}
	return nil
}
