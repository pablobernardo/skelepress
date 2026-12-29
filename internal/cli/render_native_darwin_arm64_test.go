//go:build !ios

package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/pablobernardo/skelepress/i18n"
	"github.com/pablobernardo/skelepress/internal/minimalpdf"
)

func TestMain(m *testing.M) {
	minimalpdf.RunWorkerIfRequested()
	os.Exit(m.Run())
}

func renderMessage(t *testing.T, key string) string {
	t.Helper()
	catalog, err := i18n.Load("en")
	if err != nil {
		t.Fatal(err)
	}
	message := catalog.Message("render.native." + key)
	if message == "" {
		t.Errorf("missing English render message: %s", key)
	}
	return message
}

func renderFixture(t *testing.T) (string, []byte) {
	t.Helper()
	t.Setenv("SKELEPRESS_LANG", "en")
	root, err := filepath.EvalSymlinks(qualifiedValidationProject(t))
	if err != nil {
		t.Fatal(err)
	}
	project := filepath.Join(root, "project")
	writeValidationFile(t, filepath.Join(project, "chapters", "one.md"), []byte("# One\n"), 0600)
	data, err := os.ReadFile("../../tests/conformance/cases/minimal.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return project, data
}

func TestNativeRenderPhysicalSelection(t *testing.T) {
	project, data := renderFixture(t)
	t.Setenv("PATH", "") // Admitted paths reach preflight, never composition.
	const colon, backslash = "Edición: invierno.yaml", `Edition\draft.yaml`
	for _, name := range []string{"libro á.yaml", "line\n.yaml", "line\r.yaml", colon, backslash} {
		writeValidationFile(t, filepath.Join(project, name), data, 0600)
	}
	for _, dir := range []string{colon, backslash} {
		writeValidationFile(t, filepath.Join(project, "chapters", dir, "book.yaml"), data, 0600)
	}
	for link, target := range map[string]string{"alias": "chapters", "final": "libro á.yaml"} {
		if err := os.Symlink(target, filepath.Join(project, link)); err != nil {
			t.Fatal(err)
		}
	}
	for _, flag := range []string{"-c", "--config"} {
		for _, prefix := range []string{project + "/", "project/"} {
			for _, path := range []string{colon, backslash, "./libro á.yaml", "/libro á.yaml", "chapters/../libro á.yaml"} {
				assertValidationCommand(t, "", filepath.Dir(project), 1, "❌ "+renderMessage(t, "tools")+"\n", "render", flag, prefix+path)
			}
			for _, path := range []string{"chapters/" + colon + "/book.yaml", "chapters/" + backslash + "/book.yaml",
				"alias/../libro á.yaml", "missing/../libro á.yaml", "final", "line\n.yaml", "line\r.yaml"} {
				assertValidationCommand(t, "", filepath.Dir(project), 1, "❌ Invalid path in '-c': …\n", "render", flag, prefix+path)
			}
		}
	}
}

func TestNativeRenderRejections(t *testing.T) {
	for _, key := range []string{"missing", "invalid", "profile", "tools", "parent", "destination", "composition"} {
		t.Run(key, func(t *testing.T) {
			project, data := renderFixture(t)
			t.Setenv("PATH", "")
			args := []string{"render"}
			selected := filepath.Join(project, "skelepress.config.yaml")
			cwd := project
			switch key {
			case "missing":
				writeValidationFile(t, filepath.Join(project, "mi-libro.yaml"), data, 0600)
				assertValidationCommand(t, "", cwd, 1, "❌ "+renderMessage(t, key)+"\n", args...)
				writeValidationFile(t, selected, data, 0600)
				// A valid conventional file must not rescue a rejected explicit selection.
				for _, flag := range []string{"-c", "--config"} {
					for _, path := range []string{"absent.yaml", "chapters", "private\nname.yaml"} {
						assertValidationCommand(t, "", cwd, 1, "❌ Invalid path in '-c': …\n", "render", flag, path)
					}
				}
				return
			case "invalid":
				data = []byte("not: [valid yaml\n")
			case "profile":
				data = bytes.Replace(data, []byte("keep_merged_markdown: true"), []byte("keep_merged_markdown: false"), 1)
			case "parent":
				cwd = filepath.Dir(project)
				args = []string{"render", "-c", selected}
				if err := os.Chmod(project, 0755); err != nil {
					t.Fatal(err)
				}
			case "destination":
				writeValidationFile(t, filepath.Join(project, "output", "untouched"), []byte("existing"), 0600)
			case "composition":
				renderTools(t, "echo 'XeTeX synthetic'\n", "printf DO-NOT-LEAK >&2; exit 7")
			}
			writeValidationFile(t, selected, data, 0600)
			assertValidationCommand(t, "", cwd, 1, "❌ "+renderMessage(t, key)+"\n", args...)
			if key == "parent" {
				if info, err := os.Stat(project); err != nil || info.Mode().Perm() != 0755 {
					t.Fatalf("publication parent mode changed: %v, %v", info, err)
				}
			}
		})
	}
}

func renderCommand(t *testing.T, cwd string, args ...string) (*exec.Cmd, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	image, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	t.Cleanup(cancel)
	child := exec.CommandContext(ctx, image, append([]string{validationChildTest, "--", "render"}, args...)...)
	stdout, stderr := new(bytes.Buffer), new(bytes.Buffer)
	child.Dir, child.Stdout, child.Stderr = cwd, stdout, stderr
	return child, stdout, stderr
}

func renderTools(t *testing.T, engine, compile string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("TMPDIR", t.TempDir())
	writeValidationFile(t, filepath.Join(dir, "xelatex"), []byte("#!/bin/sh\n"+engine), 0700)
	writeValidationFile(t, filepath.Join(dir, "pandoc"), []byte(`#!/bin/sh
case "$1" in
  --version) echo 'pandoc synthetic';;
  -f) exit 0;;
  *) `+compile+`;;
esac
`), 0700)
}

func TestNativeRenderPublishes(t *testing.T) {
	for _, name := range []string{"default", "-c", "--config", "closed pipe"} {
		t.Run(name, func(t *testing.T) {
			project, data := renderFixture(t)
			renderTools(t, "echo 'XeTeX synthetic'\n", `printf '%%PDF-1.4\nstartxref\n0\n%%%%EOF\n' > "$4"`)
			cwd := project
			var args []string
			selected := filepath.Join(project, "skelepress.config.yaml")
			switch name {
			case "-c", "--config":
				writeValidationFile(t, selected, []byte("not: [valid yaml\n"), 0600)
				selected = filepath.Join(project, "mi-libro.yaml")
				cwd = filepath.Dir(project)
				args = []string{name, filepath.Join("project", "mi-libro.yaml")}
			}
			writeValidationFile(t, selected, data, 0600)
			child, stdout, stderr := renderCommand(t, cwd, args...)
			destination := filepath.Join(project, "output")
			pdf, md := filepath.Join(destination, "report-recorded.pdf"), filepath.Join(destination, "report-recorded.md")
			wantOut := strings.NewReplacer("{pdf}", pdf, "{markdown}", md).Replace(renderMessage(t, "success")) + "\n"
			wantErr := ""
			if name == "closed pipe" {
				reader, writer, err := os.Pipe()
				if err != nil {
					t.Fatal(err)
				}
				defer writer.Close()
				if err := reader.Close(); err != nil {
					t.Fatal(err)
				}
				child.Stdout = writer
				wantOut, wantErr = "", renderMessage(t, "warning")+"\n"
			}
			if err := child.Run(); err != nil || stdout.String() != wantOut || stderr.String() != wantErr {
				t.Fatalf("render: %v, stdout %q, stderr %q; want success, %q, %q", err, stdout, stderr, wantOut, wantErr)
			}
			for path, contains := range map[string]string{pdf: "%PDF-1.4\n", md: "# One\n"} {
				if body, err := os.ReadFile(path); err != nil || !bytes.Contains(body, []byte(contains)) {
					t.Errorf("lost publication %s: %v", path, err)
				}
			}
			if info, err := os.Lstat(filepath.Join(destination, ".skelepress")); err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 {
				t.Errorf("missing private publication marker: %v, %v", info, err)
			}
			before := validationInventory(t, destination)
			assertValidationCommand(t, "", cwd, 1, "❌ "+renderMessage(t, "destination")+"\n", append([]string{"render"}, args...)...)
			if !reflect.DeepEqual(before, validationInventory(t, destination)) {
				t.Error("repeat changed the publication")
			}
			if name == "default" {
				writeValidationFile(t, filepath.Join(destination, ".skelepress"), []byte("{broken"), 0600)
				before = validationInventory(t, project)
				assertValidationCommand(t, "", cwd, 1, "❌ "+renderMessage(t, "destination")+"\n", "render")
				if !reflect.DeepEqual(before, validationInventory(t, project)) {
					t.Error("refusal changed the malformed publication or project")
				}
			}
		})
	}
}

func TestNativeRenderSignals(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		t.Run(sig.String(), func(t *testing.T) {
			project, data := renderFixture(t)
			writeValidationFile(t, filepath.Join(project, "skelepress.config.yaml"), data, 0600)
			ready := filepath.Join(t.TempDir(), "ready")
			renderTools(t, fmt.Sprintf(": > '%s'\nexec /bin/sleep 30\n", ready), "exit 7")
			before := validationInventory(t, project)
			child, stdout, stderr := renderCommand(t, project)
			if err := child.Start(); err != nil {
				t.Fatal(err)
			}
			deadline := time.Now().Add(5 * time.Second)
			for {
				if _, err := os.Stat(ready); err == nil {
					break
				}
				if time.Now().After(deadline) {
					_ = child.Wait()
					t.Fatalf("never reached preflight: %q, %q", stdout, stderr)
				}
				time.Sleep(10 * time.Millisecond)
			}
			signalErr := child.Process.Signal(sig)
			var exit *exec.ExitError
			err := child.Wait()
			if signalErr != nil || !errors.As(err, &exit) || exit.ExitCode() != 1 || stdout.String() != "❌ "+renderMessage(t, "canceled")+"\n" || stderr.Len() != 0 {
				t.Errorf("signal %v: %v; exit %v, stdout %q, stderr %q", sig, signalErr, err, stdout, stderr)
			}
			if !reflect.DeepEqual(before, validationInventory(t, project)) || len(validationInventory(t, os.Getenv("TMPDIR"))) != 1 {
				t.Error("cancellation left project or workspace changes")
			}
		})
	}
}
