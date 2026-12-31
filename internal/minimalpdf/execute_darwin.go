//go:build arm64 && !ios

// PDF qualification accepts the pinned M1.5 fixture and controlled local projects.
// It is not a general configuration or tool selection interface.
package minimalpdf

import (
	"bytes"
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
	destination          string      // empty for legacy fixture publication
	ownedWorkspace       os.FileInfo // non-nil only for managed project execution
	archive              []byte
	embeddedToolkit      bool // only for project mode with no external pair
	publicRender         bool
	// False means consumers may still be alive; retire the entire workspace.
	run func(context.Context, processrunner.Spec) (processrunner.Result, bool, error)
	pin [32]byte
}

func selected(path, name string) error {
	if !filepath.IsAbs(path) || filepath.Base(path) != name || strings.ContainsAny(path, ":\x00\r\n") {
		return fmt.Errorf("unavailable: %s", name)
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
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
	return j.toolSpec()
}

func (j job) toolSpec() (processrunner.Spec, error) {
	var spec processrunner.Spec
	if err := selected(j.pandoc, "pandoc"); err != nil {
		return spec, j.renderPhaseError(ErrTools, err)
	}
	if err := selected(j.engine, "xelatex"); err != nil {
		return spec, j.renderPhaseError(ErrTools, err)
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
	return j.execute(ctx, plan, markdown, nil)
}

func (j job) execute(ctx context.Context, plan renderplan.PDFInputs, markdown []byte, project *plannedPandoc) (result publication, err error) {
	borrowed := filepath.Join(j.base, "toolkit")
	qualify := func(root string) (payloadidentity.ToolkitResources, func() error, error) {
		return payloadidentity.QualifyToolkitResources(root, j.archive, j.pin)
	}
	if j.embeddedToolkit {
		qualify = payloadidentity.QualifyEmbeddedToolkitResources
	}
	resources, release, err := qualify(borrowed)
	if err != nil {
		if j.ownedWorkspace != nil {
			err = errors.Join(err, j.finishWorkspace(nil))
		}
		return result, j.renderPhaseError(ErrResources, err)
	}
	safe := true
	var stage string
	finish := func() error { return j.finishWorkspace(release) }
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
		return result, j.renderPhaseError(ErrResources, err)
	}
	var spec processrunner.Spec
	var probe []string
	reader, destination, names := "markdown", filepath.Join(j.base, "output"), fixturePair
	if project == nil {
		spec, err = j.invocation(plan, root)
		if err == nil {
			probe = plan.Argv[3:6]
		}
	} else {
		spec, err = j.toolSpec()
		reader, destination = projectReader, j.destination
		probe = project.probe
		geometry := project.paper.geometryArgs()
		if j.embeddedToolkit && (len(geometry) != 0 || project.covers != [2]string{}) {
			data, err := os.ReadFile(filepath.Join(root, "templates/default.tex"))
			if err != nil {
				return result, j.renderPhaseError(ErrResources, err)
			}
			native := filepath.Join(j.base, "scratch", "native-cover.tex")
			if err := os.WriteFile(native, []byte(strings.ReplaceAll(string(data), "\n$-- native-cover: ", "\n")), 0600); err != nil {
				return result, j.renderPhaseError(ErrResources, err)
			}
			project.args[slices.Index(project.args, probe[0])] = "--template=" + native
			probe[0] = "--template=" + native
			project.args = append(project.args, geometry...)
			probe = append(probe, geometry...)
		}
		names = pairNames{markdown: project.stem + ".md", pdf: project.stem + ".pdf"}
	}
	if err != nil {
		return result, err
	}
	safe, err = j.preflight(ctx, spec, reader, probe)
	if err != nil {
		return result, err
	}
	var renderInput string
	if project != nil {
		images := projectImages{
			scratch: filepath.Join(j.base, "scratch"), files: make(map[string]projectImage),
			bytesLeft: maxTotalImageBytes, pixelsLeft: maxTotalPixels,
		}
		if project.covers != [2]string{} {
			if err := images.prepareCovers(ctx, project); err != nil {
				return result, err
			}
			// Template operands are generated leaf names, never TeX syntax
			// derived from a project or temporary-directory path.
			spec.Dir = images.scratch
		}
		renderInput, safe, err = j.prepareProjectInput(ctx, spec, project.chapters, markdown, &images)
		if err != nil {
			var failure *ToolError
			if !errors.As(err, &failure) {
				err = j.renderPhaseError(ErrResources, err)
			}
			return result, err
		}
	}
	parent := filepath.Dir(destination)
	if j.publicRender && !privateDirectory(parent) {
		return result, ErrParent
	}
	stage, err = os.MkdirTemp(parent, ".stage-")
	if err != nil {
		return result, j.renderPhaseError(ErrParent, err)
	}
	safe, err = j.compilePDF(ctx, spec, plan, project, names, stage, renderInput, markdown)
	if err != nil {
		return result, err
	}
	err = finish()
	finish = nil
	if err != nil {
		return result, err
	}
	// The atomic rename is the commit point. Only legacy publication may
	// displace files to stage, whose cleanup cannot turn success into failure.
	var binding *[32]byte
	if j.publicRender {
		binding = &project.binding
	}
	err = publishPair(ctx, stage, destination, markdown, names, project == nil, binding)
	if err == nil && project != nil {
		stage = ""
	}
	return result, err
}

func (j job) preflight(ctx context.Context, spec processrunner.Spec, reader string, toolkitArgs []string) (bool, error) {
	// Empty stdin exercises the actual Lua filters and LaTeX writer offline.
	for _, probe := range []struct {
		tool   string
		args   []string
		prefix string
	}{
		{j.engine, []string{"--version"}, "XeTeX"},
		{j.pandoc, []string{"--version"}, "pandoc "},
		{j.pandoc, append([]string{"-f", reader, "-t", "latex"}, toolkitArgs...), ""},
	} {
		check := spec
		check.Executable, check.Args = probe.tool, probe.args
		result, safe, err := j.run(ctx, check)
		if err != nil || !safe || !result.Waited || result.ExitCode != 0 || !strings.HasPrefix(string(result.Stdout), probe.prefix) {
			kind := ErrTools
			if probe.prefix == "" {
				kind = ErrResources
			}
			return safe, j.renderPhaseError(kind, toolFailure("preflight: "+filepath.Base(probe.tool), result, err))
		}
	}
	return true, nil
}

func (j job) renderPhaseError(kind, cause error) error {
	if j.publicRender {
		return kind
	}
	return cause
}

func (j job) compilePDF(ctx context.Context, spec processrunner.Spec, plan renderplan.PDFInputs, project *plannedPandoc, names pairNames, stage, renderInput string, markdown []byte) (bool, error) {
	md, pdf := filepath.Join(stage, names.markdown), filepath.Join(stage, names.pdf)
	if err := os.WriteFile(md, markdown, 0600); err != nil {
		return true, err
	}
	if project == nil {
		spec.Args = slices.Clone(plan.Argv[1:])
		spec.Args[0] = md
		spec.Args[1] = "--pdf-engine=" + j.engine
		spec.Args[len(spec.Args)-1] = pdf
		spec.Args = append(spec.Args, "--pdf-engine-opt=-no-shell-escape")
	} else {
		input, reader := md, projectReader
		if renderInput != "" {
			input, reader = renderInput, "json"
		}
		spec.Args = append([]string{input, "--from=" + reader, "-o", pdf}, project.args...)
	}
	spec.Timeout = 90 * time.Second
	result, safe, err := j.run(ctx, spec)
	if !safe || err != nil || !result.Waited || result.ExitCode != 0 {
		if safe && result.Waited && result.ExitCode > 0 && errors.Is(err, processrunner.ErrExit) &&
			project != nil && project.paper.layout.TwoSided &&
			bytes.Contains(result.Stderr, []byte("\n! Package skelepress Error: Facing page support unavailable.\n")) {
			return true, ErrFacingSupport
		}
		return safe, toolFailure("render", result, err)
	}
	return true, nil
}
