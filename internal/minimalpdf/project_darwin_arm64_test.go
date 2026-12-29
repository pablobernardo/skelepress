//go:build !ios

package minimalpdf

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/pablobernardo/skelepress/internal/processrunner"
	"github.com/pablobernardo/skelepress/internal/renderplan"
)

func TestLegacyArchivePath(t *testing.T) {
	j := verifierFixture(t)
	root, err := filepath.EvalSymlinks(t.TempDir())
	checkJob(t, err)
	dir := filepath.Join(root, "archives")
	checkJob(t, os.Mkdir(dir, 0700))
	archive := filepath.Join(dir, "payload")
	checkJob(t, os.WriteFile(archive, j.archive, 0600))
	checkJob(t, os.Symlink(dir, filepath.Join(root, "alias")))
	checkJob(t, os.Symlink(archive, filepath.Join(dir, "leaf")))
	checkJob(t, os.Mkdir(filepath.Join(root, "archive:parent"), 0700))
	for _, name := range []string{"archives/payload:release", "archive:parent/payload", `archives/payload:\release`} {
		checkJob(t, os.WriteFile(filepath.Join(root, name), j.archive, 0600))
	}
	checkJob(t, os.Symlink(archive, filepath.Join(dir, "leaf:alias")))
	// A real preflight exit proves the archive passed the qualified read and
	// digest check without requiring an installed toolchain.
	checkJob(t, os.WriteFile(j.engine, []byte("#!/bin/sh\nexit 7\n"), 0700))
	const admitted = "preflight: xelatex exit 7\nprocess: unsuccessful exit"
	const rejected = "payload: unreadable archive or digest mismatch"
	for _, tc := range []struct {
		path, diagnostic string
		wrongDigest      bool
	}{
		{"//archives/payload", admitted, false},
		{"/alias/payload", admitted, false},
		{"/alias/leaf", rejected, false},
		{"/archives/payload:release", admitted, false},
		{"/archive:parent/payload", admitted, false},
		{"/archives/payload:release", rejected, true},
		{"/archives/leaf:alias", rejected, false},
		{`/archives/payload:\release`, rejected, false},
	} {
		t.Run(tc.path, func(t *testing.T) {
			base, err := filepath.EvalSymlinks(t.TempDir())
			checkJob(t, err)
			checkJob(t, os.Chmod(base, 0700))
			checkJob(t, os.Mkdir(filepath.Join(base, "chapters"), 0700))
			for _, name := range []string{"minimal.yaml", "chapters/chapter-2.md", "chapters/chapter-10.md"} {
				data, err := os.ReadFile(filepath.Join(j.base, name))
				checkJob(t, err)
				checkJob(t, os.WriteFile(filepath.Join(base, name), data, 0600))
			}
			pin := j.pin
			if tc.wrongDigest {
				pin[0] ^= 1
			}
			warning, err := Qualify(context.Background(), base, root+tc.path, fmt.Sprintf("%x", pin), j.pandoc, j.engine)
			if warning || err == nil || err.Error() != tc.diagnostic {
				t.Errorf("warning %v, error %v; want %q", warning, err, tc.diagnostic)
			}
			if _, err := os.Lstat(filepath.Join(base, "output")); !os.IsNotExist(err) {
				t.Fatalf("unexpected publication: %v", err)
			}
			if tc.diagnostic == rejected {
				entries, err := os.ReadDir(base)
				if err != nil || len(entries) != 2 {
					t.Fatalf("rejected archive changed workspace: %v %v", entries, err)
				}
			}
		})
	}
}

func TestCanceledProjectAdmission(t *testing.T) {
	work, err := filepath.EvalSymlinks(t.TempDir())
	checkJob(t, err)
	parent, err := filepath.EvalSymlinks(t.TempDir())
	checkJob(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	pdf, md, err := QualifyProject(ctx, "", &work, filepath.Join(parent, "new"), "", "", "", "")
	if pdf != "" || md != "" || !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled admission: %q %q %v", pdf, md, err)
	}
	for _, dir := range []string{work, parent} {
		if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
			t.Fatalf("canceled admission changed a directory: %v %v", entries, err)
		}
	}
}

// Inject the existing supervisor result at the engine boundary: a CLI test
// cannot reliably make Darwin report a process group that may still be alive.
func TestManagedProjectCleanup(t *testing.T) {
	for _, tc := range []struct {
		mode, diagnostic string
	}{
		{"canceled", "context canceled"},
		{"unknown consumers", "consumer state unknown: retire workspace and publication staging intact"},
		{"unexpected entry", errQualification.Error()},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			j := verifierFixture(t)
			temp, err := filepath.EvalSymlinks(t.TempDir())
			checkJob(t, err)
			t.Setenv("TMPDIR", temp)
			parent, err := filepath.EvalSymlinks(t.TempDir())
			checkJob(t, err)
			checkJob(t, os.Chmod(parent, 0700))
			j.destination = filepath.Join(parent, "new")
			archive := filepath.Join(j.base, "toolkit.tar.gz")
			checkJob(t, os.WriteFile(archive, j.archive, 0600))
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			calls := 0
			var workspace, stage string
			j.run = func(_ context.Context, spec processrunner.Spec) (processrunner.Result, bool, error) {
				calls++
				r := processrunner.Result{Waited: true}
				switch calls {
				case 1:
					r.Stdout = []byte("XeTeX synthetic\n")
				case 2:
					r.Stdout = []byte("pandoc synthetic\n")
				case 4:
					i := slices.Index(spec.Args, "-o")
					if i < 0 || i+1 == len(spec.Args) {
						t.Fatal("missing compile output")
					}
					out := spec.Args[i+1]
					workspace, stage = spec.Dir, filepath.Dir(out)
					checkJob(t, os.WriteFile(out, []byte(verifierPDF), 0600))
					switch tc.mode {
					case "canceled":
						cancel()
					case "unknown consumers":
						checkJob(t, os.WriteFile(filepath.Join(workspace, "scratch", "consumer"), []byte("in use"), 0600))
						return r, false, context.Canceled
					case "unexpected entry":
						checkJob(t, os.WriteFile(filepath.Join(workspace, "keep"), []byte("not owned"), 0600))
					}
				}
				return r, true, nil
			}
			pdf, md, err := j.qualifyProject(ctx, filepath.Join(j.base, "minimal.yaml"), nil, archive, fmt.Sprintf("%x", j.pin))
			if calls != 4 || filepath.Dir(workspace) != temp || pdf != "" || md != "" || err == nil || err.Error() != tc.diagnostic {
				t.Fatalf("managed outcome after %d calls: %q %q %v", calls, pdf, md, err)
			}
			if _, err := os.Lstat(j.destination); !os.IsNotExist(err) {
				t.Fatalf("unexpected publication: %v", err)
			}
			switch tc.mode {
			case "canceled":
				if _, err := os.Lstat(workspace); !os.IsNotExist(err) {
					t.Fatalf("canceled workspace retained: %v", err)
				}
			case "unknown consumers":
				for path, want := range map[string]string{
					filepath.Join(workspace, "scratch", "consumer"):           "in use",
					filepath.Join(workspace, "toolkit/templates/default.tex"): "x",
					filepath.Join(stage, publishPDF):                          verifierPDF,
				} {
					b, err := os.ReadFile(path)
					if err != nil || string(b) != want {
						t.Errorf("retired artifact changed: %s: %v", path, err)
					}
				}
				return
			case "unexpected entry":
				b, err := os.ReadFile(filepath.Join(workspace, "keep"))
				if err != nil || string(b) != "not owned" {
					t.Fatalf("unexpected entry changed: %v", err)
				}
			}
			if entries, err := os.ReadDir(parent); err != nil || len(entries) != 0 {
				t.Fatalf("safe failure left publication residue: %v %v", entries, err)
			}
		})
	}
}

func TestCanceledProjectAnalysis(t *testing.T) {
	j := verifierFixture(t)
	parent, err := filepath.EvalSymlinks(t.TempDir())
	checkJob(t, err)
	j.destination = filepath.Join(parent, "new")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	j.run = func(_ context.Context, spec processrunner.Spec) (processrunner.Result, bool, error) {
		calls++
		r := processrunner.Result{Waited: true}
		switch calls {
		case 1:
			r.Stdout = []byte("XeTeX synthetic\n")
		case 2:
			r.Stdout = []byte("pandoc synthetic\n")
		case 4:
			if !slices.Contains(spec.Args, "--sandbox") || !slices.Contains(spec.Args, "json") {
				t.Errorf("fourth call was not sandboxed analysis: %v", spec.Args)
			}
			cancel()
			return r, true, context.Canceled
		}
		return r, true, nil
	}
	result, err := j.execute(ctx, renderplan.PDFInputs{}, []byte("![Caption](asset.png)\n"), &plannedPandoc{stem: "book-draft"})
	if calls != 4 || result.cleanupWarning != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation after %d calls: %+v %v", calls, result, err)
	}
	if entries, err := os.ReadDir(parent); err != nil || len(entries) != 0 {
		t.Fatalf("cancellation left sibling staging or publication: %v %v", entries, err)
	}
	checkReleased(t, j)
	if _, err := os.Lstat(filepath.Join(j.base, "scratch")); !os.IsNotExist(err) {
		t.Fatalf("scratch was not released: %v", err)
	}
}

func TestCanceledProjectPublication(t *testing.T) {
	j := verifierFixture(t)
	parent, err := filepath.EvalSymlinks(t.TempDir())
	checkJob(t, err)
	checkJob(t, os.Chmod(parent, 0700))
	j.destination = filepath.Join(parent, "new")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	j.run = func(_ context.Context, spec processrunner.Spec) (processrunner.Result, bool, error) {
		calls++
		r := processrunner.Result{Waited: true}
		switch calls {
		case 1:
			r.Stdout = []byte("XeTeX synthetic\n")
		case 2:
			r.Stdout = []byte("pandoc synthetic\n")
		case 4:
			i := slices.Index(spec.Args, "-o")
			if i < 0 || i+1 == len(spec.Args) {
				t.Fatal("missing compile output")
			}
			checkJob(t, os.WriteFile(spec.Args[i+1], []byte(verifierPDF), 0600))
			cancel()
		}
		return r, true, nil
	}
	result, err := j.execute(ctx, renderplan.PDFInputs{}, []byte("# Chapter\n"), &plannedPandoc{stem: "book-draft"})
	if calls != 4 || result.cleanupWarning != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("publication after %d calls: %+v %v", calls, result, err)
	}
	if entries, err := os.ReadDir(parent); err != nil || len(entries) != 0 {
		t.Fatalf("cancellation left sibling staging or publication: %v %v", entries, err)
	}
	checkReleased(t, j)
	if _, err := os.Lstat(filepath.Join(j.base, "scratch")); !os.IsNotExist(err) {
		t.Fatalf("scratch was not released: %v", err)
	}
}
