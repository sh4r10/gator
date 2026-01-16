package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sh4r10/gator/internal/database"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("Usage: gator agg <time between reqs>\nCan be: 1s, 1m, 1h etc.")
	}
	time_between_reqs := cmd.args[0]
	duration, err := time.ParseDuration(time_between_reqs)
	if err != nil {
		return fmt.Errorf("Invalid time between reqs: %v.", time_between_reqs)
	}

	fmt.Printf("Collecting feeds every %v\n", duration.String())
	ticker := time.NewTicker(duration)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

func scrapeFeeds(s *state) {
	feedToFetch, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return
	}

	markedFeed, err := s.db.MarkFeedFetched(context.Background(), feedToFetch.ID)
	if err != nil {
		return
	}

	feed, err := fetchFeed(context.Background(), markedFeed.Url)
	if err != nil {
		return
	}
	for _, item := range feed.Channel.Item {
		post := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       item.Title,
			Description: sql.NullString{},
			Url:         item.Link,
			FeedID:      markedFeed.ID,
		}
		if item.Description != "" {
			post.Description = sql.NullString{
				String: item.Description,
				Valid:  true,
			}
		}

		pubDate, err := parseDate(item.PubDate)
		if err != nil {
			fmt.Printf("Could not create post: %v\n", err)
			continue
		}

		post.PublishedAt = pubDate

		existingPost, err := s.db.GetPostByUrl(context.Background(), item.Link)
		if err == nil {
			fmt.Printf("Existing post: %v\n", existingPost.Title)
			continue
		}

		newPost, err := s.db.CreatePost(context.Background(), post)
		if err != nil {
			fmt.Printf("Could not create post: %v\n", err)
			continue
		}

		fmt.Printf("New post: %v\n", newPost.Title)
	}
}

func parseDate(dateString string) (time.Time, error) {
	var layouts = []string{
		time.RFC3339,
		time.RFC1123,
		time.RFC1123Z,
		"2006-01-02",
		"02-01-2006",
		"2006/01/02",
		"Jan 02, 2006",
	}

	var t time.Time
	var err error

	for _, layout := range layouts {
		t, err = time.Parse(layout, dateString)
		if err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse date: %s", dateString)
}
