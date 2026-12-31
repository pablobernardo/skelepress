//go:build !ios

package minimalpdf

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/pablobernardo/skelepress/internal/config"
)

var (
	ErrConfig        = errors.New("invalid project configuration")
	ErrProfile       = errProjectProfile
	ErrTools         = errors.New("project tools unavailable")
	ErrFacingSupport = errors.New("LaTeX facing page support unavailable")
	ErrResources     = errors.New("project resources unavailable")
	ErrParent        = errors.New("publication requires a private physical parent directory")
	ErrDestination   = errors.New("publication destination already exists")
)

// RenderProject commits the qualified PDF, Markdown and identity marker together.
// A successful return reports the two result paths even if ctx is now canceled.
func RenderProject(ctx context.Context, selected string) (pdf, markdown string, err error) {
	j := job{publicRender: true, embeddedToolkit: true, run: supervised}
	defer func() {
		if j.ownedWorkspace != nil {
			err = errors.Join(err, j.finishWorkspace(nil))
		}
		if err != nil {
			err = publicRenderError(ctx, err)
		}
	}()
	if err := ctx.Err(); err != nil {
		return "", "", err
	}
	dir, leaf := filepath.Split(selected)
	if leaf == "" || leaf == "." || leaf == ".." || strings.ContainsAny(selected, "\r\n") {
		return "", "", invalidSelectedPath()
	}
	absolute := filepath.Clean(selected)
	if absolute != selected {
		// Check traversal before dropping components. The same leaf must
		// remain under the same physical parent, even across a mount.
		if !config.QualifiedDirectory(dir) {
			return "", "", invalidSelectedPath()
		}
		original, err := os.Stat(dir)
		cleaned, cleanErr := os.Stat(filepath.Dir(absolute))
		if err != nil || cleanErr != nil || !os.SameFile(original, cleaned) {
			return "", "", invalidSelectedPath()
		}
	}
	if !filepath.IsAbs(selected) {
		cwd, err := filepath.Abs(".")
		if err == nil {
			cwd, err = filepath.EvalSymlinks(cwd)
		}
		if err != nil {
			return "", "", invalidSelectedPath()
		}
		absolute = filepath.Join(cwd, absolute)
	}
	return j.renderSelected(ctx, absolute, "", "", nil, nil)
}

func invalidSelectedPath() error {
	failure := config.InvalidConfigPath()
	return errors.Join(ErrConfig, &failure)
}

func publicRenderError(ctx context.Context, err error) error {
	if canceled := ctx.Err(); canceled != nil {
		return canceled
	}
	var failure *config.ValidationMessage
	if errors.Is(err, ErrConfig) || errors.As(err, &failure) {
		return err
	}
	for _, kind := range []error{ErrProfile, ErrTools, ErrFacingSupport, ErrResources, ErrParent, ErrDestination} {
		if errors.Is(err, kind) {
			return kind
		}
	}
	return errQualification
}

func publicPlanError(err error) error {
	if failure, ok := err.(*config.ValidationMessage); ok {
		return errors.Join(ErrConfig, failure)
	}
	key := err.Error()
	switch {
	case strings.HasPrefix(key, "pdf_chapter"), key == "pdf_no_chapters", key == "pdf_explicit_chapter_not_regular":
		return ErrResources
	case strings.HasPrefix(key, "pdf_"):
		return ErrProfile
	default:
		return ErrConfig
	}
}
