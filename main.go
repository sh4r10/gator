package main

import (
	"fmt"
	"os"

	"github.com/sh4r10/gator/internal/config"
)

type state struct {
	config *config.Config
}

func main() {
	s := state{}
	conf, err := config.Read()
	if err != nil {
		fmt.Printf("error reading gator config: %w", err)
		os.Exit(1)
	}

	s.config = &conf

	cmds := commands{
		handlers: make(map[string]func(*state, command) error),
	}

	cmds.register("login", handlerLogin)

	args := os.Args
	if len(args) < 2 {
		fmt.Println("Usage: cli <command> [args...]")
		os.Exit(1)
	}

	cmd := command{
		name: args[1],
		args: args[2:],
	}

	err = cmds.run(&s, cmd)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
