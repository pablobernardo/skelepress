//go:build arm64 && !ios

package cli

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
)

func TestRenderConfigRejection(t *testing.T) {
	qualifiedValidationProject(t)
	t.Setenv("SKELEPRESS_LANG", "en")
	launcher := noRenderEffects(t)
	for _, tc := range []struct {
		fixture, flag string
		code          int
		stdout        string
	}{
		{"invalid-missing-version.yaml", "-c", 1, "❌ In 'root' required fields are missing: version\n"},
		{"invalid-missing-chapters-dir.yaml", "--config", 1, "❌ Invalid path in 'input.chapters_dir': directory does not exist (…)\n"},
		{"valid-missing-template.config.yaml", "-c", 1, "❌ " + renderMessage(t, "profile") + "\n"},
	} {
		t.Run(tc.fixture, func(t *testing.T) {
			project := qualifiedValidationProject(t)
			data, err := os.ReadFile(filepath.Join("../../tests/fixtures", tc.fixture))
			if err != nil {
				t.Fatal(err)
			}
			writeValidationFile(t, filepath.Join(project, "fixture.yaml"), data, 0600)
			writeValidationFile(t, filepath.Join(project, "chapters", "one.md"), []byte("# One\n"), 0600)
			assertValidationCommand(t, launcher, project, tc.code, tc.stdout, "render", tc.flag, "fixture.yaml")
		})
	}
}

const noEffectsProfile = `(version 1)
(allow default)
(deny file-write-create process-fork (with send-signal SIGKILL))
(deny process-exec (require-not (literal (param "TARGET"))) (with send-signal SIGKILL))`

// A before/after inventory cannot detect a file created and immediately removed.
// Kill the command on creation, fork, or exec of any other image. Exercise each
// guard first so a permissive or broken profile cannot silently pass the test.
func noRenderEffects(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, script := range []string{"exit 0", `: > "$1"`, "(exit 0); :", "exec /usr/bin/true"} {
		ctl := exec.Command("/usr/bin/sandbox-exec", "-D", "TARGET=/bin/bash", "-p", noEffectsProfile,
			"/bin/bash", "--noprofile", "--norc", "-c", script, "control", filepath.Join(dir, "forbidden"))
		data, err := ctl.CombinedOutput()
		if script == "exit 0" && err == nil {
			continue
		}
		var exit *exec.ExitError
		if script == "exit 0" || !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
			t.Fatalf("sandbox control %q: %v, %s", script, err, data)
		}
	}
	image, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	image, err = filepath.EvalSymlinks(image)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("NEG01_TARGET", image)
	t.Setenv("NEG01_PROFILE", noEffectsProfile)
	launcher := filepath.Join(dir, "run")
	writeValidationFile(t, launcher, []byte(`#!/bin/bash
exec /usr/bin/sandbox-exec -D "TARGET=$NEG01_TARGET" -p "$NEG01_PROFILE" "$NEG01_TARGET" "$@"
`), 0700)
	return launcher
}
