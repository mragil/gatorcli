package main

import (
	"context"
	"fmt"
	"gatorcli/internal/database"
	"time"

	"github.com/google/uuid"
)

type state struct {
	config config
	db     *database.Queries
}

type command struct {
	Name      string
	Arguments []string
}

type commands struct {
	List map[string]func(*state, command) error
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Arguments) == 0 {
		return fmt.Errorf("You must provide username to login!\n")
	}

	userName := cmd.Arguments[0]

	if _, err := s.db.GetUser(context.Background(), userName); err != nil {
		return fmt.Errorf("User with name %v is not exist!:\n", userName)
	}

	err := s.config.setUser(userName)
	if err != nil {
		return err
	}

	fmt.Printf("Welcome %v\n", userName)

	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.Arguments) == 0 {
		return fmt.Errorf("You must provide username to register!\n")
	}
	userName := cmd.Arguments[0]

	if _, err := s.db.GetUser(context.Background(), userName); err == nil {
		return fmt.Errorf("User with name %v already exist!:\n", userName)
	}

	user, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      userName,
	})

	if err != nil {
		return fmt.Errorf("Failed to create user %v!\n", userName)
	}

	s.config.setUser(user.Name)

	fmt.Printf("User successfully registered: %v\n", user)

	return nil
}

func handlerReset(s *state, cmd command) error {
	if err := s.db.ResetUser(context.Background()); err != nil {
		return err
	}

	fmt.Println("Successfully reset users data")

	return nil
}

func handlerUsers(s * state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}
	currentTag := "(current)"
	
	for _, user := range users {
		if user.Name == s.config.CurrentUser {
			fmt.Printf("* %v %v\n", user.Name, currentTag)
			break
		}
		fmt.Println(user.Name)
	}

	return nil
}

func (c *commands) run(s *state, cmd command) error {
	err := c.List[cmd.Name](s, cmd)

	if err != nil {
		return err
	}

	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.List[name] = f
}
