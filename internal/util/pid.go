package util

import (
	"errors"
	"syscall"
)

func PidExists(pid int) bool {
	// kill(0) and kill(-1) address the process group / every process,
	// they say nothing about a single pid (apps are stored with PID -1 until started)
	if pid <= 0 {
		return false
	}

	// Signal 0 does not actually send a signal
	err := syscall.Kill(pid, 0)
	if err == nil {
		return true // process exists
	}
	if errors.Is(err, syscall.ESRCH) {
		return false // process does not exist
	}
	return true // some other error (like EPERM), assume it exists
}

// ProcessAlive reports whether the process identified by pid and identity (see ProcessIdentity) is
// still alive. A pid that exists but belongs to another process, because it was reused (e.g. after
// a reboot), is not alive. An empty identity (not recorded) only checks the pid.
func ProcessAlive(pid int, identity string) bool {
	if !PidExists(pid) {
		return false
	}
	if identity == "" {
		return true
	}

	current, err := ProcessIdentity(pid)
	if err != nil {
		DebugLog("cannot identify process %d: %v", pid, err)
		return true // cannot tell, keep the pid-only answer
	}
	return current == identity
}
