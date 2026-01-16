package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/sh4r10/gator/internal/database"
)

func printPost(post database.Post) {
	fmt.Println()
	fmt.Printf("Title: %v\n", post.Title)
	fmt.Printf("URL: %v\n", post.Url)
	fmt.Printf("Published Date: %v\n", post.PublishedAt.Local())
	if post.Description.Valid {
		fmt.Printf("Description: %v\n", post.Description.String)
	}
	fmt.Println()
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	if len(cmd.args) > 1 {
		return fmt.Errorf("Usage: gator browse <limit?>")
	}
	var limit int32 = 2
	if len(cmd.args) == 1 {
		parsedInt, err := strconv.Atoi(cmd.args[0])
		if err != nil {
			return fmt.Errorf("Invalid limit parameter %v", cmd.args[0])
		}
		limit = int32(parsedInt)
	}

	params := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  limit,
	}

	userPosts, err := s.db.GetPostsForUser(context.Background(), params)
	if err != nil {
		return fmt.Errorf("Failed to fetch posts: %w", err)
	}

	for _, post := range userPosts {
		printPost(post)
	}
	return nil
}
