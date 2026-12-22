package cli

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/0xB1a60/runapp/internal/apps"
	"github.com/0xB1a60/runapp/internal/common"
)

func TestShouldStartOnBoot(t *testing.T) {
	tests := map[string]struct {
		app  apps.App
		want bool
	}{
		"interrupted while starting": {app: apps.App{Mode: common.RunModeOnBoot, Status: common.AppStatusStarting}, want: true},
		"failed":                     {app: apps.App{Mode: common.RunModeOnBoot, Status: common.AppStatusFailed}, want: true},
		"success":                    {app: apps.App{Mode: common.RunModeOnBoot, Status: common.AppStatusSuccess}, want: true},
		"running":                    {app: apps.App{Mode: common.RunModeOnBoot, Status: common.AppStatusRunning}, want: false},
		"run once":                   {app: apps.App{Mode: common.RunModeOnce, Status: common.AppStatusFailed}, want: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, tt.want, shouldStartOnBoot(tt.app))
		})
	}
}
