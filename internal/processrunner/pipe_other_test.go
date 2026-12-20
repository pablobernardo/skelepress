//go:build !windows

package processrunner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestRejectUnpollableReader(t *testing.T) {
	if testing.Short() {
		t.Skip("requires a native subprocess")
	}
	// Wrap a blocking pipe without registering it with the runtime poller.
	var fds [2]int
	if err := syscall.Pipe(fds[:]); err != nil {
		t.Fatal(err)
	}
	reader := os.NewFile(uintptr(fds[0]), "blocking reader")
	writer := os.NewFile(uintptr(fds[1]), "blocking writer")
	defer reader.Close()
	defer writer.Close()
	if err := reader.SetReadDeadline(time.Time{}); !errors.Is(err, os.ErrNoDeadline) {
		t.Fatalf("expected unpollable fixture, got %v", err)
	}

	// Fail the second admission so Run must unwind the first pipe as well.
	original := newPipe
	defer func() { newPipe = original }()
	calls := 0
	var firstReader, firstWriter *os.File
	newPipe = func() (*os.File, *os.File, error) {
		calls++
		if calls == 1 {
			var err error
			firstReader, firstWriter, err = original()
			return firstReader, firstWriter, err
		}
		return reader, writer, nil
	}

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	marker := filepath.Join(dir, "started")
	r, err := Run(context.Background(), Spec{
		Executable: exe, Dir: dir, Timeout: 2 * time.Second,
		Args: []string{"-test.run=^TestRunnerHelper$", "--", "block", marker},
	})
	if calls != 2 || err != ErrIO || r.Waited || r.ExitCode != -1 ||
		len(r.Stdout)+len(r.Stderr) != 0 || r.StdoutTruncated || r.StderrTruncated {
		t.Fatalf("expected pre-launch I/O failure, got calls=%d result=%+v err=%v", calls, r, err)
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("unexpected child marker: %v", err)
	}
	for _, f := range []*os.File{firstReader, firstWriter, reader, writer} {
		if _, err := f.Stat(); !errors.Is(err, os.ErrClosed) {
			t.Errorf("%s not closed: %v", f.Name(), err)
		}
	}
}
