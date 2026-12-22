package cli

import (
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestStopProcess_ForceKillsProcessThatIgnoresSigterm(t *testing.T) {
	cmd := exec.Command("/bin/sh", "-c", `trap "" TERM; while :; do sleep 0.05; done`)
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
	time.Sleep(100 * time.Millisecond) // let the shell install the trap

	require.NoError(t, stopProcess(t.Context(), cmd.Process.Pid))

	select {
	case <-exited:
	case <-time.After(time.Second):
		t.Fatal("stopProcess returned but the process is still running")
	}
}

func TestStopProcess_AppWithoutProcess(t *testing.T) {
	// an app that is still starting has no PID yet: removing or restarting it must not fail
	require.NoError(t, stopProcess(t.Context(), -1))
}
