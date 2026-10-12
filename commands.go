package main

import "fmt"

type command struct {
	name string
	args []string
}

type commands struct {
	handler map[string]func(s *state, cmd command) error
}

func (c *commands) run(s *state, cmd command) error {
	f, ok := c.handler[cmd.name]
	if !ok {
		return fmt.Errorf("Command Doesnt Exist")
	}
	err := f(s, cmd)
	if err != nil {
		return err
	}
	return nil
}

func (c *commands) register(name string, f func(s *state, cmd command) error) {
	c.handler[name] = f
}
