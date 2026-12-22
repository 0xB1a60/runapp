package util

import (
	"os"
	"os/exec"
	"testing"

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

	identity, err := ProcessIdentity(pid)
	require.NoError(t, err)
	require.NotEmpty(t, identity)

	again, err := ProcessIdentity(pid)
	require.NoError(t, err)
	require.Equal(t, identity, again, "the identity of a process is stable")

	cmd := exec.Command("sleep", "5")
	require.NoError(t, cmd.Start())
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	other, err := ProcessIdentity(cmd.Process.Pid)
	require.NoError(t, err)

	require.True(t, ProcessAlive(pid, identity))
	require.True(t, ProcessAlive(pid, ""), "no recorded identity only checks the pid")
	require.False(t, ProcessAlive(pid, other), "the pid belongs to another process now")
	require.False(t, ProcessAlive(999999, identity))
	require.False(t, ProcessAlive(-1, ""))
}
