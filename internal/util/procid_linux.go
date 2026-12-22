package util

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"
)

// ProcessIdentity returns a value that identifies the process with the given pid across pid reuse
// and reboots, and that does not depend on the wall clock (which may jump, e.g. when NTP syncs the
// clock of a device without RTC after boot): the boot id and the start time in ticks since boot.
func ProcessIdentity(pid int) (string, error) {
	bootID, err := os.ReadFile("/proc/sys/kernel/random/boot_id")
	if err != nil {
		return "", err
	}

	stat, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return "", err
	}

	// the command name (2nd field) is in parentheses and may contain spaces or parentheses
	end := bytes.LastIndexByte(stat, ')')
	if end < 0 {
		return "", errors.New("malformed stat")
	}
	// fields after the command name start with the 3rd field, the start time is the 22nd
	fields := strings.Fields(string(stat[end+1:]))
	const startTimeIdx = 22 - 3
	if len(fields) <= startTimeIdx {
		return "", errors.New("malformed stat")
	}

	return strings.TrimSpace(string(bootID)) + ":" + fields[startTimeIdx], nil
}
