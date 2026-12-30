// Package renderplan projects validated configuration into read-only render inputs.
package renderplan

import (
	"encoding/json"
	"errors"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/pablobernardo/skelepress/internal/config"
)

// PDFInputs contains the ordered chapter paths and the complete Pandoc argv.
type PDFInputs struct {
	Chapters []string
	Argv     []string
}

// ProjectPDFInputs projects a previously validated planning input. The caller
// can remove metadata it handles separately before handing it to the planner.
func ProjectPDFInputs(input config.PlanningInput, toolkitRoot string, date time.Time, directoryLimit int) (PDFInputs, error) {
	return pdfInputs(input.Value, input.MetadataKeys, input.SelectedPath, toolkitRoot, date, directoryLimit)
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

var babelLanguage = map[string]string{
	"en": "english", "es": "spanish", "pt": "portuguese", "gl": "galician", "fr": "french", "de": "german",
	"it": "italian", "ca": "catalan", "nl": "dutch", "da": "danish", "nb": "norsk", "sv": "swedish",
}

// pdfInputs projects the default-template PDF subset of the 3.x plan.
// The selected filename is the original config name, not a resolved file
// target. The date's location is the caller's local planning location.
func pdfInputs(value map[string]any, metadataKeys []config.MetadataKey, selected, toolkitRoot string, date time.Time, directoryLimit ...int) (PDFInputs, error) {
	if filepath.Separator != '/' {
		return PDFInputs{}, errors.New("pdf_posix_paths_required")
	}
	project := value["project"].(map[string]any)
	document := value["document"].(map[string]any)
	input := value["input"].(map[string]any)
	output := value["output"].(map[string]any)
	pandoc := value["pandoc"].(map[string]any)
	filters := value["filters"].(map[string]any)
	if formats, ok := output["formats"].([]any); ok && !slices.Contains(formats, any("pdf")) {
		return PDFInputs{}, errors.New("pdf_not_selected")
	}
	if template, _ := pandoc["template"].(string); trimPDFWhitespace(template) != "" {
		return PDFInputs{}, errors.New("pdf_custom_template_not_supported")
	}
	if metadataFile, _ := pandoc["metadata_file"].(string); trimPDFWhitespace(metadataFile) != "" {
		return PDFInputs{}, errors.New("pdf_metadata_file_not_supported")
	}

	root, err := joinPDFPath("", toolkitRoot)
	if err != nil || !path.IsAbs(root) {
		return PDFInputs{}, errors.New("pdf_absolute_toolkit_root_required")
	}
	selectedName, err := joinPDFPath("", selected)
	if err != nil {
		return PDFInputs{}, err
	}
	selectedDir, _ := path.Split(selectedName)
	baseName, err := joinPDFPath(selectedDir, project["base_dir"].(string))
	if err != nil {
		return PDFInputs{}, err
	}
	if !path.IsAbs(baseName) {
		cwd, err := os.Getwd()
		if err != nil {
			return PDFInputs{}, errors.New("pdf_working_directory_unavailable")
		}
		baseName, err = joinPDFPath(cwd, baseName)
		if err != nil {
			return PDFInputs{}, err
		}
	}
	base, err := resolvePDFPath("/", baseName)
	if err != nil {
		return PDFInputs{}, err
	}
	maxEntries := 0
	if len(directoryLimit) != 0 {
		maxEntries = directoryLimit[0]
	}
	chapters, err := pdfChapters(base, input, maxEntries)
	if err != nil {
		return PDFInputs{}, err
	}

	stem, _ := output["file_prefix"].(string)
	stem = trimPDFWhitespace(stem)
	if stem == "" {
		stem = document["title"].(string)
	}
	if len(stem) != utf8.RuneCountInString(stem) {
		return PDFInputs{}, errors.New("pdf_non_ascii_slug_seed")
	}
	stem = strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(stem), "-"), "-")
	if stem == "" {
		stem = "document"
	}
	suffix := output["suffix"].(string)
	if strings.ContainsAny(suffix, "/\x00") {
		return PDFInputs{}, errors.New("pdf_unsupported_suffix")
	}
	suffix = strings.ReplaceAll(suffix, "${date:YYYYMMDD}", date.Format("20060102"))
	out, err := resolvePDFPath(base, output["dir"].(string))
	if err != nil {
		return PDFInputs{}, err
	}
	prefix := path.Join(out, stem+"-"+suffix)
	argv := []string{"pandoc", prefix + ".md", "--pdf-engine=" + pandoc["pdf_engine"].(string),
		"--template=" + pdfChild(root, "templates/default.tex")}
	if division, _ := pandoc["top_level_division"].(string); division != "" && division != "default" {
		argv = append(argv, "--top-level-division="+division)
	}
	for _, key := range []string{"emoji", "mermaid"} {
		if filters[key].(map[string]any)["enabled"].(bool) {
			argv = append(argv, "--lua-filter="+pdfChild(root, "filters/"+key+".lua"))
		}
	}
	argv = append(argv, "--lua-filter="+pdfChild(root, "filters/inline-code-breaks.lua"),
		"--lua-filter="+pdfChild(root, "filters/heading-page-break.lua"))
	for _, extra := range filters["extra_lua_filters"].([]any) {
		file, err := pdfArgumentPath(base, extra.(string))
		if err != nil {
			return PDFInputs{}, err
		}
		argv = append(argv, "--lua-filter="+file)
	}
	if pandoc["toc"].(bool) {
		argv = append(argv, "--toc", "--toc-depth="+pandoc["toc_depth"].(json.Number).String())
	}
	if pandoc["number_sections"].(bool) {
		argv = append(argv, "--number-sections")
	}
	argv = append(argv, "-V", "fig-pos=!htbp")
	if pandoc["running_headers"] == true {
		argv = append(argv, "-V", "running-headers=true")
	}

	resources := pandoc["resource_path"].([]any)
	search := make([]string, 0, len(resources)+1)
	seenResources := make(map[string]bool, len(resources)+1)
	for _, raw := range resources {
		resource, err := pdfArgumentPath(base, raw.(string))
		if err != nil {
			return PDFInputs{}, err
		}
		if !seenResources[resource] {
			search = append(search, resource)
			seenResources[resource] = true
		}
	}
	if !seenResources[base] {
		search = append(search, base)
	}
	argv = append(argv, "--resource-path="+strings.Join(search, string(os.PathListSeparator)))

	for _, key := range []string{"title", "subtitle", "publisher", "author", "date", "rights"} {
		if field, _ := document[key].(string); trimPDFWhitespace(field) != "" {
			argv = append(argv, "-V", key+"="+field)
		}
	}
	metadata, _ := document["metadata"].(map[string]any)
	cover, _ := metadata["cover-image"].(string)
	if cover = trimPDFWhitespace(cover); cover != "" && !path.IsAbs(cover) {
		return PDFInputs{}, errors.New("pdf_relative_cover_not_supported")
	}
	if len(metadataKeys) != len(metadata) {
		return PDFInputs{}, errors.New("pdf_metadata_order_mismatch")
	}
	seenKeys := make(map[string]bool, len(metadataKeys))
	for _, entry := range metadataKeys {
		key := entry.Name
		// Legacy YAML readers may coerce distinct plain keys to the same
		// scalar (e.g. yes and on). Never emit a silently different argv.
		if entry.Plain && !portablePlainMetadataKey(key) {
			return PDFInputs{}, errors.New("pdf_ambiguous_plain_metadata_key")
		}
		field, ok := metadata[key].(string)
		if !ok || seenKeys[key] {
			return PDFInputs{}, errors.New("pdf_metadata_order_mismatch")
		}
		seenKeys[key] = true
		argv = append(argv, "--metadata", key+"="+field)
	}
	language, _ := document["language"].(string)
	babel := babelLanguage[language]
	if babel == "" {
		babel = "english"
	}
	titlepage := "true"
	if document["titlepage"] == false {
		titlepage = "false"
	}
	argv = append(argv, "-V", "babel-lang="+babel, "--metadata", "titlepage="+titlepage, "-o", prefix+".pdf")
	return PDFInputs{Chapters: chapters, Argv: argv}, nil
}

var plainMetadataName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)

func portablePlainMetadataKey(key string) bool {
	switch strings.ToLower(key) {
	case "y", "n", "yes", "no", "on", "off", "true", "false", "null":
		return false
	}
	return plainMetadataName.MatchString(key)
}

func pdfChapters(base string, input map[string]any, maxEntries int) ([]string, error) {
	explicit := input["explicit_files"].([]any)
	if len(explicit) == 0 && input["glob"] != "*.md" {
		return nil, errors.New("pdf_unsupported_chapter_glob")
	}
	dir, err := joinPDFPath(base, input["chapters_dir"].(string))
	if err != nil {
		return nil, err
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return nil, errors.New("pdf_chapters_directory_unavailable")
	}
	if len(explicit) == 0 {
		return discoverPDFChapters(dir, input["order"] == "natural", maxEntries)
	}
	chapters := make([]string, 0, len(explicit))
	for _, entry := range explicit {
		if chapter, ok := entry.(map[string]any); ok {
			if formats, ok := chapter["formats"].([]any); ok && !slices.Contains(formats, any("pdf")) {
				continue
			}
			entry = chapter["file"]
			if name, ok := entry.(string); ok && trimPDFWhitespace(name) == "" {
				return nil, errors.New("pdf_blank_chapter_file")
			}
		}
		name, ok := entry.(string)
		if !ok {
			return nil, errors.New("pdf_explicit_chapter_not_string")
		}
		file, err := joinPDFPath(dir, name)
		if err != nil {
			return nil, err
		}
		if info, err := os.Stat(file); err != nil || !info.Mode().IsRegular() {
			return nil, errors.New("pdf_explicit_chapter_not_regular")
		}
		chapters = append(chapters, file)
	}
	if len(chapters) == 0 {
		return nil, errors.New("pdf_no_chapters")
	}
	return chapters, nil
}

func trimPDFWhitespace(text string) string {
	return strings.TrimFunc(text, func(r rune) bool {
		return unicode.IsSpace(r) || (r >= '\u001c' && r <= '\u001f')
	})
}
