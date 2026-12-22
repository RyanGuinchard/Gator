package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/ryanguinchard/gator/internal/config"
	"github.com/ryanguinchard/gator/internal/database"

	"os"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}

type command struct {
	name string
	args []string
}

type commands struct {
	commandsMap map[string]func(*state, command) error
}

func handlerLogin(s *state, cmd command) error {

	if len(cmd.args) < 1 {
		fmt.Println("Username required")
		os.Exit(1)

	}

	userName := cmd.args[0]

	_, err := s.db.GetUser(context.Background(), userName)
	if err != nil {
		fmt.Printf("user %s not found: %v\n", userName, err)
		os.Exit(1)
	}

	err = s.cfg.SetUser(userName)
	if err != nil {
		fmt.Printf("Error setting user in config: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("User set to: %s\n", s.cfg.CurrentUserName)

	return nil
}

func handlerRegister(s *state, cmd command) error {

	if len(cmd.args) < 1 {
		fmt.Println("A name is required to register a user")
		os.Exit(1)
	}

	userName := cmd.args[0]

	user, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      userName,
	})

	if err != nil {
		fmt.Printf("Error creating user: %v\n", err)
		os.Exit(1)
	}

	err = s.cfg.SetUser(user.Name)
	if err != nil {
		fmt.Printf("Error setting user in config: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("User created: %s\n", user.Name)
	fmt.Printf("Logged User Data: %+v\n", user)

	return nil
}

func handlerReset(s *state, cmd command) error {

	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		fmt.Printf("Error resetting users: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Users reset")

	return nil
}

func handlerGetUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		fmt.Printf("Error getting users: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Users:")
	for _, user := range users {
		if user.Name == s.cfg.CurrentUserName {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {

			fmt.Printf("* %s\n", user.Name)
		}
	}

	return nil
}

func handlerAgg(s *state, cmd command) error {

	feed, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		fmt.Printf("Error fetching feed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("%+v\n", feed)

	return nil
}

func handlerAddFeed(s *state, cmd command) error {

	if len(cmd.args) < 2 {
		fmt.Println("A feed name and URL are required to add a feed")
		os.Exit(1)
	}

	name := cmd.args[0]
	url := cmd.args[1]

	// Get current user
	currentUser, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		fmt.Printf("Error getting current user: %v\n", err)
		os.Exit(1)
	}

	// Create feed
	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
		Url:       url,
		UserID:    currentUser.ID,
	})

	if err != nil {
		fmt.Printf("Error creating feed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Feed created")
	fmt.Printf("ID: %s\n", feed.ID)
	fmt.Printf("Name: %s\n", feed.Name)
	fmt.Printf("URL: %s\n", feed.Url)
	fmt.Printf("User ID: %s\n", feed.UserID)
	fmt.Printf("Created At: %s\n", feed.CreatedAt)
	fmt.Printf("Updated At: %s\n", feed.UpdatedAt)

	return nil
}

func handlerFeeds(s *state, cmd command) error {

	feeds, err := s.db.GetFeedsWithUser(context.Background())
	if err != nil {
		fmt.Printf("Error getting feeds: %v\n", err)
		os.Exit(1)
	}

	if len(feeds) == 0 {
		fmt.Println("No feeds found")
		return nil
	}

	fmt.Println("Feeds:")
	for _, feed := range feeds {
		fmt.Printf("* Name: %s\n", feed.FeedName)
		fmt.Printf("  URL: %s\n", feed.Url)
		fmt.Printf("  User: %s\n", feed.UserName)
	}

	return nil
}

func (c *commands) run(s *state, cmd command) error {

	fn, ok := c.commandsMap[cmd.name]
	if !ok {
		return fmt.Errorf("Unknown command: %s", cmd.name)
	}

	return fn(s, cmd)

}

func (c *commands) register(name string, fn func(*state, command) error) {
	c.commandsMap[name] = fn
}
