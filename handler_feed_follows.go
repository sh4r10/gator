package main

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/google/uuid"
	"github.com/sh4r10/gator/internal/database"
)

func handlerFollowFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("Usage: gator follow <url>")
	}

	feedURL := cmd.args[0]

	if _, err := url.ParseRequestURI(feedURL); err != nil {
		return fmt.Errorf("Invalid URL, try again.")
	}

	feed, err := s.db.GetFieldByUrl(context.Background(), feedURL)
	if err != nil {
		return fmt.Errorf("Unable to find feed, create it with the addfeed command.")
	}

	followEntry := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}

	feedFollow, err := s.db.CreateFeedFollow(context.Background(), followEntry)
	if err != nil {
		return fmt.Errorf("Unable to follow feed, something went wrong: %w", err)
	}

	fmt.Printf("User %v now follows %v\n", feedFollow.UserName, feedFollow.FeedName)
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("Usage: gator following")
	}

	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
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

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("Usage: gator unfollow <url>")
	}

	feedURL := cmd.args[0]

	if _, err := url.ParseRequestURI(feedURL); err != nil {
		return fmt.Errorf("Invalid URL, try again.")
	}

	feed, err := s.db.GetFieldByUrl(context.Background(), feedURL)
	if err != nil {
		return fmt.Errorf("Unable to find requested feed.")
	}

	params := database.DeleteFeedFollowForUserParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}

	err = s.db.DeleteFeedFollowForUser(context.Background(), params)
	if err != nil {
		return fmt.Errorf("Unable to unfollow feed, something went wrong: %w", err)
	}

	fmt.Printf("User %v no longer follows %v\n", user.Name, feed.Name)
	return nil
}
