package util

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"syscall"
	"time"

	"github.com/shirou/gopsutil/v4/process"
)

// collectChildren recursively collects all child processes of the given process
func collectChildren(proc *process.Process) ([]*process.Process, error) {
	var allChildren []*process.Process

	children, err := proc.Children()
	if err != nil {
		return nil, err
	}

	for _, child := range children {
		allChildren = append(allChildren, child)

		// Recursively get child's descendants
		descendants, err := collectChildren(child)
		if err != nil {
			return nil, err
		}

		allChildren = append(allChildren, descendants...)
	}

	return allChildren, nil
}

// ErrKillTimeout is returned when the process or one of its children survived the signal
var ErrKillTimeout = fmt.Errorf("process did not exit in time")

// killWaitTimeout is how long to wait for the processes to exit after signaling them
var killWaitTimeout = 10 * time.Second

func killProcessAndChildren(pid int, signal syscall.Signal) error {
	if pid <= 0 {
		return fmt.Errorf("invalid pid %d", pid)
	}

	root, err := process.NewProcess(int32(pid))
	if err != nil {
		if errors.Is(err, process.ErrorProcessNotRunning) {
			return nil // already gone
		}
		return err
	}

	children, err := collectChildren(root)
	if err != nil {
		return err
	}

	allProcesses := append(children, root)

	var multiErr error
	for _, proc := range allProcesses {
		if err := proc.SendSignal(signal); err != nil && !isProcessGone(err) {
			multiErr = errors.Join(multiErr, err)
		}
	}
	if multiErr != nil {
		return multiErr
	}

	timeout := time.After(killWaitTimeout)
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			DebugLog("killProcessAndChildren: waiting for pid and children death timeout exceeded")
			return ErrKillTimeout
		case <-ticker.C:
			if !anyAlive(allProcesses) {
				return nil
			}
		}
	}
}

// isProcessGone reports whether a signal failed only because the process already exited
func isProcessGone(err error) bool {
	return errors.Is(err, os.ErrProcessDone) || errors.Is(err, syscall.ESRCH)
}

func anyAlive(procs []*process.Process) bool {
	for _, proc := range procs {
		if !PidExists(int(proc.Pid)) {
			continue
		}
		// a zombie has exited already, it is only waiting to be reaped by its parent
		if status, err := proc.Status(); err == nil && slices.Contains(status, process.Zombie) {
			continue
		}
		return true
	}
	return false
}

// SoftKill sends a SIGTERM signal to the process and its children and waits for them to exit,
// it returns ErrKillTimeout if any of them is still alive after the wait
func SoftKill(pid int) error {
	return killProcessAndChildren(pid, syscall.SIGTERM)
}

// ForceKill sends a SIGKILL signal to the process and its children
func ForceKill(pid int) error {
	return killProcessAndChildren(pid, syscall.SIGKILL)
}
