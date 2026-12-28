// Package preflight evaluates local publishing requirements without running tools.
package preflight

import (
	"errors"
	"os/exec"
	"regexp"
	"slices"
	"strings"
)

var commandName = regexp.MustCompile(`^[A-Za-z0-9._+-]+$`)

// CommandReport describes only command availability, not render readiness.
type CommandReport struct {
	Missing             []string
	InvalidNameKey      string
	Fatal               bool
	LaxPDFEngineMissing bool
}

// CheckCommands checks PATH availability for a schema-validated configuration.
func CheckCommands(config map[string]any) CommandReport {
	requirements, invalidNameKey := commandRequirements(config)
	if invalidNameKey != "" {
		return CommandReport{InvalidNameKey: invalidNameKey, Fatal: true}
	}

	var report CommandReport
	for _, required := range requirements {
		// ErrDot identifies an executable found via a relative PATH entry.
		// Count it as available only here: this check never executes it.
		if _, err := exec.LookPath(required.name); err != nil && !errors.Is(err, exec.ErrDot) {
			report.Missing = append(report.Missing, required.name)
			report.Fatal = report.Fatal || required.fatal
			report.LaxPDFEngineMissing = report.LaxPDFEngineMissing || required.laxPDFEngine
		}
	}
	return report
}

type commandRequirement struct {
	name         string
	fatal        bool
	laxPDFEngine bool
}

// commandRequirements merges declarations and PDF requirements without probing PATH.
func commandRequirements(config map[string]any) ([]commandRequirement, string) {
	runtime := config["runtime"].(map[string]any)
	strict := runtime["strict"].(bool)
	formats, declared := config["output"].(map[string]any)["formats"].([]any)
	pdf := !declared || slices.Contains(formats, any("pdf"))
	var engine string
	if pdf {
		pandoc, _ := config["pandoc"].(map[string]any)
		name, ok := pandoc["pdf_engine"].(string)
		if !ok {
			return nil, "preflight.error.invalid_pdf_engine"
		}
		engine = strings.TrimSpace(name)
	}
	var requirements []commandRequirement
	positions := make(map[string]int)
	add := func(name string, fatal, laxPDFEngine bool) {
		if i, ok := positions[name]; ok {
			requirements[i].fatal = requirements[i].fatal || fatal
			requirements[i].laxPDFEngine = requirements[i].laxPDFEngine || laxPDFEngine
			return
		}
		positions[name] = len(requirements)
		requirements = append(requirements, commandRequirement{name, fatal, laxPDFEngine})
	}

	for _, value := range runtime["required_commands"].([]any) {
		name := value.(string)
		if strings.TrimSpace(name) == "" {
			continue
		}
		if !commandName.MatchString(name) {
			return nil, "preflight.error.invalid_required_command"
		}
		if pdf && (name == "pandoc" || name == engine) {
			add(name, strict, false)
		} else {
			requirements = append(requirements, commandRequirement{name: name, fatal: strict})
		}
	}

	if pdf {
		if !commandName.MatchString(engine) {
			return nil, "preflight.error.invalid_pdf_engine"
		}
		add("pandoc", true, false)
		add(engine, true, !strict)
	}
	return requirements, ""
}
