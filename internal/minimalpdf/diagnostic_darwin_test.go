//go:build arm64 && !ios

package minimalpdf

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/pablobernardo/skelepress/internal/processrunner"
)

func TestToolFailure(t *testing.T) {
	const private = "/private/source.tex HOME=/private/home manuscript text \x1b[31m"
	unknown := errors.New(private)
	for _, tc := range []struct {
		name, stage   string
		result        processrunner.Result
		cause, target error
		want          string
	}{
		{
			name: "render exit", stage: "render", result: processrunner.Result{Waited: true, ExitCode: 7},
			cause: processrunner.ErrExit, target: processrunner.ErrExit,
			want: "render exit 7\nprocess: unsuccessful exit",
		},
		{
			name: "deadline after exit", stage: "render", result: processrunner.Result{Waited: true},
			cause: context.DeadlineExceeded, target: context.DeadlineExceeded,
			want: "render exit 0\ncontext deadline exceeded",
		},
		{
			name: "paired TeX and Pandoc diagnostics", stage: "render",
			result: processrunner.Result{Waited: true, ExitCode: 43, Stderr: []byte("Error producing PDF.\n! Undefined control sequence.\r\nl.42 \\PrivateMacro " + private + "\n")},
			cause:  fmt.Errorf("%s: %w", private, processrunner.ErrExit), target: processrunner.ErrExit,
			want: "render exit 43\nprocess: unsuccessful exit\nXeLaTeX: undefined control sequence",
		},
		{
			name: "Pandoc PDF error without known TeX detail", stage: "render",
			result: processrunner.Result{Waited: true, ExitCode: 43, Stderr: []byte("Error producing PDF.\n" + private)},
			cause:  processrunner.ErrExit, target: processrunner.ErrExit,
			want: "render exit 43\nprocess: unsuccessful exit\nPandoc: error producing PDF",
		},
		{
			name: "preflight without exit status", stage: "preflight: pandoc", result: processrunner.Result{ExitCode: -1},
			cause: fmt.Errorf("%s: %w", private, processrunner.ErrStart), target: processrunner.ErrStart,
			want: "preflight: pandoc exit unavailable\nprocess: start failed",
		},
		{
			name: "unexpected successful probe", stage: "preflight: pandoc", result: processrunner.Result{Waited: true, Stdout: []byte(private)},
			want: "preflight: pandoc exit 0\nunexpected tool result",
		},
		{
			name: "terminated preflight", stage: "preflight: xelatex",
			result: processrunner.Result{Waited: true, ExitCode: -1, Stdout: []byte("! Undefined control sequence.\n" + private)},
			cause:  context.Canceled, target: context.Canceled,
			want: "preflight: xelatex exit unavailable (terminated)\ncontext canceled",
		},
		{
			name: "xelatex stdout diagnostic", stage: "preflight: xelatex",
			result: processrunner.Result{Waited: true, ExitCode: 1, Stdout: []byte("! Undefined control sequence.\n" + private)},
			cause:  processrunner.ErrExit, target: processrunner.ErrExit,
			want: "preflight: xelatex exit 1\nprocess: unsuccessful exit\nXeLaTeX: undefined control sequence",
		},
		{
			name: "unknown stage and cause withheld", stage: private,
			result: processrunner.Result{Waited: true, ExitCode: 9, Stderr: []byte(private)}, cause: unknown, target: unknown,
			want: "tool exit 9\ntool failed",
		},
		{
			name: "unrecognized or incomplete lines withheld", stage: "render",
			result: processrunner.Result{Waited: true, ExitCode: 1, Stderr: []byte(private + " ! Undefined control sequence.\n! Undefined control sequence. " + private + "\n! Undefined control sequence."), StderrTruncated: true},
			cause:  processrunner.ErrExit, target: processrunner.ErrExit,
			want: "render exit 1\nprocess: unsuccessful exit",
		},
		{
			name: "bytes beyond runner capture limit ignored", stage: "render",
			result: processrunner.Result{Waited: true, ExitCode: 1, Stderr: []byte(strings.Repeat("\n", processrunner.OutputLimit) + "! Undefined control sequence.\n")},
			cause:  processrunner.ErrExit, target: processrunner.ErrExit,
			want: "render exit 1\nprocess: unsuccessful exit",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := toolFailure(tc.stage, tc.result, tc.cause)
			if tc.target != nil && !errors.Is(err, tc.target) {
				t.Error("lost original error classification")
			}
			var diagnostic *ToolError
			if !errors.As(errors.Join(err, unknown), &diagnostic) {
				t.Fatal("safe display error not found")
			}
			if got := diagnostic.Error(); got != tc.want {
				t.Errorf("diagnostic = %q; want %q", got, tc.want)
			}
		})
	}
}
