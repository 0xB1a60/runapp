package cli

import (
	"bytes"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/0xB1a60/runapp/internal/common"
	"github.com/0xB1a60/runapp/internal/logs"
)

func TestViewLogs_ReportsTheRecordedResult(t *testing.T) {
	app := newTestApp(t, "true")

	// the app process is gone, but its result is not recorded yet
	app.Status = common.AppStatusRunning
	app.PID = 999999
	app.StartedAt = new(time.Now())
	require.NoError(t, app.SaveToFile())

	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w
	t.Cleanup(func() { os.Stdout = oldStdout })

	done := make(chan error, 1)
	go func() {
		done <- viewLogs(t.Context(), *app, logs.AllLogs)
	}()

	// the background process records the result shortly after the first status check
	time.Sleep(700 * time.Millisecond)
	recorded := *app
	recorded.Status = common.AppStatusSuccess
	recorded.ExitCode = new(0)
	require.NoError(t, recorded.SaveToFile())

	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("viewLogs did not return")
	}

	require.NoError(t, w.Close())
	os.Stdout = oldStdout
	var out bytes.Buffer
	_, err = out.ReadFrom(r)
	require.NoError(t, err)

	require.Contains(t, out.String(), "Process completed with status: Success (0)")
	require.NotContains(t, out.String(), "Failed")
}
