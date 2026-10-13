package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kradmoned/gator/internal/database"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("Incorrect Number Of Arguments")
	}
	userName := cmd.args[0]
	//Checking if the user exists in databse
	_, err := s.db.GetUser(context.Background(), userName)
	if err != nil {
		return fmt.Errorf("user doesnt exist")
	}

	err = s.cfg.SetUser(userName)
	if err != nil {
		return err
	}
	fmt.Printf("%v has been set", userName)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("register takes one argument")
	}
	user, err := s.db.CreateUser(context.Background(),
		database.CreateUserParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Name:      cmd.args[0],
		})
	if err != nil {
		return err
	}
	err = s.cfg.SetUser(user.Name)
	if err != nil {
		return err
	}
	fmt.Printf("%s Created at %v, with name: %s", user.ID, user.CreatedAt, user.Name)

	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.TruncateUser(context.Background())
	if err != nil {
		fmt.Printf("Table reset Unsuccesful")
		return err

	}
	fmt.Printf("Table Reset Succesfully")
	return nil
}

func handlerGetUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}
	currentUser := s.cfg.CurrentUserName

	for _, user := range users {

		output := fmt.Sprintf("* %s", user.Name)
		if user.Name == currentUser {
			output += " (current)"
		}
		fmt.Println(output)

	}
	return nil
}
