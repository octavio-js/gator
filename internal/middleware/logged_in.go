package middleware

import (
	"context"

	"github.com/octavio-js/gator/internal/command"
	"github.com/octavio-js/gator/internal/database"
	"github.com/octavio-js/gator/internal/state"
)

func MiddlewareLoggedIn(handler func(state *state.State, cmd command.Command, user database.User) error) func(*state.State, command.Command) error {
	return func(state *state.State, cmd command.Command) (e error) {
		user, err := state.DB.GetUser(context.Background(), state.Cfg.CurrentUserName)
		if err != nil {
			return err
		}

		err = handler(state, cmd, user)
		if err != nil {
			return err
		}

		return nil
	}
}
