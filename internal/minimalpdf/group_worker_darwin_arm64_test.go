//go:build darwin && arm64 && !ios

package minimalpdf

import (
	"bytes"
	"context"
	"encoding/gob"
	"os"
	"os/exec"
	"syscall"
	"testing"
)

func TestMain(m *testing.M) {
	RunWorkerIfRequested()
	// Race-instrumented workers must exit before the grace period expires.
	workerEnv = []string{"GORACE=atexit_sleep_ms=0"}
	os.Exit(m.Run())
}

func TestGroupRejectsStdioWorker(t *testing.T) {
	spec := groupToolSpec(t, "streams", "must not run", "")
	spec.Args[len(spec.Args)-1] = spec.Dir
	spec.Env = append(spec.Env, "GROUP_TEST=controlled")
	var input, stdout, stderr bytes.Buffer
	if err := gob.NewEncoder(&input).Encode(spec); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), spec.Timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, spec.Executable, pdfWorkerArg)
	cmd.Env = []string{"GORACE=atexit_sleep_ms=0"}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = &input, &stdout, &stderr
	// Even a group leader cannot enter worker mode via ordinary stdin/stdout.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	err := cmd.Run()
	if status, ok := err.(*exec.ExitError); !ok || status.ExitCode() != 2 || stdout.Len() != 0 ||
		!bytes.HasPrefix(stderr.Bytes(), []byte("flag provided but not defined: "+pdfWorkerArg+"\n")) {
		t.Fatalf("normal test entry did not reject marker: err=%v stdout=%q stderr=%q", err, stdout.Bytes(), stderr.Bytes())
	}
}
