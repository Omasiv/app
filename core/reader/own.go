package reader

import (
	"context"
	"encoding/json"
	"net/url"
	"time"
)

// ownPage is how many entries one page of an account's own posts is made of.
const ownPage = "40"

// OwnPost is a post of the user's own account, and what its network counts on it (ADR 0255).
type OwnPost struct {
	Item
	Answers, Likes, Boosts int
}

// OwnPage is one page of an account's own posts, newest first: those that start a thread. Oldest is the time of the last entry
// the network gave, listed or not. Next is where the next page starts, "" after the last.
type OwnPage struct {
	Posts  []OwnPost
	Oldest time.Time
	Next   string
}

// BlueskyOwn reads a page of the posts of an account, by its DID. ask is app.bsky.feed.getAuthorFeed, which needs no sign-in.
func BlueskyOwn(ctx context.Context, ask Ask, did, from string) (OwnPage, error) {
	q := url.Values{"actor": {did}, "limit": {ownPage}, "filter": {"posts_no_replies"}}
	if from != "" {
		q.Set("cursor", from)
	}
	var got struct {
		Cursor string `json:"cursor"`
		Feed   []struct {
			Post   bskyPost        `json:"post"`
			Reply  json.RawMessage `json:"reply"`
			Reason struct {
				Type      string `json:"$type"`
				IndexedAt string `json:"indexedAt"`
			} `json:"reason"`
		} `json:"feed"`
	}
	if err := ask(ctx, q, &got); err != nil {
		return OwnPage{}, err
	}
	out := OwnPage{Next: next(got.Cursor, from)}
	for _, e := range got.Feed {
		if e.Reason.Type == "app.bsky.feed.defs#reasonRepost" {
			if at := parseTime(e.Reason.IndexedAt); !at.IsZero() {
				out.Oldest = at
			}
			continue
		}
		it := bskyItem(e.Post, false)
		// The writer's clock can be wrong, and the service's is not.
		if seen := parseTime(e.Post.IndexedAt); !seen.IsZero() && seen.Before(it.Published) {
			it.Published = seen
		}
		out.Oldest = it.Published
		if len(e.Reply) == 0 || string(e.Reply) == "null" {
			out.Posts = append(out.Posts, OwnPost{Item: it, Answers: e.Post.Replies, Likes: e.Post.Likes, Boosts: e.Post.Reposts})
		}
	}
	return out, nil
}

// FediverseOwn reads a page of the signed-in account's posts. ask is its statuses on its own server.
func FediverseOwn(ctx context.Context, ask Ask, from string) (OwnPage, error) {
	q := url.Values{"limit": {ownPage}, "exclude_reblogs": {"true"}, "exclude_replies": {"true"}}
	if from != "" {
		q.Set("max_id", from)
	}
	var got []fediversePost
	if err := ask(ctx, q, &got); err != nil {
		return OwnPage{}, err
	}
	var out OwnPage
	last := ""
	for _, p := range got {
		last, out.Oldest = p.ID, parseTime(p.CreatedAt)
		// exclude_replies keeps the account's replies to itself, and its own list has its private mentions.
		if p.Boosted == nil && p.ReplyTo == nil && p.Visibility != "direct" {
			out.Posts = append(out.Posts, OwnPost{Item: fediverseItem(p), Answers: p.Replies, Likes: p.Likes, Boosts: p.Boosts})
		}
	}
	out.Next = next(last, from)
	return out, nil
}

// next is where the next page starts. A server that names this page again has no more.
func next(at, from string) string {
	if at == from {
		return ""
	}
	return at
}
