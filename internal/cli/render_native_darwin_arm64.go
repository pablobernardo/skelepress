//go:build !ios

package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/pablobernardo/skelepress/i18n"
	"github.com/pablobernardo/skelepress/internal/config"
	"github.com/pablobernardo/skelepress/internal/minimalpdf"
)

const nativeRenderAvailable = true
const defaultRenderConfig = "skelepress.config.yaml"

func runRender(args []string, out io.Writer) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	selected := defaultRenderConfig
	if len(args) != 0 {
		selected = args[1]
	}
	locale := i18n.Resolve(os.Getenv("SKELEPRESS_LANG"), os.Getenv("LC_ALL"), os.Getenv("LANG"))
	messages, err := i18n.Load(locale)
	if err != nil {
		return 1
	}
	pdf, markdown, err := minimalpdf.RenderProject(ctx, selected)
	if err != nil {
		var failure *config.ValidationMessage
		if errors.As(err, &failure) && (len(args) != 0 || failure.Key == "render.native.cover_ratio") {
			fmt.Fprintln(out, "❌", strings.NewReplacer(failure.Replacements...).Replace(messages.Message(failure.Key)))
		} else {
			fmt.Fprintln(out, "❌", messages.Message(renderErrorKey(err, len(args) == 0)))
		}
		return 1
	}

	// Go normally exits on a broken stdout/stderr pipe. After commit, route
	// that signal to a channel so the write reports EPIPE instead.
	pipe := make(chan os.Signal, 1)
	signal.Notify(pipe, syscall.SIGPIPE)
	defer signal.Stop(pipe)
	message := strings.NewReplacer("{pdf}", diagnosticToken(pdf), "{markdown}", diagnosticToken(markdown)).
		Replace(messages.Message("render.native.success"))
	if _, err := fmt.Fprintln(out, message); err != nil {
		fmt.Fprintln(os.Stderr, messages.Message("render.native.warning"))
	}
	return 0
}

func renderErrorKey(err error, implicit bool) string {
	switch {
	case errors.Is(err, context.Canceled):
		return "render.native.canceled"
	case errors.Is(err, minimalpdf.ErrConfig):
		// The default-only message must not imply discovery on explicit
		// selections. Admission and validation remain engine-owned.
		if implicit {
			if _, statErr := os.Lstat(defaultRenderConfig); os.IsNotExist(statErr) {
				return "render.native.missing"
			}
		}
		return "render.native.invalid"
	case errors.Is(err, minimalpdf.ErrProfile):
		return "render.native.profile"
	case errors.Is(err, minimalpdf.ErrTools):
		return "render.native.tools"
	case errors.Is(err, minimalpdf.ErrFacingSupport):
		return "render.native.facing_support"
	case errors.Is(err, minimalpdf.ErrResources):
		return "render.native.resources"
	case errors.Is(err, minimalpdf.ErrParent):
		return "render.native.parent"
	case errors.Is(err, minimalpdf.ErrDestination):
		return "render.native.destination"
	default:
		return "render.native.composition"
	}
}
