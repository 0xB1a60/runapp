package cli

import (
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
