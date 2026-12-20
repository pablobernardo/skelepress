// Package processrunner runs a caller-selected executable without a shell or
// inherited environment. It is not a sandbox or executable trust check.
package processrunner

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const OutputLimit = 64 << 10 // Bytes retained per stream.
const drainGrace = time.Second

var (
	ErrInvalidSpec = errors.New("process: invalid request")
	ErrStart       = errors.New("process: start failed")
	ErrExit        = errors.New("process: unsuccessful exit")
	ErrIO          = errors.New("process: I/O or wait failed")
)

type Spec struct {
	Executable string // Absolute; on Windows, include .exe.
	Args       []string
	Dir        string   // Absolute; never implicitly uses the parent's cwd.
	Env        []string // Unique NAME=value entries; nil means empty.
	Timeout    time.Duration
}

type Result struct {
	Stdout, Stderr                   []byte
	StdoutTruncated, StderrTruncated bool
	ExitCode                         int  // -1 without a numeric exit status.
	Waited                           bool // A direct-child process state was collected.
}

// Run attempts to kill and wait for the direct child on cancellation. It does
// not kill descendants. Returned output is data, not safe to log by default.
func Run(ctx context.Context, spec Spec) (Result, error) {
	r := Result{ExitCode: -1}
	if ctx == nil || !validSpec(spec) {
		return r, ErrInvalidSpec
	}
	ctx, cancel := context.WithTimeout(ctx, spec.Timeout)
	defer cancel()
	if ctx.Err() != nil {
		return r, ctx.Err()
	}
	null, err := os.Open(os.DevNull)
	if err != nil {
		return r, ErrIO
	}
	defer null.Close()
	out, outChild, err := outputPipe()
	if err != nil {
		return r, ErrIO
	}
	defer out.Close()
	errOut, errChild, err := outputPipe()
	if err != nil {
		outChild.Close()
		return r, ErrIO
	}
	defer errOut.Close()
	if ctx.Err() != nil {
		outChild.Close()
		errChild.Close()
		return r, ctx.Err()
	}
	// Use StartProcess rather than exec.Command: on Windows the latter may
	// append a PATHEXT suffix even to an absolute path. Pass the application
	// and argv separately, and do not request the default environment.
	p, err := os.StartProcess(spec.Executable, append([]string{spec.Executable}, spec.Args...), &os.ProcAttr{
		Dir: spec.Dir, Env: append([]string{}, spec.Env...), Files: []*os.File{null, outChild, errChild},
	})
	outChild.Close()
	errChild.Close()
	if err != nil {
		return r, ErrStart
	}
	return wait(ctx, p, out, errOut)
}

func wait(ctx context.Context, p *os.Process, out, errOut *os.File) (Result, error) {
	r := Result{ExitCode: -1}
	killed := make(chan struct{})
	stop := context.AfterFunc(ctx, func() { _ = p.Kill(); close(killed) })
	var stdout, stderr capture
	done := make(chan error, 2)
	go func() { _, err := io.Copy(&stdout, out); done <- err }()
	go func() { _, err := io.Copy(&stderr, errOut); done <- err }()
	state, waitErr := p.Wait()
	if !stop() {
		<-killed
	}
	// A descendant may keep either pipe open after the direct child exits.
	// Close our reads after a bounded grace period, then join both copies.
	expired := make(chan struct{})
	timer := time.AfterFunc(drainGrace, func() { out.Close(); errOut.Close(); close(expired) })
	first, second := <-done, <-done
	drained := timer.Stop()
	if !drained {
		<-expired
	}
	r.Stdout, r.Stderr = stdout.data, stderr.data
	r.StdoutTruncated, r.StderrTruncated = stdout.truncated, stderr.truncated
	if state != nil {
		r.ExitCode, r.Waited = state.ExitCode(), true
	}
	switch {
	case ctx.Err() != nil:
		return r, ctx.Err()
	case waitErr != nil || state == nil || !drained || first != nil || second != nil:
		return r, ErrIO
	case !state.Success():
		return r, ErrExit
	default:
		return r, nil
	}
}

func validSpec(spec Spec) bool {
	return filepath.IsAbs(spec.Executable) && filepath.Base(spec.Executable) != spec.Executable && filepath.IsAbs(spec.Dir) &&
		spec.Timeout > 0 && (runtime.GOOS != "windows" || strings.EqualFold(filepath.Ext(spec.Executable), ".exe")) && validEnv(spec.Env)
}

func validEnv(env []string) bool {
	seen := make(map[string]bool, len(env))
	for _, entry := range env {
		name, _, ok := strings.Cut(entry, "=")
		if !ok || name == "" || strings.ContainsRune(entry, 0) {
			return false
		}
		if runtime.GOOS == "windows" {
			name = strings.ToUpper(name)
		}
		if seen[name] {
			return false
		}
		seen[name] = true
	}
	return true
}

type capture struct {
	data      []byte
	truncated bool
}

func (c *capture) Write(p []byte) (int, error) {
	n := min(len(p), OutputLimit-len(c.data))
	c.data = append(c.data, p[:n]...)
	c.truncated = c.truncated || n < len(p)
	return len(p), nil // Keep draining even when the retention budget is full.
}
