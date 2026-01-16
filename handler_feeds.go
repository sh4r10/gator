package main

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/google/uuid"
	"github.com/sh4r10/gator/internal/database"
)

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 2 {
		return fmt.Errorf("Usage: gator addfeed <name> <url>")
	}

	if _, err := url.ParseRequestURI(cmd.args[1]); err != nil {
		return fmt.Errorf("Invalid URL, try again.")
	}

	feedParams := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
		Url:       cmd.args[1],
		UserID:    user.ID,
	}

	feed, err := s.db.CreateFeed(context.Background(), feedParams)
	if err != nil {
		return fmt.Errorf("Unable to create new feed, something went wrong: %w", err)
	}

	followEntry := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}
	fmt.Println("Feed added.")
	fmt.Printf("%v\t %v\n", feed.Name, feed.Url)

	feedFollow, err := s.db.CreateFeedFollow(context.Background(), followEntry)
	if err != nil {
		return fmt.Errorf("Unable to follow feed, something went wrong: %w", err)
	}

	fmt.Printf("User %v now follows %v\n", feedFollow.UserName, feedFollow.FeedName)

	return nil
}

func handlerFeeds(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("Usage: gator feeds")
	}

	feeds, err := s.db.GetDetailedFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("Unable to get feeds, something went wrong: %w", err)
	}

	for _, feed := range feeds {
		fmt.Printf("%v\t%v\t\t%v\n", feed.CreatorName, feed.FeedName, feed.Url)
	}
	return nil
}
