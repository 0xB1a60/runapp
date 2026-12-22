package util

import (
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPidExists(t *testing.T) {
	t.Run("existing pid should return true", func(t *testing.T) {
		cmd := exec.Command("sleep", "5")
		err := cmd.Start()
		require.NoError(t, err)
		defer func() {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}()

		pid := cmd.Process.Pid
		exists := PidExists(pid)
		require.True(t, exists, "expected PidExists to return true for running process")
	})

	t.Run("non-existent pid should return false", func(t *testing.T) {
		fakePid := 999999 // unlikely to be real
		require.False(t, PidExists(fakePid), "expected PidExists to return false for nonexistent PID")
	})

	t.Run("non-positive pids should return false", func(t *testing.T) {
		for _, pid := range []int{0, -1, -2} {
			require.False(t, PidExists(pid), "pid %d", pid)
		}
	})
}

func TestKill_RejectsNonPositivePid(t *testing.T) {
	for _, pid := range []int{0, -1} {
		require.Error(t, SoftKill(pid))
		require.Error(t, ForceKill(pid))
	}
}

func TestProcessAlive(t *testing.T) {
	pid := os.Getpid()
	now := time.Now()
	dayAgo := now.Add(-24 * time.Hour)

	require.True(t, ProcessAlive(pid, nil))
	require.True(t, ProcessAlive(pid, &now))
	require.False(t, ProcessAlive(pid, &dayAgo), "a process created after startedAt reuses the pid")
	require.False(t, ProcessAlive(999999, &now))
	require.False(t, ProcessAlive(-1, nil))
}
