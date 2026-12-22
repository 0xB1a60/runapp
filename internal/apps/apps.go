package apps

import (
	"path"
	"time"

	"github.com/bytedance/sonic"

	"github.com/0xB1a60/runapp/internal/common"
	"github.com/0xB1a60/runapp/internal/util"
)

type App struct {
	Name   string           `json:"name" yaml:"name"`
	Mode   common.RunMode   `json:"mode" yaml:"mode"`
	Status common.AppStatus `json:"status" yaml:"status"`

	Command string `json:"command" yaml:"command"`
	PID     int    `json:"pid" yaml:"pid"`
	// ProcessIdentity tells the app's process apart from a later process with the same PID
	ProcessIdentity string   `json:"process_identity,omitempty" yaml:"process_identity,omitempty"`
	CWD             string   `json:"cwd" yaml:"cwd"`
	Env             []string `json:"env" yaml:"env"`

	ConfigPath string `json:"config_path" yaml:"config_path"`
	StdoutPath string `json:"stdout_path" yaml:"stdout_path"`
	StderrPath string `json:"stderr_path" yaml:"stderr_path"`

	StartedAt  *time.Time `json:"started_at" yaml:"started_at"`
	ExitCode   *int       `json:"exit_code" yaml:"exit_code"`
	FinishedAt *time.Time `json:"finished_at" yaml:"finished_at"`
}

func (app *App) SaveToFile() error {
	homeDir, err := util.HomeDirPath()
	if err != nil {
		return err
	}

	b, err := sonic.Marshal(app)
	if err != nil {
		return err
	}

	if err := util.WriteFile(path.Join(homeDir, app.Name, common.FileConfig), b); err != nil {
		return err
	}
	return nil
}

// IsCurrentRun reports whether the stored config still describes the run of the process with the
// given pid: once the app is restarted, re-created or removed, a finishing older run must not
// overwrite the new state
func (app *App) IsCurrentRun(pid int) bool {
	stored, err := read(app.Name)
	if err != nil {
		util.DebugLog("cannot read the stored config of %s: %v", app.Name, err)
		return false
	}
	return stored.PID == pid
}

// because runapp is daemon-less sometimes processes will be killed from the outside and runapp will show them as running
func (app *App) checkAndCorrectStatus() {
	if app.Status == common.AppStatusRunning && !util.ProcessAlive(app.PID, app.ProcessIdentity) {
		app.Status = common.AppStatusFailed
		if app.ExitCode != nil && *app.ExitCode == 0 {
			app.Status = common.AppStatusSuccess
		}
		// the background process may have recorded the real result since the config was read:
		// only persist the correction if the stored state is still the stale one
		stored, err := read(app.Name)
		if err != nil || stored.Status != common.AppStatusRunning || stored.PID != app.PID {
			return
		}
		if err := app.SaveToFile(); err != nil {
			util.DebugLog("error saving app to file: %v", err)
		}
	}
}

func (app *App) IsRunning() bool {
	return app.Status == common.AppStatusRunning || app.Status == common.AppStatusStarting
}
