package util

import (
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// startProcess starts a shell command and reaps it in the background, so it does not linger as a zombie
func startProcess(t *testing.T, script string) (int, <-chan struct{}) {
	t.Helper()
	cmd := exec.Command("/bin/sh", "-c", script)
	require.NoError(t, cmd.Start())

	exited := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(exited)
	}()
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		<-exited
	})
	return cmd.Process.Pid, exited
}

func TestSoftKill_ReportsProcessThatIgnoresSigterm(t *testing.T) {
	old := killWaitTimeout
	killWaitTimeout = 500 * time.Millisecond
	t.Cleanup(func() { killWaitTimeout = old })

	pid, exited := startProcess(t, `trap "" TERM; while :; do sleep 0.05; done`)
	time.Sleep(100 * time.Millisecond) // let the shell install the trap

	require.ErrorIs(t, SoftKill(pid), ErrKillTimeout)
	require.True(t, PidExists(pid), "the process ignores SIGTERM")

	require.NoError(t, ForceKill(pid))
	select {
	case <-exited:
	case <-time.After(5 * time.Second):
		t.Fatal("process survived SIGKILL")
	}
}

func TestSoftKill_KillsProcessAndChildren(t *testing.T) {
	pid, exited := startProcess(t, `sleep 60 & sleep 60 & wait`)
	time.Sleep(100 * time.Millisecond)

	require.NoError(t, SoftKill(pid))
	select {
	case <-exited:
	case <-time.After(5 * time.Second):
		t.Fatal("process survived SIGTERM")
	}
}

func TestSoftKill_AlreadyExitedProcess(t *testing.T) {
	pid, exited := startProcess(t, `exit 0`)
	<-exited

	require.NoError(t, SoftKill(pid))
}
