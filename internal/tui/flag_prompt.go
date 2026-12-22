package tui

import (
	"errors"
	"fmt"

	"charm.land/huh/v2"
)

var (
	ErrStop = fmt.Errorf("stop")
)

type FlagOrPromptEntry struct {
	Value string

	TUIFunc      func() (*string, error)
	ValidateFunc func(string) error
	SetFunc      func(value string)
}

func ResolveFlagsOrPrompt(values ...FlagOrPromptEntry) error {
	for _, value := range values {
		if len(value.Value) == 0 {
			val, err := value.TUIFunc()
			if err != nil {
				if errors.Is(err, huh.ErrUserAborted) {
					return ErrStop
				}
				if IsNoTTY(err) {
					if err := value.ValidateFunc(value.Value); err != nil {
						return err
					}
					continue
				}
				return err
			}
			value.SetFunc(*val)
			continue
		}

		if err := value.ValidateFunc(value.Value); err != nil {
			return err
		}
	}
	return nil
}
