package command

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/octavio-js/gator/internal/database"
	"github.com/octavio-js/gator/internal/rss"
	"github.com/octavio-js/gator/internal/state"
)

func HandlerLogin(state *state.State, cmd Command) (e error) {
	if len(cmd.Arguments) == 0 {
		return errors.New("no username given")
	}

	if _, getErr := state.DB.GetUser(context.Background(), cmd.Arguments[0]); getErr != nil {
		return getErr
	}

	setErr := state.Cfg.SetUser(cmd.Arguments[0])
	if setErr != nil {
		return setErr
	}

	fmt.Printf("Username '%s' has been set successfully to the config file!\n", cmd.Arguments[0])
	return nil
}

func HandlerRegister(state *state.State, cmd Command) (e error) {
	if len(cmd.Arguments) == 0 {
		return errors.New("no name given")
	}

	newUser := database.User{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Arguments[0],
	}
	_, createErr := state.DB.CreateUser(context.Background(), database.CreateUserParams(newUser))
	if createErr != nil {
		return createErr
	}

	setErr := state.Cfg.SetUser(cmd.Arguments[0])
	if setErr != nil {
		return setErr
	}

	fmt.Printf("User '%s' was created successfully!\n", cmd.Arguments[0])
	return nil
}

func HandlerReset(state *state.State, cmd Command) (e error) {
	deleteErr := state.DB.DeleteUsers(context.Background())
	if deleteErr != nil {
		return deleteErr
	}

	fmt.Println("All users from the database have been deleted!")
	return nil
}

func HandlerUsers(state *state.State, cmd Command) (e error) {
	usernames, getErr := state.DB.GetUsers(context.Background())
	if getErr != nil {
		return getErr
	}

	if len(usernames) == 0 {
		fmt.Println("No users in the database!")
		return nil
	}

	for _, username := range usernames {
		str := fmt.Sprintf("* %s", username)
		if username == state.Cfg.CurrentUserName {
			str += " (current)"
		}
		fmt.Println(str)
	}

	return nil
}

func HandlerAgg(state *state.State, cmd Command) (e error) {
	if len(cmd.Arguments) < 1 {
		return errors.New("no time between requests given!")
	}

	timeBetweenReqs, err := time.ParseDuration(cmd.Arguments[0])
	if err != nil {
		return err
	}
	fmt.Println("Collecting feeds every", timeBetweenReqs, "...")

	ticker := time.NewTicker(timeBetweenReqs)
	for ; ; <-ticker.C {
		err := rss.ScrapeFeeds(state)
		if err != nil {
			return err
		}
	}
}

func HandlerAddFeed(state *state.State, cmd Command, user database.User) (e error) {
	if len(cmd.Arguments) < 2 {
		return errors.New("not enough arguments given")
	}

	name := cmd.Arguments[0]
	url := cmd.Arguments[1]

	newFeed := database.Feed{
		ID:            uuid.New(),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
		Name:          name,
		Url:           url,
		UserID:        user.ID,
		LastFetchedAt: sql.NullTime{},
	}
	state.DB.CreateFeed(context.Background(), database.CreateFeedParams(newFeed))

	newFeedFollow := database.FeedFollow{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    newFeed.ID,
	}
	state.DB.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams(newFeedFollow))

	fmt.Println("Feed added and connected to current user successfully!")
	return nil
}

func HandlerFeeds(state *state.State, cmd Command) (e error) {
	feeds, err := state.DB.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	if len(feeds) == 0 {
		return errors.New("no feeds connected to this user!")
	}

	for _, feed := range feeds {
		fmt.Println("-------------------")
		fmt.Printf(" * Feed name: %s", feed.Name)
		fmt.Printf(" * Feed url: %s", feed.Url)
		fmt.Printf(" * User name: %s", feed.UserName)
		fmt.Println("-------------------")
	}

	return nil
}

func HandlerFollow(state *state.State, cmd Command, user database.User) (e error) {
	if len(cmd.Arguments) < 1 {
		return errors.New("no feed url given!")
	}

	url := cmd.Arguments[0]

	feed, err := state.DB.GetFeedByUrl(context.Background(), url)
	if err != nil {
		return err
	}

	newFollow := database.FeedFollow{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}
	fF, err := state.DB.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams(newFollow))
	if err != nil {
		return err
	}

	fmt.Printf("User '%s' now follows '%s'!\n", fF.UserName, fF.FeedName)
	return nil
}

func HandlerFollowing(state *state.State, cmd Command, user database.User) (e error) {
	feeds, err := state.DB.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	if len(feeds) == 0 {
		return errors.New("no feeds found!")
	}

	for _, feed := range feeds {
		fmt.Printf(" * Feed name: %s", feed.FeedName)
	}

	return nil
}

func HandlerUnfollow(state *state.State, cmd Command, user database.User) (e error) {
	if len(cmd.Arguments) < 1 {
		return errors.New("no url parameter given!")
	}

	url := cmd.Arguments[0]

	feed, err := state.DB.GetFeedByUrl(context.Background(), url)
	if err != nil {
		return err
	}

	err = state.DB.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{FeedID: feed.ID, UserID: user.ID})
	if err != nil {
		return err
	}

	return nil
}

func HandlerBrowse(state *state.State, cmd Command) (e error) {
	if len(cmd.Arguments) > 1 {
		return errors.New("too many arguments given")
	}

	limit := 2
	if len(cmd.Arguments) == 1 {
		l, err := strconv.Atoi(cmd.Arguments[0])
		if err != nil {
			return err
		}
		limit = l
	}

	user, err := state.DB.GetUser(context.Background(), state.Cfg.CurrentUserName)
	if err != nil {
		return err
	}

	posts, err := state.DB.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return err
	}

	if len(posts) == 0 {
		fmt.Println("No posts found.")
		return nil
	}

	for _, post := range posts {
		fmt.Println("-------------------")
		if post.Title.Valid {
			fmt.Printf("Title: %s\n", post.Title.String)
		}
		if post.Url.Valid {
			fmt.Printf("URL: %s\n", post.Url.String)
		}
		if post.Description.Valid {
			fmt.Printf("Description: %s\n", post.Description.String)
		}
		fmt.Printf("Published: %s\n", post.PublishedAt.Format(time.RFC1123))
		fmt.Println("-------------------")
	}

	return nil
}
