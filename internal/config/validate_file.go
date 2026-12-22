package config

import (
	"os"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v4"
)

// validateConfigFile loads and checks a selected configuration before returning
// its typed value. The invocation directory and toolkit root are caller-owned
// absolute paths. File admission remains the responsibility of readConfigPath.
func validateConfigFile(invocationDir, explicit, toolkitRoot string) (map[string]any, error) {
	return validateConfigFileWithRoot(invocationDir, explicit, func() string { return toolkitRoot })
}

func validateConfigFileWithRoot(invocationDir, explicit string, toolkitRoot func() string, public ...*ValidationMessage) (map[string]any, error) {
	file, err := loadValidatedConfigFile(invocationDir, explicit, toolkitRoot, public...)
	return file.value, err
}

type validatedConfigFile struct {
	value        map[string]any
	root         *yaml.Node
	selectedPath string
}

func loadValidatedConfigFile(invocationDir, explicit string, toolkitRoot func() string, public ...*ValidationMessage) (validatedConfigFile, error) {
	return loadCheckedConfigFile(invocationDir, explicit, toolkitRoot, nil, public...)
}

// A planning profile may reject unsupported settings before resource checks
// can follow their configured paths.
func loadCheckedConfigFile(invocationDir, explicit string, toolkitRoot func() string, check func(map[string]any) ValidationMessage, public ...*ValidationMessage) (validatedConfigFile, error) {
	selected, err := selectConfigPath(explicit, true)
	if err != nil {
		return validatedConfigFile{}, err
	}
	selectedPath := anchorPOSIXPath(invocationDir, selected)
	data, err := readConfigPath(selectedPath)
	if err != nil {
		return validatedConfigFile{}, err
	}
	root, err := parseYAML(data)
	if err != nil {
		return validatedConfigFile{}, err
	}
	value, err := convertYAML(root)
	if err != nil {
		return validatedConfigFile{}, err
	}
	origins, err := validatePOSIXPathOrigins(invocationDir, selected, value, public...)
	if err != nil {
		return validatedConfigFile{}, err
	}
	if check != nil {
		if failure := check(value); failure.Key != "" {
			*public[0] = failure
			return validatedConfigFile{}, &schemaDiagnostic{Category: "planning_profile"}
		}
	}
	if err := validateConfigResources(value, origins, toolkitRoot, len(public) != 0); err != nil {
		return validatedConfigFile{}, err
	}
	return validatedConfigFile{value: value, root: root, selectedPath: selectedPath}, nil
}

const (
	maxStylesheetBytes      = 1 << 20
	maxStylesheetTotalBytes = 8 << 20
)

type stylesheetIdentity struct {
	device uint64
	inode  uint64
}

type stylesheetReadBudget struct {
	remaining int64
	checked   map[stylesheetIdentity]os.FileInfo
}

// validateConfigResources accepts only schema- and semantic-checked values.
// Resource checks retain legacy order and declared versus checked path origins.
func validateConfigResources(value map[string]any, origins posixPathOrigins, toolkitRoot func() string, public bool) error {
	base, ok := resolveConfigCheckPath(origins.checkedBase)
	if !ok {
		return &schemaDiagnostic{Category: "invalid_project_base", InstancePath: "/*/*"}
	}

	html, _ := value["output"].(map[string]any)["html"].(map[string]any)
	styles, _ := html["custom_css"].([]any)
	budget := stylesheetReadBudget{remaining: maxStylesheetTotalBytes}
	for i, style := range styles {
		// Public validation checks readability and encoding. The internal-only
		// D.6 boundary retains its existing file-type check.
		var ok bool
		if public {
			var checked string
			checked, ok = configResourceCheckPath(origins.declaredBase, style.(string))
			ok = ok && budget.readableUTF8Stylesheet(checked)
		} else {
			ok = configResourceIs(origins.declaredBase, style.(string), 0)
		}
		if !ok {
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
				// Look up the executable's package only here, after the
				// checks that precede named templates.
				root := toolkitRoot()
				if root == "" {
					return &schemaDiagnostic{Category: "invalid_template", InstancePath: "/*/*"}
				}
				templateBase, template = "", anchorPOSIXPath(root, "templates/"+template+".tex")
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
