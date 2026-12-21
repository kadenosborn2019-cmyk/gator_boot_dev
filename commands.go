package main

import "errors"

type command struct {
	name string
	args []string
}

type commands struct {
	registerdCommands map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	f, ok := c.registerdCommands[cmd.name]
	if !ok {
		return errors.New("command not found")
	}
	return f(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.registerdCommands[name] = f
}
