package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/0xB1a60/runapp/internal/apps"
	"github.com/0xB1a60/runapp/internal/common"
)

func buildOnBootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                "onboot",
		DisableAutoGenTag:  true,
		Hidden:             true,
		DisableSuggestions: true,
		SilenceUsage:       true,
		RunE: func(_ *cobra.Command, _ []string) error {
			list, err := apps.List()
			if err != nil {
				return err
			}
			if len(list) == 0 {
				fmt.Println(common.NoAppsMessage)
				return nil
			}

			fmt.Println("Running on-boot")
			for _, app := range list {
				fmt.Println()

				if app.Mode != common.RunModeOnBoot {
					continue
				}

				if !shouldStartOnBoot(app) {
					fmt.Println("application already running", app.Name)
					continue
				}

				if err := runApp(app); err != nil {
					fmt.Println(fmt.Sprintf("error while running (%s) on boot:", app.Name), err)
				}
			}
			fmt.Println("Finished on-boot")
			return nil
		},
	}
	return cmd
}

// shouldStartOnBoot reports whether an on-boot app has to be started. The status of a running app
// whose process is gone is already corrected when it is loaded, while an app left 'starting'
// cannot be in the middle of starting at boot: it was interrupted before the reboot.
func shouldStartOnBoot(app apps.App) bool {
	return app.Mode == common.RunModeOnBoot && app.Status != common.AppStatusRunning
}
