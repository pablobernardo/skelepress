//go:build arm64 && !ios

package minimalpdf

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pablobernardo/skelepress/internal/processrunner"
	"github.com/pablobernardo/skelepress/internal/renderplan"
)

func checkJob(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func fixtureJob(t *testing.T, dir string) job {
	t.Helper()
	base, err := filepath.EvalSymlinks(dir)
	checkJob(t, err)
	for _, sub := range []string{"chapters", "toolkit", "toolkit/templates", "toolkit/filters", "scratch"} {
		checkJob(t, os.Mkdir(filepath.Join(base, sub), 0700))
	}
	for _, name := range []string{"minimal.yaml", "chapters/chapter-2.md", "chapters/chapter-10.md"} {
		b, err := os.ReadFile(filepath.Join("../../tests/conformance/cases", name))
		checkJob(t, err)
		checkJob(t, os.WriteFile(filepath.Join(base, name), b, 0600))
	}
	return job{base: base, run: supervised}
}

func TestRejectedJob(t *testing.T) {
	for _, invalid := range []bool{true, false} {
		j := fixtureJob(t, t.TempDir())
		j.run = func(context.Context, processrunner.Spec) (processrunner.Result, bool, error) {
			t.Fatal("tool invoked on rejected input")
			return processrunner.Result{}, false, nil
		}
		want := "payload_digest_mismatch"
		if invalid {
			checkJob(t, os.WriteFile(filepath.Join(j.base, "minimal.yaml"), []byte("{}"), 0600))
			want = "config"
		}
		_, err := j.render(context.Background())
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("expected %s, got %v", want, err)
		}
		if _, err := os.Lstat(filepath.Join(j.base, "output")); !os.IsNotExist(err) {
			t.Fatal("unexpected output")
		}
	}
}

func TestToolSelection(t *testing.T) {
	for _, p := range []string{"xelatex", filepath.Join(t.TempDir(), "xelatex")} {
		if selected(p, "xelatex") == nil {
			t.Fatal("accepted missing or relative engine")
		}
	}
}

func TestInvocation(t *testing.T) {
	j := fixtureJob(t, t.TempDir())
	root := filepath.Join(j.base, "toolkit")
	plan, err := renderplan.LoadPDF(filepath.Join(j.base, "minimal.yaml"), root, time.Now())
	checkJob(t, err)
	j.pandoc = filepath.Join(j.base, "pandoc")
	j.engine = filepath.Join(j.base, "xelatex")
	for _, path := range []string{j.pandoc, j.engine} {
		if _, err := j.invocation(plan, root); err == nil {
			t.Fatalf("accepted missing %s", path)
		}
		checkJob(t, os.WriteFile(path, nil, 0700))
	}
	t.Setenv("UNRELATED_PARENT", "not inherited")
	spec, err := j.invocation(plan, root)
	checkJob(t, err)
	golden, err := os.ReadFile("../../tests/conformance/expected/minimal.plan.json")
	checkJob(t, err)
	var want struct {
		Chapters []string
		Pandoc   struct{ Argv []string }
	}
	checkJob(t, json.Unmarshal(golden, &want))
	expand := strings.NewReplacer("<CASES>", j.base, "<REPO>", root)
	for _, list := range [][]string{want.Chapters, want.Pandoc.Argv} {
		for i := range list {
			list[i] = expand.Replace(list[i])
		}
	}
	if !slices.Equal(plan.Argv, want.Pandoc.Argv) || !slices.Equal(plan.Chapters, want.Chapters) {
		t.Fatal("plan mismatch")
	}
	if spec.Dir != j.base || !filepath.IsAbs(spec.Dir) || spec.Executable != j.pandoc || spec.Timeout <= 0 {
		t.Fatal("effective invocation mismatch")
	}
	expected := []string{"HOME=" + j.base + "/scratch", "LANG=en_US.UTF-8", "PANDOC_EMOJI_BALLOT_ICONS=1", "PANDOC_EMOJI_DIR=" + j.base + "/output/emoji", "PANDOC_MERMAID_BACKGROUND=transparent", "PANDOC_MERMAID_BACKGROUND_EXPLICIT=1", "PANDOC_MERMAID_OUTPUT_DIR=" + j.base + "/output/mermaid", "PATH=" + j.base, "TMPDIR=" + j.base + "/scratch", "shell_escape=f"}
	if !slices.Equal(spec.Env, expected) {
		t.Fatal("environment mismatch")
	}
	plan.Argv[4], plan.Argv[5] = plan.Argv[5], plan.Argv[4]
	if _, err = j.invocation(plan, root); err == nil {
		t.Fatal("accepted reordered filters")
	}
}

func nativeJob(t *testing.T, name string) job {
	t.Helper()
	base := os.Getenv("M1_EVIDENCE")
	if base == "" {
		t.Skip("requires independent M1 qualification inputs")
	}
	dir := filepath.Join(base, name)
	checkJob(t, os.Mkdir(dir, 0700))
	j := fixtureJob(t, dir)
	var err error
	j.archive, err = os.ReadFile(os.Getenv("M1_ARCHIVE"))
	checkJob(t, err)
	pin, err := hex.DecodeString(os.Getenv("M1_SHA256"))
	checkJob(t, err)
	if len(pin) != 32 {
		t.Fatal("invalid pin")
	}
	copy(j.pin[:], pin)
	j.pandoc = os.Getenv("M1_PANDOC")
	j.engine = os.Getenv("M1_XELATEX")
	return j
}

// This simulated uncertainty deliberately leaves one private workspace retired.
func TestNativeRetirement(t *testing.T) {
	j := nativeJob(t, "retired")
	j.run = func(context.Context, processrunner.Spec) (processrunner.Result, bool, error) {
		return processrunner.Result{}, false, context.Canceled
	}
	if _, err := j.render(context.Background()); err == nil || !strings.Contains(err.Error(), "retire workspace") {
		t.Fatalf("expected retirement: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(j.base, "output")); !os.IsNotExist(err) {
		t.Fatal("published despite uncertainty")
	}
	for _, asset := range []string{"templates/default.tex", "filters/inline-code-breaks.lua", "filters/heading-page-break.lua"} {
		if _, err := os.Stat(filepath.Join(j.base, "toolkit", asset)); err != nil {
			t.Fatal("premature release", err)
		}
	}
}

func TestNativeFailure(t *testing.T) {
	j := nativeJob(t, "failure")
	output := filepath.Join(j.base, "output")
	checkJob(t, os.Mkdir(output, 0700))
	for _, ext := range []string{"md", "pdf"} {
		checkJob(t, os.WriteFile(filepath.Join(output, "report-recorded."+ext), []byte("previous"), 0600))
	}
	checkJob(t, os.WriteFile(filepath.Join(j.base, "chapters/chapter-2.md"), []byte("\\MOneUndefinedCommand{}\n"), 0600))
	_, err := j.render(context.Background())
	if err == nil || !strings.Contains(err.Error(), "render exit") {
		t.Fatalf("expected render failure: %v", err)
	}
	for _, ext := range []string{"md", "pdf"} {
		b, err := os.ReadFile(filepath.Join(output, "report-recorded."+ext))
		checkJob(t, err)
		if string(b) != "previous" {
			t.Fatal("previous output changed")
		}
	}
	checkReleased(t, j)
}

func TestNativePDF(t *testing.T) {
	j := nativeJob(t, "success")
	// Inspect Pandoc's actual TeX command without logging its environment.
	j.run = func(ctx context.Context, spec processrunner.Spec) (processrunner.Result, bool, error) {
		if !slices.Contains(spec.Args, "-o") {
			return supervised(ctx, spec)
		}
		spec.Args = append(spec.Args, "--verbose")
		r, safe, err := supervised(ctx, spec)
		if err == nil && safe {
			trace := string(r.Stderr)
			if !strings.Contains(trace, j.engine) || !strings.Contains(trace, "-no-shell-escape") {
				t.Error("Pandoc did not confirm the selected engine and disabled shell escape")
			} else {
				t.Log("Pandoc confirmed", j.engine, "-no-shell-escape")
			}
		}
		return r, safe, err
	}
	result, err := j.render(context.Background())
	checkJob(t, err)
	if result.cleanupWarning != nil {
		t.Fatalf("published with cleanup warning: %v", result.cleanupWarning)
	}
	checkReleased(t, j)
	t.Log("verified pair and released resources", j.base)
}

func checkReleased(t *testing.T, j job) {
	t.Helper()
	stages, err := filepath.Glob(filepath.Join(j.base, ".stage-*"))
	checkJob(t, err)
	if len(stages) != 0 {
		t.Fatal("stage retained")
	}
	for _, sub := range []string{"templates", "filters"} {
		entries, err := os.ReadDir(filepath.Join(j.base, "toolkit", sub))
		checkJob(t, err)
		if len(entries) != 0 {
			t.Fatal("toolkit not released")
		}
	}
}

func TestFreshWorkspace(t *testing.T) {
	for _, extra := range []string{"", "scratch", "output", "toolkit"} {
		j := fixtureJob(t, t.TempDir())
		checkJob(t, os.Chmod(j.base, 0700))
		for _, name := range []string{"scratch", "toolkit"} {
			checkJob(t, os.RemoveAll(filepath.Join(j.base, name)))
		}
		if extra != "" {
			checkJob(t, os.Mkdir(filepath.Join(j.base, extra), 0700))
		}
		if fresh(j.base) != (extra == "") {
			t.Fatalf("unexpected admission with %q", extra)
		}
		if fresh(".") {
			t.Fatal("relative workspace")
		}
		checkJob(t, os.Chmod(j.base, 0755))
		if fresh(j.base) {
			t.Fatal("shared workspace")
		}
	}
}
