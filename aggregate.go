package main

import (
	"context"
	"fmt"
)

func handlerAgg(_ *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("the agg handler expects no arguments.")
	}

	feed, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return err
	}

	fmt.Println(feed)
	return nil
}
