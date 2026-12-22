package apps

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/0xB1a60/runapp/internal/common"
	"github.com/0xB1a60/runapp/internal/util"
)

func setupHome(t *testing.T) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	homeDir, err := util.HomeDirPath()
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(homeDir, 0o700))
	return homeDir
}

func saveApp(t *testing.T, app App) {
	t.Helper()
	homeDir, err := util.HomeDirPath()
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Join(homeDir, app.Name), 0o700))
	require.NoError(t, app.SaveToFile())
}

func names(list []App) []string {
	res := make([]string, 0, len(list))
	for _, app := range list {
		res = append(res, app.Name)
	}
	return res
}

func TestList_SkipsDirectoriesWithoutConfig(t *testing.T) {
	homeDir := setupHome(t)

	saveApp(t, App{Name: "real-app", Status: common.AppStatusSuccess, ExitCode: new(0)})
	// e.g. an app directory that is being created right now, or a stray directory
	require.NoError(t, os.MkdirAll(filepath.Join(homeDir, "no-config"), 0o700))

	list, err := List()
	require.NoError(t, err)
	require.Equal(t, []string{"real-app"}, names(list))

	has, err := HasAny()
	require.NoError(t, err)
	require.True(t, has)
}

func TestHasAny_IgnoresDirectoriesWithoutConfig(t *testing.T) {
	homeDir := setupHome(t)
	require.NoError(t, os.MkdirAll(filepath.Join(homeDir, "no-config"), 0o700))

	has, err := HasAny()
	require.NoError(t, err)
	require.False(t, has)
}
