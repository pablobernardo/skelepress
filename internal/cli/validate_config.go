package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/pablobernardo/skelepress/i18n"
	"github.com/pablobernardo/skelepress/internal/config"
)

func runConfigCheck(cmd action, args []string, out io.Writer) int {
	path, problem := parseValidateConfigArgs(args)
	if problem != nil && problem.kind == "unknown_argument" {
		_ = writeUsage(out, unknownValidateConfigArgument, "")
		return 1
	}

	locale := i18n.Resolve(os.Getenv("SKELEPRESS_LANG"), os.Getenv("LC_ALL"), os.Getenv("LANG"))
	messages, err := i18n.Load(locale)
	if err != nil {
		return 1
	}

	switch {
	case problem != nil:
		fmt.Fprintln(out, "❌", messages.Message("cli.error.config_required"))
	default:
		if failure := config.ValidateFile(path); failure.Key != "" {
			message := strings.NewReplacer(failure.Replacements...).Replace(messages.Message(failure.Key))
			fmt.Fprintln(out, "❌", message)
		} else if cmd == renderConfig {
			// An admitted configuration is not a rendered document.
			return 2
		} else if _, err := fmt.Fprintln(out, "✅", messages.Message("validate.ok")); err == nil {
			return 0
		}
	}
	return 1
}
