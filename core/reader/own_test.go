package reader

import (
	"context"
	"net/url"
	"testing"
	"time"
)

func TestBlueskyOwn(t *testing.T) {
	const me = `"author":{"did":"did:plc:me","handle":"me.example","labels":[{"val":"!no-unauthenticated"}]}`
	var asked []url.Values
	got, err := BlueskyOwn(context.Background(), answers(&asked, `{"cursor":"c2","feed":[
		{"post":{"uri":"at://did:plc:me/app.bsky.feed.post/3",`+me+`,"record":{"text":"Mine","createdAt":"2030-01-01T00:00:00Z"},
		 "indexedAt":"2026-12-20T10:00:00Z","replyCount":3,"likeCount":12,"repostCount":2}},
		{"post":{"uri":"at://did:plc:bo/app.bsky.feed.post/9","author":{"did":"did:plc:bo"},"record":{"text":"Bo's","createdAt":"2020-01-01T00:00:00Z"}},
		 "reason":{"$type":"app.bsky.feed.defs#reasonRepost","indexedAt":"2026-12-20T09:30:00Z"}},
		{"post":{"uri":"at://did:plc:me/app.bsky.feed.post/2",`+me+`,"record":{"text":"To myself","createdAt":"2026-12-20T09:00:00Z"}},"reply":{"root":{}}}]}`),
		"did:plc:me", "c1")
	if err != nil {
		t.Fatal(err)
	}
	if q := asked[0]; q.Get("actor") != "did:plc:me" || q.Get("cursor") != "c1" || q.Get("filter") != "posts_no_replies" {
		t.Errorf("asked %v", q)
	}
	if len(got.Posts) != 1 || got.Next != "c2" || !got.Oldest.Equal(time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)) {
		t.Fatalf("page = %+v", got)
	}
	if p := got.Posts[0]; p.Answers != 3 || p.Likes != 12 || p.Boosts != 2 || p.Published.Year() != 2026 || p.Summary != "Mine" {
		t.Errorf("post = %+v", p)
	}
}

func TestFediverseOwn(t *testing.T) {
	var asked []url.Values
	ask := answers(&asked, `[
		{"id":"9","url":"https://social.example/@me/9","created_at":"2026-12-20T09:00:00Z","account":{"acct":"me"},"content":"<p>Mine</p>","visibility":"public",
		 "replies_count":1,"favourites_count":4,"reblogs_count":2},
		{"id":"8","created_at":"2026-12-20T08:00:00Z","in_reply_to_id":"9","account":{"acct":"me"},"content":"<p>To myself</p>","visibility":"public"},
		{"id":"7","created_at":"2026-12-20T07:00:00Z","account":{"acct":"me"},"content":"<p>Psst</p>","visibility":"direct"},
		{"id":"6","created_at":"2026-12-20T06:00:00Z","account":{"acct":"me"},"content":"","reblog":{"id":"1","account":{"acct":"bo"}}}]`, `[]`)
	got, err := FediverseOwn(context.Background(), ask, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Posts) != 1 || got.Next != "6" || got.Oldest.Hour() != 6 {
		t.Fatalf("page = %+v", got)
	}
	if p := got.Posts[0]; p.Ref != "9" || p.Answers != 1 || p.Likes != 4 || p.Boosts != 2 {
		t.Errorf("post = %+v", p)
	}
	if got, err = FediverseOwn(context.Background(), ask, got.Next); err != nil || got.Next != "" || asked[1].Get("max_id") != "6" {
		t.Errorf("after the last = %+v, %v, asked %v", got, err, asked[1])
	}
}
