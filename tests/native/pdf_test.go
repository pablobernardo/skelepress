//go:build nativepdf

package native

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"maps"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	check(t, err)
	return data
}

func run(t *testing.T, name string, args ...string) string {
	t.Helper()
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %v: %s", name, args, err, out)
	}
	return string(out)
}

// Compare the entire project including empty directories and rejected output.
func snapshot(t *testing.T, root string) map[string]string {
	files := map[string]string{}
	check(t, filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		files[rel] = info.Mode().String()
		if info.Mode().IsRegular() {
			files[rel] += fmt.Sprintf(":%x", sha256.Sum256(read(t, path)))
		}
		return nil
	}))
	return files
}

func TestNativePDF(t *testing.T) {
	t.Log(runtime.Version(), runtime.GOOS, runtime.GOARCH)
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" || testing.Short() {
		t.Fatal("full Darwin ARM64 acceptance required")
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	check(t, err)
	bin := filepath.Join(root, "skelepress")
	t.Setenv("CGO_ENABLED", "0")
	t.Setenv("GOTOOLCHAIN", "local")
	// A blank GOFLAGS alone still lets Go load persisted test flags.
	if os.Getenv("GOENV") != "off" || os.Getenv("GOFLAGS") != "" {
		t.Fatal("native acceptance requires GOENV=off and empty GOFLAGS")
	}
	if strings.TrimSpace(run(t, "go", "env", "GOFLAGS")) != "" {
		t.Fatal("public binary build inherited Go flags")
	}
	run(t, "go", "build", "-o", bin, "../../cmd/skelepress")
	t.Logf("public binary SHA256 %x", sha256.Sum256(read(t, bin)))
	tools := filepath.Join(root, "tools")
	check(t, os.Mkdir(tools, 0700))
	for _, name := range []string{"pandoc", "xelatex", "xdvipdfmx", "pdfinfo", "pdftotext", "pdfimages"} {
		flag := "--version"
		if strings.HasPrefix(name, "pdf") {
			flag = "-v"
		}
		t.Log(name, strings.Split(run(t, name, flag), "\n")[0])
		if flag == "--version" {
			path, err := exec.LookPath(name)
			check(t, err)
			check(t, os.Symlink(path, filepath.Join(tools, name)))
		}
	}
	base := string(read(t, "../../tests/conformance/cases/minimal.yaml"))
	yaml := strings.NewReplacer("toc: false", "toc: true", "number_sections: false", "number_sections: true",
		"title: Conformance}", "title: Conformance, titlepage: false, metadata: {cover-image: front.png, back-cover-image: back.png}}").Replace(base) + `
page:
  size: a5
  layout: two-sided
  binding_offset: 4
  margins: {top: 18, bottom: 18, inner: 15, outer: 13}
`
	catalog := map[string]string{}
	check(t, json.Unmarshal(read(t, "../../i18n/locales/en.json"), &catalog))
	for _, tc := range []string{"invalid", "destination", "discovery", "explicit"} {
		t.Run(tc, func(t *testing.T) {
			project := filepath.Join(root, tc)
			check(t, os.MkdirAll(filepath.Join(project, "chapters"), 0700))
			tmp := filepath.Join(root, tc+"-tmp")
			check(t, os.Mkdir(tmp, 0700))
			write := func(name string, data []byte) { check(t, os.WriteFile(filepath.Join(project, name), data, 0600)) }
			write("chapters/10.md", []byte("# Rivers {.page-break}\n\nDeltaMarker\n"))
			write("chapters/2.md", []byte(`# Hills {.page-break}

SummitMarker

![Rock sample](rock.png)

| Material | Count |
|----------|------:|
| Granite  |    37 |
`))
			for i, name := range []string{"front.png", "back.png", "chapters/rock.png"} {
				img := image.NewGray(image.Rect(0, 0, 148, 210))
				for j := range img.Pix {
					img.Pix[j] = uint8(50 + i*70)
				}
				var buf bytes.Buffer
				check(t, png.Encode(&buf, img))
				write(name, buf.Bytes())
			}
			config := "skelepress.config.yaml"
			args := []string{"render"}
			if tc == "explicit" {
				write(config, []byte("invalid: ["))
				config = "book.yaml"
				args = append(args, "-c", config)
			}
			data := yaml
			if tc == "invalid" {
				data = "invalid: ["
			}
			write(config, []byte(data))
			out := filepath.Join(project, "output")
			if tc == "destination" {
				check(t, os.Mkdir(out, 0700))
				write("output/keep", []byte("untouched"))
			}
			before := snapshot(t, project)
			cmd := exec.Command(bin, args...)
			cmd.Dir = project
			cmd.Env = []string{"PATH=" + tools, "HOME=" + root, "TMPDIR=" + tmp, "LANG=en_US.UTF-8"}
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			t.Logf("render %v: %v stdout=%q stderr=%q", args, err, stdout.String(), stderr.String())
			after := snapshot(t, project)
			if entries, err := os.ReadDir(tmp); err != nil || len(entries) != 0 {
				t.Fatalf("temporary residue %v %v", entries, err)
			}
			if tc == "invalid" || tc == "destination" {
				if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 1 || stderr.Len() != 0 || stdout.String() != "❌ "+catalog["render.native."+tc]+"\n" || !maps.Equal(before, after) {
					t.Fatalf("rejection or integrity failure: %v", after)
				}
				return
			}
			pdf, md := filepath.Join(out, "report-recorded.pdf"), filepath.Join(out, "report-recorded.md")
			want := strings.NewReplacer("{pdf}", pdf, "{markdown}", md).Replace(catalog["render.native.success"]) + "\n"
			if err != nil || stdout.String() != want || stderr.Len() != 0 {
				t.Fatal("publication failed")
			}
			for _, p := range []string{"output", "output/.skelepress", "output/report-recorded.pdf", "output/report-recorded.md"} {
				if p != "output" && !strings.HasPrefix(after[p], "-") {
					t.Fatalf("not regular: %s", p)
				}
				delete(after, p)
			}
			if !maps.Equal(before, after) {
				t.Fatalf("changed originals or residue: %v", after)
			}
			var marker struct {
				Version int
				Project string
				Files   map[string]string
			}
			check(t, json.Unmarshal(read(t, filepath.Join(out, ".skelepress")), &marker))
			if marker.Version != 2 || !regexp.MustCompile("^[0-9a-f]{64}$").MatchString(marker.Project) || len(marker.Files) != 2 {
				t.Fatal("invalid publication identity")
			}
			for _, p := range []string{pdf, md} {
				if marker.Files[filepath.Base(p)] != fmt.Sprintf("%x", sha256.Sum256(read(t, p))) {
					t.Fatalf("digest mismatch: %s", p)
				}
			}
			t.Log("originals, cleanup and v2 file digests verified")
			inspect(t, pdf, string(read(t, md)))
		})
	}
}

func inspect(t *testing.T, pdf, md string) {
	info := run(t, "pdfinfo", pdf)
	images := run(t, "pdfimages", "-list", pdf)
	body := run(t, "pdftotext", "-layout", pdf, "-")
	t.Log(info, images, body)
	for _, s := range []string{md, body} {
		if strings.Index(s, "SummitMarker") < 0 || strings.Index(s, "DeltaMarker") <= strings.Index(s, "SummitMarker") {
			t.Fatal("chapter order or content")
		}
	}
	if !regexp.MustCompile(`Page size:\s+419\.5[0-9]* x 595\.2[0-9]* pts`).MatchString(info) || !strings.Contains(info, "xdvipdfmx") {
		t.Fatal("expected A5 from xdvipdfmx")
	}
	pages := strings.Split(body, "\f")
	if len(pages) != 6 || strings.TrimSpace(pages[0]+pages[4]+pages[5]) != "" {
		t.Fatal("expected five pages with graphical covers")
	}
	for _, page := range []int{1, 3, 5} {
		if !regexp.MustCompile(fmt.Sprintf(`(?m)^ *%d +\d+ +image +148 +210\b`, page)).MatchString(images) {
			t.Fatalf("missing image on page %d", page)
		}
	}
	toc := strings.Join(strings.Fields(pages[1]), " ")
	if !strings.Contains(toc, "Contents 1 Hills 2 2 Rivers 3") {
		t.Fatal("incorrect numbered contents")
	}
	if !strings.Contains(pages[2], "Figure 1: Rock sample") || !regexp.MustCompile(`Material\s+Count\s+Granite\s+37`).MatchString(pages[2]) {
		t.Fatal("caption or table")
	}
	// Physical page three uses the inner margin plus binding; four uses the outer margin.
	for i, word := range []string{"SummitMarker", "DeltaMarker"} {
		page := strconv.Itoa(i + 3)
		box := run(t, "pdftotext", "-f", page, "-l", page, "-bbox", pdf, "-")
		m := regexp.MustCompile(`<word xMin="([0-9.]+)"[^>]*>` + word + `</word>`).FindStringSubmatch(box)
		if m == nil {
			t.Fatalf("missing %s on page %s", word, page)
		}
		x, err := strconv.ParseFloat(m[1], 64)
		check(t, err)
		want := []float64{19, 13}[i] * 72 / 25.4
		t.Logf("page %s: %s x=%.2f pt; expected %.2f", page, word, x, want)
		if math.Abs(x-want) > 1.5 || !strings.HasSuffix(strings.TrimSpace(pages[i+2]), strconv.Itoa(i+2)) {
			t.Fatal("binding or folio")
		}
	}
}
