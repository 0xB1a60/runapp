package cli

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/0xB1a60/runapp/internal/common"
)

func TestPrepareRestart_ToleratesMissingLogs(t *testing.T) {
	app := newTestApp(t, "true")
	app.Status = common.AppStatusFailed
	app.ExitCode = new(1)
	app.PID = 1234
	require.NoError(t, app.SaveToFile())

	require.NoError(t, os.WriteFile(app.StderrPath, []byte("old"), 0o600))
	require.NoError(t, os.Remove(app.StdoutPath))

	require.NoError(t, prepareRestart(app))

	saved := savedApp(t, app.Name)
	require.Equal(t, common.AppStatusStarting, saved.Status)
	require.Nil(t, saved.ExitCode)
	require.Equal(t, -1, saved.PID)
	require.NoFileExists(t, app.StderrPath)
	require.NoFileExists(t, app.StdoutPath)
}
