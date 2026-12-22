package util

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExecuteCommand_LogsAllOutputToDebug(t *testing.T) {
	resetCachedDebug()
	t.Cleanup(resetCachedDebug)
	t.Setenv("DEBUG", "true")
	t.Setenv("SHELL", "/bin/sh")

	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w
	t.Cleanup(func() { os.Stdout = oldStdout })

	var buf bytes.Buffer
	copied := make(chan struct{})
	go func() {
		_, _ = buf.ReadFrom(r)
		close(copied)
	}()

	err = ExecuteCommand(`i=0; while [ $i -lt 2000 ]; do echo out$i; echo err$i >&2; i=$((i+1)); done`, true)
	require.NoError(t, err)

	require.NoError(t, w.Close())
	<-copied
	os.Stdout = oldStdout

	output := buf.String()
	for _, line := range []string{"stdout: out0", "stdout: out1999", "stderr: err0", "stderr: err1999"} {
		require.Contains(t, output, line)
	}
	require.Equal(t, 2000, strings.Count(output, "stdout: out"), "lost stdout lines")
	require.Equal(t, 2000, strings.Count(output, "stderr: err"), "lost stderr lines")
}
