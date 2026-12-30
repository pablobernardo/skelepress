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
			mustIllustrated(t, os.WriteFile(filepath.Join(chapters, "chapter.md"), []byte(chapter.String()), 0600))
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
		})
	}
}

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
