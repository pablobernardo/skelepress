//go:build arm64 && !ios

package renderplan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/pablobernardo/skelepress/internal/config"
)

func manualRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	var volume syscall.Statfs_t
	if err := syscall.Statfs(root, &volume); err != nil {
		t.Fatal(err)
	}
	if volume.Flags&0x1000 == 0 || volume.Fstypename != [16]int8{'a', 'p', 'f', 's'} {
		t.Skip("requires the example configuration on local APFS")
	}
	return root
}

func TestLoadPDF(t *testing.T) {
	root := manualRoot(t)
	date := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	got, err := LoadPDF(filepath.Join(root, "examples/manual/skelepress.config.yaml"), root, date)
	if err != nil || len(got.Chapters) != 7 || len(got.Argv) != 37 || !strings.HasSuffix(got.Argv[len(got.Argv)-1], "/honest-machine-manual-20261210.pdf") {
		t.Fatalf("manual projection: %v, %v", got, err)
	}
	got, err = LoadPDF(filepath.Join(root, "tests/fixtures/invalid-missing-version.yaml"), root, date)
	if err == nil || got.Chapters != nil || got.Argv != nil {
		t.Fatalf("invalid configuration produced inputs: %v, %v", got, err)
	}
}

func TestLoadPDFMinimalConformance(t *testing.T) {
	root := manualRoot(t)
	fixtures := filepath.Join(root, "tests/conformance")
	cases := filepath.Join(fixtures, "cases")
	raw, err := os.ReadFile(filepath.Join(fixtures, "expected/minimal.plan.json"))
	if err != nil {
		t.Fatal(err)
	}
	var want struct {
		Chapters []string
		Pandoc   struct{ Argv []string }
	}
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	expand := strings.NewReplacer("<CASES>", cases, "<REPO>", root)
	for _, values := range [][]string{want.Chapters, want.Pandoc.Argv} {
		for i, value := range values {
			values[i] = expand.Replace(value)
		}
	}
	got, err := LoadPDF(filepath.Join(cases, "minimal.yaml"), root, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got.Chapters, want.Chapters) || !slices.Equal(got.Argv, want.Pandoc.Argv) {
		t.Fatalf("minimal PDF inputs: got %+v, want %+v", got, want)
	}
}

func TestLoadPDFMetadataSpelling(t *testing.T) {
	root := manualRoot(t)
	manual := filepath.Join(root, "examples/manual")
	raw, err := os.ReadFile(filepath.Join(manual, "skelepress.config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	base := strings.Replace(string(raw), `base_dir: "."`, "base_dir: "+strconv.Quote(manual), 1)
	start, end := strings.Index(base, "  metadata:\n"), strings.Index(base, "\ninput:\n")
	if start < 0 || end <= start {
		t.Fatal("expected inline metadata in manual")
	}
	for _, quoted := range []bool{false, true} {
		var block strings.Builder
		block.WriteString("  metadata:\n")
		for _, key := range []string{"yes", "on", "off"} {
			name := key
			if quoted {
				name = strconv.Quote(name)
			}
			block.WriteString("    " + name + ": 'value'\n")
		}
		file := filepath.Join(t.TempDir(), "manual.yaml")
		if err := os.WriteFile(file, []byte(base[:start]+block.String()+base[end:]), 0600); err != nil {
			t.Fatal(err)
		}
		if msg := config.ValidateFile(file); msg.Key != "" {
			t.Fatalf("public validation changed: %v", msg)
		}
		got, err := LoadPDF(file, root, time.Now())
		if !quoted {
			if err == nil || got.Chapters != nil || got.Argv != nil {
				t.Fatal("ambiguous plain metadata keys must reject without a partial plan")
			}
			continue
		}
		var metadata []string
		for i, arg := range got.Argv {
			if arg == "--metadata" {
				metadata = append(metadata, got.Argv[i+1])
			}
		}
		if err != nil || !slices.Equal(metadata, []string{"yes=value", "on=value", "off=value", "titlepage=true"}) {
			t.Fatalf("quoted metadata: %q, %v", metadata, err)
		}
	}
}
