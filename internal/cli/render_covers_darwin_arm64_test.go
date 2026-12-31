//go:build !ios

package cli

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Clockwise from top left; flips and rotations must not move any mark.
var coverCorners = [...]color.NRGBA{
	{G: 240, A: 255}, {R: 240, G: 240, A: 255},
	{G: 240, B: 240, A: 255}, {R: 240, B: 240, A: 255},
}

func coverRaster(t *testing.T, w, h int, asJPEG bool) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if asJPEG {
				img.SetNRGBA(x, y, color.NRGBA{B: 230, A: 255})
			} else if x < w/3 || x >= 2*w/3 || y < h/3 || y >= 2*h/3 {
				img.SetNRGBA(x, y, color.NRGBA{R: 230, A: 255})
			}
		}
	}
	dx, dy := w/8, h/8
	for i, rect := range []image.Rectangle{
		image.Rect(0, 0, dx, dy), image.Rect(w-dx, 0, w, dy),
		image.Rect(w-dx, h-dy, w, h), image.Rect(0, h-dy, dx, h),
	} {
		draw.Draw(img, rect, image.NewUniform(coverCorners[i]), image.Point{}, draw.Src)
	}
	var data bytes.Buffer
	if asJPEG {
		if err := jpeg.Encode(&data, img, nil); err != nil {
			t.Fatal(err)
		}
		// JFIF with unequal horizontal and vertical DPI values.
		return bytes.Join([][]byte{data.Bytes()[:2], {0xff, 0xe0, 0, 16, 'J', 'F', 'I', 'F', 0, 1, 1, 1, 0, 72, 0, 144, 0, 0}, data.Bytes()[2:]}, nil)
	}
	if err := png.Encode(&data, img); err != nil {
		t.Fatal(err)
	}
	// pHYs after IHDR: 5669 × 2835 pixels/metre (roughly 144 × 72 dpi).
	phys := []byte{0, 0, 0, 9, 'p', 'H', 'Y', 's', 0, 0, 22, 37, 0, 0, 11, 19, 1, 0xd4, 0xb0, 0x85, 0xa6}
	return bytes.Join([][]byte{data.Bytes()[:33], phys, data.Bytes()[33:]}, nil)
}

func coveredConfig(data []byte, titlepage bool, metadata string) []byte {
	return bytes.Replace(data, []byte("document: {title: Conformance}"),
		[]byte(fmt.Sprintf("document:\n  title: Conformance\n  titlepage: %t\n%s", titlepage, metadata)), 1)
}

func TestNativeRenderCoverRejections(t *testing.T) {
	valid := coverRaster(t, 210, 297, false)
	badRatio := coverRaster(t, 211, 297, false)
	// The pixel-rounding tolerance alone would admit 841 × 1189, but
	// fitting the width leaves 87/841 mm uncovered (> 0.10 mm).
	badResidual := coverRaster(t, 841, 1189, false)
	// The fitted residual is under 0.10 mm, but the cross product is 255 > 507/2.
	badRounding := coverRaster(t, 1805, 2554, false)
	for _, tc := range []struct{ name, key, path, diagnostic string }{
		{"front ratio", "cover-image", "ratio.png", "cover-image is 211 × 297 px; expected 210:297 (A4). Resize or export at 210 × 297 px."},
		{"back ratio", "back-cover-image", "residual.png", "back-cover-image is 841 × 1189 px; expected 210:297 (A4). Resize or export at 840 × 1188 px."},
		{"rounding only", "cover-image", "rounding.png", "cover-image is 1805 × 2554 px; expected 210:297 (A4). Resize or export at 1750 × 2475 px."},
		{"extension mismatch", "cover-image", "cover.jpg", ""},
		{"truncated", "back-cover-image", "truncated.png", ""},
		{"missing", "cover-image", "missing.png", ""},
		{"empty", "back-cover-image", "", ""},
		{"absolute", "cover-image", "/sample.png", ""},
		{"traversal", "back-cover-image", "../sample.png", ""},
		{"remote", "cover-image", "https://invalid.example/cover.png", ""},
		{"leaf symlink", "cover-image", "link.png", ""},
		{"directory symlink", "back-cover-image", "alias/cover.png", ""},
		{"other metadata", "skelepress-front-cover", "cover.png", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project, data := renderFixture(t)
			renderTools(t, "echo 'XeTeX synthetic'\n", "exit 7")
			for name, image := range map[string][]byte{"ratio.png": badRatio, "residual.png": badResidual, "rounding.png": badRounding, "cover.jpg": valid, "truncated.png": valid[:len(valid)/2], "real/cover.png": valid} {
				writeValidationFile(t, filepath.Join(project, name), image, 0600)
			}
			for name, target := range map[string]string{"link.png": "real/cover.png", "alias": "real"} {
				if err := os.Symlink(target, filepath.Join(project, name)); err != nil {
					t.Fatal(err)
				}
			}
			writeValidationFile(t, filepath.Join(project, "skelepress.config.yaml"), coveredConfig(data, false,
				fmt.Sprintf("  metadata: {%s: %q}", tc.key, tc.path)), 0600)
			want := tc.diagnostic
			if want == "" {
				key := "resources"
				if tc.name == "other metadata" {
					key = "profile"
				}
				want = renderMessage(t, key)
			}
			for _, args := range [][]string{{"render"}, {"render", "-c", "skelepress.config.yaml"}} {
				assertValidationCommand(t, "", project, 1, "❌ "+want+"\n", args...)
			}
			if len(validationInventory(t, os.Getenv("TMPDIR"))) != 1 {
				t.Error("rejection left a workspace")
			}
		})
	}
}

func TestLegacyCoverAndBindingMetadata(t *testing.T) {
	if _, err := exec.LookPath("pandoc"); err != nil {
		t.Skip("requires pandoc")
	}
	args := []string{"-f", "markdown", "-t", "latex", "--standalone",
		"--template=../../templates/default.tex", "-M", "cover-image=legacy.png", os.DevNull}
	want := coverInspect(t, "pandoc", args...)
	if !bytes.Contains(want, []byte(`\includegraphics[width=\paperwidth,height=\paperheight,keepaspectratio]{legacy.png}`)) {
		t.Fatal("legacy cover-image not rendered")
	}
	for _, key := range []string{"skelepress-front-cover", "skelepress-back-cover", "skelepress-page-geometry", "skelepress-body-margins", "skelepress-two-sided"} {
		t.Run(key, func(t *testing.T) {
			for _, flag := range []string{"-M", "-V"} {
				got := coverInspect(t, "pandoc", append(args, flag, key+"=paperwidth=148mm,paperheight=210mm")...)
				if !bytes.Equal(got, want) {
					t.Fatalf("legacy LaTeX changed with %s %s", flag, key)
				}
			}
		})
	}
}

func TestNativeRenderCoverPages(t *testing.T) {
	for _, tool := range []string{"xelatex", "pandoc", "pdftotext", "pdftoppm"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("requires %s: %v", tool, err)
		}
	}
	front, back := coverRaster(t, 210, 297, false), coverRaster(t, 842, 1191, true)
	illustration := coverRaster(t, 40, 40, false)
	for _, title := range []bool{false, true} {
		var interior []string
		for sides := 0; sides < 4; sides++ {
			t.Run(fmt.Sprintf("title=%t/sides=%02b", title, sides), func(t *testing.T) {
				project, data := renderFixture(t)
				t.Setenv("TMPDIR", t.TempDir())
				// Markdown metadata must stay literal, not choose a template operand.
				chapter := "---\nskelepress-front-cover: NOT-A-COVER\n---\n\n# One\n\n"
				if title {
					chapter += "![Interior figure](figure.png)\n\n"
					writeValidationFile(t, filepath.Join(project, "chapters", "figure.png"), illustration, 0600)
				}
				chapter += "FINAL MARKER\n"
				writeValidationFile(t, filepath.Join(project, "chapters", "one.md"), []byte(chapter), 0600)
				var entries string
				if sides&1 != 0 {
					entries += "    cover-image: assets/Portada á.png\n"
					writeValidationFile(t, filepath.Join(project, "assets", "Portada á.png"), front, 0600)
				}
				if sides&2 != 0 {
					entries += "    back-cover-image: assets/back.jpg\n"
					writeValidationFile(t, filepath.Join(project, "assets", "back.jpg"), back, 0600)
				}
				if entries != "" {
					entries = "  metadata:\n" + entries
				}
				writeValidationFile(t, filepath.Join(project, "skelepress.config.yaml"), coveredConfig(data, title, entries), 0600)
				child, stdout, stderr := renderCommand(t, project)
				pdf := filepath.Join(project, "output", "report-recorded.pdf")
				md := filepath.Join(project, "output", "report-recorded.md")
				want := strings.NewReplacer("{pdf}", pdf, "{markdown}", md).Replace(renderMessage(t, "success")) + "\n"
				if err := child.Run(); err != nil || stdout.String() != want || stderr.Len() != 0 {
					t.Fatalf("render: %v, stdout %q, stderr %q", err, stdout, stderr)
				}
				merged, err := os.ReadFile(md)
				if err != nil || !bytes.Contains(merged, []byte(chapter)) {
					t.Errorf("editorial Markdown changed: %q (%v)", merged, err)
				}
				out := coverInspect(t, "pdftotext", "-layout", pdf, "-")
				pages := strings.Split(strings.TrimSuffix(string(out), "\f"), "\f")
				if sides&1 != 0 {
					checkCoverPage(t, pdf, 1, pages[0], true)
					pages = pages[1:]
				}
				if sides&2 != 0 && len(pages) > 0 {
					page := len(pages) + (sides & 1)
					checkCoverPage(t, pdf, page, pages[len(pages)-1], false)
					pages = pages[:len(pages)-1]
				}
				if sides == 0 {
					interior = pages
					count := 1
					if title {
						count++
						if !strings.Contains(pages[len(pages)-1], "Interior figure") {
							t.Errorf("lost illustration caption: %q", pages)
						}
					}
					if len(pages) != count || !strings.Contains(pages[len(pages)-1], "FINAL MARKER") {
						t.Fatalf("unexpected control pages: %q", pages)
					}
				} else if !reflect.DeepEqual(interior, pages) {
					t.Errorf("interior changed: %q; control %q", pages, interior)
				}
			})
		}
	}
}

func TestNativePageSizeValidation(t *testing.T) {
	const valid = "✅ Config valid\n"
	const choices = "❌ 'page.size' must be one of: a4, a5, 6x9 (got '…')\n"
	for _, tc := range []struct{ name, field, out string }{
		{"omitted", "", valid},
		{"empty page", "page: {}", valid},
		{"a4", "page: {size: a4}", valid},
		{"a5", "page: {size: a5}", valid},
		{"6x9", "page: {size: 6x9}", valid},
		{"unsupported", "page: {size: letter}", choices},
		{"uppercase", "page: {size: A5}", choices},
		{"free geometry", "page: {size: 'paperwidth=99mm'}", choices},
		{"empty size", "page: {size: ''}", choices},
		{"null size", "page: {size: null}", "❌ 'page.size' must be of type string\n"},
		{"non-object page", "page: a5", "❌ 'page' must be of type object\n"},
		{"closed page", "page: {size: a5, margin: 0}", "❌ In 'page' there are disallowed fields: …\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project, data := renderFixture(t)
			writeValidationFile(t, filepath.Join(project, "skelepress.config.yaml"), append(data, tc.field+"\n"...), 0600)
			if tc.out == valid {
				assertValidationCommand(t, "", project, 0, valid, "validate-config", "-c", "skelepress.config.yaml")
				return
			}
			t.Setenv("PATH", "")
			assertValidationCommand(t, "", project, 1, tc.out, "validate-config", "-c", "skelepress.config.yaml")
			assertValidationCommand(t, "", project, 1, tc.out, "render", "-c", "skelepress.config.yaml")
			assertValidationCommand(t, "", project, 1, tc.out, "doctor", "-c", "skelepress.config.yaml")
		})
	}
}

func TestNativePageSizeCoverRejections(t *testing.T) {
	for _, tc := range []struct {
		name, size, key, diagnostic string
		w, h                        int
	}{
		{"A5 residual", "a5", "cover-image", "cover-image is 100 × 141 px; expected 148:210 (A5). Resize or export at 74 × 105 px.", 100, 141},
		{"A5 rounding", "a5", "back-cover-image", "back-cover-image is 1298 × 1843 px; expected 148:210 (A5). Resize or export at 1258 × 1785 px.", 1298, 1843},
		{"A5 tiny", "a5", "cover-image", "cover-image is 60 × 90 px; expected 148:210 (A5). Resize or export at 74 × 105 px.", 60, 90},
		{"6x9 residual", "6x9", "back-cover-image", "back-cover-image is 100 × 149 px; expected 152.4:228.6 (6x9). Resize or export at 98 × 147 px.", 100, 149},
		{"6x9 rounding", "6x9", "cover-image", "cover-image is 1523 × 2286 px; expected 152.4:228.6 (6x9). Resize or export at 1522 × 2283 px.", 1523, 2286},
		{"6x9 with A4 art", "6x9", "back-cover-image", "back-cover-image is 210 × 297 px; expected 152.4:228.6 (6x9). Resize or export at 198 × 297 px.", 210, 297},
		{"configuration metadata collision", "a5", "skelepress-page-geometry", "", 74, 105},
		{"margin metadata collision", "a5", "skelepress-body-margins", "", 74, 105},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project, data := renderFixture(t)
			renderTools(t, "echo 'XeTeX synthetic'\n", "exit 7")
			writeValidationFile(t, filepath.Join(project, "cover.png"), coverRaster(t, tc.w, tc.h, false), 0600)
			data = coveredConfig(data, false, fmt.Sprintf("  metadata: {%s: cover.png}", tc.key))
			data = append(data, fmt.Sprintf("page: {size: %s}\n", tc.size)...)
			writeValidationFile(t, filepath.Join(project, "skelepress.config.yaml"), data, 0600)
			want := tc.diagnostic
			if want == "" {
				want = renderMessage(t, "profile")
			}
			assertValidationCommand(t, "", project, 1, "❌ "+want+"\n", "render")
			if len(validationInventory(t, os.Getenv("TMPDIR"))) != 1 {
				t.Error("rejection left a workspace")
			}
		})
	}
}

func TestNativeRenderCoverGeometry(t *testing.T) {
	for _, tool := range []string{"pandoc", "xelatex", "pdfinfo", "pdftoppm", "pdfseparate"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("requires %s: %v", tool, err)
		}
	}
	boxes := map[string][2]float64{
		"": {595.28, 841.89}, "a4": {595.28, 841.89}, "a5": {419.53, 595.28}, "6x9": {432, 648},
	}
	for _, tc := range []struct {
		name, size string
		w, h       int
		back       bool
	}{
		{"exact", "", 70, 99, false},
		{"original gap", "", 2480, 3508, true},
		{"largest ideal physical crop", "", 976, 1381, false},
		{"wide at 0.10 mm residual", "", 2100, 2969, false},
		{"near 24 megapixels", "", 4119, 5826, true},
		{"explicit A4", "a4", 70, 99, false},
		{"A5 without art", "a5", 0, 0, false},
		{"A5 exact", "a5", 74, 105, false},
		{"A5 tall at 0.10 mm residual", "a5", 493, 700, true},
		{"A5 wide at 0.10 mm residual", "a5", 1480, 2099, false},
		{"A5 back at upper rounding boundary", "a5", 1829, 2594, true},
		{"6x9 without art", "6x9", 0, 0, false},
		{"6x9 exact", "6x9", 98, 147, true},
		{"6x9 tall", "6x9", 509, 764, false},
		{"6x9 wide at 0.10 mm residual", "6x9", 1524, 2285, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project, data := renderFixture(t)
			t.Setenv("TMPDIR", t.TempDir())
			key, name, page := "cover-image", "cover.png", 1
			if tc.back {
				key, name, page = "back-cover-image", "cover.jpg", 2
			}
			var metadata string
			if tc.w > 0 {
				writeValidationFile(t, filepath.Join(project, name), coverRaster(t, tc.w, tc.h, tc.back), 0600)
				metadata = fmt.Sprintf("  metadata: {%s: %s}", key, name)
			}
			// Chapter metadata is literal even when native template operands are active.
			chapter := "---\nskelepress-page-geometry: paperwidth=99mm,paperheight=99mm\n---\n\n# One\n"
			writeValidationFile(t, filepath.Join(project, "chapters", "one.md"), []byte(chapter), 0600)
			data = coveredConfig(data, false, metadata)
			if tc.size != "" {
				data = append(data, fmt.Sprintf("page: {size: %s}\n", tc.size)...)
			}
			writeValidationFile(t, filepath.Join(project, "skelepress.config.yaml"), data, 0600)
			pdf := filepath.Join(project, "output", "report-recorded.pdf")
			md := filepath.Join(project, "output", "report-recorded.md")
			want := strings.NewReplacer("{pdf}", pdf, "{markdown}", md).Replace(renderMessage(t, "success")) + "\n"
			child, stdout, stderr := renderCommand(t, project)
			if err := child.Run(); err != nil || stdout.String() != want || stderr.Len() != 0 {
				t.Fatalf("render: %v, stdout %q, stderr %q", err, stdout, stderr)
			}
			merged, err := os.ReadFile(md)
			if err != nil || !bytes.Contains(merged, []byte(chapter)) {
				t.Fatalf("editorial Markdown changed: %q (%v)", merged, err)
			}
			box := boxes[tc.size]
			pages := 1
			if tc.w > 0 {
				pages++
				minClipBP := -0.00005 // Historical A4 tolerance.
				if tc.size == "a5" || tc.size == "6x9" {
					minClipBP = 0
				}
				checkCoverMatrix(t, pdf, page, tc.w, tc.h, box[0], box[1], minClipBP)
				checkCoverPage(t, pdf, page, "", !tc.back)
			}
			checkPageBoxes(t, pdf, pages, box[0], box[1])
		})
	}
}

func checkPageBoxes(t *testing.T, pdf string, pages int, pageW, pageH float64) {
	t.Helper()
	info := string(coverInspect(t, "pdfinfo", "-f", "1", "-l", strconv.Itoa(pages), "-box", pdf))
	for _, name := range []string{"Pages:", "MediaBox:", "CropBox:"} {
		rows := strings.Split(info, name)[1:]
		if name == "Pages:" {
			if len(rows) != 1 || strings.Fields(rows[0])[0] != strconv.Itoa(pages) {
				t.Fatalf("expected %d pages\n%s", pages, info)
			}
			continue
		}
		if len(rows) != pages {
			t.Fatalf("expected %d %s entries\n%s", pages, name, info)
		}
		for _, row := range rows {
			var left, bottom, right, top float64
			if n, _ := fmt.Sscan(row, &left, &bottom, &right, &top); n != 4 ||
				left != 0 || bottom != 0 || right != pageW || top != pageH {
				t.Fatalf("expected %.2f × %.2f bp %s\n%s", pageW, pageH, name, info)
			}
		}
	}
}

// Read the actual image CTM from xdvipdfmx's two axis-aligned cm operands,
// not a DPI estimate or a raster where sub-pixel gaps can disappear.
var coverMatrix = regexp.MustCompile(`\bq 1 0 0 1 ([-\d.]+) ([-\d.]+) cm .*?\bq ([-\d.]+) 0 0 ([-\d.]+) ([-\d.]+) ([-\d.]+) cm /Im\d+ Do\b`)

func checkCoverMatrix(t *testing.T, pdf string, page, pixelsW, pixelsH int, pageW, pageH, minClipBP float64) {
	t.Helper()
	// Poppler separates the page and expands its object dictionaries, but can
	// carry unused content streams. Follow the selected page's own reference.
	leaf, number := filepath.Join(t.TempDir(), "page-%d.pdf"), strconv.Itoa(page)
	coverInspect(t, "pdfseparate", "-f", number, "-l", number, pdf, leaf)
	data, err := os.ReadFile(fmt.Sprintf(leaf, page))
	if err != nil {
		t.Fatal(err)
	}
	kid := regexp.MustCompile(`/Kids\s*\[\s*(\d+) 0 R\s*\]`).FindSubmatch(data)
	if len(kid) != 2 {
		t.Fatal("missing separated page reference")
	}
	contents := regexp.MustCompile(`\n` + string(kid[1]) + ` 0 obj\s+<<[^\r\n]*?/Contents\s*\[\s*(\d+) 0 R`).FindSubmatch(data)
	if len(contents) != 2 {
		t.Fatal("missing separated page contents")
	}
	stream := regexp.MustCompile(`(?s)\n` + string(contents[1]) + ` 0 obj\b.*?stream\r?\n`).FindIndex(data)
	if stream == nil {
		t.Fatal("missing page stream")
	}
	r, err := zlib.NewReader(bytes.NewReader(data[stream[1]:]))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	body, err := io.ReadAll(io.LimitReader(r, 1024))
	if err != nil {
		t.Fatal(err)
	}
	matches := coverMatrix.FindAllSubmatch(body, -1)
	if len(matches) != 1 {
		t.Fatalf("expected exactly one cover image matrix, got %d", len(matches))
	}
	var m [6]float64
	for i, field := range matches[0][1:] {
		m[i], err = strconv.ParseFloat(string(field), 64)
		if err != nil {
			t.Fatal(err)
		}
	}
	x, y, w, h := m[0]+m[4], m[1]+m[5], m[2], m[3]
	if delta := math.Abs(w*float64(pixelsH)/(h*float64(pixelsW)) - 1); delta > 1e-6 {
		t.Errorf("image ratio changed by %.9g (matrix %.5f × %.5f bp)", delta, w, h)
	}
	clipped := [4]float64{-x, x + w - pageW, -y, y + h - pageH}
	for i, edge := range []string{"left", "right", "bottom", "top"} {
		bp := clipped[i]
		mm := bp * 25.4 / 72
		px := bp * float64(pixelsW) / w
		if i >= 2 {
			px = bp * float64(pixelsH) / h
		}
		if bp < minClipBP || mm > 0.078 || px > 0.69 {
			t.Errorf("%s clipping %.5f bp (%.5f mm, %.5f source px): expected edge coverage with microscopic loss", edge, bp, mm, px)
		}
	}
	if math.Abs(clipped[0]-clipped[1]) > 0.018 || math.Abs(clipped[2]-clipped[3]) > 0.018 {
		t.Errorf("cover not centered: clipping %v bp", clipped)
	}
}

func TestNativeRenderCoverSharedBudget(t *testing.T) {
	for _, tool := range []string{"pandoc", "xelatex"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("requires %s: %v", tool, err)
		}
	}
	project, data := renderFixture(t)
	t.Setenv("TMPDIR", t.TempDir())
	raster := coverRaster(t, 210, 297, false)
	writeValidationFile(t, filepath.Join(project, "cover.png"), raster, 0600)
	var chapter strings.Builder
	for i := 0; i < 128; i++ {
		name := fmt.Sprintf("picture-%d.png", i)
		writeValidationFile(t, filepath.Join(project, "chapters", name), raster, 0600)
		fmt.Fprintf(&chapter, "![Picture](%s)\n\n", name)
	}
	writeValidationFile(t, filepath.Join(project, "chapters", "one.md"), []byte(chapter.String()), 0600)
	writeValidationFile(t, filepath.Join(project, "skelepress.config.yaml"), coveredConfig(data, false,
		"  metadata: {back-cover-image: cover.png}"), 0600)
	assertValidationCommand(t, "", project, 1, "❌ "+renderMessage(t, "resources")+"\n", "render")
	if len(validationInventory(t, os.Getenv("TMPDIR"))) != 1 {
		t.Error("budget rejection left a workspace")
	}
}

func coverInspect(t *testing.T, tool string, args ...string) []byte {
	t.Helper()
	data, err := exec.Command(tool, args...).Output()
	if err != nil {
		t.Fatalf("%s: %v", tool, err)
	}
	return data
}

func checkCoverPage(t *testing.T, pdf string, page int, text string, front bool) {
	t.Helper()
	if strings.TrimSpace(text) != "" {
		t.Errorf("cover page %d has visible text %q", page, text)
	}
	p := fmt.Sprint(page)
	data := coverInspect(t, "pdftoppm", "-r", "18", "-f", p, "-l", p, "-singlefile", "-png", pdf)
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	for _, at := range []image.Point{{1, h / 2}, {w - 2, h / 2}, {w / 2, 1}, {w / 2, h - 2}} {
		r, _, b, _ := img.At(at.X, at.Y).RGBA()
		if front && (r < 0xc000 || b > 0x3000) || !front && (b < 0xc000 || r > 0x3000) {
			t.Errorf("cover page %d missing colored edge at %v (red=%#x blue=%#x)", page, at, r, b)
		}
	}
	for i, at := range []image.Point{{w / 16, h / 16}, {15 * w / 16, h / 16}, {15 * w / 16, 15 * h / 16}, {w / 16, 15 * h / 16}} {
		r, g, b, _ := img.At(at.X, at.Y).RGBA()
		c := coverCorners[i]
		if (r > 0x8000) != (c.R != 0) || (g > 0x8000) != (c.G != 0) || (b > 0x8000) != (c.B != 0) {
			t.Errorf("cover page %d has wrong corner at %v (red=%#x green=%#x blue=%#x)", page, at, r, g, b)
		}
	}
	if front {
		r, g, b, _ := img.At(w/2, h/2).RGBA()
		if r != 0xffff || g != 0xffff || b != 0xffff {
			t.Errorf("transparent center did not show white paper: %#x %#x %#x", r, g, b)
		}
	}
}
