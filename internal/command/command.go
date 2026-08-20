package command

import (
	"errors"
	"github.com/octavio-js/gator/internal/state"
)

type Command struct {
	Name      string
	Arguments []string
}

type Commands struct {
	Commands map[string]func(*state.State, Command) error
}

func (c *Commands) Run(state *state.State, cmd Command) (err error) {
	if _, ok := c.Commands[cmd.Name]; !ok {
		return errors.New("command not found")
	}

	runErr := c.Commands[cmd.Name](state, cmd)
	if runErr != nil {
		return runErr
	}

	return nil
}

func (c *Commands) Register(name string, f func(*state.State, Command) error) {
	c.Commands[name] = f
}

func NewCommands() Commands {
	return Commands{
		Commands: make(map[string]func(*state.State, Command) error),
	}
}
