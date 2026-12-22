//go:build darwin && arm64 && !ios

package minimalpdf

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"testing"
	"time"

	"github.com/pablobernardo/skelepress/internal/processrunner"
	"golang.org/x/sys/unix"
)

func TestGroupPreservesRunnerResult(t *testing.T) {
	spec := groupToolSpec(t, "streams", "literal $; λ", "")
	spec.Args[len(spec.Args)-1] = spec.Dir
	spec.Env = append(spec.Env, "GROUP_TEST=controlled")
	r, safe, err := supervised(context.Background(), spec)
	if err != nil || !safe || !r.Waited || r.ExitCode != 0 || !r.StdoutTruncated || r.StderrTruncated ||
		!bytes.Equal(r.Stdout, bytes.Repeat([]byte("x"), processrunner.OutputLimit)) || string(r.Stderr) != "literal $; λ" {
		t.Fatalf("safe=%v err=%v waited=%v exit=%d stdout=%d truncated=%v/%v stderr=%q",
			safe, err, r.Waited, r.ExitCode, len(r.Stdout), r.StdoutTruncated, r.StderrTruncated, r.Stderr)
	}

	spec.Executable = filepath.Join(spec.Dir, "missing-private-tool")
	r, safe, err = supervised(context.Background(), spec)
	if err != processrunner.ErrStart || !safe || r.Waited || r.ExitCode != -1 || len(r.Stdout)+len(r.Stderr) != 0 {
		t.Fatalf("start failure: result=%+v safe=%v err=%v", r, safe, err)
	}

	spec.Env = []string{"X=one", "X=two"}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r, safe, err = supervised(ctx, spec)
	if err != processrunner.ErrInvalidSpec || !safe || r.Waited || r.ExitCode != -1 || len(r.Stdout)+len(r.Stderr) != 0 {
		t.Fatalf("invalid request: result=%+v safe=%v err=%v", r, safe, err)
	}
}

func TestGroupDrainsInheritedStreams(t *testing.T) {
	for _, mode := range []string{"idle", "active"} {
		t.Run(mode, func(t *testing.T) {
			spec := groupToolSpec(t, "inherit", mode, "")
			asset := filepath.Join(spec.Dir, "borrowed-resource")
			spec.Args[len(spec.Args)-1] = asset
			r, safe, err := supervised(context.Background(), spec)
			if err != processrunner.ErrIO || !safe || !r.Waited || r.ExitCode != 0 {
				t.Fatalf("inherited pipes: safe=%v err=%v waited=%v exit=%d", safe, err, r.Waited, r.ExitCode)
			}
			wantOut, wantErr := []byte("tool-out"), []byte("tool-err")
			active := mode == "active"
			if active {
				wantOut = append(wantOut, bytes.Repeat([]byte("x"), processrunner.OutputLimit-len(wantOut))...)
				wantErr = append(wantErr, bytes.Repeat([]byte("y"), processrunner.OutputLimit-len(wantErr))...)
			}
			if !bytes.Equal(r.Stdout, wantOut) || !bytes.Equal(r.Stderr, wantErr) || r.StdoutTruncated != active || r.StderrTruncated != active {
				t.Fatalf("stream capture: lengths=%d/%d truncated=%v/%v", len(r.Stdout), len(r.Stderr), r.StdoutTruncated, r.StderrTruncated)
			}
			assertGroupResourceReleased(t, asset, "ready\nterm\ngraceful-exit\n")
		})
	}
}

func TestGroupTerminatesDescendants(t *testing.T) {
	for _, tc := range []struct {
		name, mode string
		want       error
	}{
		{"normal-exit", "graceful", processrunner.ErrExit},
		{"cancel-gracefully", "graceful", context.Canceled},
		{"cancel-by-force", "stubborn", context.Canceled},
		{"timeout-by-force", "stubborn", context.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			action := "hold"
			if tc.want == processrunner.ErrExit {
				action = "exit"
			}
			spec := groupToolSpec(t, action, tc.mode, "")
			asset := filepath.Join(spec.Dir, "borrowed-resource")
			spec.Args[len(spec.Args)-1] = asset
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tc.want == context.DeadlineExceeded {
				spec.Timeout = 2 * time.Second
			}
			if tc.want == context.Canceled {
				done := make(chan struct{})
				defer func() { cancel(); <-done }()
				go func() {
					defer close(done)
					if groupResourceReady(ctx, asset) {
						cancel()
					}
				}()
			}

			r, safe, err := supervised(ctx, spec)
			if err != tc.want || !safe {
				t.Fatalf("safe=%v err=%v; want safe and %v", safe, err, tc.want)
			}
			if tc.want == processrunner.ErrExit && (!r.Waited || r.ExitCode != 7 || string(r.Stdout) != "tool-out" || string(r.Stderr) != "tool-err") {
				t.Fatalf("normal exit lost direct-child result: %+v", r)
			}
			want := "ready\nterm\n"
			if tc.mode == "graceful" {
				want += "graceful-exit\n"
			}
			assertGroupResourceReleased(t, asset, want)
		})
	}
}

func assertGroupResourceReleased(t *testing.T, asset, want string) {
	t.Helper()
	f, err := os.Open(asset)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		t.Fatalf("descendant still holds the resource at release: %v", err)
	}
	data, err := os.ReadFile(asset)
	if err != nil || string(data) != want {
		t.Fatalf("descendant termination markers: got %q, %v; want %q", data, err, want)
	}
}

func groupToolSpec(t *testing.T, action, mode, asset string) processrunner.Spec {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return processrunner.Spec{
		Executable: exe, Args: []string{"-test.run=^TestPDFGroupTool$", "--", action, mode, asset},
		Dir: t.TempDir(), Env: []string{"GORACE=atexit_sleep_ms=0"}, Timeout: 5 * time.Second,
	}
}

func groupResourceReady(ctx context.Context, asset string) bool {
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for {
		if data, err := os.ReadFile(asset); err == nil && bytes.HasPrefix(data, []byte("ready\n")) {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-tick.C:
		}
	}
}

// TestPDFGroupTool is invoked only by the focused tests, never through a shell.
func TestPDFGroupTool(t *testing.T) {
	if len(os.Args) != 6 || os.Args[2] != "--" {
		return
	}
	action, mode, asset := os.Args[3], os.Args[4], os.Args[5]
	switch action {
	case "streams":
		got, gotErr := os.Stat(".")
		want, wantErr := os.Stat(asset)
		if gotErr != nil || wantErr != nil || !os.SameFile(got, want) || os.Getenv("GROUP_TEST") != "controlled" || len(os.Environ()) != 2 {
			t.Fatal("tool did not receive the requested working directory and environment")
		}
		_, _ = os.Stdout.Write(bytes.Repeat([]byte("x"), processrunner.OutputLimit+1))
		fmt.Fprint(os.Stderr, mode)
		os.Exit(0)
	case "descendant":
		term := make(chan os.Signal, 1)
		signal.Notify(term, unix.SIGTERM)
		f, err := os.OpenFile(asset, os.O_CREATE|os.O_WRONLY, 0600)
		if err != nil {
			t.Fatal(err)
		}
		if err := unix.Flock(int(f.Fd()), unix.LOCK_EX); err != nil {
			t.Fatal(err)
		}
		var writes <-chan time.Time
		if mode == "active" {
			// The runner closes its readers at the drain deadline. Stay alive
			// with the resource held until group supervision sends TERM.
			signal.Ignore(unix.SIGPIPE)
			_, _ = os.Stdout.Write(bytes.Repeat([]byte("x"), processrunner.OutputLimit+1))
			_, _ = os.Stderr.Write(bytes.Repeat([]byte("y"), processrunner.OutputLimit+1))
			tick := time.NewTicker(5 * time.Millisecond)
			defer tick.Stop()
			writes = tick.C
		}
		if _, err := f.WriteString("ready\n"); err != nil {
			t.Fatal(err)
		}
		guard := time.NewTimer(8 * time.Second)
		for {
			select {
			case <-writes:
				_, _ = os.Stdout.WriteString("x")
				_, _ = os.Stderr.WriteString("y")
			case <-term:
				if _, err := f.WriteString("term\n"); err != nil {
					t.Fatal(err)
				}
				if mode == "stubborn" {
					<-guard.C
					_, _ = f.WriteString("expired\n")
				} else if _, err := f.WriteString("graceful-exit\n"); err != nil {
					t.Fatal(err)
				}
				os.Exit(0)
			case <-guard.C:
				_, _ = f.WriteString("expired\n")
				os.Exit(0)
			}
		}
	case "exit", "hold", "inherit":
		null, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		stdout, stderr := null, null
		if action == "inherit" {
			stdout, stderr = os.Stdout, os.Stderr
			fmt.Fprint(stdout, "tool-out")
			fmt.Fprint(stderr, "tool-err")
		}
		p, err := os.StartProcess(os.Args[0], []string{os.Args[0], os.Args[1], "--", "descendant", mode, asset},
			&os.ProcAttr{Env: []string{"GORACE=atexit_sleep_ms=0"}, Files: []*os.File{null, stdout, stderr}})
		if err != nil {
			t.Fatal(err)
		}
		defer p.Release()
		ready, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		if !groupResourceReady(ready, asset) {
			t.Fatal("descendant never acquired resource")
		}
		if action == "exit" {
			fmt.Fprint(os.Stdout, "tool-out")
			fmt.Fprint(os.Stderr, "tool-err")
			os.Exit(7)
		}
		if action == "inherit" {
			os.Exit(0)
		}
		// Self-expire if a failed test leaves this helper alive.
		time.Sleep(8 * time.Second)
	}
}
