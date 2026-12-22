package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/0xB1a60/runapp/internal/apps"
	"github.com/0xB1a60/runapp/internal/common"
	"github.com/0xB1a60/runapp/internal/util"
)

// startFailedExitCode is recorded when the app's command could not be started at all
const startFailedExitCode = 255

// Go does not natively support fork so we let's get creative
func buildBackgroundCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                "background",
		DisableAutoGenTag:  true,
		Hidden:             true,
		DisableSuggestions: true,
		SilenceUsage:       true,
		Args:               cobra.ExactArgs(1),
		RunE: func(cobraCmd *cobra.Command, args []string) error {
			app, err := apps.Get(args[0])
			if err != nil {
				return err
			}

			sig := make(chan os.Signal, 1)
			signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
			defer signal.Stop(sig)

			return runInBackground(cobraCmd.Context(), app, sig)
		},
	}
	return cmd
}

// runInBackground runs the app's command, records its state in the app config and waits for it
// to finish; a value on sig (or a cancelled ctx) forwards SIGTERM to the command
func runInBackground(ctx context.Context, app *apps.App, sig <-chan os.Signal) error {
	stdoutFile, err := os.OpenFile(app.StdoutPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, appFilePerm)
	if err != nil {
		markStartFailed(app, err)
		return err
	}
	defer closeLog(stdoutFile)

	stderrFile, err := os.OpenFile(app.StderrPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, appFilePerm)
	if err != nil {
		markStartFailed(app, err)
		return err
	}
	defer closeLog(stderrFile)

	cmdArgs := append(util.GetShellArgs(), app.Command)

	cmd := exec.Command(cmdArgs[0], cmdArgs[1:]...)
	cmd.Env = app.Env
	cmd.Dir = app.CWD
	cmd.Stdout = stdoutFile
	cmd.Stderr = stderrFile

	if err := cmd.Start(); err != nil {
		markStartFailed(app, err)
		return err
	}

	// only now do we know the real PID of the spawned process —
	// persist that instead of this wrapper's own PID
	app.Status = common.AppStatusRunning
	app.PID = cmd.Process.Pid
	app.ProcessIdentity = ""
	if identity, err := util.ProcessIdentity(app.PID); err == nil {
		app.ProcessIdentity = identity
	} else {
		util.DebugLog("cannot identify process %d: %v", app.PID, err)
	}
	app.ExitCode = nil
	app.StartedAt = new(time.Now())
	app.FinishedAt = nil // left over from a previous run when restarted

	if err := app.SaveToFile(); err != nil {
		// nobody could manage (or kill) a process whose PID is not recorded
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		markStartFailed(app, err)
		return err
	}

	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	for {
		select {
		case s := <-sig:
			util.DebugLog("signal received: %s", s.String())
			if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
				fmt.Println("failed to send SIGTERM", err)
			}
		case <-ctx.Done():
			if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
				fmt.Println("failed to send SIGTERM", err)
			}
			ctx = context.Background() // signal once
		case err := <-done:
			markFinished(app, err)
			return nil
		}
	}
}

// markFinished records the result of the app's command, unless the app was restarted,
// re-created or removed in the meantime
func markFinished(app *apps.App, waitErr error) {
	if !app.IsCurrentRun(app.PID) {
		util.DebugLog("app %s (pid %d) is not the current run anymore, not recording its result", app.Name, app.PID)
		return
	}

	app.FinishedAt = new(time.Now())
	app.Status = common.AppStatusSuccess
	app.ExitCode = new(0)

	if waitErr != nil {
		app.Status = common.AppStatusFailed
		app.ExitCode = new(startFailedExitCode)
		if exitErr, ok := errors.AsType[*exec.ExitError](waitErr); ok {
			if status, ok := exitErr.Sys().(syscall.WaitStatus); ok {
				app.ExitCode = new(exitCode(status))
			}
		}
		writeStdErr(app.StderrPath, waitErr)
	}

	if err := app.SaveToFile(); err != nil {
		writeStdErr(app.StderrPath, err)
	}
}

// markStartFailed records that the app's command could not be started, otherwise the app would stay "starting" forever
func markStartFailed(app *apps.App, startErr error) {
	app.Status = common.AppStatusFailed
	app.ExitCode = new(startFailedExitCode)
	app.FinishedAt = new(time.Now())

	writeStdErr(app.StderrPath, startErr)
	if err := app.SaveToFile(); err != nil {
		writeStdErr(app.StderrPath, err)
	}
}

func closeLog(f *os.File) {
	if err := f.Close(); err != nil {
		fmt.Println("failed to close", f.Name(), err)
	}
}

func writeStdErr(path string, err error) {
	stderrFile, stdErr := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, appFilePerm)
	if stdErr != nil {
		fmt.Println("failed to open stderr", stdErr)
		return
	}
	defer closeLog(stderrFile)

	if _, err := stderrFile.WriteString(err.Error() + "\n"); err != nil {
		fmt.Println("failed to write stderr", err)
	}
}

// exitCode returns the exit code like a shell reports it: 128+signal for a process killed by a
// signal (WaitStatus.ExitStatus returns -1 for those)
func exitCode(status syscall.WaitStatus) int {
	if status.Signaled() {
		return 128 + int(status.Signal())
	}
	return status.ExitStatus()
}
