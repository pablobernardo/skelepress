//go:build arm64 && !ios

package minimalpdf

import (
	"bytes"
	"context"
	"errors"
	"strconv"

	"github.com/pablobernardo/skelepress/internal/processrunner"
)

// ToolError is a tool failure with a terminal-safe Error message. The wrapped
// cause is for classification, not display.
type ToolError struct {
	message string
	cause   error
}

func (e *ToolError) Error() string { return e.message }
func (e *ToolError) Unwrap() error { return e.cause }

func toolFailure(stage string, result processrunner.Result, cause error) error {
	switch stage {
	case "render", "preflight: pandoc", "preflight: xelatex":
	default:
		stage = "tool"
	}

	message := stage + " exit "
	switch {
	case !result.Waited:
		message += "unavailable"
	case result.ExitCode < 0:
		message += "unavailable (terminated)"
	default:
		message += strconv.Itoa(result.ExitCode)
	}

	reason := "tool failed"
	if cause == nil {
		reason = "unexpected tool result"
	}
	for _, known := range []error{
		context.DeadlineExceeded, context.Canceled,
		processrunner.ErrInvalidSpec, processrunner.ErrStart, processrunner.ErrIO, processrunner.ErrExit,
	} {
		if errors.Is(cause, known) {
			reason = known.Error()
			if known == processrunner.ErrExit && result.Waited && result.ExitCode > 0 && stage != "tool" {
				reason += toolExitDetail(result)
			}
			break
		}
	}
	return &ToolError{message: message + "\n" + reason, cause: cause}
}

// Only fixed replacements for known complete tool messages may reach the
// terminal. Prefer the actionable XeLaTeX error to Pandoc's generic wrapper.
func toolExitDetail(result processrunner.Result) string {
	detail := ""
	for _, stream := range []struct {
		data      []byte
		truncated bool
	}{
		{result.Stderr, result.StderrTruncated},
		{result.Stdout, result.StdoutTruncated},
	} {
		n := min(len(stream.data), processrunner.OutputLimit)
		for line := range bytes.Lines(stream.data[:n]) {
			if (stream.truncated || n < len(stream.data)) && line[len(line)-1] != '\n' {
				break
			}
			switch string(bytes.TrimRight(line, "\r\n")) {
			case "! Undefined control sequence.":
				return "\nXeLaTeX: undefined control sequence"
			case "Error producing PDF.":
				detail = "\nPandoc: error producing PDF"
			}
		}
	}
	return detail
}
