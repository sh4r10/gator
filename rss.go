package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Unable to create request, please check the URL.")
	}

	req.Header.Add("User-Agent", "gator")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Unable to fetch feed, something went wrong.")
	}
	defer res.Body.Close()

	var feed RSSFeed
	dataBytes, err := io.ReadAll(res.Body)

	if err = xml.Unmarshal(dataBytes, &feed); err != nil {
		return nil, fmt.Errorf("Unable to parse the feed, something went wrong.")
	}

	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)

	for i, entry := range feed.Channel.Item {
		entry.Title = html.UnescapeString(entry.Title)
		entry.Description = html.UnescapeString(entry.Description)
		feed.Channel.Item[i] = entry
	}

	return &feed, nil
}
