package clip

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// HNAPI is the official read-only Hacker News API.
const HNAPI = "https://hacker-news.firebaseio.com/v0"

// HNItem is a Hacker News story: its article and its discussion. For a
// story with no link (Ask HN), URL is the discussion and Discussion is "".
type HNItem struct {
	Title, URL, Discussion string
}

// HNDiscussion is the discussion page of item id.
func HNDiscussion(id int) string {
	return "https://news.ycombinator.com/item?id=" + strconv.Itoa(id)
}

// HNItemID reports the item ID if rawURL is a Hacker News item page.
func HNItemID(rawURL string) (int, bool) {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return 0, false
	}
	if strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") != "news.ycombinator.com" ||
		u.Path != "/item" {
		return 0, false
	}
	id, err := strconv.Atoi(u.Query().Get("id"))
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

// ResolveHN reads item id from the API at base ("" = HNAPI).
func ResolveHN(ctx context.Context, c *http.Client, base string, id int) (HNItem, error) {
	if base == "" {
		base = HNAPI
	}
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		fmt.Sprintf("%s/item/%d.json", base, id),
		nil,
	)
	if err != nil {
		return HNItem{}, fmt.Errorf("clip: hacker news: %w", err)
	}
	req.Header.Set("User-Agent", UserAgent)
	resp, err := c.Do(req)
	if err != nil {
		return HNItem{}, fmt.Errorf("clip: hacker news: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return HNItem{}, fmt.Errorf(
			"clip: hacker news item %d: %w",
			id,
			&StatusError{Code: resp.StatusCode},
		)
	}
	var it *struct {
		Title string `json:"title"`
		URL   string `json:"url"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 1<<20)).Decode(&it); err != nil {
		return HNItem{}, fmt.Errorf("clip: hacker news item %d: %w", id, err)
	}
	if it == nil {
		return HNItem{}, fmt.Errorf("clip: hacker news item %d: %w", id, errors.New("no such item"))
	}
	disc := HNDiscussion(id)
	if it.URL == "" {
		return HNItem{Title: it.Title, URL: disc}, nil
	}
	return HNItem{Title: it.Title, URL: it.URL, Discussion: disc}, nil
}
