package main

import (
	"database/sql"
	"errors"
	"fmt"
	"os"

	_ "github.com/lib/pq"

	"github.com/octavio-js/gator/internal/command"
	"github.com/octavio-js/gator/internal/config"
	"github.com/octavio-js/gator/internal/database"
	"github.com/octavio-js/gator/internal/middleware"
	"github.com/octavio-js/gator/internal/state"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Printf("error reading config file: %v\n", err)
		os.Exit(1)
	}

	db, err := sql.Open("postgres", cfg.DBUrl)
	if err != nil {
		fmt.Printf("error connecting to the database: %v\n", err)
		os.Exit(1)
	}

	if err := db.Ping(); err != nil {
		fmt.Printf("error connecting to the database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	dbQueries := database.New(db)

	appState := state.State{Cfg: &cfg, DB: dbQueries}
	commands := command.NewCommands()
	commands.Register("login", command.HandlerLogin)
	commands.Register("register", command.HandlerRegister)
	commands.Register("reset", command.HandlerReset)
	commands.Register("users", command.HandlerUsers)
	commands.Register("agg", command.HandlerAgg)
	commands.Register("addfeed", middleware.MiddlewareLoggedIn(command.HandlerAddFeed))
	commands.Register("feeds", command.HandlerFeeds)
	commands.Register("follow", middleware.MiddlewareLoggedIn(command.HandlerFollow))
	commands.Register("following", middleware.MiddlewareLoggedIn(command.HandlerFollowing))
	commands.Register("unfollow", middleware.MiddlewareLoggedIn(command.HandlerUnfollow))
	commands.Register("browse", command.HandlerBrowse)

	if len(os.Args) < 2 {
		newErr := errors.New("not enough arguments given")
		fmt.Println(newErr)
		os.Exit(1)
	}

	cmdName := os.Args[1]
	cmdArgs := os.Args[2:]
	newCommand := command.Command{Name: cmdName, Arguments: cmdArgs}

	err = commands.Run(&appState, newCommand)
	if err != nil {
		fmt.Printf("error running command '%s': %v\n", cmdName, err)
		os.Exit(1)
	}
}
