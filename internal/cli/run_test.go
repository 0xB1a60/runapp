package cli

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/0xB1a60/runapp/internal/common"
	"github.com/0xB1a60/runapp/internal/util"
)

func TestCreateAndRunApp_RejectsInvalidNameWithoutTouchingOtherApps(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	homeDir, err := util.HomeDirPath()
	require.NoError(t, err)

	otherApp := filepath.Join(homeDir, "other-app", common.FileConfig)
	require.NoError(t, os.MkdirAll(filepath.Dir(otherApp), 0o700))
	require.NoError(t, os.WriteFile(otherApp, []byte("{}"), 0o600))

	for _, name := range []string{"", ".", "..", "../x", "a"} {
		err := createAndRunApp(t.Context(), name, common.RunModeOnce, "true", true)
		require.Error(t, err, "name %q must be rejected", name)

		require.FileExists(t, otherApp, "name %q wiped another app", name)
		require.NoFileExists(t, filepath.Join(homeDir, common.FileConfig))
	}
}

func TestCreateApp_IsPrivateToTheUser(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("RUNAPP_TEST_SECRET", "s3cr3t")

	app, err := createApp("private-app", common.RunModeOnce, "true")
	require.NoError(t, err)

	requireMode := func(name string, want os.FileMode) {
		t.Helper()
		info, err := os.Stat(name)
		require.NoError(t, err)
		require.Equal(t, want, info.Mode().Perm(), name)
	}

	requireMode(app.ConfigPath, 0o700)
	requireMode(filepath.Join(app.ConfigPath, common.FileConfig), 0o600)
	requireMode(app.StdoutPath, 0o600)
	requireMode(app.StderrPath, 0o600)
	require.Contains(t, app.Env, "RUNAPP_TEST_SECRET=s3cr3t")
}

func TestWriteStdErr_CreatesPrivateFile(t *testing.T) {
	name := filepath.Join(t.TempDir(), common.FileStdErr)
	writeStdErr(name, errors.New("boom"))

	info, err := os.Stat(name)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}
