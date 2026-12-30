//go:build !ios

package cli

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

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
	return data.Bytes()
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
	for _, tc := range []struct{ name, key, path, diagnostic string }{
		{"front ratio", "cover-image", "ratio.png", "cover-image is 211 × 297 px; expected 210:297 (A4). Resize or export at 210 × 297 px."},
		{"back ratio", "back-cover-image", "residual.png", "back-cover-image is 841 × 1189 px; expected 210:297 (A4). Resize or export at 840 × 1188 px."},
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
			for name, image := range map[string][]byte{"ratio.png": badRatio, "residual.png": badResidual, "cover.jpg": valid, "truncated.png": valid[:len(valid)/2], "real/cover.png": valid} {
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

func TestLegacyCoverMetadata(t *testing.T) {
	if _, err := exec.LookPath("pandoc"); err != nil {
		t.Skip("requires pandoc")
	}
	args := []string{"-f", "markdown", "-t", "latex", "--standalone",
		"--template=../../templates/default.tex", "-M", "cover-image=legacy.png", os.DevNull}
	want := coverInspect(t, "pandoc", args...)
	if !bytes.Contains(want, []byte(`\includegraphics[width=\paperwidth,height=\paperheight,keepaspectratio]{legacy.png}`)) {
		t.Fatal("legacy cover-image not rendered")
	}
	for _, side := range []string{"front", "back"} {
		t.Run(side, func(t *testing.T) {
			got := coverInspect(t, "pandoc", append(args, "-M", "skelepress-"+side+"-cover=draft")...)
			if !bytes.Equal(got, want) {
				t.Fatalf("legacy LaTeX changed with %s cover metadata", side)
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
	if front {
		r, g, b, _ := img.At(w/2, h/2).RGBA()
		if r != 0xffff || g != 0xffff || b != 0xffff {
			t.Errorf("transparent center did not show white paper: %#x %#x %#x", r, g, b)
		}
	}
}
