package cli

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"github.com/liamg/tml"
	"github.com/spf13/cobra"

	"github.com/0xB1a60/runapp/internal/apps"
	"github.com/0xB1a60/runapp/internal/common"
	"github.com/0xB1a60/runapp/internal/logs"
	"github.com/0xB1a60/runapp/internal/tui"
	"github.com/0xB1a60/runapp/internal/util"
)

func buildRestartCmd() *cobra.Command {
	var skipLogs bool

	cmd := &cobra.Command{
		Use:          "restart",
		SilenceUsage: true,
		Short:        "Restart an app",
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

			if app.IsRunning() {
				doRestart, err := tui.OnBool("App is already running, do you want to restart it?")
				if err != nil {
					util.DebugLog("failed to create restart confirmation")
					return fmt.Errorf("%s", tml.Sprintf("app is running and cannot be restarted. Use <magenta>runapp kill %s</magenta> to stop it", app.Name))
				}
				if !doRestart {
					return nil
				}
				if err := killApp(cmd.Context(), app); err != nil {
					return err
				}
			}

			if err := prepareRestart(app); err != nil {
				return err
			}

			if err := runApp(*app); err != nil {
				return err
			}

			if skipLogs {
				return nil
			}
			return viewLogs(cmd.Context(), *app, logs.AllLogs)
		},
	}
	cmd.Flags().BoolVar(&skipLogs, "skip-logs", false, "skip logs streaming after restart")
	return cmd
}

// prepareRestart clears the logs and the state of the previous run
func prepareRestart(app *apps.App) error {
	// the logs may be gone already (e.g. the previous run failed early or they were deleted)
	for _, logPath := range []string{app.StderrPath, app.StdoutPath} {
		if err := os.Remove(logPath); err != nil && !os.IsNotExist(err) {
			return err
		}
	}

	app.Status = common.AppStatusStarting
	app.ExitCode = nil
	app.PID = -1
	app.ProcessIdentity = ""
	return app.SaveToFile()
}

func runApp(app apps.App) error {
	pid, err := startBackground(app.Name)
	if err != nil {
		return err
	}

	fmt.Println(tml.Sprintf("<italic>%s</italic> started with PID: %d", app.Name, pid))
	return nil
}

// startBackground starts the detached background process that runs the app and returns its PID
func startBackground(name string) (int, error) {
	cmd := exec.Command(os.Args[0], "background", name)
	cmd.Env = os.Environ()

	// the background process outlives this one: it must not hold on to our stdout/stderr
	// (a pipe reading our output would only see EOF once the app exits)
	if util.IsDebug() {
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
	}

	cmd.Stdin = nil
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true, // start new session
	}

	if err := cmd.Start(); err != nil {
		return 0, err
	}
	pid := cmd.Process.Pid
	// the process is detached, nothing waits for it
	if err := cmd.Process.Release(); err != nil {
		util.DebugLog("failed to release background process: %v", err)
	}
	return pid, nil
}
