package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/liamg/tml"
	"github.com/spf13/cobra"

	"github.com/0xB1a60/runapp/internal/apps"
	"github.com/0xB1a60/runapp/internal/common"
	"github.com/0xB1a60/runapp/internal/logs"
	"github.com/0xB1a60/runapp/internal/tui"
	"github.com/0xB1a60/runapp/internal/util"
)

func buildLogsCmd() *cobra.Command {
	var logType logs.LogType

	cmd := &cobra.Command{
		Use:          "logs",
		SilenceUsage: true,
		Short:        "Stream the logs (stdout,stderr) of an app",
		Args:         cobra.RangeArgs(0, 1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !slices.Contains(logs.ValidTypes, logType) {
				return fmt.Errorf("type must be %s, %s or %s", logs.AllLogs, logs.OutLogs, logs.ErrLogs)
			}

			has, err := apps.HasAny()
			if err != nil {
				return err
			}

			if !has {
				fmt.Println(common.NoAppsMessage)
				return nil
			}

			var appName string
			if len(args) != 0 {
				appName = args[0]
			}

			entry := tui.FlagOrPromptEntry{
				Value:        appName,
				TUIFunc:      tui.NamePicker,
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

			return viewLogs(cmd.Context(), *app, logType)
		},
	}
	cmd.Flags().StringVar(&logType, "type", logs.AllLogs,
		fmt.Sprintf("type of logs to show (one of: %s)", strings.Join(logs.ValidTypes, ", ")))

	return cmd
}

func viewLogs(ctx context.Context, app apps.App, logType logs.LogType) error {
	if !app.IsRunning() {
		return logs.PrintLines(app, logType)
	}

	fmt.Println(tml.Sprintf("<yellow>▶ Streaming logs for app: %s. You can stop the streaming with CTRL+C, the process won't be interrupted</yellow>", app.Name))

	ctx, cancelFunc := context.WithCancel(ctx)
	defer cancelFunc()

	stream := logs.Stream(ctx, app, logType)

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	statusTick := ticker.C

	// printed once the remaining logs of the finished app are printed
	var completedMsg string
	var waitedForResult bool

	for {
		select {
		case <-statusTick:
			current, err := apps.Get(app.Name)
			if err != nil {
				if errors.Is(err, apps.ErrNotFound) {
					util.DebugLog("app does not exist anymore")
					fmt.Fprintln(os.Stderr, tml.Sprintf("<red>%s</red>", "app was removed"))
					return nil
				}
				util.DebugLog("failed to read app status: %v", err)
				continue
			}
			if current.IsRunning() {
				continue
			}
			if current.ExitCode == nil && !waitedForResult {
				// the process is gone but its result is not recorded yet (the background process
				// records it right after the app exits): give it one more tick
				waitedForResult = true
				continue
			}
			completedMsg = formatCompleted(current)
			statusTick = nil
			stream.Finish()
		case log, ok := <-stream.Logs:
			if !ok {
				if completedMsg != "" {
					fmt.Println(completedMsg)
				}
				return nil
			}
			if log.IsErr {
				fmt.Fprintln(os.Stderr, tml.Sprintf("<red>%s</red>", log.Value)) // no lint // handling this error is not needed
				continue
			}
			fmt.Println(log.Value)
		case <-ctx.Done():
			return nil
		}
	}
}

func formatCompleted(app *apps.App) string {
	status := common.AppStatusPretty[app.Status]
	if app.ExitCode != nil {
		status = fmt.Sprintf("%s (%d)", status, *app.ExitCode)
	}
	if app.Status == common.AppStatusFailed {
		return tml.Sprintf("<red>Process completed with status: %s</red>", status)
	}
	return tml.Sprintf("<green>Process completed with status: %s</green>", status)
}
