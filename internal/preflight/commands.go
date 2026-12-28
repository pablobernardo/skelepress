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

// CommandReport describes only the availability of explicitly listed commands.
type CommandReport struct {
	Missing             []string
	InvalidName         bool
	Fatal               bool
	LaxPDFEngineMissing bool
}

// CheckCommands takes a schema-validated configuration. Only names from
// runtime.required_commands may reach PATH lookup.
func CheckCommands(config map[string]any) CommandReport {
	runtime := config["runtime"].(map[string]any)
	listed := runtime["required_commands"].([]any)
	strict := runtime["strict"].(bool)
	var commands []string
	for _, value := range listed {
		name := value.(string)
		if strings.TrimSpace(name) == "" {
			continue
		}
		if !commandName.MatchString(name) {
			return CommandReport{InvalidName: true, Fatal: true}
		}
		commands = append(commands, name)
	}

	output := config["output"].(map[string]any)
	formats, declared := output["formats"].([]any)
	pdf := !declared || slices.Contains(formats, any("pdf"))
	engine := strings.TrimSpace(config["pandoc"].(map[string]any)["pdf_engine"].(string))

	var report CommandReport
	for _, name := range commands {
		// ErrDot identifies an executable found via a relative PATH entry.
		// Count it as available only here: this check never executes it.
		if _, err := exec.LookPath(name); err != nil && !errors.Is(err, exec.ErrDot) {
			report.Missing = append(report.Missing, name)
			// The PDF default affects severity, not the lookup set.
			mandatoryEngine := pdf && name == engine
			report.Fatal = report.Fatal || strict || mandatoryEngine
			report.LaxPDFEngineMissing = report.LaxPDFEngineMissing || (!strict && mandatoryEngine)
		}
	}
	return report
}
