package main

import (
	"fmt"
	"os"
	"errors"

	"github.com/octavio-js/gator/internal/command"
	"github.com/octavio-js/gator/internal/config"
	"github.com/octavio-js/gator/internal/state"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Printf("error reading config file: %v\n", err)
		panic(err)
	}

	state := state.State{Cfg: &cfg}
	commands := command.NewCommands()
	commands.Register("login", command.HandlerLogin)

	if len(os.Args) < 2 {
		newErr := errors.New("not enough arguments given")
		fmt.Println(newErr)
		panic(newErr)
	}

	cmdName := os.Args[1]
	cmdArgs := os.Args[2:]
	newCommand := command.Command{Name: cmdName, Arguments: cmdArgs}

	err = commands.Run(&state, newCommand)
	if err != nil {
		fmt.Println(err)
		panic(err)
	}
}
