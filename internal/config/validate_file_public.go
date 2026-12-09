package config

import (
	"os"
	"path/filepath"
	"strings"
)

const omitted = "…"

// ValidationMessage describes a localized rejection with safe placeholder
// replacements. A zero value means validation succeeded. It holds no raw error.
type ValidationMessage struct {
	Key          string
	Replacements []string
}

func validationMessage(key string, replacements ...string) ValidationMessage {
	return ValidationMessage{Key: key, Replacements: replacements}
}

// ValidateFile checks the explicit configuration using the native admission and
// validation pipeline and returns only a public, redacted diagnostic on failure.
func ValidateFile(explicit string) ValidationMessage {
	var cwd string
	if explicit != "" && !filepath.IsAbs(explicit) {
		var err error
		cwd, err = os.Getwd()
		if err != nil {
			return invalidConfigPath()
		}
	}
	var public ValidationMessage
	_, err := validateConfigFileWithRoot(cwd, explicit, executableToolkitRoot, &public)
	if err == nil || public.Key != "" {
		return public
	}
	switch diagnostic := err.(type) {
	case *parseError:
		if diagnostic.category == "mapping_required" || diagnostic.category == "null_root" {
			return validationMessage("validate.error.yaml_root_object")
		}
		return validationMessage("validate.error.yaml_invalid_generic")
	case *schemaDiagnostic:
		return publicConfigRejection(diagnostic)
	default:
		if err == errConfigPathRequired {
			return validationMessage("cli.error.config_required")
		}
		return invalidConfigPath()
	}
}

func invalidConfigPath() ValidationMessage {
	// The selected path did not meet the native command's admission/read
	// requirements. Do not infer that it is absent or that a parser is missing.
	return validationMessage("validate.error.invalid_path", "{field}", "-c", "{detail}", omitted)
}

func executableToolkitRoot() string {
	executable, err := os.Executable()
	if err != nil || !filepath.IsAbs(executable) {
		return ""
	}
	resolved, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return ""
	}
	bin := filepath.Dir(resolved)
	if filepath.Base(bin) != "bin" {
		return ""
	}
	return filepath.Dir(bin)
}

func publicConfigRejection(diagnostic *schemaDiagnostic) ValidationMessage {
	pathMessage := func(key string) ValidationMessage {
		return validationMessage(key, "{path}", omitted)
	}
	switch diagnostic.Category {
	case "blank_project_base":
		return validationMessage("validate.error.base_dir_required")
	case "invalid_project_base":
		return validationMessage("validate.error.invalid_path", "{field}", "project.base_dir", "{detail}", omitted)
	case "html_theme_not_supported":
		return publicChoiceFailure("output.html.theme", omitted)
	case "html_custom_css_file":
		return validationMessage("validate.error.html_custom_css_file", "{index}", resourceIndex(diagnostic), "{path}", omitted)
	case "invalid_chapters_dir":
		return pathMessage("validate.error.invalid_chapters_dir")
	case "unknown_template_name":
		return validationMessage("template.error.unknown_name", "{name}", omitted, "{allowed}", omitted)
	case "invalid_template":
		return pathMessage("validate.error.invalid_template")
	case "invalid_metadata_file":
		return pathMessage("validate.error.invalid_metadata_file")
	case "invalid_extra_filter":
		return validationMessage("validate.error.invalid_extra_filter", "{idx}", resourceIndex(diagnostic), "{path}", omitted)
	case "schema_compile", "schema_resource_denied":
		return validationMessage("validate.error.schema_json_invalid", "{error}", omitted)
	default:
		return validationMessage("render.error.required_section", "{section}", omitted)
	}
}

func resourceIndex(diagnostic *schemaDiagnostic) string {
	// These fixed resource checks build the last segment with strconv.Itoa.
	return diagnostic.InstancePath[strings.LastIndexByte(diagnostic.InstancePath, '/')+1:]
}

func publicChoiceFailure(label, allowed string) ValidationMessage {
	return validationMessage("validate.error.not_in_enum", "{label}", label, "{allowed}", allowed, "{value}", omitted)
}
