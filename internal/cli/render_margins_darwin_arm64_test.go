//go:build !ios

package cli

import (
	"bytes"
	"fmt"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestNativeMarginsValidation(t *testing.T) {
	const valid = "✅ Config valid"
	const area = "❌ 'page.margins' must leave a body at least 106 mm wide and 140 mm high"
	const precision = "❌ 'page.margins.top' must be a whole number or an exact tenth of a millimeter"
	for _, tc := range []struct{ name, size, margins, out string }{
		{"example", "a5", "18,22,20,16", valid},
		{"minimum default sheet", "", "16,16,10,10", valid},
		{"both body limits", "a5", "16,54,10,32", valid},
		{"6x9 exact decimals", "6x9", "16.1,72.50,22.4,24", valid},
		{"exact exponent", "a4", "1.84e+1,22,20,16", valid},
		{"narrow by one tenth", "a5", "16,54,10,32.1", area},
		{"short by one tenth", "a5", "16,54.1,10,32", area},
		{"M4 A5 overflow", "a5", "35,35,20,23", area},
		{"incompatible sheet", "6x9", "18,22,30,40", area},
		{"overflow", "", "999999999999999999999999999999,22,20,16", area},
		{"tiny residual", "", "18.40000000000000000001,22,20,16", precision},
		{"rounded up to minimum", "", "15.99999999999999999999,22,20,16", "❌ 'page.margins.top' must be >= 16"},
		{"negative", "", "-1,22,20,16", "❌ 'page.margins.top' must be >= 16"},
		{"bottom minimum", "", "16,15.9,10,10", "❌ 'page.margins.bottom' must be >= 16"},
		{"inner minimum", "", "16,16,9.9,10", "❌ 'page.margins.inner' must be >= 10"},
		{"outer minimum", "", "16,16,10,9.9", "❌ 'page.margins.outer' must be >= 10"},
		{"boolean", "", "true,22,20,16", "❌ 'page.margins.top' must be of type number"},
		{"null", "", "null,22,20,16", "❌ 'page.margins.top' must be of type number"},
		{"quoted", "", "'18',22,20,16", "❌ 'page.margins.top' must be of type number"},
		{"expression", "", "'18mm + 1pt',22,20,16", "❌ 'page.margins.top' must be of type number"},
		{"object required", "", "null", "❌ 'page.margins' must be of type object"},
		{"missing", "", "{top: 18, bottom: 22, inner: 20}", "❌ In 'page.margins' required fields are missing: outer"},
		{"unknown", "", "{top: 18, bottom: 22, inner: 20, outer: 16, left: 10}", "❌ In 'page.margins' there are disallowed fields: …"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project, data := renderFixture(t)
			renderTools(t, "echo 'XeTeX synthetic'\n", "exit 7")
			margins := tc.margins
			if parts := strings.Split(margins, ","); len(parts) == 4 && !strings.HasPrefix(margins, "{") {
				margins = fmt.Sprintf("{top: %s, bottom: %s, inner: %s, outer: %s}", parts[0], parts[1], parts[2], parts[3])
			}
			data = append(data, marginPage(tc.size, margins)...)
			writeValidationFile(t, filepath.Join(project, "skelepress.config.yaml"), data, 0600)
			code := 1
			if tc.out == valid {
				code = 0
			}
			assertValidationCommand(t, "", project, code, tc.out+"\n", "validate-config", "-c", "skelepress.config.yaml")
			if code == 1 {
				for _, cmd := range []string{"doctor", "render"} {
					assertValidationCommand(t, "", project, 1, tc.out+"\n", cmd, "-c", "skelepress.config.yaml")
				}
				if len(validationInventory(t, os.Getenv("TMPDIR"))) != 1 {
					t.Error("rejection left a workspace")
				}
			}
		})
	}
}

func TestNativeBindingValidation(t *testing.T) {
	const valid = "✅ Config valid"
	const area = "❌ 'page.margins' must leave a body at least 106 mm wide and 140 mm high"
	for _, tc := range []struct{ page, out string }{
		{"size: a5, layout: two-sided, binding_offset: 2", valid},
		{"size: a5, binding_offset: 2.1", area},
		{"size: a5, layout: one-sided, binding_offset: 14, margins: {top: 16, bottom: 54, inner: 15, outer: 13}", valid},
		{"size: a5, layout: two-sided, binding_offset: 14.1, margins: {top: 16, bottom: 54, inner: 15, outer: 13}", area},
		{"size: 6x9, binding_offset: 4.1", valid},
		{"layout: one-sided, binding_offset: 0", valid},
		{"layout: two-sided", valid},
		{"layout: twoside", "❌ 'page.layout' must be one of: one-sided, two-sided (got '…')"},
		{"layout: true", "❌ 'page.layout' must be of type string"},
		{"binding_offset: -0.1", "❌ 'page.binding_offset' must be >= 0"},
		{"binding_offset: 4.10000000000000000001", "❌ 'page.binding_offset' must be a whole number or an exact tenth of a millimeter"},
		{"binding_offset: 999999999999999999999999999999", area},
		{"binding_offset: true", "❌ 'page.binding_offset' must be of type number"},
		{"binding_offset: null", "❌ 'page.binding_offset' must be of type number"},
		{"binding_offset: '4mm'", "❌ 'page.binding_offset' must be of type number"},
	} {
		t.Run(tc.page, func(t *testing.T) {
			project, data := renderFixture(t)
			renderTools(t, "echo 'XeTeX synthetic'\n", "exit 7")
			writeValidationFile(t, filepath.Join(project, "skelepress.config.yaml"),
				append(data, fmt.Sprintf("page: {%s}\n", tc.page)...), 0600)
			if tc.out == valid {
				assertValidationCommand(t, "", project, 0, valid+"\n", "validate-config", "-c", "skelepress.config.yaml")
				return
			}
			for _, cmd := range []string{"validate-config", "doctor", "render"} {
				assertValidationCommand(t, "", project, 1, tc.out+"\n", cmd, "-c", "skelepress.config.yaml")
			}
			if len(validationInventory(t, os.Getenv("TMPDIR"))) != 1 {
				t.Error("rejection left a workspace")
			}
		})
	}
}

func marginPage(size, margins string) string {
	if margins == "" {
		return ""
	}
	if size != "" {
		size = "  size: " + size + "\n"
	}
	return "page:\n" + size + "  margins: " + margins + "\n"
}

func TestNativeMarginsBodyBoxAndPairedCovers(t *testing.T) {
	for _, tool := range []string{"xelatex", "pandoc", "pdfinfo", "pdftotext", "pdftoppm", "pdfseparate"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("requires %s: %v", tool, err)
		}
	}
	const chapter = "BODYMARK\n\n* * *\n\n---\nskelepress-body-margins: left=0mm,right=0mm\n---\n"
	var baseline [2]float64
	var defaultBody []byte
	for _, tc := range []struct {
		name, size, margins string
		w, h                int
		pageW, pageH        float64
		top, left, right    float64
	}{
		{"default", "", "", 210, 297, 595.28, 841.89, 20, 20, 20},
		{"explicit default", "", "{top: 20, bottom: 20.0, inner: 20, outer: 20}", 210, 297, 595.28, 841.89, 20, 20, 20},
		{"A4 margins only", "", "{top: 18.4, bottom: 22, inner: 25.1, outer: 16}", 210, 297, 595.28, 841.89, 18.4, 25.1, 16},
		{"A5 body limits", "a5", "{top: 16, bottom: 54, inner: 10, outer: 32}", 148, 210, 419.53, 595.28, 16, 10, 32},
		{"6x9 tenths", "6x9", "{top: 16.1, bottom: 72.50, inner: 22.4, outer: 24}", 152, 228, 432, 648, 16.1, 22.4, 24},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project, data := renderFixture(t)
			t.Setenv("TMPDIR", t.TempDir())
			writeValidationFile(t, filepath.Join(project, "chapters", "one.md"), []byte(chapter), 0600)
			writeValidationFile(t, filepath.Join(project, "front.png"), coverRaster(t, tc.w, tc.h, false), 0600)
			writeValidationFile(t, filepath.Join(project, "back.jpg"), coverRaster(t, 2*tc.w, 2*tc.h, true), 0600)
			data = append(coveredConfig(data, false, "  metadata: {cover-image: front.png, back-cover-image: back.jpg}"), '\n')
			writeValidationFile(t, filepath.Join(project, "skelepress.config.yaml"), append(data, marginPage(tc.size, tc.margins)...), 0600)
			before := validationInventory(t, project)
			output := filepath.Join(project, "output")
			pdf, md := filepath.Join(output, "report-recorded.pdf"), filepath.Join(output, "report-recorded.md")
			child, stdout, stderr := renderCommand(t, project)
			want := strings.NewReplacer("{pdf}", pdf, "{markdown}", md).Replace(renderMessage(t, "success")) + "\n"
			if err := child.Run(); err != nil || stdout.String() != want || stderr.Len() != 0 {
				t.Fatalf("render: %v, stdout %q, stderr %q", err, stdout, stderr)
			}
			after := validationInventory(t, project)
			for path, original := range before {
				if after[path] != original {
					t.Fatalf("source changed: %s", filepath.Base(path))
				}
			}
			merged, err := os.ReadFile(md)
			if err != nil || !bytes.Contains(merged, []byte(chapter)) {
				t.Fatalf("editorial Markdown changed: %q (%v)", merged, err)
			}
			assertValidationCommand(t, "", project, 1, "❌ "+renderMessage(t, "destination")+"\n", "render")
			checkPageBoxes(t, pdf, 3, tc.pageW, tc.pageH)
			pages := strings.Split(string(coverInspect(t, "pdftotext", pdf, "-")), "\f")
			for _, page := range []int{1, 3} {
				checkCoverPage(t, pdf, page, pages[page-1], page == 1)
				scale, tolerance := 1, 0.0
				if page == 3 {
					scale = 2
				}
				if tc.size == "" {
					tolerance = -0.00005 // Historical A4 placement.
				}
				checkCoverMatrix(t, pdf, page, scale*tc.w, scale*tc.h, tc.pageW, tc.pageH, tolerance)
			}
			point, raster := marginBody(t, pdf, 2, tc.pageW, tc.left, tc.right)
			if tc.name == "default" {
				baseline, defaultBody = point, raster
			}
			if tc.name == "explicit default" && (point != baseline || !bytes.Equal(raster, defaultBody)) {
				t.Error("explicit 20 mm changed default composition")
			}
			// The word includes the unchanged paragraph indent; compare its displacement.
			if math.Abs(point[0]-baseline[0]-(tc.left-20)*72/25.4) > 0.1 || math.Abs(point[1]-baseline[1]-(tc.top-20)*72/25.4) > 0.1 {
				t.Errorf("unexpected body origin %v; baseline %v", point, baseline)
			}
		})
	}
}

func marginBody(t *testing.T, pdf string, page int, sheetBP, left, right float64) ([2]float64, []byte) {
	t.Helper()
	number := strconv.Itoa(page)
	bbox := coverInspect(t, "pdftotext", "-f", number, "-l", number, "-bbox", pdf, "-")
	word := regexp.MustCompile(`<word xMin="([\d.]+)" yMin="([\d.]+)" [^>]+>BODYMARK</word>`).FindSubmatch(bbox)
	var point [2]float64
	if word == nil {
		t.Fatalf("body marker missing from page %d", page)
	}
	for i := range point {
		var err error
		point[i], err = strconv.ParseFloat(string(word[i+1]), 64)
		if err != nil {
			t.Fatal(err)
		}
	}
	raster := coverInspect(t, "pdftoppm", "-r", "144", "-f", number, "-l", number, "-singlefile", "-png", pdf)
	img, err := png.Decode(bytes.NewReader(raster))
	if err != nil {
		t.Fatal(err)
	}
	// Pandoc's centered thematic break occupies half the line width.
	width := sheetBP - (left+right)*72/25.4
	start, end := 2*left*72/25.4+width/2, 2*left*72/25.4+3*width/2
	for y := int(2*point[1]) + 25; y < int(2*point[1])+125; y++ {
		lo, hi := img.Bounds().Dx(), 0
		for x := 0; x < img.Bounds().Dx(); x++ {
			r, _, _, _ := img.At(x, y).RGBA()
			if r < 0x8000 {
				lo, hi = min(lo, x), x
			}
		}
		if math.Abs(float64(lo)-start) <= 2 && math.Abs(float64(hi)-end) <= 2 {
			return point, raster
		}
	}
	t.Errorf("body rule did not span expected pixels %.1f–%.1f", start, end)
	return point, raster
}
