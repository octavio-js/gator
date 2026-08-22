package rss

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/octavio-js/gator/internal/database"
	"github.com/octavio-js/gator/internal/state"
)

func parseRSSDate(raw string) (time.Time, error) {
	layouts := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC3339,
		"Mon, 02 Jan 2006 15:04:05 MST",
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unsupported RSS pubDate format: %q", raw)
}

func ScrapeFeeds(state *state.State) (e error) {
	nextFeed, err := state.DB.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}

	if err := state.DB.MarkFeedFetched(context.Background(), nextFeed.ID); err != nil {
		return err
	}

	feed, err := FetchFeed(context.Background(), nextFeed.Url)
	if err != nil {
		return err
	}

	for _, item := range feed.Channel.Item {
		parsedTime, err := parseRSSDate(item.PubDate)
		if err != nil {
			return err
		}

		newPost := database.Post{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Title: sql.NullString{
				String: item.Title,
				Valid:  item.Title != "",
			},
			Url: sql.NullString{
				String: item.Link,
				Valid:  item.Link != "",
			},
			Description: sql.NullString{
				String: item.Description,
				Valid:  item.Description != "",
			},
			PublishedAt: parsedTime,
			FeedID: uuid.NullUUID{
				UUID:  nextFeed.ID,
				Valid: true,
			},
		}

		_, err = state.DB.CreatePost(context.Background(), database.CreatePostParams(newPost))
		if err != nil {
			return err
		}
	}

	return nil
}
