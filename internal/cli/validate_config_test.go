package cli

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

const validateConfigUsage = "  skelepress validate-config -c <skelepress.config.yaml>\n"

func TestValidateConfigPublicDispatch(t *testing.T) {
	t.Setenv("SKELEPRESS_LANG", "en")
	project := t.TempDir()
	writeValidationFile(t, filepath.Join(project, "skelepress.config.yaml"), []byte("private default"), 0600)
	for _, tc := range []struct {
		name string
		args []string
		code int
		out  string
	}{
		{"explicit config required despite local file", []string{"validate-config"}, 1, "❌ You must provide -c <skelepress.config.yaml>\n"},
		{"missing operand", []string{"validate-config", "--config"}, 1, "❌ You must provide -c <skelepress.config.yaml>\n"},
		{"last operand empty", []string{"validate-config", "-c", "skelepress.config.yaml", "--config", ""}, 1, "❌ You must provide -c <skelepress.config.yaml>\n"},
		{"redacted unknown arg", []string{"validate-config", "-c", "skelepress.config.yaml", "private path\n\x1b[31m"}, 1, "❌ Unknown argument: …\n" + prototypeUsage + validateConfigUsage},
		{"render stays unavailable", []string{"render", "-c", "skelepress.config.yaml"}, 2, ""},
		{"help shows validation, not render", []string{"--help"}, 0, prototypeHelp},
		{"unadmitted directory is not a missing YAML backend", []string{"validate-config", "-c", "."}, 1, "❌ Invalid path in '-c': …\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertValidationCommand(t, "", project, tc.code, tc.out, tc.args...)
		})
	}
	t.Run("localized config rejection", func(t *testing.T) {
		t.Setenv("SKELEPRESS_LANG", "es")
		assertValidationCommand(t, "", project, 1, "❌ Debes indicar -c <skelepress.config.yaml>\n", "validate-config")
	})
}

func TestValidateConfigPublicFile(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("requires qualified Darwin config file admission")
	}
	t.Setenv("SKELEPRESS_LANG", "en")
	valid, err := os.ReadFile("../../tests/fixtures/valid-missing-template.config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	base := string(valid)
	for _, tc := range []struct {
		name, yaml, out string
		flags           []string
		code            int
	}{
		{"short explicit path uses declared symlink parent", base, "✅ Config valid\n", []string{"-c"}, 0},
		{"long explicit path takes final operand", base, "✅ Config valid\n", []string{"-c", "not selected.yaml", "--config"}, 0},
		{"safe known schema field", strings.Replace(base, "strict: true", "strict: PRIVATE_BOOLEAN", 1), "❌ 'runtime.strict' must be of type boolean\n", []string{"-c"}, 1},
		{"trusted choices and input before runtime", strings.Replace(strings.Replace(base, "strict: true", "strict: 14", 1), "order: natural", "order: private-order-marker", 1), "❌ 'input.order' must be one of: natural, alphabetical (got '…')\n", []string{"-c"}, 1},
		{"safe required name before unknown property", strings.TrimPrefix(base, "version: 1\n") + "PRIVATE_KEY: PRIVATE_VALUE\n", "❌ In 'root' required fields are missing: version\n", []string{"-c"}, 1},
		{"unknown field omitted", base + "PRIVATE_KEY: PRIVATE_VALUE\n", "❌ In 'root' there are disallowed fields: …\n", []string{"-c"}, 1},
		{"arbitrary schema path segment omitted", strings.Replace(base, "document:\n", "document:\n  metadata:\n    '123': false\n", 1), "❌ 'document.metadata.…' must be of type string\n", []string{"-c"}, 1},
		{"chapter failure before template failure", strings.Replace(strings.Replace(base, "chapters_dir: \"chapters\"", "chapters_dir: PRIVATE_CHAPTERS", 1), "pandoc:\n", "pandoc:\n  template: ./PRIVATE_TEMPLATE.tex\n", 1), "❌ Invalid path in 'input.chapters_dir': directory does not exist (…)\n", []string{"-c"}, 1},
		{"malformed input omitted", "PRIVATE_KEY: [PRIVATE_VALUE\n", "❌ Invalid YAML\n", []string{"-c"}, 1},
		{"empty document is not a missing backend", "---\n", "❌ Invalid YAML\n", []string{"-c"}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project := t.TempDir()
			writeValidationFile(t, filepath.Join(project, "physical", "contents.yaml"), []byte(tc.yaml), 0600)
			writeValidationFile(t, filepath.Join(project, "declared", "chapters", "one.md"), []byte("# One\n"), 0600)
			selected := filepath.Join("declared", "private config.yaml")
			if err := os.Symlink("../physical/contents.yaml", filepath.Join(project, selected)); err != nil {
				t.Fatal(err)
			}
			args := append(append([]string{"validate-config"}, tc.flags...), selected)
			assertValidationCommand(t, "", project, tc.code, tc.out, args...)
		})
	}
}

func TestValidateConfigPublicTemplate(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("requires qualified Darwin config file admission")
	}
	t.Setenv("SKELEPRESS_LANG", "en")
	project, install, launch := t.TempDir(), t.TempDir(), t.TempDir()
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	image, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	packaged := filepath.Join(install, "bin", "skelepress")
	writeValidationFile(t, packaged, image, 0700)
	launcher := filepath.Join(launch, "skelepress")
	if err := os.Symlink(packaged, launcher); err != nil {
		t.Fatal(err)
	}
	valid, err := os.ReadFile("../../tests/fixtures/valid-missing-template.config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	writeValidationFile(t, filepath.Join(project, "config.yaml"), bytes.Replace(valid, []byte("pandoc:\n"), []byte("pandoc:\n  template: book\n"), 1), 0600)
	writeValidationFile(t, filepath.Join(project, "chapters", "one.md"), []byte("# One\n"), 0600)
	writeValidationFile(t, filepath.Join(project, "templates", "book.tex"), []byte("project lookalike\n"), 0600)
	args := []string{"validate-config", "--config", "config.yaml"}
	assertValidationCommand(t, launcher, project, 1, "❌ Invalid path in 'pandoc.template': file does not exist (…)\n", args...)
	writeValidationFile(t, filepath.Join(install, "templates", "book.tex"), []byte("packaged template\n"), 0600)
	assertValidationCommand(t, launcher, project, 0, "✅ Config valid\n", args...)
}

const validationChildTest = "-test.run=^TestValidateConfigCLIProcess$"

func TestValidateConfigCLIProcess(t *testing.T) {
	if len(os.Args) >= 3 && os.Args[1] == validationChildTest && os.Args[2] == "--" {
		os.Exit(Run(os.Args[3:], os.Stdout))
	}
}

func assertValidationCommand(t *testing.T, binary, project string, wantCode int, wantOut string, args ...string) {
	t.Helper()
	if binary == "" {
		var err error
		binary, err = os.Executable()
		if err != nil {
			t.Fatal(err)
		}
	}
	before := validationInventory(t, project)
	var stdout, stderr bytes.Buffer
	child := exec.Command(binary, append([]string{validationChildTest, "--"}, args...)...)
	child.Dir, child.Stdout, child.Stderr = project, &stdout, &stderr
	code := 0
	if err := child.Run(); err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			t.Fatal(err)
		}
		code = exit.ExitCode()
	}
	if code != wantCode || stdout.String() != wantOut || stderr.Len() != 0 {
		t.Errorf("exit/stdout/stderr = %d / %q / %q, want %d / %q / empty", code, stdout.String(), stderr.String(), wantCode, wantOut)
	}
	if !reflect.DeepEqual(before, validationInventory(t, project)) {
		t.Error("command changed project inventory")
	}
}

func writeValidationFile(t *testing.T, name string, data []byte, mode fs.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, data, mode); err != nil {
		t.Fatal(err)
	}
}

func validationInventory(t *testing.T, project string) map[string]string {
	t.Helper()
	entries := make(map[string]string)
	if err := filepath.WalkDir(project, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		switch mode := entry.Type(); {
		case mode.IsDir():
			entries[name] = "dir"
		case mode.IsRegular():
			data, err := os.ReadFile(name)
			entries[name] = "file:" + string(data)
			return err
		case mode&os.ModeSymlink != 0:
			target, err := os.Readlink(name)
			entries[name] = "link:" + target
			return err
		default:
			t.Fatalf("unexpected project entry type %s at %s", mode, name)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return entries
}
