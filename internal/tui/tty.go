package tui

import (
	"strings"
)

// IsNoTTY reports whether a prompt failed because there is no terminal to prompt on
// (e.g. runapp is used from a script): callers then fall back to flags and defaults.
// Bubble Tea has no sentinel error for it, only this message.
func IsNoTTY(err error) bool {
	return err != nil && strings.Contains(err.Error(), "could not open TTY")
}
