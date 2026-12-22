//go:build !linux

package util

import (
	"strconv"

	"github.com/shirou/gopsutil/v4/process"
)

// ProcessIdentity returns a value that identifies the process with the given pid across pid reuse:
// its creation time
func ProcessIdentity(pid int) (string, error) {
	proc, err := process.NewProcess(int32(pid))
	if err != nil {
		return "", err
	}
	createdAt, err := proc.CreateTime()
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(createdAt, 10), nil
}
