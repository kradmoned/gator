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

func handlerAgg(s *state, cmd command) error {
	feed, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return err
	}
	fmt.Printf("%+v", feed)
	return nil
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 2 {
		return fmt.Errorf("Insufficent number of args")
	}
	feedName := cmd.args[0]
	feedURL := cmd.args[1]
	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      feedName,
		Url:       feedURL,
		UserID:    user.ID,
	})
	if err != nil {
		return err
	}
	fmt.Println(feed)
	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	})
	if err != nil {
		return err
	}
	return nil
}

func handlerFeeds(s *state, cmd command) error {

	feeds, err := s.db.GetFeedsJoinUserName(context.Background())
	if err != nil {
		return err
	}
	for _, feed := range feeds {
		fmt.Printf("Feed Name: %s\n", feed.Name)
		fmt.Printf("Feed Url: %s\n", feed.Url)
		fmt.Printf("Created By: %s\n", feed.Username)
	}
	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("Insufficient Number of args")
	}
	arg_url := cmd.args[0]
	db_feed, err := s.db.GetFeedByURL(context.Background(), arg_url)
	if err != nil {
		return err
	}
	dbFeedFollow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    db_feed.ID,
	})
	if err != nil {
		return err
	}
	fmt.Printf("Followed Feed: %s\n", dbFeedFollow.FeedName)
	fmt.Printf("Followed By: %s", dbFeedFollow.UserName)
	return nil

}

func handlerFollowing(s *state, cmd command, user database.User) error {

	dbFeedFollow, err := s.db.GetFeedFollowForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}
	for i, feedFollow := range dbFeedFollow {
		fmt.Printf("%d. %s", i, feedFollow.FeedName)
	}
	return nil
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(s *state, cmd command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return err
		}

		err = handler(s, cmd, user)
		if err != nil {
			return err
		}
		return nil
	}

}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("incorrect args")
	}
	feedID := cmd.args[0]
	err := s.db.DeleteFeedFollowByUserIDandFeedURL(context.Background(), database.DeleteFeedFollowByUserIDandFeedURLParams{
		UserID: user.ID,
		Url:    feedID,
	})
	if err != nil {
		return err
	}
	return nil
}
