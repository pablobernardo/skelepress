//go:build arm64 && !ios

// This qualification job only consumes a freshly provisioned copy of minimal.yaml.
// It is not a general configuration or tool selection interface.
package minimalpdf

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/pablobernardo/skelepress/internal/config"
	"github.com/pablobernardo/skelepress/internal/payloadidentity"
	"github.com/pablobernardo/skelepress/internal/processrunner"
	"github.com/pablobernardo/skelepress/internal/renderplan"
)

type job struct {
	base, pandoc, engine string
	archive              []byte
	// False means consumers may still be alive; retire the entire workspace.
	run func(context.Context, processrunner.Spec) (processrunner.Result, bool, error)
	pin [32]byte
}

func selected(path, name string) error {
	info, err := os.Stat(path)
	if !filepath.IsAbs(path) || filepath.Base(path) != name || strings.ContainsAny(path, ":\n") || err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		return fmt.Errorf("unavailable: %s", name)
	}
	return nil
}

// Admit only the qualified engine, resources and chapters before indexing argv.
func (j job) invocation(plan renderplan.PDFInputs, root string) (processrunner.Spec, error) {
	var spec processrunner.Spec
	chapters := filepath.Join(j.base, "chapters")
	if !slices.Equal(plan.Chapters, []string{filepath.Join(chapters, "chapter-2.md"), filepath.Join(chapters, "chapter-10.md")}) ||
		len(plan.Argv) != 17 || plan.Argv[2] != "--pdf-engine=xelatex" ||
		plan.Argv[3] != "--template="+filepath.Join(root, "templates/default.tex") ||
		plan.Argv[4] != "--lua-filter="+filepath.Join(root, "filters/inline-code-breaks.lua") ||
		plan.Argv[5] != "--lua-filter="+filepath.Join(root, "filters/heading-page-break.lua") {
		return spec, errors.New("minimal plan mismatch")
	}
	if err := selected(j.pandoc, "pandoc"); err != nil {
		return spec, err
	}
	if err := selected(j.engine, "xelatex"); err != nil {
		return spec, err
	}
	scratch := filepath.Join(j.base, "scratch")
	env := []string{
		"PATH=" + filepath.Dir(j.engine),
		"HOME=" + scratch,
		"TMPDIR=" + scratch,
		"LANG=en_US.UTF-8",
		"shell_escape=f",
		"PANDOC_EMOJI_BALLOT_ICONS=1",
		"PANDOC_EMOJI_DIR=" + filepath.Join(j.base,
			"output/emoji"),
		"PANDOC_MERMAID_BACKGROUND=transparent",
		"PANDOC_MERMAID_BACKGROUND_EXPLICIT=1",
		"PANDOC_MERMAID_OUTPUT_DIR=" + filepath.Join(j.base,
			"output/mermaid"),
	}
	slices.Sort(env)
	return processrunner.Spec{Executable: j.pandoc, Dir: j.base, Env: env, Timeout: 15 * time.Second}, nil
}

// A nil render error means the new pair is committed. A cleanup warning
// identifies unresolved files from the previous publication for recovery.
type publication struct {
	cleanupWarning error
}

func (j job) render(ctx context.Context) (result publication, err error) {
	borrowed := filepath.Join(j.base, "toolkit")
	plan, err := renderplan.LoadPDF(filepath.Join(j.base, "minimal.yaml"), borrowed, time.Now())
	if err != nil {
		return result, fmt.Errorf("config: %w", err)
	}
	markdown, err := plan.AssemblePlainMarkdown(config.ReadQualifiedChapter)
	if err != nil {
		return result, err
	}
	resources, release, err := payloadidentity.QualifyToolkitResources(borrowed, j.archive, j.pin)
	if err != nil {
		return result, err
	}
	safe := true
	var stage string
	finish := func() error {
		return errors.Join(release(), os.RemoveAll(filepath.Join(j.base, "scratch")))
	}
	defer func() {
		if !safe {
			err = errors.Join(err, errRetire)
			return
		}
		if finish != nil {
			err = errors.Join(err, finish())
		}
		if stage != "" {
			cleanup := os.RemoveAll(stage)
			if err != nil {
				err = errors.Join(err, cleanup)
			} else {
				result.cleanupWarning = cleanup
			}
		}
	}()
	root, err := resources.Root()
	if err != nil {
		return result, err
	}
	spec, err := j.invocation(plan, root)
	if err != nil {
		return result, err
	}
	safe, err = j.preflight(ctx, spec, plan)
	if err != nil {
		return result, err
	}
	stage, err = os.MkdirTemp(j.base, ".stage-")
	if err != nil {
		return result, err
	}
	safe, err = j.compilePDF(ctx, spec, plan, stage, markdown)
	if err != nil {
		return result, err
	}
	err = finish()
	finish = nil
	if err != nil {
		return result, err
	}
	if err = ctx.Err(); err != nil {
		return result, err
	}
	// The atomic rename in publish is the commit point. Only removal of
	// displaced files remains; it cannot turn publication into failure.
	return result, publish(stage, filepath.Join(j.base, "output"), markdown)
}

func (j job) preflight(ctx context.Context, spec processrunner.Spec, plan renderplan.PDFInputs) (bool, error) {
	// Empty stdin exercises the actual Lua filters and LaTeX writer offline.
	for _, probe := range []struct {
		tool   string
		args   []string
		prefix string
	}{
		{j.engine, []string{"--version"}, "XeTeX"},
		{j.pandoc, []string{"--version"}, "pandoc "},
		{j.pandoc, []string{"-f", "markdown", "-t", "latex", plan.Argv[3], plan.Argv[4], plan.Argv[5]}, ""},
	} {
		check := spec
		check.Executable, check.Args = probe.tool, probe.args
		result, safe, err := j.run(ctx, check)
		if err != nil || !safe || !result.Waited || result.ExitCode != 0 || !strings.HasPrefix(string(result.Stdout), probe.prefix) {
			return safe, toolFailure("preflight: "+filepath.Base(probe.tool), result, err)
		}
	}
	return true, nil
}

func (j job) compilePDF(ctx context.Context, spec processrunner.Spec, plan renderplan.PDFInputs, stage string, markdown []byte) (bool, error) {
	md := filepath.Join(stage, "report-recorded.md")
	if err := os.WriteFile(md, markdown, 0600); err != nil {
		return true, err
	}
	spec.Args = slices.Clone(plan.Argv[1:])
	spec.Args[0] = md
	spec.Args[1] = "--pdf-engine=" + j.engine
	spec.Args[len(spec.Args)-1] = filepath.Join(stage, "report-recorded.pdf")
	spec.Args = append(spec.Args, "--pdf-engine-opt=-no-shell-escape")
	spec.Timeout = 90 * time.Second
	result, safe, err := j.run(ctx, spec)
	if !safe || err != nil || !result.Waited || result.ExitCode != 0 {
		return safe, toolFailure("render", result, err)
	}
	return true, nil
}
