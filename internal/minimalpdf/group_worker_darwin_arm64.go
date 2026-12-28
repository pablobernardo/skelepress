//go:build darwin && arm64 && !ios

package minimalpdf

import (
	"context"
	"encoding/gob"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"

	"github.com/pablobernardo/skelepress/internal/processrunner"
	"golang.org/x/sys/unix"
)

const (
	pdfWorkerArg = "-skelepress-private-pdf-worker"
	requestFD    = 3
	replyFD      = 4
	groupGrace   = 300 * time.Millisecond
	groupDrain   = time.Second
	groupPoll    = 10 * time.Millisecond
)

var workerEnv = []string{} // Never inherit the caller environment.

var workerErrors = [...]error{
	nil, processrunner.ErrInvalidSpec, processrunner.ErrStart, processrunner.ErrExit, processrunner.ErrIO, context.DeadlineExceeded,
}

type groupReply struct {
	Result processrunner.Result
	Class  int
}

// supervised runs the tool through the current executable's Worker entry.
// The bool gates release of borrowed resources and publication: false means
// retire them untouched.
// This is not a sandbox. The approved tools and their descendants must stay
// in the dedicated group, under the same user; a process that changes group
// or session, or delegates work outside it, is not covered by the proof.
func supervised(ctx context.Context, spec processrunner.Spec) (processrunner.Result, bool, error) {
	empty := processrunner.Result{ExitCode: -1}
	if ctx == nil {
		return empty, true, processrunner.ErrInvalidSpec
	}
	// Reuse V4-009's validation and precedence, without starting the tool.
	check, stopCheck := context.WithCancel(ctx)
	stopCheck()
	if _, err := processrunner.Run(check, spec); err == processrunner.ErrInvalidSpec {
		return empty, true, err
	}
	ctx, cancel := context.WithTimeout(ctx, spec.Timeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return empty, true, err
	}

	exe, err := os.Executable()
	if err != nil {
		return empty, true, processrunner.ErrIO
	}
	request, send, err := os.Pipe()
	if err != nil {
		return empty, true, processrunner.ErrIO
	}
	defer send.Close()
	read, response, err := os.Pipe()
	if err != nil {
		request.Close()
		return empty, true, processrunner.ErrIO
	}
	defer read.Close()
	null, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		request.Close()
		response.Close()
		return empty, true, processrunner.ErrIO
	}
	worker, err := os.StartProcess(exe, []string{exe, pdfWorkerArg}, &os.ProcAttr{
		Env:   workerEnv,
		Files: []*os.File{null, null, null, request, response},
		Sys:   &syscall.SysProcAttr{Setpgid: true},
	})
	request.Close()
	response.Close()
	null.Close()
	if err != nil {
		return empty, true, processrunner.ErrIO
	}

	go func() {
		defer send.Close()
		_ = gob.NewEncoder(send).Encode(spec) // A failed request produces no valid reply.
	}()
	reply := make(chan groupReply, 1)
	go func() {
		defer close(reply)
		var value groupReply
		if gob.NewDecoder(read).Decode(&value) == nil {
			reply <- value
		}
	}()

	var value groupReply
	var received, decoded bool
	select {
	case value, received = <-reply:
		decoded = true
	case <-ctx.Done():
	}

	pgid := -worker.Pid
	// Do not reap the leader before the last real signal. Darwin keeps the
	// child's PID reserved until Wait, even on abrupt exit. Together with
	// Setpgid at launch this prevents signaling a recycled group identity.
	if unix.Kill(pgid, unix.SIGTERM) != unix.ESRCH && !groupAbsent(pgid, time.After(groupGrace)) {
		_ = unix.Kill(pgid, unix.SIGKILL)
	}
	wait := make(chan *os.ProcessState, 1)
	go func() {
		state, err := worker.Wait()
		if err != nil {
			state = nil
		}
		wait <- state
	}()

	// After Wait the number can be recycled. Only signal 0 (a read-only
	// existence check) is allowed here. A reused ID can delay confirmation
	// or cause retirement, but cannot make a live original group disappear.
	end := time.NewTimer(groupDrain)
	defer end.Stop()
	var state *os.ProcessState
	select {
	case state = <-wait:
	case <-end.C:
	}
	safe := state != nil && groupAbsent(pgid, end.C)

	if !decoded && safe {
		// Only the worker inherits the reply pipe; wait within the same bound.
		select {
		case value, received = <-reply:
		case <-end.C:
		}
	}
	result, runErr := empty, processrunner.ErrIO
	if received && value.Class >= 0 && value.Class < len(workerErrors) {
		result = value.Result
		if safe && state.Success() {
			runErr = workerErrors[value.Class]
		}
	}
	if err := ctx.Err(); err != nil {
		runErr = err
	}
	return result, safe, runErr
}

func groupAbsent(pgid int, limit <-chan time.Time) bool {
	tick := time.NewTicker(groupPoll)
	defer tick.Stop()
	for {
		if unix.Kill(pgid, 0) == unix.ESRCH {
			return true
		}
		select {
		case <-limit:
			return false
		case <-tick.C:
		}
	}
}

// RunWorkerIfRequested must be called first by the executable entry point. It returns
// on normal entry. Private reentry requires a dedicated group and two inherited
// pipe ends; no request is taken from stdin, argv or the environment. This is
// an internal protocol, not an authentication boundary between local processes.
func RunWorkerIfRequested() {
	if len(os.Args) == 2 && os.Args[1] == pdfWorkerArg && unix.Getpgrp() == os.Getpid() &&
		workerPipe(requestFD, unix.O_RDONLY) && workerPipe(replyFD, unix.O_WRONLY) {
		os.Exit(workerExitCode())
	}
}

func workerExitCode() int {
	unix.CloseOnExec(requestFD)
	unix.CloseOnExec(replyFD)
	request := os.NewFile(requestFD, "worker-request")
	reply := os.NewFile(replyFD, "worker-reply")

	// Catch (don't ignore) TERM: exec resets the caught disposition for the
	// tools. The worker stays to collect the direct child's result if it can.
	signal.Notify(make(chan os.Signal, 1), unix.SIGTERM)
	var spec processrunner.Spec
	err := gob.NewDecoder(request).Decode(&spec)
	request.Close()
	if err != nil {
		return 1
	}
	if len(spec.Args) >= len(projectAnalysisArgs) && slices.Equal(spec.Args[:len(projectAnalysisArgs)], projectAnalysisArgs) {
		// Cap the analysis file during generation, not just at admission.
		// This worker is disposable and only its analysis child inherits the limit.
		var limit unix.Rlimit
		if unix.Getrlimit(unix.RLIMIT_FSIZE, &limit) != nil {
			return 1
		}
		limit.Cur = min(limit.Cur, maxProjectASTBytes)
		if unix.Setrlimit(unix.RLIMIT_FSIZE, &limit) != nil {
			return 1
		}
	}
	result, err := processrunner.Run(context.Background(), spec)
	for class, known := range workerErrors {
		if err == known && gob.NewEncoder(reply).Encode(groupReply{Result: result, Class: class}) == nil {
			return 0
		}
	}
	return 1
}

func workerPipe(fd uintptr, mode int) bool {
	var info unix.Stat_t
	if unix.Fstat(int(fd), &info) != nil || info.Mode&unix.S_IFMT != unix.S_IFIFO {
		return false
	}
	flags, err := unix.FcntlInt(fd, unix.F_GETFL, 0)
	return err == nil && flags&unix.O_ACCMODE == mode
}
