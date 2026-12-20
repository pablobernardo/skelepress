package processrunner_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/pablobernardo/skelepress/internal/processrunner"
)

const parentKey = "SKELEPRESS_RUNNER_TEST_PARENT"
const childKey = "SKELEPRESS_RUNNER_TEST_CHILD"
const canary = "synthetic-canary-do-not-log"

type observation struct {
	Dir, Parent, Child string
	Args               []string
}

func TestRunnerHelper(t *testing.T) {
	i := slices.Index(os.Args, "--")
	if i < 0 || i+1 == len(os.Args) {
		return
	}
	args := os.Args[i+2:]
	switch os.Args[i+1] {
	case "inspect":
		dir, err := os.Getwd()
		if err != nil {
			os.Exit(98)
		}
		if err := json.NewEncoder(os.Stdout).Encode(observation{dir, os.Getenv(parentKey), os.Getenv(childKey), args}); err != nil {
			os.Exit(98)
		}
		fmt.Fprintln(os.Stderr, "separate stderr")
	case "exit":
		fmt.Fprint(os.Stdout, "partial stdout")
		fmt.Fprint(os.Stderr, canary)
		os.Exit(17)
	case "output":
		a, b := strings.Repeat("a", processrunner.OutputLimit+1), strings.Repeat("b", processrunner.OutputLimit)
		if args[0] == "stderr" {
			a, b = b, a
		}
		fmt.Fprint(os.Stdout, a)
		fmt.Fprint(os.Stderr, b)
	case "retain pipes":
		p, err := os.StartProcess(os.Args[0], append(os.Args[:i+1:i+1], "hold", args[0]), &os.ProcAttr{
			Env: os.Environ(), Files: []*os.File{os.Stdin, os.Stdout, os.Stderr},
		})
		if err != nil || p.Release() != nil {
			os.Exit(98)
		}
		if !awaitFile("ready", 5*time.Second) {
			os.Exit(98)
		}
		fmt.Fprint(os.Stdout, "direct child exited")
	case "hold":
		// A broken pipe must not terminate the fixture before explicit release.
		signal.Ignore(syscall.SIGPIPE)
		if args[0] == "busy" {
			block := strings.Repeat("x", 4096)
			for n := 0; n <= processrunner.OutputLimit; n += len(block) {
				if _, err := os.Stderr.WriteString(block); err != nil {
					os.Exit(98)
				}
			}
			go func() {
				for {
					if _, err := os.Stderr.WriteString(block); err != nil {
						return
					}
				}
			}()
		}
		if os.WriteFile("ready", nil, 0600) != nil || !awaitFile("release", 15*time.Second) {
			os.Exit(98)
		}
		os.Stdout.Close()
		os.Stderr.Close()
		if os.WriteFile("finished", nil, 0600) != nil {
			os.Exit(98)
		}
	case "block":
		if err := os.WriteFile(args[0], []byte("ready"), 0o600); err != nil {
			os.Exit(98)
		}
		time.Sleep(15 * time.Second)
		os.Exit(97)
	default:
		os.Exit(99)
	}
	os.Exit(0)
}

func helper(t *testing.T, args ...string) processrunner.Spec {
	t.Helper()
	if testing.Short() {
		t.Skip("requires a native subprocess")
	}
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return processrunner.Spec{
		Executable: path, Dir: t.TempDir(), Timeout: 5 * time.Second,
		Args: append([]string{"-test.run=^TestRunnerHelper$", "--"}, args...),
		Env:  []string{"GORACE=atexit_sleep_ms=0"},
	}
}

func checkResult(t *testing.T, r processrunner.Result, stdout, stderr string, code int, waited bool) {
	t.Helper()
	if string(r.Stdout) != stdout || string(r.Stderr) != stderr || r.ExitCode != code || r.Waited != waited {
		t.Errorf("unexpected result: stdout bytes=%d stderr bytes=%d code=%d waited=%v", len(r.Stdout), len(r.Stderr), r.ExitCode, r.Waited)
	}
}

func TestRunnerLiteralInvocation(t *testing.T) {
	t.Setenv(parentKey, canary)
	args := []string{"", "two words", "Unicode: ñ 雪", `$(echo no); & | * > \\"`}
	spec := helper(t, append([]string{"inspect"}, args...)...)
	cwd, err := filepath.EvalSymlinks(spec.Dir)
	if err != nil {
		t.Fatal(err)
	}
	spec.Dir = cwd
	for _, child := range []string{"", "explicit value"} {
		t.Run(child, func(t *testing.T) {
			spec.Env = nil
			if child != "" {
				spec.Env = []string{childKey + "=" + child}
			}
			r, err := processrunner.Run(context.Background(), spec)
			if err != nil {
				t.Fatal(err)
			}
			want, err := json.Marshal(observation{cwd, "", child, args})
			if err != nil {
				t.Fatal(err)
			}
			checkResult(t, r, string(want)+"\n", "separate stderr\n", 0, true)
		})
	}
}

func TestRunnerErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*processrunner.Spec)
		want error
	}{
		{"name must not search PATH", func(s *processrunner.Spec) { s.Executable = filepath.Base(s.Executable) }, processrunner.ErrInvalidSpec},
		{"relative directory", func(s *processrunner.Spec) { s.Dir = "." }, processrunner.ErrInvalidSpec},
		{"missing timeout", func(s *processrunner.Spec) { s.Timeout = 0 }, processrunner.ErrInvalidSpec},
		{"invalid environment", func(s *processrunner.Spec) { s.Env = []string{"=" + canary} }, processrunner.ErrInvalidSpec},
		{"missing executable", func(s *processrunner.Spec) { s.Executable = filepath.Join(s.Dir, canary+".exe") }, processrunner.ErrStart},
		{"invalid executable", func(s *processrunner.Spec) { s.Executable = filepath.Join(s.Dir, "directory.exe") }, processrunner.ErrStart},
		{"missing directory", func(s *processrunner.Spec) { s.Dir = filepath.Join(s.Dir, canary) }, processrunner.ErrStart},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spec := helper(t, "exit")
			tc.edit(&spec)
			if tc.name == "invalid executable" {
				if err := os.Mkdir(spec.Executable, 0o700); err != nil {
					t.Fatal(err)
				}
			}
			r, err := processrunner.Run(context.Background(), spec)
			checkResult(t, r, "", "", -1, false)
			if !errors.Is(err, tc.want) || err.Error() != tc.want.Error() {
				t.Errorf("got %v, want redacted %v", err, tc.want)
			}
		})
	}
	r, err := processrunner.Run(context.Background(), helper(t, "exit"))
	checkResult(t, r, "partial stdout", canary, 17, true)
	if err != processrunner.ErrExit {
		t.Errorf("got %v, want redacted exit error", err)
	}
}

func TestRunnerOutputLimit(t *testing.T) {
	for _, stream := range []string{"stdout", "stderr"} {
		t.Run(stream, func(t *testing.T) {
			r, err := processrunner.Run(context.Background(), helper(t, "output", stream))
			out, other := strings.Repeat("a", processrunner.OutputLimit), strings.Repeat("b", processrunner.OutputLimit)
			if stream == "stderr" {
				out, other = other, out
			}
			checkResult(t, r, out, other, 0, true)
			if err != nil || r.StdoutTruncated != (stream == "stdout") || r.StderrTruncated != (stream == "stderr") {
				t.Errorf("incorrect truncation: stdout=%v stderr=%v err=%v", r.StdoutTruncated, r.StderrTruncated, err)
			}
		})
	}
}

func awaitFile(path string, limit time.Duration) bool {
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return false
}

func TestRunnerInheritedPipes(t *testing.T) {
	for _, mode := range []string{"idle", "busy"} {
		t.Run(mode, func(t *testing.T) {
			spec := helper(t, "retain pipes", mode)
			spec.Timeout = 10 * time.Second
			var r processrunner.Result
			var err error
			returned := make(chan struct{})
			go func() {
				r, err = processrunner.Run(context.Background(), spec)
				close(returned)
			}()
			defer func() {
				if e := os.WriteFile(filepath.Join(spec.Dir, "release"), nil, 0600); e != nil {
					t.Error(e)
				}
				if !awaitFile(filepath.Join(spec.Dir, "finished"), 5*time.Second) {
					t.Error("holder did not close its pipes")
				}
				select {
				case <-returned:
				case <-time.After(5 * time.Second):
					t.Error("runner still blocked after release")
				}
			}()
			if !awaitFile(filepath.Join(spec.Dir, "ready"), 5*time.Second) {
				t.Fatal("holder not ready")
			}
			select {
			case <-returned:
			case <-time.After(4 * time.Second):
				t.Fatal("runner waited for descendant release")
			}
			stderr := ""
			if mode == "busy" {
				stderr = strings.Repeat("x", processrunner.OutputLimit)
			}
			checkResult(t, r, "direct child exited", stderr, 0, true)
			if err != processrunner.ErrIO || r.StdoutTruncated || r.StderrTruncated != (mode == "busy") {
				t.Errorf("unexpected inherited-pipe result: err=%v truncation=%v/%v", err, r.StdoutTruncated, r.StderrTruncated)
			}
		})
	}
}

func TestRunnerContext(t *testing.T) {
	for _, mode := range []string{"already canceled", "cancel running child", "request timeout"} {
		t.Run(mode, func(t *testing.T) {
			ready := filepath.Join(t.TempDir(), "child-ready")
			spec := helper(t, "block", ready)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			want := context.Canceled
			switch mode {
			case "already canceled":
				cancel()
			case "cancel running child":
				done := make(chan struct{})
				defer close(done)
				go func() {
					tick := time.NewTicker(5 * time.Millisecond)
					defer tick.Stop()
					for {
						select {
						case <-tick.C:
							if _, err := os.Stat(ready); err == nil {
								cancel()
								return
							}
						case <-done:
							return
						}
					}
				}()
			case "request timeout":
				spec.Timeout, want = 2*time.Second, context.DeadlineExceeded
			}
			start := time.Now()
			r, err := processrunner.Run(ctx, spec)
			_, readyErr := os.Stat(ready)
			if mode == "already canceled" {
				checkResult(t, r, "", "", -1, false)
				if !errors.Is(readyErr, os.ErrNotExist) {
					t.Errorf("canceled request touched the fixture: %v", readyErr)
				}
			} else if !r.Waited || r.ExitCode == 0 || r.ExitCode == 97 || readyErr != nil || len(r.Stdout)+len(r.Stderr) != 0 {
				t.Errorf("expected started and reaped child with no output: waited=%v code=%d fixture=%v", r.Waited, r.ExitCode, readyErr)
			}
			if err != want || time.Since(start) >= 8*time.Second {
				t.Errorf("got %v in %s, want %v before cleanup ceiling", err, time.Since(start), want)
			}
		})
	}
}
