package util

import (
	"bufio"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
)

func ExecuteCommand(command string, logToDebug bool) error {
	args := append(GetShellArgs(), command)

	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = os.Environ()

	if !logToDebug {
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}

	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return err
	}

	if err := cmd.Start(); err != nil {
		return err
	}

	// the pipes must be read completely before Wait, which closes them
	var wg sync.WaitGroup
	wg.Go(func() {
		logLines("stdout", stdoutPipe)
	})
	wg.Go(func() {
		logLines("stderr", stderrPipe)
	})
	wg.Wait()

	return cmd.Wait()
}

func logLines(name string, r io.Reader) {
	reader := bufio.NewReader(r)
	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			DebugLog("%s: %s", name, strings.TrimSuffix(line, "\n"))
		}
		if err != nil {
			if err != io.EOF {
				DebugLog("error reading %s: %v", name, err)
			}
			return
		}
	}
}
