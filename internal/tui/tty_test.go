package tui

import (
	"errors"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsNoTTY(t *testing.T) {
	if tty, err := os.Open("/dev/tty"); err == nil {
		_ = tty.Close()
		t.Skip("a terminal is attached, the prompt would wait for input")
	}

	// the prompts fall back to flags and defaults when there is no terminal: the error of
	// the prompt library must be recognized, or every non-interactive use breaks
	_, err := OnBool("question?")
	require.Error(t, err)
	require.True(t, IsNoTTY(err), "unrecognized error: %v", err)

	value := ""
	err = ResolveFlagsOrPrompt(FlagOrPromptEntry{
		TUIFunc:      TextWithPlaceholder("title", "placeholder"),
		ValidateFunc: func(string) error { return nil },
		SetFunc:      func(v string) { value = v },
	})
	require.NoError(t, err, "no terminal must not be an error")
	require.Empty(t, value)

	require.False(t, IsNoTTY(nil))
	require.False(t, IsNoTTY(errors.New("boom")))
}
