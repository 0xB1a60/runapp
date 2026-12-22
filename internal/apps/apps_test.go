package apps

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/0xB1a60/runapp/internal/common"
)

func TestGet_CorrectsStatusOfReusedPid(t *testing.T) {
	setupHome(t)

	// the app was started long ago: a process with its PID that was created
	// later (here: the test process, e.g. after a reboot) is not the app
	startedAt := time.Now().Add(-24 * time.Hour)
	saveApp(t, App{Name: "stale", Status: common.AppStatusRunning, PID: os.Getpid(), StartedAt: &startedAt})

	app, err := Get("stale")
	require.NoError(t, err)
	require.Equal(t, common.AppStatusFailed, app.Status)
	require.False(t, app.IsRunning())

	// the correction is persisted
	list, err := List()
	require.NoError(t, err)
	require.Equal(t, common.AppStatusFailed, list[0].Status)
}

func TestGet_KeepsRunningAppRunning(t *testing.T) {
	setupHome(t)

	startedAt := time.Now()
	saveApp(t, App{Name: "alive", Status: common.AppStatusRunning, PID: os.Getpid(), StartedAt: &startedAt})

	app, err := Get("alive")
	require.NoError(t, err)
	require.Equal(t, common.AppStatusRunning, app.Status)
}

func TestGet_CorrectsStatusOfDeadPid(t *testing.T) {
	setupHome(t)

	startedAt := time.Now()
	saveApp(t, App{Name: "dead", Status: common.AppStatusRunning, PID: 999999, StartedAt: &startedAt})

	app, err := Get("dead")
	require.NoError(t, err)
	require.Equal(t, common.AppStatusFailed, app.Status)
}

func TestCheckAndCorrectStatus_KeepsAResultRecordedInTheMeantime(t *testing.T) {
	setupHome(t)

	startedAt := time.Now()
	stale := App{Name: "finishing", Status: common.AppStatusRunning, PID: 999999, StartedAt: &startedAt}
	saveApp(t, stale)

	// the background process records the result after the config was read
	recorded := stale
	recorded.Status = common.AppStatusSuccess
	recorded.ExitCode = new(0)
	require.NoError(t, recorded.SaveToFile())

	stale.checkAndCorrectStatus()

	app, err := Get("finishing")
	require.NoError(t, err)
	require.Equal(t, common.AppStatusSuccess, app.Status)
	require.Equal(t, 0, *app.ExitCode)
}
