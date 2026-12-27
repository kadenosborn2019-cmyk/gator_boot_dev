package main

import (
	"context"
	"errors"
	"fmt"
)

type command struct {
	Name string
	Args []string
}

type commands struct {
	registerdCommands map[string]func(*state, command) error
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.registerdCommands[name] = f
}

func (c *commands) run(s *state, cmd command) error {
	f, ok := c.registerdCommands[cmd.Name]
	if !ok {
		return errors.New("command not found")
	}
	return f(s, cmd)
}

func agg(s *state, cmd command) error {
	rss, err := fetchFeed(context.Background(), `https://www.wagslane.dev/index.xml`)
	if err != nil {
		return err
	}
	fmt.Printf("%v\n", rss)
	return nil
}
