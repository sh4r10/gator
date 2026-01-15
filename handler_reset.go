package main

import (
	"context"
	"fmt"
)

func handlerResetUsers(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("Usage: gator reset")
	}
	err := s.db.DropAllUsers(context.Background())
	if err != nil {
		return fmt.Errorf("Unable to delete all users, something went wrong.")
	}

	fmt.Println("All registered users were removed.")
	return nil
}
