package main

import (
	"context"
	"fmt"

	"github.com/sh4r10/gator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, c command) error {
		user, err := s.db.GetUserByName(context.Background(), s.config.CurrentUsername)
		if err != nil {
			return fmt.Errorf("Unable to find current user, confirm that you are logged in.")
		}
		return handler(s, c, user)
	}
}
