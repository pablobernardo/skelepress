//go:build !ios

package main

import (
	"bytes"
	"os"
	"os/exec"
	"testing"

	"github.com/pablobernardo/skelepress/internal/minimalpdf"
)

func TestMain(m *testing.M) {
	minimalpdf.RunWorkerIfRequested()
	if os.Getenv("PDFQUAL_TEST_ENTRY") == "1" {
		main()
		return
	}
	os.Exit(m.Run())
}

const usage = "usage: pdfqual -workspace DIR -archive FILE -sha256 PIN -pandoc FILE -xelatex FILE (absolute paths)\n"
const projectUsage = "project: pdfqual -config FILE [-workspace EMPTY_PRIVATE_DIR] -publish-dir NEW_DIR [-archive FILE -sha256 PIN] [-pandoc FILE] [-xelatex FILE] (embedded config/publication paths may be relative; private publication parent)\n"

func TestArguments(t *testing.T) {
	names := []string{"workspace", "archive", "sha256", "pandoc", "xelatex"}
	first, second := t.TempDir(), t.TempDir()
	var args []string
	for _, name := range names {
		args = append(args, "-"+name, first)
	}
	check := func(args []string, code int, want string) {
		t.Helper()
		cmd := exec.Command(os.Args[0], args...)
		cmd.Env = []string{"PDFQUAL_TEST_ENTRY=1", "GORACE=atexit_sleep_ms=0"}
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != code || stdout.Len() != 0 || stderr.String() != want {
			t.Errorf("exit %v stdout %q stderr %q; want %d %q", err, stdout.String(), stderr.String(), code, want)
		}
		for _, dir := range []string{first, second} {
			if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
				t.Fatal("workspace changed", entries, err)
			}
		}
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			want := "duplicate option: -" + name + "\n"
			check(append(args, "-"+name, first), 2, want)
			check(append(args, "--"+name+"="+second), 2, want)
			check(append(args, "-"+name+"=\x1b[31mprivate"), 2, want)
		})
	}
	check([]string{"-h"}, 2, usage)
	check([]string{"--help"}, 2, usage)
	check([]string{"-config", first, "--help"}, 2, usage+projectUsage)
	check(args[:6], 2, usage)
	check(append(args[:6:6], args[8:]...), 2, usage)
	check(args[:8], 2, usage)
	check(args[2:], 2, usage)
	check(append(args, "--unknown"), 2, usage)
	// Valid syntax reaches workspace admission, not a usage error.
	check(args, 1, "workspace: expected a fresh private physical directory with minimal.yaml and chapters\n")
}
