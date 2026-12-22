package cli

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/0xB1a60/runapp/internal/apps"
	"github.com/0xB1a60/runapp/internal/common"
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

func newTestApp(t *testing.T, command string) *apps.App {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("SHELL", "/bin/sh")

	app, err := createApp("test-app", common.RunModeOnce, command)
	require.NoError(t, err)
	return app
}

func savedApp(t *testing.T, name string) *apps.App {
	t.Helper()
	app, err := apps.Get(name)
	require.NoError(t, err)
	return app
}

func TestRunInBackground_Success(t *testing.T) {
	app := newTestApp(t, "echo hello")

	require.NoError(t, runInBackground(t.Context(), app, nil))

	saved := savedApp(t, app.Name)
	require.Equal(t, common.AppStatusSuccess, saved.Status)
	require.Equal(t, 0, *saved.ExitCode)
	require.NotNil(t, saved.StartedAt)
	require.NotNil(t, saved.FinishedAt)
	require.Positive(t, saved.PID)
	require.NotEmpty(t, saved.ProcessIdentity, "the process identity is recorded to detect PID reuse")

	stdout, err := os.ReadFile(app.StdoutPath)
	require.NoError(t, err)
	require.Equal(t, "hello\n", string(stdout))
}

func TestRunInBackground_Failure(t *testing.T) {
	app := newTestApp(t, "echo oops >&2; exit 3")

	require.NoError(t, runInBackground(t.Context(), app, nil))

	saved := savedApp(t, app.Name)
	require.Equal(t, common.AppStatusFailed, saved.Status)
	require.Equal(t, 3, *saved.ExitCode)

	stderr, err := os.ReadFile(app.StderrPath)
	require.NoError(t, err)
	require.Equal(t, "oops\nexit status 3\n", string(stderr))
}

func TestRunInBackground_FailureBeforeStartIsRecorded(t *testing.T) {
	app := newTestApp(t, "true")

	// the stdout log cannot be opened
	require.NoError(t, os.Remove(app.StdoutPath))
	require.NoError(t, os.Mkdir(app.StdoutPath, 0o700))

	require.Error(t, runInBackground(t.Context(), app, nil))

	saved := savedApp(t, app.Name)
	require.Equal(t, common.AppStatusFailed, saved.Status, "the app must not stay 'starting' forever")
	require.Equal(t, startFailedExitCode, *saved.ExitCode)
	require.NotNil(t, saved.FinishedAt)
}

func TestRunInBackground_SignalStopsTheApp(t *testing.T) {
	app := newTestApp(t, "sleep 30")

	sig := make(chan os.Signal, 1)
	sig <- syscall.SIGTERM

	require.NoError(t, runInBackground(t.Context(), app, sig))

	saved := savedApp(t, app.Name)
	require.Equal(t, common.AppStatusFailed, saved.Status)
	require.Equal(t, 128+int(syscall.SIGTERM), *saved.ExitCode)
}

func TestMarkFinished_DoesNotOverwriteANewerRun(t *testing.T) {
	app := newTestApp(t, "true")

	// the app was restarted: the new run is stored with another PID
	newRun := *app
	newRun.Status = common.AppStatusRunning
	newRun.PID = 2222
	require.NoError(t, newRun.SaveToFile())

	oldRun := *app
	oldRun.Status = common.AppStatusRunning
	oldRun.PID = 1111
	markFinished(&oldRun, fmt.Errorf("signal: terminated"))

	saved := savedApp(t, app.Name)
	require.Equal(t, 2222, saved.PID)
	require.Nil(t, saved.ExitCode)

	stderr, err := os.ReadFile(app.StderrPath)
	require.NoError(t, err)
	require.Empty(t, string(stderr), "the old run must not write into the new run's log")
}

func TestMarkFinished_DoesNotRecreateARemovedApp(t *testing.T) {
	app := newTestApp(t, "true")
	app.PID = 1111
	require.NoError(t, app.SaveToFile())
	require.NoError(t, os.RemoveAll(app.ConfigPath))

	markFinished(app, nil)

	require.NoDirExists(t, app.ConfigPath)
}

func TestMarkFinished_RecordsTheCurrentRun(t *testing.T) {
	app := newTestApp(t, "true")
	app.PID = 1111
	require.NoError(t, app.SaveToFile())

	markFinished(app, nil)

	saved := savedApp(t, app.Name)
	require.Equal(t, common.AppStatusSuccess, saved.Status)
	require.Equal(t, 0, *saved.ExitCode)
}
