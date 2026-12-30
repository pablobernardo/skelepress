//go:build !ios

package main

import (
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestPDFNavigation(t *testing.T) {
	tools := make(map[string]string)
	for _, name := range []string{"pandoc", "xelatex", "pdftotext", "pdftohtml", "pdfinfo"} {
		path, err := exec.LookPath(name)
		if errors.Is(err, exec.ErrNotFound) {
			t.Skipf("real PDF prerequisite %s: %v", name, err)
		}
		mustIllustrated(t, err)
		tools[name], err = filepath.Abs(path)
		mustIllustrated(t, err)
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	mustIllustrated(t, err)
	probe := filepath.Join(root, "navigation.swift")
	mustIllustrated(t, os.WriteFile(probe, []byte(navigationHitProbe), 0600))
	binary := filepath.Join(root, "pdfqual")
	runIllustratedTool(t, "", filepath.Join(runtime.GOROOT(), "bin", "go"), "build", "-o", binary, ".")
	config, err := os.ReadFile("../../../tests/conformance/cases/minimal.yaml")
	mustIllustrated(t, err)

	levels := []string{"One", "Two", "Three", "Four", "Five", "Six", "Interlude"}
	var chapter strings.Builder
	for i, level := range levels[:6] {
		// Distinct pages make a wrong but otherwise valid link target observable.
		fmt.Fprintf(&chapter, "%s Level%s {.page-break}\n\nBody%s.\n\n", strings.Repeat("#", i+1), level, level)
	}
	chapter.WriteString("# LevelInterlude {.unnumbered .page-break}\n\nBodyInterlude. [Back to start](#levelone).\n")

	for _, tc := range []struct {
		name          string
		depth         int
		toc, numbered bool
	}{
		{"depth1", 1, true, true},
		{"example-defaults", 2, true, true}, // Required keys, with values from examples/ohmyfake.
		{"depth3", 3, true, true},
		{"depth4", 4, true, true},
		{"depth5", 5, true, true},
		{"depth6", 6, true, true},
		{"unnumbered-toc", 5, true, false},
		{"numbering-off", 2, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := filepath.Join(root, tc.name)
			project, work, publish := filepath.Join(base, "project"), filepath.Join(base, "work"), filepath.Join(base, "publish")
			chapters := filepath.Join(project, "chapters")
			mustIllustrated(t, os.Mkdir(base, 0700))
			mustIllustrated(t, os.MkdirAll(chapters, 0700))
			mustIllustrated(t, os.Mkdir(work, 0700))
			configPath := filepath.Join(project, "book.yaml")
			yaml := strings.NewReplacer("toc: false", fmt.Sprintf("toc: %t", tc.toc),
				"toc_depth: 2", fmt.Sprintf("toc_depth: %d", tc.depth),
				"number_sections: false", fmt.Sprintf("number_sections: %t", tc.numbered),
				"title: Conformance}", "title: Conformance, titlepage: false}").Replace(string(config))
			mustIllustrated(t, os.WriteFile(configPath, []byte(yaml), 0600))
			markdown := chapter.String()
			sharedPage := tc.name == "depth3" || tc.name == "unnumbered-toc"
			if sharedPage {
				markdown += "\n# SharedHeading\n\nBodyShared.\n"
			}
			mustIllustrated(t, os.WriteFile(filepath.Join(chapters, "chapter.md"), []byte(markdown), 0600))
			out := runIllustratedTool(t, work, binary, "-config", configPath, "-workspace", work, "-publish-dir", publish,
				"-pandoc", tools["pandoc"], "-xelatex", tools["xelatex"])
			if want := "published: report-recorded.pdf and report-recorded.md\n"; string(out) != want {
				t.Fatalf("pdfqual output %q, want %q", out, want)
			}
			pdf := filepath.Join(publish, "report-recorded.pdf")
			pages := strings.Split(string(runIllustratedTool(t, base, tools["pdftotext"], "-layout", pdf, "-")), "\f")
			var contents string
			if hasTOC := strings.Contains(pages[0], "Contents"); hasTOC != tc.toc {
				t.Errorf("contents visible = %t, want %t", hasTOC, tc.toc)
			} else if hasTOC {
				contents = pages[0]
			}

			links := navigationPDFLinks(t, runIllustratedTool(t, base, tools["pdftohtml"], "-q", "-xml", "-i", "-stdout", pdf))
			dests := string(runIllustratedTool(t, base, tools["pdfinfo"], "-dests", pdf))
			lastPage, lastEntry, firstPage := 0, -1, 0
			for i, level := range levels {
				label := "Level" + level
				prefix := ""
				if tc.numbered && i < 5 {
					prefix = "1" + strings.Repeat(`\.1`, i) + `\s+`
				}
				bodyPage := checkNavigationBody(t, pages, "Body"+level+".", prefix+label)
				if bodyPage <= lastPage {
					t.Errorf("%s body page %d, expected after %d", level, bodyPage, lastPage)
				}
				lastPage = bodyPage
				if i == 0 {
					firstPage = bodyPage
				}
				if level == "Interlude" {
					checkNavigationLink(t, links[bodyPage]["Back to start"], "Back to start", firstPage)
				}
				entry := strings.Index(contents, label)
				if !tc.toc || i >= min(tc.depth, 5) && level != "Interlude" {
					if entry >= 0 || len(links[1][label]) != 0 {
						t.Errorf("unexpected contents entry or link for %s", label)
					}
					continue
				}
				if entry <= lastEntry || !regexp.MustCompile(fmt.Sprintf(`(?m)^ *%s%s[ .]+%d *$`, prefix, label, bodyPage)).MatchString(contents) {
					t.Errorf("contents: want %s%s in order with page %d", prefix, label, bodyPage)
				}
				lastEntry = entry
				if !regexp.MustCompile(fmt.Sprintf(`(?m)^ *%d +\[.*\] "(section|subsection|subsubsection|paragraph|subparagraph)\*?\.`, bodyPage)).MatchString(dests) {
					t.Errorf("missing heading destination for %s on page %d", label, bodyPage)
				}
				checkNavigationLink(t, links[1][label], label, bodyPage)
			}
			if sharedPage {
				prefix := ""
				if tc.numbered {
					prefix = `2\s+`
				}
				if got := checkNavigationBody(t, pages, "BodyShared.", prefix+"SharedHeading"); got != lastPage {
					t.Fatalf("SharedHeading is on page %d, want Interlude's page %d", got, lastPage)
				}
				swift, err := exec.LookPath("swift")
				mustIllustrated(t, err)
				t.Logf("%s", runIllustratedTool(t, base, swift, "-module-cache-path", filepath.Join(root, "swift-cache"),
					probe, pdf, fmt.Sprint(lastPage), fmt.Sprint(tc.numbered)))
			}
		})
	}
}

// PDFKit resolves the actual GoTo action under the printed text, including
// named destinations, in the same bottom-left coordinates as the heading.
const navigationHitProbe = `
import PDFKit

let args = CommandLine.arguments
let physicalPage = Int(args[2])!
let document = PDFDocument(url: URL(fileURLWithPath: args[1]))!
let contents = document.page(at: 0)!
let body = document.page(at: physicalPage - 1)!
let text = contents.string!
var failures = 0
var previousHeadingY = CGFloat.infinity

for (title, number) in [("LevelInterlude", ""), ("SharedHeading", args[3] == "true" ? "2" : "")] {
    let prefix = number.isEmpty ? "" : "(\(number))[ \t]+"
    let row = try! NSRegularExpression(pattern: "(?m)^[ \t]*\(prefix)(\(title))[ .\t]+(\(physicalPage))[ \t]*$")
    let full = NSRange(text.startIndex..., in: text)
    let headingRange = (body.string! as NSString).range(of: title)
    guard let match = row.firstMatch(in: text, range: full),
          headingRange.location != NSNotFound, let heading = body.selection(for: headingRange) else {
        print("Could not locate contents row and heading for \(title) on page \(physicalPage):\n\(text)")
        exit(1)
    }
    let headingY = heading.bounds(for: body).maxY
    // Non-overlapping target windows make a same-page link to the wrong heading fail.
    let tolerance: CGFloat = 12
    if previousHeadingY - headingY <= 2 * tolerance {
        print("Heading positions are not distinct: \(previousHeadingY), \(headingY)")
        exit(1)
    }
    previousHeadingY = headingY
    let parts = number.isEmpty ? ["title", "page number"] : ["section number", "title", "page number"]
    for (index, part) in parts.enumerated() {
        let bounds = contents.selection(for: match.range(at: index + 1))!.bounds(for: contents)
        for x in [bounds.minX + 1, bounds.midX, bounds.maxX - 1] {
            let annotation = contents.annotation(at: CGPoint(x: x, y: bounds.midY))
            let target = annotation?.destination ?? (annotation?.action as? PDFActionGoTo)?.destination
            guard let target, let page = target.page, document.index(for: page) + 1 == physicalPage,
                  abs(target.point.y - headingY) <= tolerance else {
                print("\(title) \(part) at (\(x), \(bounds.midY)): expected page \(physicalPage) near heading Y=\(headingY); got \(String(describing: target))")
                failures += 1
                continue
            }
            print("\(title) \(part) at (\(x), \(bounds.midY)): page \(physicalPage) Y=\(target.point.y), heading Y=\(headingY)")
        }
    }
}
exit(failures == 0 ? 0 : 1)
`

func checkNavigationBody(t *testing.T, pages []string, marker, heading string) int {
	t.Helper()
	page := 0
	for i, body := range pages {
		if count := strings.Count(body, marker); count == 0 {
			continue
		} else if page != 0 || count > 1 {
			t.Errorf("duplicate body marker %s", marker)
		}
		page = i + 1
		if !regexp.MustCompile(`(?m)^ *` + heading + `\b`).MatchString(body) {
			t.Errorf("body page %d: want %q, got %q", page, heading, strings.Join(strings.Fields(body), " "))
		}
	}
	return page
}

func navigationPDFLinks(t *testing.T, data []byte) map[int]map[string][]string {
	t.Helper()
	var links struct {
		Pages []struct {
			Number int `xml:"number,attr"`
			Links  []struct {
				Href string `xml:"href,attr"`
				Text string `xml:",innerxml"`
			} `xml:"text>a"`
		} `xml:"page"`
	}
	mustIllustrated(t, xml.Unmarshal(data, &links))
	byPage := make(map[int]map[string][]string)
	for _, page := range links.Pages {
		byPage[page.Number] = make(map[string][]string)
		for _, link := range page.Links {
			text := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(link.Text, "<b>"), "</b>"))
			byPage[page.Number][text] = append(byPage[page.Number][text], link.Href)
		}
	}
	return byPage
}

func checkNavigationLink(t *testing.T, targets []string, label string, page int) {
	t.Helper()
	if want := []string{fmt.Sprintf("report-recorded.html#%d", page)}; !slices.Equal(targets, want) {
		t.Errorf("link for %s: got %q, want %q", label, targets, want)
	}
}
