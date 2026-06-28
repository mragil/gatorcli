package main

import (
	"database/sql"
	"fmt"
	"gatorcli/internal/database"
	"os"

	_ "github.com/lib/pq"
)

func main() {
	fmt.Printf("GatorCLI\n")
	cfg, err := read()
	if err != nil {
		fmt.Println("Gor error: \n", err)
	}

	var cliState state
	db, err := sql.Open("postgres", cfg.DBUrl)
	dbQueries := database.New(db)
	cliState.config = cfg
	cliState.db = dbQueries
	commands := commands{
		List: make(map[string]func(*state, command) error),
	}

	commands.register("login", handlerLogin)
	commands.register("register", handlerRegister)
	commands.register("reset", handlerReset)
	commands.register("users", handlerUsers)
	commands.register("agg", handlerAgg)
	commands.register("feeds", handlerFeeds)
	commands.register("browse", handlerBrowse)
	commands.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	commands.register("follow", middlewareLoggedIn(handlerFollow))
	commands.register("following", middlewareLoggedIn(handlerFollowing))
	commands.register("unfollow", middlewareLoggedIn(handlerUnfollow))

	arguments := os.Args
	if len(arguments) < 2 {
		fmt.Println("You need provide command name")
		os.Exit(1)
	}

	errCommand := commands.run(&cliState, command{
		Name:      arguments[1],
		Arguments: arguments[2:],
	})

	if errCommand != nil {
		fmt.Printf("Error: %v", errCommand)
		os.Exit(1)
	}

}
