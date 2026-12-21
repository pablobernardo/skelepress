//go:build darwin && arm64 && !ios

package minimalpdf

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/pablobernardo/skelepress/internal/processrunner"
	"golang.org/x/sys/unix"
)

func verifierFixture(t *testing.T) job {
	t.Helper()
	j := fixtureJob(t, t.TempDir())
	checkJob(t, os.Chmod(j.base, 0700))
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	w := tar.NewWriter(z)
	for _, name := range []string{"VERSION", "templates/default.tex", "filters/inline-code-breaks.lua", "filters/heading-page-break.lua"} {
		checkJob(t, w.WriteHeader(&tar.Header{Name: name, Mode: 0644, Typeflag: tar.TypeReg, Size: 1, Format: tar.FormatGNU}))
		_, err := w.Write([]byte("x"))
		checkJob(t, err)
	}
	checkJob(t, w.Close())
	checkJob(t, z.Close())
	j.archive = b.Bytes()
	j.pin = sha256.Sum256(j.archive) // synthetic fixture only; real pin remains independent
	j.pandoc = filepath.Join(j.base, "pandoc")
	j.engine = filepath.Join(j.base, "xelatex")
	for _, p := range []string{j.pandoc, j.engine} {
		checkJob(t, os.WriteFile(p, nil, 0700))
	}
	return j
}

const verifierPDF = "%PDF-1.7\nfake\nstartxref\n9\n%%EOF\n"

func TestPublicationOutcome(t *testing.T) {
	for _, mode := range []string{"immutable previous file", "scratch cleanup error", "tool error", "unsafe compile", "canceled before publish", "success"} {
		t.Run(mode, func(t *testing.T) {
			j := verifierFixture(t)
			output := filepath.Join(j.base, "output")
			checkJob(t, os.Mkdir(output, 0700))
			writePublishFile(t, output, publishMarkdown, "previous Markdown")
			writePublishFile(t, output, publishPDF, "%PDF-1.7\nprevious\nstartxref\n9\n%%EOF\n")
			writePublishFile(t, j.base, "unrelated", "keep")
			var immutable string
			switch mode {
			case "immutable previous file":
				immutable = filepath.Join(output, publishPDF)
			case "scratch cleanup error":
				immutable = filepath.Join(j.base, "scratch", "unrelated")
				writePublishFile(t, filepath.Dir(immutable), filepath.Base(immutable), "keep")
			}
			if immutable != "" {
				checkJob(t, unix.Chflags(immutable, unix.UF_IMMUTABLE))
				t.Cleanup(func() {
					for _, p := range append([]string{immutable}, mustStageGlob(t, j.base)...) {
						if filepath.Base(p) != filepath.Base(immutable) {
							p = filepath.Join(p, filepath.Base(immutable))
						}
						if err := unix.Chflags(p, 0); err != nil && !errors.Is(err, unix.ENOENT) {
							t.Error(err)
						}
					}
				})
			}
			md, pdf := verifierHash(t, output, publishMarkdown), verifierHash(t, output, publishPDF)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var calls int
			j.run = func(_ context.Context, s processrunner.Spec) (processrunner.Result, bool, error) {
				calls++
				r := processrunner.Result{Waited: true}
				if calls < 4 {
					switch calls {
					case 1:
						r.Stdout = []byte("XeTeX synthetic\n")
						if s.Executable != j.engine {
							t.Fatal(s.Executable)
						}
					case 2:
						r.Stdout = []byte("pandoc synthetic\n")
						if s.Executable != j.pandoc {
							t.Fatal(s.Executable)
						}
					case 3:
						if s.Executable != j.pandoc || !slices.Equal(s.Args[:4], []string{"-f", "markdown", "-t", "latex"}) {
							t.Fatal(s.Args)
						}
					}
					return r, true, nil
				}
				if calls != 4 || s.Executable != j.pandoc || !filepath.IsAbs(s.Dir) || !slices.Contains(s.Env, "shell_escape=f") || !slices.Contains(s.Args, "--pdf-engine-opt=-no-shell-escape") || !slices.Contains(s.Env, "PATH="+filepath.Dir(j.engine)) {
					t.Fatalf("bad synthetic invocation: %+v", s)
				}
				if mode == "success" && !slices.Contains(s.Args, "--pdf-engine="+j.engine) {
					t.Errorf("Pandoc was not given the absolute engine: %q", s.Args[1])
				}
				if _, err := os.Stat(filepath.Join(j.base, "toolkit/templates/default.tex")); err != nil {
					t.Fatal(err)
				}
				if mode == "tool error" {
					r.ExitCode = 7
					return r, true, processrunner.ErrExit
				}
				if mode == "unsafe compile" {
					return r, false, context.DeadlineExceeded
				}
				if mode == "canceled before publish" {
					cancel()
				}
				out := s.Args[slices.Index(s.Args, "-o")+1]
				checkJob(t, os.WriteFile(out, []byte(verifierPDF), 0600))
				return r, true, nil
			}
			result, err := j.render(ctx)
			if mode != "immutable previous file" && result.cleanupWarning != nil {
				t.Fatal(result.cleanupWarning)
			}
			if calls != 4 {
				t.Fatalf("only %d calls: %v", calls, err)
			}
			gotMD, gotPDF := verifierHash(t, output, publishMarkdown), verifierHash(t, output, publishPDF)
			if err != nil && (gotMD != md || gotPDF != pdf) {
				t.Errorf("render returned %q but replaced previous pair: Markdown %x -> %x; PDF %x -> %x", err, md, gotMD, pdf, gotPDF)
			}
			switch mode {
			case "immutable previous file":
				checkJob(t, err)
				var warning *os.PathError
				paths := mustStageGlob(t, j.base)
				if len(paths) != 1 || !errors.As(result.cleanupWarning, &warning) || warning.Path != filepath.Join(paths[0], publishPDF) || verifierHash(t, paths[0], publishPDF) != pdf {
					t.Fatalf("missing recovery artifact or warning: %v", result.cleanupWarning)
				}
				if gotMD == md || gotPDF != sha256.Sum256([]byte(verifierPDF)) {
					t.Fatal("published pair lost")
				}
			case "scratch cleanup error":
				if !errors.Is(err, unix.EPERM) {
					t.Fatalf("scratch error: %v", err)
				}
				if b, e := os.ReadFile(immutable); e != nil || string(b) != "keep" {
					t.Fatal("unresolved scratch lost")
				}
				checkReleased(t, j)
			case "tool error":
				if err == nil || err.Error() != "render exit 7\nprocess: unsuccessful exit" {
					t.Errorf("diagnostic: %v", err)
				}
			case "unsafe compile":
				if err == nil || err.Error() != "render exit 0\ncontext deadline exceeded\nconsumer state unknown: retire workspace intact" {
					t.Errorf("diagnostic: %v", err)
				}
				paths := mustStageGlob(t, j.base)
				if len(paths) != 1 {
					t.Fatalf("lost staging: %v", paths)
				}
				for _, p := range []string{filepath.Join(paths[0], publishMarkdown), filepath.Join(j.base, "scratch"), filepath.Join(j.base, "toolkit/templates/default.tex")} {
					if _, e := os.Stat(p); e != nil {
						t.Error(e)
					}
				}
			case "canceled before publish":
				if err == nil || err.Error() != "context canceled" {
					t.Errorf("diagnostic: %v", err)
				}
			case "success":
				checkJob(t, err)
				if gotMD == md || gotPDF != sha256.Sum256([]byte(verifierPDF)) {
					t.Error("new pair not committed")
				}
			}
			if mode == "tool error" || mode == "canceled before publish" || mode == "success" {
				checkReleased(t, j)
				if _, e := os.Stat(filepath.Join(j.base, "scratch")); !os.IsNotExist(e) {
					t.Errorf("scratch not released: %v", e)
				}
			}
			if b, e := os.ReadFile(filepath.Join(j.base, "unrelated")); e != nil || string(b) != "keep" {
				t.Errorf("unrelated file modified: %q, %v", b, e)
			}
		})
	}
}

func mustStageGlob(t *testing.T, root string) []string {
	t.Helper()
	p, e := filepath.Glob(filepath.Join(root, ".stage-*"))
	checkJob(t, e)
	return p
}

func verifierHash(t *testing.T, root, leaf string) [32]byte {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(root, leaf))
	checkJob(t, e)
	return sha256.Sum256(b)
}
