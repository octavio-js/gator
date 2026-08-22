package command

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/octavio-js/gator/internal/database"
	"github.com/octavio-js/gator/internal/state"
)

func HandlerLogin(state *state.State, cmd Command) (err error) {
	if len(cmd.Arguments) == 0 {
		return errors.New("no username given")
	}

	if _, getErr := state.DB.GetUser(context.Background(), cmd.Arguments[0]); getErr != nil {
		return getErr
	}

	setErr := state.Cfg.SetUser(cmd.Arguments[0])
	if setErr != nil {
		return setErr
	}

	fmt.Printf("Username '%s' has been set successfully to the config file!\n", cmd.Arguments[0])
	return nil
}

func HandlerRegister(state *state.State, cmd Command) (err error) {
	if len(cmd.Arguments) == 0 {
		return errors.New("no name given")
	}

	newUser := database.User{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name: cmd.Arguments[0],
	}
	_, createErr := state.DB.CreateUser(context.Background(), database.CreateUserParams(newUser))
	if createErr != nil {
		return createErr
	}

	setErr := state.Cfg.SetUser(cmd.Arguments[0])
	if setErr != nil {
		return setErr
	}

	fmt.Printf("User '%s' was created successfully!\n", cmd.Arguments[0])
	return nil
}

func HandlerReset(state *state.State, cmd Command) (err error) {
	deleteErr := state.DB.DeleteUsers(context.Background())
	if deleteErr != nil {
		return deleteErr
	}

	fmt.Println("All users from the database have been deleted!")
	return nil
}
