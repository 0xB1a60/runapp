package util

import (
	"os"
	"path/filepath"
)

const defaultShell = "/bin/sh"

// knownShells are the shell names that understand "<shell> -c <command>"
var knownShells = map[string]struct{}{
	"sh":   {},
	"ash":  {},
	"bash": {},
	"dash": {},
	"zsh":  {},
	"ksh":  {},
	"fish": {},
	"tcsh": {},
	"csh":  {},
}

// GetShellArgs returns the shell invocation used to run a command: the user's $SHELL
// when it is a known shell (wherever it is installed), /bin/sh otherwise
func GetShellArgs() []string {
	shell := os.Getenv("SHELL")
	if filepath.IsAbs(shell) {
		if _, ok := knownShells[filepath.Base(shell)]; ok {
			return []string{shell, "-c"}
		}
	}
	return []string{defaultShell, "-c"}
}
