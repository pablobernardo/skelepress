//go:build !ios

package cli

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const bindingA5 = "page:\n  size: a5\n  margins: {top: 18, bottom: 18, inner: 15, outer: 13}\n"

func TestNativeFacingPhysicalPages(t *testing.T) {
	for _, tool := range []string{"xelatex", "pandoc", "pdfinfo", "pdftotext", "pdftoppm"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("requires %s: %v", tool, err)
		}
	}
	var simplex [2]float64
	for _, tc := range []struct {
		name, layout string
		binding      string
		cover, title bool
		left, right  [2]float64
	}{
		{"simplex", "", "", false, true, [2]float64{15, 15}, [2]float64{13, 13}},
		{"simplex with binding", "  layout: one-sided\n", "  binding_offset: 4.1\n", false, true, [2]float64{19.1, 19.1}, [2]float64{13, 13}},
		{"graphical cover", "  layout: two-sided\n", "  binding_offset: 4\n", true, false, [2]float64{13, 19}, [2]float64{19, 13}},
		{"title page then reset", "  layout: two-sided\n", "  binding_offset: 4\n", false, true, [2]float64{13, 19}, [2]float64{19, 13}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project, data := renderFixture(t)
			t.Setenv("TMPDIR", t.TempDir())
			var metadata string
			if tc.cover {
				writeValidationFile(t, filepath.Join(project, "front.png"), coverRaster(t, 148, 210, false), 0600)
				metadata = "  metadata: {cover-image: front.png}"
			}
			data = append(coveredConfig(data, tc.title, metadata), '\n')
			writeValidationFile(t, filepath.Join(project, "skelepress.config.yaml"),
				append(data, (bindingA5+tc.layout+tc.binding)...), 0600)
			const leaf = "# Print {.page-break}\n\nBODYMARK\n\n* * *\n\n"
			const metadataAttempt = "---\nskelepress-two-sided: true\n---\n\n"
			writeValidationFile(t, filepath.Join(project, "chapters", "one.md"), []byte(leaf+leaf+metadataAttempt), 0600)
			output := filepath.Join(project, "output")
			pdf, md := filepath.Join(output, "report-recorded.pdf"), filepath.Join(output, "report-recorded.md")
			child, stdout, stderr := renderCommand(t, project)
			want := strings.NewReplacer("{pdf}", pdf, "{markdown}", md).Replace(renderMessage(t, "success")) + "\n"
			if err := child.Run(); err != nil || stdout.String() != want || stderr.Len() != 0 {
				t.Fatalf("render: %v, stdout %q, stderr %q", err, stdout, stderr)
			}
			checkPageBoxes(t, pdf, 3, 419.53, 595.28)
			pages := strings.Split(string(coverInspect(t, "pdftotext", pdf, "-")), "\f")
			if tc.cover {
				checkCoverPage(t, pdf, 1, pages[0], true)
			} else if !strings.Contains(pages[0], "Conformance") {
				t.Fatalf("first page is not the title page: %q", pages[0])
			}
			for i := range tc.left {
				if folio := fmt.Sprintf("\n%d", i+1); !strings.HasSuffix(strings.TrimSpace(pages[i+1]), folio) {
					t.Errorf("physical page %d lacks visible folio %d: %q", i+2, i+1, pages[i+1])
				}
				point, _ := marginBody(t, pdf, i+2, 419.53, tc.left[i], tc.right[i])
				if tc.name == "simplex" {
					simplex[i] = point[0]
				}
				if delta := point[0] - simplex[i] - (tc.left[i]-15)*72/25.4; math.Abs(delta) > 0.1 {
					t.Errorf("physical page %d body starts at %.2f bp, off by %.2f bp", i+2, point[0], delta)
				}
			}
		})
	}
}

func TestNativeFacingRequiresKernelSupport(t *testing.T) {
	engine, err := exec.LookPath("xelatex")
	if err != nil {
		t.Skip("requires xelatex")
	}
	if _, err := exec.LookPath("pandoc"); err != nil {
		t.Skip("requires pandoc")
	}
	for name, emulate := range map[string]string{
		"no declared hook":   `\\def\\IfHookExistsTF#1#2#3{#3}`,
		"no shipout counter": `\\let\\ReadonlyShipoutCounter\\UndefinedControlSequence`,
	} {
		t.Run(name, func(t *testing.T) {
			project, data := renderFixture(t)
			bin, scratch := t.TempDir(), t.TempDir()
			t.Setenv("TMPDIR", scratch)
			t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			// Remove one capability after the class and geometry load, before
			// the qualified template installs its hook. Only Pandoc scratch is edited.
			wrapper := fmt.Sprintf(`#!/bin/sh
for arg do
  case "$arg" in
    *.tex) /usr/bin/perl -pi -e 'print "%s", "\n" if /^\\geometry\{/' "$arg" || exit $?;;
  esac
done
exec "%s" "$@"
`, emulate, engine)
			writeValidationFile(t, filepath.Join(bin, "xelatex"), []byte(wrapper), 0700)
			writeValidationFile(t, filepath.Join(project, "skelepress.config.yaml"),
				append(data, (bindingA5+"  layout: two-sided\n")...), 0600)
			const diagnostic = "❌ Two-sided PDF requires XeLaTeX with the LaTeX build/page/before hook and ReadonlyShipoutCounter. Update your TeX distribution or select one-sided layout.\n"
			assertValidationCommand(t, "", project, 1, diagnostic, "render")
			if len(validationInventory(t, scratch)) != 1 {
				t.Error("failed composition left a workspace")
			}
		})
	}
}
