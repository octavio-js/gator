package rss

import (
	"context"
	"encoding/xml"
	"html"
	"io"
	"net/http"
)

func FetchFeed(ctx context.Context, feedURL string) (rssFeed *RSSFeed, e error) {
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return &RSSFeed{}, err
	}

	req.Header.Set("User-Agent", "gator")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return &RSSFeed{}, err
	}
	defer res.Body.Close()

	bytes, err := io.ReadAll(res.Body)
	if err != nil {
		return &RSSFeed{}, err
	}

	var rF RSSFeed
	err = xml.Unmarshal(bytes, &rF)
	if err != nil {
		return &RSSFeed{}, err
	}

	for _, item := range rF.Channel.Item {
		html.UnescapeString(item.Title)
		html.UnescapeString(item.Description)
	}

	return &rF, nil
}
