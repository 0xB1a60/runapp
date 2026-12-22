package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInstallService(t *testing.T) {
	svcPath := filepath.Join(t.TempDir(), "runapp-boot.service")

	var executed []string
	err := installService(svcPath, "content", func(command string) error {
		executed = append(executed, command)
		return nil
	})
	require.NoError(t, err)

	b, err := os.ReadFile(svcPath)
	require.NoError(t, err)
	require.Equal(t, "content", string(b))

	require.Equal(t, []string{daemonReloadCmd, enableStartSvcCmd}, executed)
	for _, command := range executed {
		require.False(t, strings.HasPrefix(command, "mv "), "the service file is written in place, there is nothing to move")
	}
}

func TestInstallService_ReportsFailingCommand(t *testing.T) {
	svcPath := filepath.Join(t.TempDir(), "runapp-boot.service")

	err := installService(svcPath, "content", func(command string) error {
		if command == enableStartSvcCmd {
			return errors.New("exit status 1")
		}
		return nil
	})
	require.ErrorContains(t, err, enableStartSvcCmd)
}

func TestAbsPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	got, err := absPath("~/bin/runapp")
	require.NoError(t, err)
	require.Equal(t, filepath.Join(home, "bin", "runapp"), got)

	cwd, err := os.Getwd()
	require.NoError(t, err)
	got, err = absPath("./runapp")
	require.NoError(t, err)
	require.Equal(t, filepath.Join(cwd, "runapp"), got)

	got, err = absPath("/usr/local/bin/runapp")
	require.NoError(t, err)
	require.Equal(t, "/usr/local/bin/runapp", got)
}
