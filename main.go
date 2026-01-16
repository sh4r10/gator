package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"
	"github.com/sh4r10/gator/internal/config"
	"github.com/sh4r10/gator/internal/database"
)

type state struct {
	config *config.Config
	db     *database.Queries
}

func main() {
	programState := state{}
	conf, err := config.Read()
	if err != nil {
		fmt.Printf("error reading gator config: %v", err)
		os.Exit(1)
	}

	dbConn, err := sql.Open("postgres", conf.DBURL)
	if err != nil {
		fmt.Println("Unable to open a DB connection")
		os.Exit(1)
	}
	defer dbConn.Close()
	queries := database.New(dbConn)

	programState = state{
		config: &conf,
		db:     queries,
	}

	cmds := commands{
		handlers: make(map[string]func(*state, command) error),
	}

	cmds.register("login", handlerLogin)
	cmds.register("register", handlerCreateUser)
	cmds.register("reset", handlerResetUsers)
	cmds.register("users", handlerGetUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollowFeed))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))

	programState.db = queries

	// parsing args
	args := os.Args
	if len(args) < 2 {
		fmt.Println("Usage: cli <command> [args...]")
		os.Exit(1)
	}

	cmd := command{
		name: args[1],
		args: args[2:],
	}

	err = cmds.run(&programState, cmd)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
