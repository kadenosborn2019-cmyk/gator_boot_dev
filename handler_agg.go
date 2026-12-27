package main

import (
	"context"
	"fmt"
)

func agg(s *state, cmd command) error {
	rss, err := fetchFeed(context.Background(), `https://www.wagslane.dev/index.xml`)
	if err != nil {
		return err
	}
	fmt.Printf("%v\n", rss)
	return nil
}
