package cli

import (
	"context"
	"errors"
	"fmt"

	"github.com/charmbracelet/huh/spinner"
	"github.com/liamg/tml"
	"github.com/spf13/cobra"

	"github.com/0xB1a60/runapp/internal/apps"
	"github.com/0xB1a60/runapp/internal/common"
	"github.com/0xB1a60/runapp/internal/tui"
	"github.com/0xB1a60/runapp/internal/util"
)

func buildKillCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "kill",
		SilenceUsage: true,
		Short:        "Kill an app",
		Args:         cobra.RangeArgs(0, 1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var appName string
			if len(args) != 0 {
				appName = args[0]
			}

			has, err := apps.HasAny()
			if err != nil {
				return err
			}

			if !has {
				fmt.Println(common.NoAppsMessage)
				return nil
			}

			entry := tui.FlagOrPromptEntry{
				Value: appName,
				TUIFunc: func() (*string, error) {
					return tui.NamePickerWithValidator(namePickerValidator)
				},
				ValidateFunc: nameValidateFunc,
				SetFunc: func(value string) {
					appName = value
				},
			}

			if err := tui.ResolveFlagsOrPrompt(entry); err != nil {
				if errors.Is(err, tui.ErrStop) {
					return nil
				}
				return err
			}

			app, err := apps.Get(appName)
			if err != nil {
				if errors.Is(err, apps.ErrNotFound) {
					return fmt.Errorf("app: %s does not exist", appName)
				}
				return err
			}

			if !app.IsRunning() {
				return fmt.Errorf("app is not running")
			}

			if err := killApp(cmd.Context(), app); err != nil {
				return err
			}
			fmt.Println(tml.Sprintf("<green>App successfully killed 💀</green>"))
			return nil
		},
	}
	return cmd
}

func killApp(ctx context.Context, app *apps.App) error {
	var killErr error
	actionFunc := func() {
		killErr = stopProcess(ctx, app.PID)
	}

	err := spinner.New().
		Title("Killing app...").
		Action(actionFunc).
		Run()
	if err != nil {
		util.DebugLog("error in kill spinner: %v", err)
		fmt.Println("Killing app....")
		actionFunc()
	}
	return killErr
}

// stopProcess asks the process (and its children) to terminate and kills them if they do not exit in time
func stopProcess(ctx context.Context, pid int) error {
	if pid <= 0 {
		util.DebugLog("app has no process yet, nothing to stop")
		return nil
	}

	done := make(chan error, 1)
	go func() {
		done <- util.SoftKill(pid)
	}()

	select {
	case err := <-done:
		if err == nil {
			util.DebugLog("app stopped")
			return nil
		}
		util.DebugLog("failed to stop app: %v", err)
	case <-ctx.Done():
		return ctx.Err()
	}

	util.DebugLog("force killing app")
	if err := util.ForceKill(pid); err != nil {
		return fmt.Errorf("failed to kill app: %w", err)
	}
	util.DebugLog("app force killed")
	return nil
}

func namePickerValidator(list []apps.App, appName string) error {
	var foundApp *apps.App
	for _, app := range list {
		if app.Name == appName {
			foundApp = &app
		}
	}
	if foundApp == nil {
		util.DebugLog("app %s not found", appName)
		return nil
	}

	if foundApp.Status == common.AppStatusSuccess || foundApp.Status == common.AppStatusFailed {
		return fmt.Errorf("app is not running")
	}
	return nil
}
