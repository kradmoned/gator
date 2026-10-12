package main

import (
	"fmt"
	"os"
	"slices"

	"github.com/kradmoned/gator/interal/config"
)

type state struct {
	cfg *config.Config
}

func main() {
	userConfig, err := config.Read()
	if err != nil {
		print(err)
	}
	currentState := state{
		cfg: &userConfig,
	}
	runner := commands{
		handler: make(map[string]func(s *state, cmd command) error),
	}
	runner.register("login", handlerLogin)
	args := os.Args
	if len(args) < 2 {
		fmt.Println("No arguments")
		os.Exit(1)
	}
	err = runner.run(&currentState, command{
		name: args[1],
		args: slices.Clone(args[2:]),
	})
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

}
