package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"gatorcli/internal/database"
	"html"
	"strconv"
	"time"

	"github.com/google/uuid"
	pq "github.com/lib/pq"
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

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}
	currentTag := "(current)"

	for _, user := range users {
		if user.Name == s.config.CurrentUser {
			fmt.Printf("* %v %v\n", user.Name, currentTag)
		} else {
			fmt.Println(user.Name)
		}
	}

	return nil
}

func handlerAgg(s *state, cmd command) error {
	if len(cmd.Arguments) < 1 {
		return fmt.Errorf("You must provide time between request to use aggregate feeds\n")
	}

	duration, err := time.ParseDuration(cmd.Arguments[0])
	if err != nil {
		return err
	}

	ticker := time.NewTicker(duration)
	defer ticker.Stop()

	for ; ; <-ticker.C {
		err := scrapeFeeds(s)
		if err != nil {
			return err
		}
	}
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.Arguments) < 2 {
		return fmt.Errorf("You must provide name and url to add feed!\n")
	}

	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Arguments[0],
		Url:       cmd.Arguments[1],
		UserID:    user.ID,
	})

	if err != nil {
		return err
	}

	if _, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}); err != nil {
		return err
	}

	fmt.Printf("Success creating a new feed: %v\n", feed)

	return nil
}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeed(context.Background())
	if err != nil {
		return err
	}

	for i, feed := range feeds {
		fmt.Printf("%v\n", i+1)
		fmt.Println("Name: ", feed.Name)
		fmt.Println("URL: ", feed.Url)
		fmt.Println("Added by: ", feed.Username)
	}

	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.Arguments) < 1 {
		return fmt.Errorf("You must provide url to follow feed!\n")
	}

	url := cmd.Arguments[0]

	feed, err := s.db.GetFeedByUrl(context.Background(), url)
	if err != nil {
		return err
	}

	feedFollow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	})

	fmt.Printf("%v follow feed %v\n", feedFollow.Username, feedFollow.Feedname)

	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	feedFollowing, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	for i, feed := range feedFollowing {
		fmt.Printf("%v\n", i+1)
		fmt.Println("Name: ", feed.Feedname)
		fmt.Println("URL: ", feed.Url)
		fmt.Println("Added by: ", feed.Username)
	}

	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.Arguments) < 1 {
		return fmt.Errorf("You must provide url to unfollow feed!\n")
	}
	url := cmd.Arguments[0]
	feed, err := s.db.GetFeedByUrl(context.Background(), url)
	if err != nil {
		return err
	}

	if err := s.db.DeleteFeedFollows(context.Background(), database.DeleteFeedFollowsParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}); err != nil {
		return err
	}
	return nil
}

func handlerBrowse(s *state, cmd command) error {
	limitStr := "2"
	if len(cmd.Arguments) > 0 {
		limitStr = cmd.Arguments[0]
	}
	postLimit, err := strconv.Atoi(limitStr)
	if err != nil {
		return err
	}

	if postLimit <= 0 {
		postLimit = 2
	} else if postLimit > 100 {
		postLimit = 100
	}

	posts, err := s.db.GetPosts(context.Background(), int32(postLimit))
	if err != nil {
		return err
	}

	for i, post := range posts {
		fmt.Println("Post - ", i+1)
		fmt.Println("Title: ", post.Title)
		fmt.Println("Description: ", post.Description.String)
		fmt.Println("Published At: ", post.PublishedAt.Time)
	}

	return nil
}

func (c *commands) run(s *state, cmd command) error {
	command, ok := c.List[cmd.Name]
	if !ok {
		return fmt.Errorf("Command not found!\n")
	}
	err := command(s, cmd)

	if err != nil {
		return err
	}

	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.List[name] = f
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, c command) error {
		user, err := s.db.GetUser(context.Background(), s.config.CurrentUser)
		if err != nil {
			return err
		}

		errSetter := s.config.setUser(user.Name)
		if errSetter != nil {
			return err
		}

		handler(s, c, user)

		return nil
	}
}

func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}

	errMarking := s.db.MarkFeedFetched(context.Background(), database.MarkFeedFetchedParams{
		ID: feed.ID,
		LastFetchedAt: sql.NullTime{
			Time:  time.Now(),
			Valid: true,
		},
	})
	if errMarking != nil {
		return err
	}

	fmt.Println("Try to fetch rss for ", feed.Url)
	rss, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		return fmt.Errorf("Failed to fetch rss for %v: %v", feed.Url, err)
	}

	for _, item := range rss.Channel.Item {
		err := savePost(s, feed.ID, item)
		if err != nil {
			return err
		}
	}

	return nil
}

func savePost(s *state, feedID uuid.UUID, item RSSItem) error {
	formattedPubDate, _ := time.Parse(time.RFC1123Z, html.UnescapeString(item.PubDate))
	_, err := s.db.CreatePosts(context.Background(), database.CreatePostsParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Title:     html.UnescapeString(item.Title),
		Description: sql.NullString{
			String: html.UnescapeString(item.Description),
			Valid:  true,
		},
		Url: html.UnescapeString(item.Link),
		PublishedAt: sql.NullTime{
			Time:  formattedPubDate,
			Valid: true,
		},
		FeedID: feedID,
	})
	var pqErr *pq.Error
	if err != nil {
		if errors.As(err, &pqErr) {
			if pqErr.Code == "23505" {
				fmt.Printf("%v already exist!\n", item.Link)
				return nil
			}
		}
		return err
	}
	fmt.Println("\tRSS Item Title: ", html.UnescapeString(item.Title))
	fmt.Println("\tRSS Item Description: ", html.UnescapeString(item.Description))

	return nil
}
