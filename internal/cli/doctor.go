package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/pablobernardo/skelepress/i18n"
	"github.com/pablobernardo/skelepress/internal/config"
	"github.com/pablobernardo/skelepress/internal/preflight"
)

const doctorUsageLines = "  skelepress doctor -c <skelepress.config.yaml>\n" +
	"  skelepress doctor --config <skelepress.config.yaml>\n"

func runDoctor(args []string, out io.Writer) int {
	locale := i18n.Resolve(os.Getenv("SKELEPRESS_LANG"), os.Getenv("LC_ALL"), os.Getenv("LANG"))
	messages, err := i18n.Load(locale)
	if err != nil {
		return 1
	}
	path, problem := parseValidateConfigArgs(args)
	if problem != nil {
		if problem.kind == "unknown_argument" {
			fmt.Fprintln(out, "❌", messages.Format("cli.error.unknown_arg", "arg", "…"))
			io.WriteString(out, doctorUsageLines)
		} else {
			fmt.Fprintln(out, "❌", messages.Message("cli.error.config_required"))
		}
		return 1
	}

	input, failure := config.LoadForPlanning(path)
	if failure.Key != "" {
		message := strings.NewReplacer(failure.Replacements...).Replace(messages.Message(failure.Key))
		fmt.Fprintln(out, "❌", message)
		return 1
	}
	report := preflight.CheckCommands(input.Value)
	if report.InvalidName {
		fmt.Fprintln(out, "❌", messages.Format("preflight.error.invalid_required_command", "cmd", "…"))
		return 1
	}

	var text strings.Builder
	switch {
	case len(report.Missing) == 0:
		fmt.Fprintln(&text, "✅", messages.Message("doctor.ok.listed_commands"))
	case report.Fatal:
		if report.LaxPDFEngineMissing {
			fmt.Fprintln(&text, messages.Message("doctor.error.tex_required"))
		}
		fmt.Fprintln(&text, "❌", messages.Message("doctor.missing"))
	default:
		fmt.Fprintln(&text, "⚠️ ", messages.Message("doctor.warn.missing"))
	}
	for _, name := range report.Missing {
		fmt.Fprintln(&text, "   - "+name)
	}
	if len(report.Missing) > 0 {
		if !report.Fatal {
			fmt.Fprintln(&text, messages.Message("doctor.warn.continue"))
		}
		fmt.Fprintln(&text, messages.Message("doctor.missing.path_guidance"))
	}
	if _, err := io.WriteString(out, text.String()); err != nil || report.Fatal {
		return 1
	}
	return 0
}
