//go:build arm64 && !ios

// This qualification job only consumes a freshly provisioned copy of minimal.yaml.
// It is not a general configuration or tool selection interface.
package minimalpdf

import (
	"context"
	"encoding/json"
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
	archive, expected    []byte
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

// Reject drift before tools run. The golden supplies the fixture-specific
// environment, not the invocation: argv and chapters come from the Go planner.
func (j job) invocation(plan renderplan.PDFInputs, root string) (processrunner.Spec, error) {
	var spec processrunner.Spec
	var golden struct {
		Chapters []string
		Env      map[string]string
		Pandoc   struct {
			Argv []string
			Cwd  *string
		}
	}
	if err := json.Unmarshal(j.expected, &golden); err != nil {
		return spec, err
	}
	expand := strings.NewReplacer("<CASES>", j.base, "<REPO>", root)
	for _, list := range [][]string{golden.Chapters, golden.Pandoc.Argv} {
		for i := range list {
			list[i] = expand.Replace(list[i])
		}
	}
	if golden.Pandoc.Cwd != nil || !slices.Equal(plan.Argv, golden.Pandoc.Argv) || !slices.Equal(plan.Chapters, golden.Chapters) {
		return spec, errors.New("minimal plan mismatch")
	}
	if err := selected(j.pandoc, "pandoc"); err != nil {
		return spec, err
	}
	if err := selected(j.engine, "xelatex"); err != nil {
		return spec, err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return spec, err
	}
	scratch := filepath.Join(j.base, "scratch")
	env := []string{"PATH=" + filepath.Dir(j.engine), "HOME=" + scratch, "TMPDIR=" + scratch, "LANG=en_US.UTF-8", "shell_escape=f"}
	for k, v := range golden.Env {
		if !strings.HasPrefix(k, "PANDOC_") {
			return spec, errors.New("unexpected fixture variable")
		}
		env = append(env, k+"="+expand.Replace(v))
	}
	slices.Sort(env)
	return processrunner.Spec{Executable: j.pandoc, Dir: cwd, Env: env, Timeout: 15 * time.Second}, nil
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
			err = errors.Join(err, errors.New("consumer state unknown: retire workspace intact"))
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
			return safe, errors.Join(errors.New("preflight: "+filepath.Base(probe.tool)), err)
		}
		if probe.prefix != "" {
			line, _, _ := strings.Cut(string(result.Stdout), "\n")
			fmt.Printf("engine %.120s\n", line)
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
		return safe, errors.Join(fmt.Errorf("render exit %d", result.ExitCode), err)
	}
	return true, nil
}
