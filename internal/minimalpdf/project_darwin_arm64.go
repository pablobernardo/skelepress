//go:build !ios

package minimalpdf

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/pablobernardo/skelepress/internal/config"
	"github.com/pablobernardo/skelepress/internal/renderplan"
)

const (
	projectReader       = "markdown-raw_tex-raw_html-raw_attribute-yaml_metadata_block-pandoc_title_block-mmd_title_block-tex_math_dollars-tex_math_single_backslash-tex_math_double_backslash"
	maxChapterBytes     = 1 << 20
	maxProjectBytes     = 8 << 20
	maxProjectChapters  = 128
	maxDiscoveryEntries = 1024
)

var (
	errProjectProfile = errors.New("unsupported qualification profile")
	projectStem       = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}-[A-Za-z0-9_-]{1,63}$`)
	projectSuffix     = regexp.MustCompile(`^[A-Za-z0-9_-]{1,63}$`)
)

type projectPDF struct {
	selected               string
	base, chapters, output string
	publish                bool
	binding                [sha256.Size]byte
	covers                 [2]string
	paper                  paperSize
}

func physicalAbsolute(path string) bool {
	return filepath.IsAbs(path) && filepath.Clean(path) == path && !strings.ContainsAny(path, ":\\\x00\r\n")
}

func localRelative(path string) bool {
	return path != "" && filepath.Clean(path) == path && filepath.IsLocal(path) &&
		!strings.ContainsAny(path, ":\\\x00\r\n") && strings.TrimSpace(path) == path
}

// The config and project paths are relative to the selected config, never the
// invocation directory. Admission assumes a stable, controlled local tree.
func (p *projectPDF) load(ctx context.Context, toolkit string) (renderplan.PDFInputs, []byte, error) {
	parent := filepath.Dir(p.selected)
	checked := p.selected
	if p.publish {
		// RenderProject checks the selector and its traversal. Only its parent
		// anchors tool and resource paths; the leaf is a Darwin filename.
		checked = parent
	}
	if !physicalAbsolute(checked) || !config.QualifiedDirectory(parent) {
		return renderplan.PDFInputs{}, nil, invalidSelectedPath()
	}
	if info, err := os.Lstat(p.selected); err != nil || !info.Mode().IsRegular() {
		return renderplan.PDFInputs{}, nil, invalidSelectedPath()
	}
	var rejected error
	input, failure := config.LoadForPlanning(p.selected, func(value map[string]any) config.ValidationMessage {
		rejected = ctx.Err()
		if rejected == nil {
			rejected = p.admitConfig(value)
		}
		if rejected != nil {
			return config.ValidationMessage{Key: "pdf_unsupported_qualification_profile"}
		}
		return config.ValidationMessage{}
	})
	if rejected != nil {
		return renderplan.PDFInputs{}, nil, rejected
	}
	if failure.Key != "" {
		return renderplan.PDFInputs{}, nil, publicPlanError(&failure)
	}
	if p.publish {
		// Cover paths never become generic Pandoc metadata. The executor
		// supplies template variables only after staging admitted images.
		delete(input.Value["document"].(map[string]any), "metadata")
		input.MetadataKeys = nil
	}
	plan, err := renderplan.ProjectPDFInputs(input, toolkit, time.Now(), maxDiscoveryEntries)
	if err != nil {
		return renderplan.PDFInputs{}, nil, publicPlanError(err)
	}
	if len(plan.Chapters) > maxProjectChapters {
		return renderplan.PDFInputs{}, nil, errProjectProfile
	}
	remaining := int64(maxProjectBytes)
	markdown, err := plan.AssemblePlainMarkdown(func(path string) ([]byte, error) {
		rel, err := filepath.Rel(p.chapters, path)
		if err != nil || !localRelative(rel) || !strings.HasSuffix(rel, ".md") || !config.QualifiedDirectory(filepath.Dir(path)) {
			return nil, errProjectProfile
		}
		data, err := config.ReadBoundedQualifiedFile(ctx, path, min(remaining, maxChapterBytes))
		if err != nil {
			return nil, err
		}
		remaining -= int64(len(data))
		return data, nil
	})
	if err != nil {
		err = ErrResources
	}
	return plan, markdown, err
}

func (p *projectPDF) admitConfig(v map[string]any) error {
	project := v["project"].(map[string]any)
	document := v["document"].(map[string]any)
	input := v["input"].(map[string]any)
	output := v["output"].(map[string]any)
	pandoc := v["pandoc"].(map[string]any)
	filters := v["filters"].(map[string]any)
	runtime := v["runtime"].(map[string]any)
	compat, _ := v["compat"].(map[string]any)
	metadata, _ := document["metadata"].(map[string]any)
	formats, _ := output["formats"].([]any)
	metaFile, _ := pandoc["metadata_file"].(string)
	page, _ := v["page"].(map[string]any)
	size, _ := page["size"].(string)
	sheet, ok := config.SheetSize(size)
	margins, failure := config.ParsePageMargins(page, sheet)
	if !ok || failure.Key != "" || (!p.publish && (sheet.Name != "A4" || margins != (config.Margins{}))) {
		return errProjectProfile
	}
	p.paper = paperSize{sheet, margins}
	base, chapters, out := project["base_dir"].(string), input["chapters_dir"].(string), output["dir"].(string)
	if !localRelative(base) || !localRelative(chapters) {
		return errProjectProfile
	}
	p.base = filepath.Join(filepath.Dir(p.selected), base)
	p.chapters, p.output = filepath.Join(p.base, chapters), filepath.Join(p.base, out)
	if !config.QualifiedDirectory(p.base) {
		return ErrResources
	}
	if !config.QualifiedDirectory(p.chapters) {
		failure := config.InvalidChaptersDir()
		return errors.Join(ErrConfig, &failure)
	}
	for key, path := range metadata {
		side := slices.Index(coverKeys[:], key)
		if !p.publish || side < 0 {
			return errProjectProfile
		}
		p.covers[side] = path.(string)
		if p.covers[side] == "" {
			return ErrResources
		}
	}
	if output["html"] != nil || len(formats) != 0 && !slices.Equal(formats, []any{"pdf"}) ||
		output["keep_merged_markdown"] != true || pandoc["pdf_engine"] != "xelatex" || pandoc["template"] != nil || metaFile != "" ||
		filters["emoji"].(map[string]any)["enabled"] != false || filters["mermaid"].(map[string]any)["enabled"] != false || len(filters["extra_lua_filters"].([]any)) != 0 ||
		runtime["strict"] != false || len(runtime["required_commands"].([]any)) != 0 || compat["legacy_clearpage_between_h1"] == true || compat["clearpage_between_heading_level"] != nil {
		return errProjectProfile
	}
	if !localRelative(out) || input["glob"] != "*.md" ||
		!slices.Equal(pandoc["resource_path"].([]any), []any{chapters}) ||
		!projectSuffix.MatchString(strings.ReplaceAll(output["suffix"].(string), "${date:YYYYMMDD}", "20060102")) {
		return errProjectProfile
	}
	explicit := input["explicit_files"].([]any)
	if len(explicit) > maxProjectChapters {
		return errProjectProfile
	}
	if p.publish {
		// Check before the planner can resolve an existing output alias.
		if !privateDirectory(filepath.Dir(p.output)) {
			return ErrParent
		}
		if _, err := os.Lstat(p.output); err == nil {
			return ErrDestination
		} else if !os.IsNotExist(err) {
			return ErrParent
		}
	} else if !qualifiedProjectOutput(p.base, out) {
		return errProjectProfile
	}
	for _, entry := range explicit {
		name, ok := entry.(string)
		if !ok || !localRelative(name) || !strings.HasSuffix(name, ".md") {
			return errProjectProfile
		}
		if !config.QualifiedDirectory(filepath.Dir(filepath.Join(p.chapters, name))) {
			return ErrResources
		}
		if info, err := os.Lstat(filepath.Join(p.chapters, name)); err != nil || !info.Mode().IsRegular() {
			return ErrResources
		}
	}
	logical, _ := json.Marshal([5]string{project["name"].(string), filepath.Base(p.selected), base, chapters, out})
	p.binding = sha256.Sum256(logical)
	return nil
}

// The plan's logical output is not written, but its resolution must stay
// inside the project. Reject existing aliases before the planner sees them.
func qualifiedProjectOutput(base, relative string) bool {
	for _, part := range strings.Split(relative, "/") {
		base = filepath.Join(base, part)
		if _, err := os.Lstat(base); os.IsNotExist(err) {
			return true
		} else if err != nil || !config.QualifiedDirectory(base) {
			return false
		}
	}
	return true
}

type plannedPandoc struct {
	args, probe          []string
	stem, chapters, base string
	binding              [sha256.Size]byte
	covers               [2]string
	paper                paperSize
}

// Interpret the admitted plan by role: a Markdown input, a PDF output, the
// pinned template/filters, and only the switches that reach this profile.
func (p *projectPDF) pandoc(plan renderplan.PDFInputs, toolkit string, j job) (plannedPandoc, error) {
	actualToolkit := filepath.Join(j.base, "toolkit")
	var render plannedPandoc
	var md, pdf string
	var filters []string
	seen := map[string]bool{}
	if len(plan.Argv) == 0 || plan.Argv[0] != "pandoc" {
		return render, errProjectProfile
	}
	for i := 1; i < len(plan.Argv); i++ {
		arg := plan.Argv[i]
		key, value, _ := strings.Cut(arg, "=")
		if filepath.IsAbs(arg) && md == "" {
			md = arg
			continue
		}
		switch key {
		case "-o", "-V", "--metadata":
			i++
			if arg != key || i == len(plan.Argv) {
				return render, errProjectProfile
			}
			value = plan.Argv[i]
		case "--lua-filter":
			filters = append(filters, value)
			continue
		}
		if key == "-V" || key == "--metadata" {
			name, _, _ := strings.Cut(value, "=")
			key += " " + name
		}
		if seen[key] {
			return render, errProjectProfile
		}
		seen[key] = true
		switch key {
		case "-o":
			pdf = value
		case "--pdf-engine":
			if value != "xelatex" {
				return render, errProjectProfile
			}
			render.args = append(render.args, "--pdf-engine="+j.engine, "--pdf-engine-opt=-no-shell-escape")
		case "--template":
			if value != filepath.Join(toolkit, "templates/default.tex") {
				return render, errProjectProfile
			}
			render.probe = append(render.probe, "--template="+filepath.Join(actualToolkit, "templates/default.tex"))
		case "--resource-path":
			expected := p.chapters
			if p.chapters != p.base {
				expected += ":" + p.base
			}
			if value != expected {
				return render, errProjectProfile
			}
			render.args = append(render.args, "--resource-path="+filepath.Join(j.base, "scratch"))
		default:
			if !projectPandocOption(key, arg, value) {
				return render, errProjectProfile
			}
			render.args = append(render.args, arg)
			if arg == "-V" || arg == "--metadata" {
				render.args = append(render.args, value)
			}
		}
	}
	stem := strings.TrimSuffix(filepath.Base(pdf), ".pdf")
	if !seen["--pdf-engine"] || !seen["--template"] || !seen["--resource-path"] || !seen["-V babel-lang"] || !seen["--metadata titlepage"] ||
		seen["--toc"] != seen["--toc-depth"] || !projectStem.MatchString(stem) ||
		md != filepath.Join(p.output, stem+".md") || pdf != filepath.Join(p.output, stem+".pdf") ||
		!slices.Equal(filters, []string{filepath.Join(toolkit, "filters/inline-code-breaks.lua"), filepath.Join(toolkit, "filters/heading-page-break.lua")}) {
		return plannedPandoc{}, errProjectProfile
	}
	for _, filter := range filters {
		render.probe = append(render.probe, "--lua-filter="+filepath.Join(actualToolkit, "filters", filepath.Base(filter)))
	}
	render.args = append(render.args, render.probe...)
	render.stem, render.chapters, render.base, render.binding, render.covers = stem, p.chapters, p.base, p.binding, p.covers
	render.paper = p.paper
	return render, nil
}

func projectPandocOption(key, arg, value string) bool {
	switch key {
	case "--toc", "--number-sections":
		return arg == key
	case "--toc-depth":
		depth, err := strconv.Atoi(value)
		return err == nil && depth >= 1 && depth <= 6
	case "--top-level-division":
		return value == "section"
	case "-V fig-pos":
		return value == "fig-pos=!htbp"
	case "-V running-headers":
		return value == "running-headers=true"
	case "--metadata titlepage":
		return value == "titlepage=true" || value == "titlepage=false"
	case "-V babel-lang":
		return slices.Contains([]string{"english", "spanish", "portuguese", "galician", "french", "german", "italian", "catalan", "dutch", "danish", "norsk", "swedish"}, strings.TrimPrefix(value, "babel-lang="))
	case "-V title", "-V subtitle", "-V publisher", "-V author", "-V date", "-V rights":
		_, text, ok := strings.Cut(value, "=")
		return ok && !strings.ContainsAny(text, `\{}%$#&_~^`) && strings.IndexFunc(text, unicode.IsControl) == -1
	default:
		return false
	}
}
