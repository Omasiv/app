package api

import (
	"context"
	"errors"
	"time"

	"github.com/webxsid/pressroom/core/clip"
)

// A Hacker News discussion, read from Algolia's API in one request, so the
// Reader can show it in its own style (ADR 0042). Read-only: voting and
// replying stay on news.ycombinator.com.

// HNComment is one comment and its replies. Text is HN's HTML.
type HNComment struct {
	ID      int         `json:"id"`
	Author  string      `json:"author"`
	Text    string      `json:"text"`
	At      time.Time   `json:"at"`
	Removed bool        `json:"removed,omitempty"`
	Replies []HNComment `json:"replies"`
}

// HNThread is a story and its discussion. URL is "" for a text post.
type HNThread struct {
	ID       int         `json:"id"`
	Title    string      `json:"title"`
	URL      string      `json:"url"`
	Author   string      `json:"author"`
	Points   int         `json:"points"`
	Comments int         `json:"comments"`
	At       time.Time   `json:"at"`
	Text     string      `json:"text"`
	Link     string      `json:"link"` // the discussion on news.ycombinator.com
	Trimmed  bool        `json:"trimmed,omitempty"`
	Replies  []HNComment `json:"replies"`
}

// GetHNThread reads Hacker News story id and its comments. Offline it is
// ErrOffline.
func (s *Service) GetHNThread(ctx context.Context, id int) (HNThread, error) {
	if id <= 0 {
		return HNThread{}, errors.New("api: hacker news: no such story")
	}
	t, err := clip.HNThreadOf(ctx, s.httpc, s.hnAlgoliaBase, id)
	if err != nil {
		return HNThread{}, offlineErr(err)
	}
	return HNThread{
		ID: t.ID, Title: t.Title, URL: t.URL, Author: t.Author, Points: t.Points,
		Comments: t.Comments, At: t.At, Text: t.Text, Link: clip.HNDiscussion(t.ID),
		Trimmed: t.Trimmed, Replies: hnComments(t.Replies),
	}, nil
}

func hnComments(cs []clip.HNComment) []HNComment {
	out := make([]HNComment, 0, len(cs))
	for _, c := range cs {
		out = append(out, HNComment{
			ID: c.ID, Author: c.Author, Text: c.Text, At: c.At, Removed: c.Removed,
			Replies: hnComments(c.Replies),
		})
	}
	return out
}

// ReadableArticle is a web page's main content as Markdown, for reading in
// the app. Many sites refuse to be shown inside another app, so the Reader
// shows this copy rather than the page itself.
type ReadableArticle struct {
	URL      string `json:"url"` // after redirects
	Title    string `json:"title"`
	Byline   string `json:"byline"`
	Site     string `json:"site"`
	Markdown string `json:"markdown"`
}

// ReadArticle fetches rawURL and extracts its main content. Nothing is
// saved. Offline it is ErrOffline.
func (s *Service) ReadArticle(ctx context.Context, rawURL string) (ReadableArticle, error) {
	page, err := clip.Fetch(ctx, s.httpc, rawURL)
	if err != nil {
		return ReadableArticle{}, offlineErr(err)
	}
	art, err := clip.Extract(page)
	if err != nil {
		return ReadableArticle{}, err
	}
	return ReadableArticle{
		URL: page.URL, Title: art.Title, Byline: art.Byline, Site: art.Site, Markdown: art.Markdown,
	}, nil
}
