package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"regexp"
	"syscall"

	"github.com/charmbracelet/huh"
	petname "github.com/dustinkirkland/golang-petname"
	"github.com/liamg/tml"
	"github.com/spf13/cobra"

	"github.com/0xB1a60/runapp/internal/apps"
	"github.com/0xB1a60/runapp/internal/common"
	"github.com/0xB1a60/runapp/internal/logs"
	"github.com/0xB1a60/runapp/internal/tui"
	"github.com/0xB1a60/runapp/internal/util"
)

func buildRunCmd() *cobra.Command {
	isSystemdUsed := util.IsSystemd()

	var runOnBoot bool
	var command string
	var skipLogs bool
	var skipSystemdWarning bool

	cmd := &cobra.Command{
		Use:          "run",
		SilenceUsage: true,
		Short:        "Run an app",
		Args:         cobra.RangeArgs(0, 1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var appName string
			if len(args) != 0 {
				appName = args[0]
			}

			entry := tui.FlagOrPromptEntry{
				Value:        appName,
				TUIFunc:      nameTextInput,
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

			// without a TTY the prompt is skipped and the name stays empty:
			// fall back to a generated name, like the prompt's placeholder does
			if len(appName) == 0 {
				appName = petname.Generate(3, "_")
			}

			if isSystemdUsed {
				if !runOnBoot {
					if value, err := tui.OnBool("Do you want your app to start on boot?"); err != nil {
						util.DebugLog("error while building on-boot: %s", err)
					} else {
						runOnBoot = value
					}
				}

				if runOnBoot && !skipSystemdWarning && !util.FileExists(common.SystemdSvcPath) {
					continueWithoutSystemd, err := tui.OnBool(fmt.Sprintf("Systemd svc: %s does not exist, are you sure want to continue?", common.SystemdSvcPath))
					if err != nil {
						util.DebugLog("error while building systemd svc: %s", err)
					} else {
						if !continueWithoutSystemd {
							return nil
						}
					}
				}
			}

			entry = tui.FlagOrPromptEntry{
				Value:        command,
				TUIFunc:      commandText,
				ValidateFunc: commandValidateFunc,
				SetFunc: func(value string) {
					command = value
				},
			}
			if err := tui.ResolveFlagsOrPrompt(entry); err != nil {
				if errors.Is(err, tui.ErrStop) {
					return nil
				}
				return err
			}

			if existingApp, err := apps.Get(appName); err == nil {
				if existingApp.IsRunning() && util.PidExists(existingApp.PID) {

					doRestart, err := tui.OnBool("App is already running, do you want to kill it?")
					if err != nil {
						util.DebugLog("failed to create run confirmation")
						return errors.New(tml.Sprintf("app is already running. Use <magenta>runapp kill %s</magenta> to stop it", appName))
					}
					if !doRestart {
						return nil
					}
					if err := killApp(cmd.Context(), existingApp); err != nil {
						return err
					}
				}
			}

			runMode := common.RunModeOnce
			if runOnBoot {
				runMode = common.RunModeOnBoot
			}

			return createAndRunApp(cmd.Context(), appName, runMode, command, skipLogs)
		},
	}
	cmd.Flags().BoolVar(&runOnBoot, "start-on-boot", false, "automatically start the app on boot")
	cmd.Flags().BoolVar(&skipLogs, "skip-logs", false, "skip logs streaming after start")

	if isSystemdUsed {
		cmd.Flags().BoolVar(&skipSystemdWarning, "skip-systemd-warning", false, "suppress warning if systemd service is not detected")
	}

	cmd.Flags().StringVar(&command, "command", "", "command that will be executed")
	return cmd
}

const (
	nameMinLength = 2
	nameMaxLength = 100
)

func nameTextInput() (*string, error) {
	placeholder := petname.Generate(3, "_")

	var value string
	form := huh.NewForm(huh.NewGroup(
		huh.NewText().
			Title("Name:").
			Placeholder(placeholder).
			CharLimit(nameMaxLength).
			Lines(1).
			Validate(nameValidateFunc).
			Value(&value),
	)).WithTheme(huh.ThemeBase())
	if err := form.Run(); err != nil {
		return nil, err
	}

	if len(value) == 0 {
		return &placeholder, nil
	}
	return &value, nil
}

func nameValidateFunc(value string) error {
	if len(value) == 0 {
		return nil
	}

	if len(value) < nameMinLength {
		return fmt.Errorf("name must be at least %d characters long", nameMinLength)
	}

	if len(value) > nameMaxLength {
		return fmt.Errorf("name must be less than %d characters long", nameMaxLength)
	}

	match, _ := regexp.MatchString("^[a-z0-9_-]+$", value)
	if !match {
		return fmt.Errorf("name must only contain lowercase, alphanumeric and -_")
	}
	return nil
}

func commandText() (*string, error) {
	var value string
	form := huh.NewForm(huh.NewGroup(
		huh.NewText().
			Title("Command:").
			Lines(1).
			Validate(commandValidateFunc).
			Value(&value),
	)).WithTheme(huh.ThemeBase())
	if err := form.Run(); err != nil {
		return nil, err
	}
	return &value, nil
}

func commandValidateFunc(value string) error {
	if len(value) == 0 {
		return fmt.Errorf("value must not be empty")
	}
	return nil
}

const (
	// app directories hold the app's environment and logs, keep them private to the user
	appDirPerm  = 0o700
	appFilePerm = 0o600
)

// createApp (re)creates the app directory with empty log files and the app config
func createApp(name string, mode common.RunMode, command string) (*apps.App, error) {
	// the app directory is wiped below, an empty or invalid name would wipe
	// the whole runapp directory (or escape it)
	if len(name) == 0 {
		return nil, errors.New("name must not be empty")
	}
	if err := nameValidateFunc(name); err != nil {
		return nil, err
	}

	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	homeDir, err := util.HomeDirPath()
	if err != nil {
		return nil, err
	}

	runDir := path.Join(homeDir, name)
	if err := os.RemoveAll(runDir); err != nil {
		return nil, err
	}

	if err := os.MkdirAll(runDir, appDirPerm); err != nil {
		return nil, err
	}

	stdoutPath := path.Join(runDir, common.FileStdOut)
	if err := createEmptyFile(stdoutPath); err != nil {
		return nil, err
	}

	stdErrPath := path.Join(runDir, common.FileStdErr)
	if err := createEmptyFile(stdErrPath); err != nil {
		return nil, err
	}

	app := &apps.App{
		Name:       name,
		Mode:       mode,
		Status:     common.AppStatusStarting,
		Command:    command,
		PID:        -1,
		CWD:        cwd,
		Env:        os.Environ(),
		ConfigPath: runDir,
		StderrPath: stdErrPath,
		StdoutPath: stdoutPath,
	}

	if err := app.SaveToFile(); err != nil {
		return nil, err
	}
	return app, nil
}

func createEmptyFile(name string) error {
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, appFilePerm)
	if err != nil {
		return err
	}
	return f.Close()
}

func createAndRunApp(ctx context.Context, name string, mode common.RunMode, command string, skipLogs bool) error {
	util.DebugLog("Starting: %s with mode: %s and command: %s", name, string(mode), command)

	app, err := createApp(name, mode, command)
	if err != nil {
		return err
	}

	cmd := exec.Command(os.Args[0], "background", name)
	cmd.Env = os.Environ()

	if util.IsDebug() {
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
	} else {
		cmd.Stdout = nil
		cmd.Stderr = nil
	}

	cmd.Stdin = nil
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true, // start new session
	}

	if err := cmd.Start(); err != nil {
		return err
	}

	fmt.Println(tml.Sprintf("<italic>%s</italic> started with PID: %d", app.Name, cmd.Process.Pid))

	if skipLogs {
		return nil
	}
	return viewLogs(ctx, *app, logs.AllLogs)
}
