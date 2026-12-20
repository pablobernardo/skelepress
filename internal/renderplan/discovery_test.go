package renderplan

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

// Garay digits sort differently with the Unicode databases in Python 3.12
// and 3.15. Only alphabetical discovery and explicit selection admit this pair.
const garayChapter = "digit-\U00010D42.md"

func writeDiscoveryFixture(t *testing.T, name string, content []byte) {
	t.Helper()
	if err := os.WriteFile(name, content, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestPDFChapterDiscovery(t *testing.T) {
	ascii := []string{"chapter-10.md", "chapter-2.md", "CHAPTER-3.md", "chapter-02.md"}
	garayPair := []string{garayChapter, "digit-11.md"}
	for _, tc := range []struct {
		name, pattern, order, rejection string
		explicit                        []any
		files, want                     []string
	}{
		{name: "ASCII natural", pattern: "*.md", order: "natural", files: ascii,
			want: []string{"chapter-2.md", "CHAPTER-3.md", "chapter-02.md", "chapter-10.md"}},
		{name: "mixed alphabetical", pattern: "*.md", order: "alphabetical", files: append(slices.Clone(ascii), garayPair...),
			want: []string{"CHAPTER-3.md", "chapter-02.md", "chapter-10.md", "chapter-2.md", "digit-11.md", garayChapter}},
		{name: "natural rejects Garay digit", pattern: "*.md", order: "natural", files: garayPair, rejection: "pdf_non_ascii_natural_chapter"},
		{name: "natural rejects non-ASCII letters", pattern: "*.md", order: "natural", files: []string{"café.md"}, rejection: "pdf_non_ascii_natural_chapter"},
		{name: "no matches", pattern: "*.md", order: "natural", rejection: "pdf_no_chapters"},
		{name: "unsupported glob", pattern: "chapter-*.md", order: "natural", files: ascii, rejection: "pdf_unsupported_chapter_glob"},
		{name: "explicit bypasses discovery", pattern: "digit-*.md", order: "natural", files: garayPair,
			explicit: []any{garayChapter, "digit-11.md", garayChapter}, want: []string{garayChapter, "digit-11.md", garayChapter}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value, base, selected, root := pdfFixture(t)
			dir := filepath.Join(base, "inputs")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			writeDiscoveryFixture(t, filepath.Join(dir, "ignorar-café.MD"), nil)
			for _, name := range tc.files {
				writeDiscoveryFixture(t, filepath.Join(dir, name), nil)
			}
			input := map[string]any{"chapters_dir": "inputs", "glob": tc.pattern, "order": tc.order, "explicit_files": tc.explicit}
			value["input"] = input
			delete(value["document"].(map[string]any), "metadata")
			got, err := pdfInputs(value, nil, selected, root, time.Time{})
			if _, statErr := os.Stat(filepath.Join(filepath.Dir(base), ".output")); !os.IsNotExist(statErr) {
				t.Fatalf("output directory must remain absent: %v", statErr)
			}
			if tc.rejection != "" {
				if err == nil || err.Error() != tc.rejection || !reflect.DeepEqual(got, PDFInputs{}) {
					t.Fatalf("plan = %+v, error = %v; want no plan and %s", got, err, tc.rejection)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			want := make([]string, len(tc.want))
			explicit := make([]any, len(tc.want))
			for i, name := range tc.want {
				want[i], explicit[i] = filepath.Join(dir, name), name
			}
			input["explicit_files"] = explicit
			baseline, err := pdfInputs(value, nil, selected, root, time.Time{})
			if err != nil || !slices.Equal(got.Chapters, want) || !slices.Equal(got.Argv, baseline.Argv) {
				t.Fatalf("plan = %+v; want chapters %q and argv %q from explicit selection (error %v)", got, want, baseline.Argv, err)
			}
		})
	}
}
