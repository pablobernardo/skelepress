//go:build !ios

package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

const (
	portraitWidth, portraitHeight = 900, 2400
	portraitBorder                = 48            // source pixels
	pdfMargin                     = 2 * 72 / 2.54 // qualified template's 2 cm, in PDF points
	rasterTolerance               = 2             // pixels (points at 72 dpi)
	textTolerance                 = 0.25          // points
	captionEnd                    = "CaptionEnd"
)

func TestIllustratedPDF(t *testing.T) {
	tools := make(map[string]string)
	var missing []string
	for _, name := range []string{"pandoc", "xelatex", "pdftoppm", "pdftotext"} {
		path, err := exec.LookPath(name)
		if errors.Is(err, exec.ErrNotFound) {
			missing = append(missing, name)
			continue
		}
		mustIllustrated(t, err)
		// Use the discovered absolute tool path, not its symlink target:
		// a TeX executable's basename selects the engine format.
		tools[name], err = filepath.Abs(path)
		mustIllustrated(t, err)
	}
	if len(missing) != 0 {
		t.Skipf("real PDF prerequisites missing from PATH: %s", strings.Join(missing, ", "))
	}

	root, err := filepath.EvalSymlinks(t.TempDir())
	mustIllustrated(t, err)
	binary := filepath.Join(root, "pdfqual")
	runIllustratedTool(t, "", filepath.Join(runtime.GOROOT(), "bin", "go"), "build", "-o", binary, ".")

	repo := filepath.Join("..", "..", "..")
	payload := illustratedArchive(t, repo)
	archive := filepath.Join(root, "toolkit.tar.gz")
	mustIllustrated(t, os.WriteFile(archive, payload, 0600))
	pin := fmt.Sprintf("%x", sha256.Sum256(payload))
	config, err := os.ReadFile(filepath.Join(repo, "tests/conformance/cases/minimal.yaml"))
	mustIllustrated(t, err)

	pixels := image.NewRGBA(image.Rect(0, 0, portraitWidth, portraitHeight))
	draw.Draw(pixels, pixels.Bounds(), image.NewUniform(color.RGBA{R: 255, B: 255, A: 255}), image.Point{}, draw.Src)
	draw.Draw(pixels, pixels.Bounds().Inset(portraitBorder), image.White, image.Point{}, draw.Src)
	var portrait bytes.Buffer
	mustIllustrated(t, png.Encode(&portrait, pixels))

	for _, tc := range []struct {
		name, size, caption string
		wrap                bool
	}{
		{"short", "{width=100%}", "Portrait", false},
		{"wrapped", "{width=100%}", "Amber clouds drift above silver streams while quiet winds cross green fields and carry soft rain toward distant hills beyond the old stone bridge and through the wide plain", true},
		{"unsized", "", "Unsized portrait", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := filepath.Join(root, tc.name)
			project, work, publish := filepath.Join(base, "project"), filepath.Join(base, "work"), filepath.Join(base, "publish")
			chapters := filepath.Join(project, "chapters")
			mustIllustrated(t, os.MkdirAll(chapters, 0700))
			mustIllustrated(t, os.Mkdir(work, 0700))
			configPath := filepath.Join(project, "book.yaml")
			mustIllustrated(t, os.WriteFile(configPath, config, 0600))
			caption := tc.caption + " " + captionEnd
			chapter := fmt.Sprintf("![%s](portrait.png)%s\n", caption, tc.size)
			mustIllustrated(t, os.WriteFile(filepath.Join(chapters, "chapter.md"), []byte(chapter), 0600))
			mustIllustrated(t, os.WriteFile(filepath.Join(chapters, "portrait.png"), portrait.Bytes(), 0600))

			out := runIllustratedTool(t, work, binary, "-config", configPath, "-workspace", work, "-publish-dir", publish,
				"-archive", archive, "-sha256", pin, "-pandoc", tools["pandoc"], "-xelatex", tools["xelatex"])
			if want := "published: report-recorded.pdf and report-recorded.md\n"; string(out) != want {
				t.Fatalf("pdfqual output %q, want %q", out, want)
			}
			pdf := filepath.Join(publish, "report-recorded.pdf")
			var text struct {
				Pages []illustratedPage `xml:"body>doc>page"`
			}
			mustIllustrated(t, xml.Unmarshal(runIllustratedTool(t, base, tools["pdftotext"], "-bbox", pdf, "-"), &text))
			if len(text.Pages) == 0 {
				t.Fatal("pdftotext returned no page boxes")
			}
			found := false
			for i, page := range text.Pages {
				prefix := filepath.Join(base, "page")
				num := strconv.Itoa(i + 1)
				runIllustratedTool(t, base, tools["pdftoppm"], "-f", num, "-l", num, "-r", "72", "-png", "-singlefile", pdf, prefix+num)
				f, err := os.Open(prefix + num + ".png")
				mustIllustrated(t, err)
				raster, err := png.Decode(f)
				closeErr := f.Close()
				mustIllustrated(t, err)
				mustIllustrated(t, closeErr)
				frame := illustratedFrame(t, raster, page)
				if frame.Empty() {
					continue
				}
				if found {
					t.Fatalf("unexpected second portrait on page %s", num)
				}
				found = true
				t.Logf("page %s: box %.2f x %.2f pt, portrait %v (%d x %d px)", num, page.Width, page.Height, frame, frame.Dx(), frame.Dy())
				page.checkCaption(t, frame, strings.Fields(caption), tc.wrap)
			}
			if !found {
				t.Fatal("no portrait frame on any page")
			}
		})
	}
	t.Run("editorial", func(t *testing.T) {
		checkEditorialPDF(t, root, binary, archive, pin, tools, config, portrait.Bytes())
	})
}

func checkEditorialPDF(t *testing.T, root, binary, archive, pin string, tools map[string]string, config, portrait []byte) {
	t.Helper()
	var chapter strings.Builder
	var markers []string
	chapter.WriteString("## EditorialHeading\n\n")
	markers = append(markers, "EditorialHeading")
	for _, caption := range []string{"FirstPortrait", "SecondPortrait", "ThirdPortrait"} {
		fmt.Fprintf(&chapter, "![%s](portrait.png){width=20%%}\n\n", caption)
		markers = append(markers, caption)
	}
	for i := 1; i <= 25; i++ {
		marker := fmt.Sprintf("LeadLine%03d", i)
		fmt.Fprintf(&chapter, "%s records a sample observation.\n\n", marker)
		markers = append(markers, marker)
	}
	chapter.WriteString("| Entry | Description |\n| --- | --- |\n")
	for i := 1; i <= 90; i++ {
		marker := fmt.Sprintf("TableRow%03d", i)
		fmt.Fprintf(&chapter, "| %s | A sample observation |\n", marker)
		markers = append(markers, marker)
	}
	chapter.WriteString("\n![AfterTablePortrait](portrait.png){width=20%}\n\n")
	markers = append(markers, "AfterTablePortrait")
	for i := 1; i <= 45; i++ {
		marker := fmt.Sprintf("BodyLine%03d", i)
		fmt.Fprintf(&chapter, "%s follows the table.\n\n", marker)
		markers = append(markers, marker)
	}

	var externalPages []illustratedPage
	var externalMarkdown []byte
	var externalRasters [][]byte
	for _, mode := range []string{"external", "embedded"} {
		t.Run(mode, func(t *testing.T) {
			base := filepath.Join(root, "editorial-"+mode)
			project, work, publish := filepath.Join(base, "project"), filepath.Join(base, "work"), filepath.Join(base, "publish")
			chapters := filepath.Join(project, "chapters")
			mustIllustrated(t, os.MkdirAll(chapters, 0700))
			mustIllustrated(t, os.Mkdir(work, 0700))
			configPath := filepath.Join(project, "book.yaml")
			mustIllustrated(t, os.WriteFile(configPath, config, 0600))
			mustIllustrated(t, os.WriteFile(filepath.Join(chapters, "chapter.md"), []byte(chapter.String()), 0600))
			mustIllustrated(t, os.WriteFile(filepath.Join(chapters, "portrait.png"), portrait, 0600))
			args := []string{"-config", configPath, "-workspace", work, "-publish-dir", publish,
				"-pandoc", tools["pandoc"], "-xelatex", tools["xelatex"]}
			if mode == "external" {
				args = append(args, "-archive", archive, "-sha256", pin)
			}
			if out := runIllustratedTool(t, work, binary, args...); string(out) != "published: report-recorded.pdf and report-recorded.md\n" {
				t.Fatalf("unexpected pdfqual output %q", out)
			}
			pdf := filepath.Join(publish, "report-recorded.pdf")
			boxes := runIllustratedTool(t, base, tools["pdftotext"], "-bbox", pdf, "-")
			var content struct {
				Pages []illustratedPage `xml:"body>doc>page"`
			}
			mustIllustrated(t, xml.Unmarshal(boxes, &content))
			checkEditorialText(t, content.Pages, markers)

			markdown, err := os.ReadFile(filepath.Join(publish, "report-recorded.md"))
			mustIllustrated(t, err)
			prefix := filepath.Join(base, "page")
			runIllustratedTool(t, base, tools["pdftoppm"], "-r", "72", "-png", pdf, prefix)
			rasters, err := filepath.Glob(prefix + "-*.png")
			mustIllustrated(t, err)
			if len(rasters) != len(content.Pages) {
				t.Fatalf("got %d rasters for %d page boxes", len(rasters), len(content.Pages))
			}
			if mode == "external" {
				externalPages, externalMarkdown = content.Pages, markdown
			} else if !reflect.DeepEqual(content.Pages, externalPages) || !bytes.Equal(markdown, externalMarkdown) || len(rasters) != len(externalRasters) {
				t.Fatal("embedded and external products differ in positioned text, merged Markdown or number of rasters")
			}
			for i, path := range rasters {
				data, err := os.ReadFile(path)
				mustIllustrated(t, err)
				if mode == "external" {
					externalRasters = append(externalRasters, data)
				} else if !bytes.Equal(data, externalRasters[i]) {
					t.Errorf("embedded and external raster %d differ", i+1)
				}
			}
		})
	}
}

func checkEditorialText(t *testing.T, pages []illustratedPage, markers []string) {
	t.Helper()
	type location struct {
		page int
		y    float64
	}
	seen := make(map[string][]location)
	var outside []string
	if len(pages) == 0 || len(pages[0].Words) != 1 || pages[0].Words[0].Text != "Conformance" {
		t.Fatal("expected the separate Conformance title page before the body")
	}
	for i, page := range pages[1:] {
		num := i + 1 // The unnumbered title page is not part of the body.
		for _, word := range page.Words {
			// Exempt only the known running words in their expected positions.
			if word.Text == "Conformance" && word.YMax < pdfMargin && math.Abs(word.XMax-(page.Width-pdfMargin)) <= textTolerance {
				continue
			}
			if word.Text == strconv.Itoa(num) && word.YMin > page.Height-pdfMargin && math.Abs((word.XMin+word.XMax)-page.Width) <= 2*textTolerance {
				continue
			}
			seen[word.Text] = append(seen[word.Text], location{num, word.YMin})
			if word.XMin < pdfMargin-textTolerance || word.XMax > page.Width-pdfMargin+textTolerance ||
				word.YMin < pdfMargin-textTolerance || word.YMax > page.Height-pdfMargin+textTolerance {
				outside = append(outside, fmt.Sprintf("%s on body page %d y=%.2f–%.2f (body %.2f–%.2f)",
					word.Text, num, word.YMin, word.YMax, pdfMargin, page.Height-pdfMargin))
			}
		}
	}
	if len(outside) > 0 {
		t.Errorf("%d words outside the body: %v", len(outside), outside[:min(4, len(outside))])
	}
	// Poppler can omit entirely off-sheet words: their expected markers
	// must occur exactly once, in physical reading order.
	var missing []string
	var previous location
	var previousMarker string
	for _, marker := range markers {
		where := seen[marker]
		if len(where) == 0 {
			missing = append(missing, marker)
			continue
		}
		if len(where) != 1 {
			t.Errorf("%s appears %d times, want exactly once", marker, len(where))
		}
		pos := where[0]
		if pos.page < previous.page || (pos.page == previous.page && pos.y <= previous.y) {
			t.Errorf("%s at %+v precedes %s at %+v", marker, pos, previousMarker, previous)
		}
		previous, previousMarker = pos, marker
	}
	if len(missing) > 0 {
		t.Errorf("%d missing body markers: %v", len(missing), missing)
	}
	first, last := seen["TableRow001"], seen["TableRow090"]
	if len(first) == 1 && len(last) == 1 && first[0].page >= last[0].page {
		t.Error("fixture did not exercise a multipage table")
	}
	t.Logf("%d expected markers across %d pages; figure captions %v %v %v %v; table %v–%v; subsequent text %v–%v",
		len(markers), len(pages), seen["FirstPortrait"], seen["SecondPortrait"], seen["ThirdPortrait"], seen["AfterTablePortrait"],
		first, last, seen["BodyLine001"], seen["BodyLine045"])
}

// Keep the existing project fixture's archive members and format, replacing
// its placeholder contents with the checkout's actual toolkit files.
func illustratedArchive(t *testing.T, repo string) []byte {
	t.Helper()
	fixture, err := gzip.NewReader(bytes.NewReader(projectArchive(t)))
	mustIllustrated(t, err)
	r := tar.NewReader(fixture)
	var archive bytes.Buffer
	z := gzip.NewWriter(&archive)
	w := tar.NewWriter(z)
	for {
		h, err := r.Next()
		if err == io.EOF {
			break
		}
		mustIllustrated(t, err)
		data, err := os.ReadFile(filepath.Join(repo, h.Name))
		mustIllustrated(t, err)
		h.Size = int64(len(data))
		mustIllustrated(t, w.WriteHeader(h))
		_, err = w.Write(data)
		mustIllustrated(t, err)
	}
	mustIllustrated(t, fixture.Close())
	mustIllustrated(t, w.Close())
	mustIllustrated(t, z.Close())
	return archive.Bytes()
}

type illustratedPage struct {
	Width  float64 `xml:"width,attr"`
	Height float64 `xml:"height,attr"`
	Words  []struct {
		Text string  `xml:",chardata"`
		XMin float64 `xml:"xMin,attr"`
		YMin float64 `xml:"yMin,attr"`
		XMax float64 `xml:"xMax,attr"`
		YMax float64 `xml:"yMax,attr"`
	} `xml:"word"`
}

func (p illustratedPage) checkCaption(t *testing.T, frame image.Rectangle, want []string, wrap bool) {
	t.Helper()
	var words []string
	start := -1
	for i, word := range p.Words {
		words = append(words, word.Text)
		if word.Text == want[0] {
			if start != -1 {
				t.Fatalf("duplicate caption start %q on portrait page", word.Text)
			}
			start = i
		}
	}
	if start < 0 || start+len(want) > len(words) || strings.Join(words[start:start+len(want)], " ") != strings.Join(want, " ") {
		t.Fatalf("portrait page words %q do not contain the full caption %q ending in %s", words, want, captionEnd)
	}

	top, lastLine, bottom := math.Inf(1), 0.0, 0.0
	var bottomWord string
	for _, word := range p.Words[start : start+len(want)] {
		top = min(top, word.YMin)
		lastLine = max(lastLine, word.YMin)
		if word.YMax > bottom {
			bottom, bottomWord = word.YMax, word.Text
		}
		if word.XMin < pdfMargin-textTolerance || word.XMax > p.Width-pdfMargin+textTolerance || word.YMin < pdfMargin-textTolerance {
			t.Errorf("caption word %q (%0.2f, %0.2f)–(%0.2f, %0.2f) outside printable area", word.Text, word.XMin, word.YMin, word.XMax, word.YMax)
		}
		if word.YMin < float64(frame.Max.Y)-rasterTolerance {
			t.Errorf("caption word %q starts at %.2f pt, not below portrait bottom %d px", word.Text, word.YMin, frame.Max.Y)
		}
	}
	marker := p.Words[start+len(want)-1]
	t.Logf("caption %d words: top %.2f pt, bottom %.2f pt, printable bottom %.2f pt; %s y=%.2f–%.2f pt",
		len(want), top, bottom, p.Height-pdfMargin, marker.Text, marker.YMin, marker.YMax)
	if bottom > p.Height-pdfMargin+textTolerance {
		t.Errorf("caption bottom %.2f pt (%q) exceeds printable bottom %.2f pt", bottom, bottomWord, p.Height-pdfMargin)
	}
	// Words share a font; an 8 pt shift in their top coordinates requires
	// a line break, not a slight glyph-box difference.
	if wrap && lastLine-top < 8 {
		t.Errorf("caption did not wrap: word tops span only %.2f pt", lastLine-top)
	}
}

func illustratedFrame(t *testing.T, raster image.Image, page illustratedPage) image.Rectangle {
	t.Helper()
	bounds := raster.Bounds()
	if !(page.Width > 0 && page.Height > 0) ||
		math.Abs(float64(bounds.Dx())-page.Width) > 1 || math.Abs(float64(bounds.Dy())-page.Height) > 1 {
		t.Fatalf("72 dpi raster %v does not match PDF page %.2f x %.2f pt", bounds, page.Width, page.Height)
	}
	isFrame := func(p image.Point) bool {
		r, g, b, _ := raster.At(p.X, p.Y).RGBA()
		return r > 0xbfff && g < 0x4000 && b > 0xbfff
	}
	var frame image.Rectangle
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if isFrame(image.Pt(x, y)) {
				frame = frame.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if frame.Empty() {
		return frame
	}
	if float64(frame.Min.X) < pdfMargin-rasterTolerance || float64(frame.Min.Y) < pdfMargin-rasterTolerance ||
		float64(frame.Max.X) > page.Width-pdfMargin+rasterTolerance || float64(frame.Max.Y) > page.Height-pdfMargin+rasterTolerance {
		t.Errorf("portrait frame %v outside printable area [%.2f, %.2f] x [%.2f, %.2f] pt",
			frame, pdfMargin, page.Width-pdfMargin, pdfMargin, page.Height-pdfMargin)
	}
	if math.Abs(float64(frame.Dx())-float64(frame.Dy())*portraitWidth/portraitHeight) > rasterTolerance {
		t.Errorf("portrait frame %v does not preserve the 3:8 aspect ratio", frame)
	}

	// Bounding pixels alone cannot prove all four edges survived. Measure
	// each band's thickness at its midpoint and check continuity along it.
	for _, edge := range []struct {
		name                 string
		start, along, inward image.Point
		length               int
		thickness            float64
	}{
		{"top", frame.Min, image.Pt(1, 0), image.Pt(0, 1), frame.Dx(), float64(frame.Dy()) * portraitBorder / portraitHeight},
		{"bottom", image.Pt(frame.Min.X, frame.Max.Y-1), image.Pt(1, 0), image.Pt(0, -1), frame.Dx(), float64(frame.Dy()) * portraitBorder / portraitHeight},
		{"left", frame.Min, image.Pt(0, 1), image.Pt(1, 0), frame.Dy(), float64(frame.Dx()) * portraitBorder / portraitWidth},
		{"right", image.Pt(frame.Max.X-1, frame.Min.Y), image.Pt(0, 1), image.Pt(-1, 0), frame.Dy(), float64(frame.Dx()) * portraitBorder / portraitWidth},
	} {
		mid := edge.start.Add(edge.along.Mul(edge.length / 2))
		var n int
		for p := mid; p.In(frame) && isFrame(p); p = p.Add(edge.inward) {
			n++
		}
		if n == 0 || math.Abs(float64(n)-edge.thickness) > rasterTolerance {
			t.Errorf("%s frame edge missing or clipped: thickness %d px, want %.2f px", edge.name, n, edge.thickness)
			continue
		}
		start := edge.start.Add(edge.inward.Mul(n / 2))
		for i := rasterTolerance; i < edge.length-rasterTolerance; i++ {
			if p := start.Add(edge.along.Mul(i)); !isFrame(p) {
				t.Errorf("%s frame edge interrupted at %v", edge.name, p)
				break
			}
		}
	}
	return frame
}

func runIllustratedTool(t *testing.T, dir, tool string, args ...string) []byte {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.Dir = dir
	cmd.WaitDelay = time.Second
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil || stderr.Len() != 0 {
		t.Fatalf("%s %q: %v (context: %v)\nstdout: %s\nstderr: %s", tool, args, err, ctx.Err(), out, stderr.Bytes())
	}
	return out
}

func mustIllustrated(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
