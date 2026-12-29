// Package cli implements the bounded native Skelepress CLI prototype.
package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/pablobernardo/skelepress/i18n"
	"github.com/pablobernardo/skelepress/internal/buildinfo"
)

type action uint8

const (
	missingCommand action = iota
	help
	version
	infoJSON
	localeShow
	validateConfig
	renderConfig
	doctor
	unavailable
	unknownCommand
	unknownArgument
	unknownValidateConfigArgument
)

// parse keeps the first offending argv token intact for the diagnostic.
func parse(args []string) (action, string) {
	if len(args) == 0 || args[0] == "" {
		return missingCommand, ""
	}
	switch args[0] {
	case "help", "-h", "--help":
		return help, ""
	case "version", "-V", "--version":
		return version, ""
	case "info":
		if len(args) == 1 {
			return unavailable, ""
		}
		for _, arg := range args[1:] {
			if arg != "--json" {
				return unknownArgument, arg
			}
		}
		return infoJSON, ""
	case "locale":
		if len(args) == 1 || args[1] == "" || args[1] == "show" {
			return localeShow, ""
		}
		return unavailable, ""
	case "validate-config":
		return validateConfig, ""
	case "render":
		if len(args) == 1 && nativeRenderAvailable ||
			len(args) == 3 && (args[1] == "-c" || args[1] == "--config") && args[2] != "" {
			return renderConfig, ""
		}
		return unavailable, ""
	case "doctor":
		return doctor, ""
	case "update", "draft", "book":
		return unavailable, ""
	default:
		return unknownCommand, args[0]
	}
}

// Run writes command output to out. On qualified platforms, render can run
// local PDF tools and warn on stderr after a committed publication.
func Run(args []string, out io.Writer) int {
	cmd, token := parse(args)
	switch cmd {
	case version:
		if _, err := fmt.Fprintln(out, buildinfo.Version); err == nil {
			return 0
		}
	case infoJSON:
		if err := json.NewEncoder(out).Encode(buildinfo.Current()); err == nil {
			return 0
		}
	case localeShow:
		if err := writeLocale(out); err == nil {
			return 0
		}
	case validateConfig:
		return runConfigCheck(cmd, args[1:], out)
	case renderConfig:
		return runRender(args[1:], out)
	case doctor:
		return runDoctor(args[1:], out)
	case unavailable:
		return 2
	default:
		if err := writeUsage(out, cmd, token); err == nil && cmd == help {
			return 0
		}
	}
	return 1
}

func writeLocale(out io.Writer) error {
	locale, source := i18n.ResolveWithSource(os.Getenv("SKELEPRESS_LANG"), os.Getenv("LC_ALL"), os.Getenv("LANG"))
	messages, err := i18n.Load(locale)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "%s: %s\n%s: %s\n",
		messages.Message("cli.locale.show.language"), locale, messages.Message("cli.locale.show.source"), source)
	return err
}

func writeUsage(out io.Writer, cmd action, token string) error {
	locale := i18n.Resolve(os.Getenv("SKELEPRESS_LANG"), os.Getenv("LC_ALL"), os.Getenv("LANG"))
	messages, err := i18n.Load(locale)
	if err != nil {
		return err
	}
	var text strings.Builder
	var diagnostic string
	switch cmd {
	case unknownCommand:
		diagnostic = messages.Format("cli.error.unknown_command", "command", diagnosticToken(token))
	case unknownArgument:
		diagnostic = messages.Format("cli.error.unknown_arg", "arg", diagnosticToken(token))
	case unknownValidateConfigArgument:
		diagnostic = messages.Format("cli.error.unknown_arg", "arg", "…")
	}
	if diagnostic != "" {
		fmt.Fprintln(&text, "❌", diagnostic)
	}
	// Show only invocations implemented by this prototype, not the legacy help.
	fmt.Fprintln(&text, messages.Message("cli.help.usage"))
	text.WriteString("  skelepress --version\n" +
		"  skelepress version\n" +
		"  skelepress -V\n" +
		"  skelepress info --json\n" +
		"  skelepress help | --help | -h\n")
	if cmd == help {
		text.WriteString("  skelepress locale show\n")
	}
	if cmd == help || cmd == unknownValidateConfigArgument {
		text.WriteString("  skelepress validate-config -c <skelepress.config.yaml>\n")
	}
	if cmd == help {
		text.WriteString(doctorUsageLines)
	}
	_, err = io.WriteString(out, text.String())
	return err
}

// diagnosticToken renders data before catalog interpolation: controls must not
// become terminal instructions or additional lines. Keep legacy trailing LF omission.
func diagnosticToken(token string) string {
	var text strings.Builder
	for token = strings.TrimRight(token, "\n"); token != ""; {
		r, size := utf8.DecodeRuneInString(token)
		switch {
		case r == utf8.RuneError && size == 1:
			fmt.Fprintf(&text, `\x%02x`, token[0])
		case unicode.IsGraphic(r):
			text.WriteString(token[:size])
		default:
			quoted := strconv.QuoteRuneToGraphic(r)
			text.WriteString(quoted[1 : len(quoted)-1])
		}
		token = token[size:]
	}
	return text.String()
}
