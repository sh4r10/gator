package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sh4r10/gator/internal/database"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("the login handler expects a single argument, the username.")
	}
	username := cmd.args[0]
	user, err := s.db.GetUserByName(context.Background(), username)
	if err != nil {
		return fmt.Errorf("User %v does not exist", username)
	}

	if err = s.config.SetUser(user.Name); err != nil {
		return err
	}
	fmt.Printf("User %s has logged in.\n", user.Name)
	return nil
}

func handlerCreateUser(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("the create user handler expects a single argument, the username.")
	}
	username := cmd.args[0]
	// check if user exists
	user, err := s.db.GetUserByName(context.Background(), username)
	if err == nil {
		return fmt.Errorf("User %v already exist.\n", user.Name)
	}

	params := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      username,
	}
	user, err = s.db.CreateUser(context.Background(), params)
	if err != nil {
		return err
	}

	if err = s.config.SetUser(username); err != nil {
		return err
	}

	fmt.Printf("User %v was created.\n", user.Name)
	fmt.Println(user)
	return nil
}

func handlerGetUsers(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("the users handler expects no arguments.")
	}
	users, err := s.db.GetAllUsers(context.Background())
	if err != nil {
		return fmt.Errorf("Unable to fetch users, something went wrong.")
	}

	for _, user := range users {
		fmt.Printf("* %v", user.Name)
		if s.config.CurrentUsername == user.Name {
			fmt.Print(" (current)")
		}
		fmt.Println()
	}

	return nil
}
