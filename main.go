package main

import (
	"database/sql"
	"fmt"
	"os"
	"slices"

	"github.com/kradmoned/gator/internal/config"
	"github.com/kradmoned/gator/internal/database"
	_ "github.com/lib/pq"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}

func main() {
	userConfig, err := config.Read()
	if err != nil {
		fmt.Printf("Error Reading Config %v\n", err)
		os.Exit(1)
	}
	db, err := sql.Open("postgres", userConfig.Dburl)
	dbQuerie := database.New(db)
	currentState := state{
		db:  dbQuerie,
		cfg: &userConfig,
	}

	runner := commands{
		handler: make(map[string]func(s *state, cmd command) error),
	}
	runner.register("login", handlerLogin)
	runner.register("register", handlerRegister)
	runner.register("reset", handlerReset)
	runner.register("users", handlerGetUsers)
	runner.register("agg", handlerAgg)
	runner.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	runner.register("feeds", handlerFeeds)
	runner.register("follow", middlewareLoggedIn(handlerFollow))
	runner.register("following", middlewareLoggedIn(handlerFollowing))
	runner.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	args := os.Args
	if len(args) < 2 {
		fmt.Println("No arguments")
		os.Exit(1)
	}
	err = runner.run(&currentState, command{
		name: args[1],
		args: slices.Clone(args[2:]), //Here i am cloning to prevent any kind of modification
	})
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

}
