package util

import (
	"errors"
	"syscall"
	"time"

	"github.com/shirou/gopsutil/v4/process"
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

// pidReuseTolerance absorbs the imprecision of process creation times (whole-second boot time)
const pidReuseTolerance = 30 * time.Second

// ProcessAlive reports whether the process that was started at startedAt is still alive:
// the pid must exist and must not belong to a process created after startedAt, which
// happens when the pid was reused (e.g. after a reboot). A nil startedAt only checks the pid.
func ProcessAlive(pid int, startedAt *time.Time) bool {
	if !PidExists(pid) {
		return false
	}
	if startedAt == nil {
		return true
	}

	proc, err := process.NewProcess(int32(pid))
	if err != nil {
		return true // cannot tell, keep the pid-only answer
	}
	createdAtMs, err := proc.CreateTime()
	if err != nil {
		return true
	}
	createdAt := time.UnixMilli(createdAtMs)
	return !createdAt.After(startedAt.Add(pidReuseTolerance))
}
