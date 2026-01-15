package main

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/google/uuid"
	"github.com/sh4r10/gator/internal/database"
)

func handlerAddFeed(s *state, cmd command) error {
	if len(cmd.args) != 2 {
		return fmt.Errorf("Usage: gator addfeed <name> <url>")
	}

	if _, err := url.ParseRequestURI(cmd.args[1]); err != nil {
		return fmt.Errorf("Invalid URL, try again.")
	}

	currentUser, err := s.db.GetUserByName(context.Background(), s.config.CurrentUsername)
	if err != nil {
		return fmt.Errorf("Unable to find current user, confirm that you are logged in.")
	}

	feedParams := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
		Url:       cmd.args[1],
		UserID:    currentUser.ID,
	}

	feed, err := s.db.CreateFeed(context.Background(), feedParams)
	if err != nil {
		return fmt.Errorf("Unable to create new feed, something went wrong: %w", err)
	}

	followEntry := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    currentUser.ID,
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

func handlerFollowFeed(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("Usage: gator follow <url>")
	}

	feedURL := cmd.args[0]

	if _, err := url.ParseRequestURI(feedURL); err != nil {
		return fmt.Errorf("Invalid URL, try again.")
	}

	currentUser, err := s.db.GetUserByName(context.Background(), s.config.CurrentUsername)
	if err != nil {
		return fmt.Errorf("Unable to find current user, confirm that you are logged in.")
	}

	feed, err := s.db.GetFieldByUrl(context.Background(), feedURL)
	if err != nil {
		return fmt.Errorf("Unable to find feed, create it with the addfeed command.")
	}

	followEntry := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    currentUser.ID,
		FeedID:    feed.ID,
	}

	feedFollow, err := s.db.CreateFeedFollow(context.Background(), followEntry)
	if err != nil {
		return fmt.Errorf("Unable to follow feed, something went wrong: %w", err)
	}

	fmt.Printf("User %v now follows %v\n", feedFollow.UserName, feedFollow.FeedName)
	return nil
}

func handlerFollowing(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("Usage: gator following")
	}

	currentUser, err := s.db.GetUserByName(context.Background(), s.config.CurrentUsername)
	if err != nil {
		return fmt.Errorf("Unable to find current user, confirm that you are logged in.")
	}

	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), currentUser.ID)
	if err != nil {
		return fmt.Errorf("Unable to find feeds for current user, something went wrong: %w", err)
	}

	if len(feeds) == 0 {
		fmt.Println("You are not following any feeds yet.")
	}

	for _, feed := range feeds {
		fmt.Printf("%v\t\t%v\n", feed.FeedName, feed.FeedUrl)

	}

	return nil
}
