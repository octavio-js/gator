package command

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/octavio-js/gator/internal/database"
	"github.com/octavio-js/gator/internal/state"
	"github.com/octavio-js/gator/internal/rss"
)

func HandlerLogin(state *state.State, cmd Command) (e error) {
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

func HandlerRegister(state *state.State, cmd Command) (e error) {
	if len(cmd.Arguments) == 0 {
		return errors.New("no name given")
	}

	newUser := database.User{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Arguments[0],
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

func HandlerReset(state *state.State, cmd Command) (e error) {
	deleteErr := state.DB.DeleteUsers(context.Background())
	if deleteErr != nil {
		return deleteErr
	}

	fmt.Println("All users from the database have been deleted!")
	return nil
}

func HandlerUsers(state *state.State, cmd Command) (e error) {
	usernames, getErr := state.DB.GetUsers(context.Background())
	if getErr != nil {
		return getErr
	}

	if len(usernames) == 0 {
		fmt.Println("No users in the database!")
		return nil
	}

	for _, username := range usernames {
		str := fmt.Sprintf("* %s", username)
		if username == state.Cfg.CurrentUserName {
			str += " (current)"
		}
		fmt.Println(str)
	}

	return nil
}

func HandlerAgg(state *state.State, cmd Command) (e error) {
	url := "https://www.wagslane.dev/index.xml"
	feed, err := rss.FetchFeed(context.Background(), url)
	if err != nil {
		return err
	}

	fmt.Println(feed)

	return nil
}
