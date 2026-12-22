package util

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetShellArgs(t *testing.T) {
	tests := []struct {
		name       string
		shellEnv   string
		wantArgs   []string
		unsetShell bool
	}{
		{
			name:     "Known shell - bash",
			shellEnv: "/bin/bash",
			wantArgs: []string{"/bin/bash", "-c"},
		},
		{
			name:     "Known shell - zsh",
			shellEnv: "/usr/bin/zsh",
			wantArgs: []string{"/usr/bin/zsh", "-c"},
		},
		{
			name:     "Known shell outside /bin - homebrew zsh",
			shellEnv: "/opt/homebrew/bin/zsh",
			wantArgs: []string{"/opt/homebrew/bin/zsh", "-c"},
		},
		{
			name:     "Unknown shell falls back to sh",
			shellEnv: "/unknown/shell",
			wantArgs: []string{"/bin/sh", "-c"},
		},
		{
			name:     "Relative shell falls back to sh",
			shellEnv: "bash",
			wantArgs: []string{"/bin/sh", "-c"},
		},
		{
			name:       "No SHELL env falls back to sh",
			unsetShell: true,
			wantArgs:   []string{"/bin/sh", "-c"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Backup original SHELL env
			originalShell := os.Getenv("SHELL")
			defer func(key, value string) {
				require.NoError(t, os.Setenv(key, value))
			}("SHELL", originalShell)

			if tt.unsetShell {
				require.NoError(t, os.Unsetenv("SHELL"))
			} else {
				t.Setenv("SHELL", tt.shellEnv)
			}

			got := GetShellArgs()
			require.Equal(t, tt.wantArgs, got)
			for i := range got {
				if got[i] != tt.wantArgs[i] {
					require.Equal(t, tt.wantArgs, got)
				}
			}
		})
	}
}

func TestExecuteCommand_WithoutShellEnv(t *testing.T) {
	t.Setenv("SHELL", "")
	require.NoError(t, os.Unsetenv("SHELL"))

	out := filepath.Join(t.TempDir(), "out")
	require.NoError(t, ExecuteCommand("echo hello > "+out, false))

	b, err := os.ReadFile(out)
	require.NoError(t, err)
	require.Equal(t, "hello\n", string(b))
}
