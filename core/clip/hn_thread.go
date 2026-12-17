package clip

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// HNAlgolia is the Algolia Hacker News API: a story and its whole comment
// tree in one request (the official API needs one request per comment).
const HNAlgolia = "https://hn.algolia.com/api/v1"

// Limits on a thread, so a huge discussion stays a bounded response.
const (
	hnMaxComments = 1500
	hnMaxDepth    = 12
)

// HNComment is one comment and its replies. Text is HTML as HN writes it.
type HNComment struct {
	ID      int
	Author  string
	Text    string
	At      time.Time
	Replies []HNComment
	Removed bool // deleted or flagged: no author or text, but its replies stay
}

// HNThread is a story with its discussion. URL is "" for a text post (Ask HN).
type HNThread struct {
	ID       int
	Title    string
	URL      string
	Author   string
	Points   int
	Comments int // all comments, as HN counts them
	At       time.Time
	Text     string // a text post's body, HTML
	Replies  []HNComment
	Trimmed  bool // the thread was longer than this client keeps
}

type algoliaItem struct {
	ID        int            `json:"id"`
	Type      string         `json:"type"`
	Author    *string        `json:"author"`
	Title     *string        `json:"title"`
	URL       *string        `json:"url"`
	Text      *string        `json:"text"`
	Points    *int           `json:"points"`
	CreatedAt int64          `json:"created_at_i"`
	Children  []*algoliaItem `json:"children"`
}

// HNThreadOf reads story id and its comments from the Algolia API at base
// ("" = HNAlgolia).
func HNThreadOf(ctx context.Context, c *http.Client, base string, id int) (HNThread, error) {
	if base == "" {
		base = HNAlgolia
	}
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		fmt.Sprintf("%s/items/%d", base, id),
		nil,
	)
	if err != nil {
		return HNThread{}, fmt.Errorf("clip: hacker news thread: %w", err)
	}
	req.Header.Set("User-Agent", UserAgent)
	resp, err := c.Do(req)
	if err != nil {
		return HNThread{}, fmt.Errorf("clip: hacker news thread: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return HNThread{}, fmt.Errorf(
			"clip: hacker news thread %d: %w",
			id,
			&StatusError{Code: resp.StatusCode},
		)
	}
	var it algoliaItem
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 32<<20)).Decode(&it); err != nil {
		return HNThread{}, fmt.Errorf("clip: hacker news thread %d: %w", id, err)
	}
	t := HNThread{
		ID: it.ID, Title: str(it.Title), URL: str(it.URL), Author: str(it.Author),
		Text: str(it.Text), At: unix(it.CreatedAt),
	}
	if it.Points != nil {
		t.Points = *it.Points
	}
	kept := 0
	t.Replies = hnReplies(it.Children, 1, &kept, &t.Comments, &t.Trimmed)
	return t, nil
}

// hnReplies converts children, counting every comment and keeping at most
// hnMaxComments of them, hnMaxDepth deep.
func hnReplies(cs []*algoliaItem, depth int, kept, total *int, trimmed *bool) []HNComment {
	var out []HNComment
	for _, c := range cs {
		if c == nil || (c.Type != "" && c.Type != "comment") {
			continue
		}
		*total++
		if *kept >= hnMaxComments || depth > hnMaxDepth {
			*trimmed = true
			countAll(c.Children, total)
			continue
		}
		*kept++
		cm := HNComment{ID: c.ID, Author: str(c.Author), Text: str(c.Text), At: unix(c.CreatedAt)}
		cm.Removed = cm.Author == "" && cm.Text == ""
		cm.Replies = hnReplies(c.Children, depth+1, kept, total, trimmed)
		if cm.Removed && len(cm.Replies) == 0 {
			*kept--
			continue // a removed comment with nothing under it says nothing
		}
		out = append(out, cm)
	}
	return out
}

func countAll(cs []*algoliaItem, total *int) {
	for _, c := range cs {
		if c != nil {
			*total++
			countAll(c.Children, total)
		}
	}
}

func str(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func unix(s int64) time.Time {
	if s == 0 {
		return time.Time{}
	}
	return time.Unix(s, 0).UTC()
}
