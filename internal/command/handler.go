package command

import (
	"errors"
	"fmt"
	"github.com/octavio-js/gator/internal/state"
)

func HandlerLogin(state *state.State, cmd Command) (err error) {
	if len(cmd.Arguments) == 0 {
		return errors.New("no username given")
	}

	setErr := state.Cfg.SetUser(cmd.Arguments[0])
	if setErr != nil {
		return setErr
	}

	fmt.Printf("Username '%s' has been set successfully!\n", cmd.Arguments[0])
	return nil
}
