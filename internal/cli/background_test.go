package cli

import (
	"errors"
	"os/exec"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExitCode(t *testing.T) {
	tests := map[string]struct {
		script string
		want   int
	}{
		"exit code":   {script: "exit 3", want: 3},
		"sigterm":     {script: "kill -TERM $$", want: 128 + int(syscall.SIGTERM)},
		"sigkill":     {script: "kill -KILL $$", want: 128 + int(syscall.SIGKILL)},
		"high status": {script: "exit 200", want: 200},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := exec.Command("/bin/sh", "-c", tt.script).Run()

			exitErr, ok := errors.AsType[*exec.ExitError](err)
			require.True(t, ok, "expected an exit error, got %v", err)

			status, ok := exitErr.Sys().(syscall.WaitStatus)
			require.True(t, ok)
			require.Equal(t, tt.want, exitCode(status))
		})
	}
}
