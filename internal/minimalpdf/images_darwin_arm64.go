//go:build !ios

package minimalpdf

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/pablobernardo/skelepress/internal/config"
	"github.com/pablobernardo/skelepress/internal/processrunner"
)

const (
	maxProjectASTBytes = 32 << 20
	maxImageBytes      = 20 << 20
	maxTotalImageBytes = 128 << 20
	maxProjectImages   = 128
	maxImagePixels     = 24_000_000
	maxTotalPixels     = 96_000_000 // Limit cumulative decoding work as well as each raster.
)

var (
	projectAnalysisArgs = []string{"--sandbox", "-f", projectReader, "-t", "json", "-o"}
	imageWidth          = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?%$`)
)

// Keep the M2 path when the normalized source has no Markdown image
// introducer. Otherwise only Pandoc decides whether it denotes an image.
func (j job) prepareProjectInput(ctx context.Context, spec processrunner.Spec, chapters string, markdown []byte) (string, bool, error) {
	if !bytes.Contains(markdown, []byte("![")) {
		return "", true, nil
	}
	if err := ctx.Err(); err != nil {
		return "", true, err
	}
	scratch := filepath.Join(j.base, "scratch")
	md, ast := filepath.Join(scratch, "analysis.md"), filepath.Join(scratch, "analysis.json")
	if err := os.WriteFile(md, markdown, 0600); err != nil {
		return "", true, err
	}
	if err := os.WriteFile(ast, nil, 0600); err != nil {
		return "", true, err
	}
	spec.Dir = scratch
	spec.Args = append(slices.Clone(projectAnalysisArgs), ast, md)
	result, safe, err := j.run(ctx, spec)
	if !safe || err != nil || !result.Waited || result.ExitCode != 0 {
		return "", safe, toolFailure("render", result, err)
	}

	data, err := config.ReadBoundedQualifiedFile(ctx, ast, maxProjectASTBytes)
	if err != nil {
		return "", true, err
	}
	var doc struct {
		Version []int          `json:"pandoc-api-version"`
		Meta    map[string]any `json:"meta"`
		Blocks  []any          `json:"blocks"`
	}
	// No Markdown metadata is admitted by projectReader. Keep the tool's
	// API version, but write only this qualified envelope back to Pandoc.
	if json.Unmarshal(data, &doc) != nil || len(doc.Version) == 0 || doc.Meta == nil || len(doc.Meta) != 0 || doc.Blocks == nil {
		return "", true, errProjectProfile
	}
	images := projectImages{
		chapters: chapters, scratch: scratch, files: make(map[string]string),
		bytesLeft: maxTotalImageBytes, pixelsLeft: maxTotalPixels,
	}
	if err := images.rewrite(ctx, doc.Blocks); err != nil {
		return "", true, err
	}
	data, err = json.Marshal(doc)
	if err != nil {
		return "", true, err
	}
	if len(data) > maxProjectASTBytes {
		return "", true, errProjectProfile
	}
	input := filepath.Join(scratch, "render.json")
	return input, true, os.WriteFile(input, data, 0600)
}

type projectImages struct {
	chapters, scratch     string
	files                 map[string]string
	bytesLeft, pixelsLeft int64
}

// Pandoc supplies the typed AST; traverse all blocks and inlines, including
// nested captions, to catch both direct and resolved reference images.
func (p *projectImages) rewrite(ctx context.Context, value any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	switch node := value.(type) {
	case []any:
		for _, child := range node {
			if err := p.rewrite(ctx, child); err != nil {
				return err
			}
		}
	case map[string]any:
		tag, _ := node["t"].(string)
		switch tag {
		case "Image":
			if err := p.rewriteImage(ctx, node["c"]); err != nil {
				return err
			}
		case "RawInline", "RawBlock", "Math":
			// These must stay disabled when the input to the writer is JSON.
			return errProjectProfile
		}
		for _, child := range node {
			if err := p.rewrite(ctx, child); err != nil {
				return err
			}
		}
	}
	return nil
}

func (p *projectImages) rewriteImage(ctx context.Context, content any) error {
	parts, ok := content.([]any)
	if !ok || len(parts) != 3 || !validImageAttributes(parts[0]) {
		return errProjectProfile
	}
	target, ok := parts[2].([]any)
	if !ok || len(target) != 2 {
		return errProjectProfile
	}
	name, nameOK := target[0].(string)
	_, titleOK := target[1].(string)
	if !nameOK || !titleOK {
		return errProjectProfile
	}
	file, err := p.materialize(ctx, name)
	if err == nil {
		attrs := parts[0].([]any)
		if pairs := attrs[2].([]any); len(pairs) != 0 {
			// Leave room for captions; the template preserves the aspect ratio.
			attrs[2] = append(pairs, []any{"height", "75%"})
		}
		target[0] = file
	}
	return err
}

func validImageAttributes(value any) bool {
	attrs, ok := value.([]any)
	if !ok || len(attrs) != 3 || attrs[0] != "" {
		return false
	}
	classes, classesOK := attrs[1].([]any)
	pairs, pairsOK := attrs[2].([]any)
	if !classesOK || len(classes) != 0 || !pairsOK || len(pairs) > 1 {
		return false
	}
	if len(pairs) == 0 {
		return true
	}
	pair, ok := pairs[0].([]any)
	if !ok || len(pair) != 2 || pair[0] != "width" {
		return false
	}
	width, ok := pair[1].(string)
	if !ok || !imageWidth.MatchString(width) {
		return false
	}
	percent, err := strconv.ParseFloat(strings.TrimSuffix(width, "%"), 64)
	return err == nil && percent > 0 && percent <= 100
}

func (p *projectImages) materialize(ctx context.Context, target string) (string, error) {
	// Pandoc URI-escapes source paths, including spaces. Decode exactly
	// once, then apply the same clean relative path policy as chapters.
	rel, err := url.PathUnescape(target)
	if err != nil || strings.ContainsAny(target, "?#") || !utf8.ValidString(rel) ||
		strings.IndexFunc(rel, unicode.IsControl) >= 0 || !localRelative(rel) {
		return "", errProjectProfile
	}
	if name, ok := p.files[rel]; ok {
		return name, nil
	}
	ext := strings.ToLower(filepath.Ext(rel))
	format := "jpeg"
	switch ext {
	case ".png":
		format = "png"
	case ".jpg", ".jpeg":
	default:
		return "", errProjectProfile
	}
	path := filepath.Join(p.chapters, rel)
	if len(p.files) >= maxProjectImages || !config.QualifiedDirectory(filepath.Dir(path)) {
		return "", errProjectProfile
	}
	data, err := config.ReadBoundedQualifiedFile(ctx, path, min(p.bytesLeft, maxImageBytes))
	if err != nil {
		return "", err
	}
	pixels, err := validateImage(ctx, data, format, p.pixelsLeft)
	if err != nil {
		return "", err
	}
	name := fmt.Sprintf("image-%d%s", len(p.files)+1, ext)
	if err := os.WriteFile(filepath.Join(p.scratch, name), data, 0600); err != nil {
		return "", err
	}
	p.files[rel] = name
	p.bytesLeft -= int64(len(data))
	p.pixelsLeft -= pixels
	return name, nil
}

func validateImage(ctx context.Context, data []byte, expected string, remaining int64) (int64, error) {
	info, format, err := image.DecodeConfig(imageReader{ctx, bytes.NewReader(data)})
	w, h := int64(info.Width), int64(info.Height)
	if err != nil || format != expected || w <= 0 || h <= 0 || w > min(remaining, maxImagePixels)/h {
		return 0, errProjectProfile
	}
	// A header is not enough: decode each raster in turn without retaining
	// decoded pixels while checking the next one.
	if _, _, err := image.Decode(imageReader{ctx, bytes.NewReader(data)}); err != nil {
		return 0, err
	}
	return w * h, ctx.Err()
}

type imageReader struct {
	ctx context.Context
	io.Reader
}

func (r imageReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.Reader.Read(p)
}
