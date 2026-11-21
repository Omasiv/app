package fediverse

import (
	"context"
	"errors"
	"testing"

	"github.com/webxsid/pressroom/core/internal/fakemasto"
)

func newTest(t *testing.T) (*fakemasto.Server, Provider) {
	t.Helper()
	f := fakemasto.New()
	return f, NewMastodon(fakemasto.URL, fakemasto.Token, f.Client())
}

func TestPostSendsIdempotencyKey(t *testing.T) {
	f, p := newTest(t)
	got, err := p.Post(
		context.Background(),
		PostInput{Text: "hello", Visibility: "unlisted", Language: "en", IdempotencyKey: "k1"},
	)
	if err != nil {
		t.Fatal(err)
	}
	posts := f.Posts()
	if len(posts) != 1 || posts[0].Key != "k1" || posts[0].Text != "hello" ||
		posts[0].Visibility != "unlisted" ||
		posts[0].Language != "en" {
		t.Fatalf("posts = %+v", posts)
	}
	if got.ID == "" || got.URL == "" {
		t.Fatalf("post = %+v", got)
	}
}

func TestPostRetryReturnsSameStatus(t *testing.T) {
	f, p := newTest(t)
	f.DropNextResponse()
	in := PostInput{Text: "hello", Visibility: "public", IdempotencyKey: "k1"}
	if _, err := p.Post(context.Background(), in); err == nil {
		t.Fatal("first call should fail: the response was dropped")
	}
	got, err := p.Post(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(f.Posts()); n != 1 {
		t.Fatalf("posts = %d, want 1", n)
	}
	if got.ID != f.Posts()[0].ID {
		t.Fatalf("retry returned %q, server has %q", got.ID, f.Posts()[0].ID)
	}
}

func TestInstanceLimits(t *testing.T) {
	_, p := newTest(t)
	info, err := p.Instance(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if info.MaxChars != 500 || info.URLChars != 23 {
		t.Fatalf("info = %+v", info)
	}
}

func TestVerify(t *testing.T) {
	_, p := newTest(t)
	a, err := p.Verify(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != fakemasto.AccountID || a.Acct != fakemasto.Acct {
		t.Fatalf("account = %+v", a)
	}
}

func TestRepliesFromContext(t *testing.T) {
	f, p := newTest(t)
	post, _ := p.Post(
		context.Background(),
		PostInput{Text: "hi", Visibility: "public", IdempotencyKey: "k"},
	)
	f.AddReply(post.ID, "bob@other.example", "Bob", "<p>nice</p>")
	f.SetCounts(post.ID, 1, 4, 2)
	th, err := p.Replies(context.Background(), post.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(th.Replies) != 1 || th.Replies[0].AuthorAcct != "bob@other.example" ||
		th.Replies[0].HTML != "<p>nice</p>" ||
		th.Replies[0].URL == "" {
		t.Fatalf("replies = %+v", th.Replies)
	}
	if th.ReplyCount != 1 || th.Favourites != 4 || th.Boosts != 2 {
		t.Fatalf("counts = %+v", th)
	}
}

func TestUnauthorizedAndMissing(t *testing.T) {
	f, p := newTest(t)
	if _, err := p.Replies(context.Background(), "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown id: err = %v, want ErrNotFound", err)
	}
	f.Revoke()
	if _, err := p.Verify(context.Background()); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("revoked: err = %v, want ErrUnauthorized", err)
	}
}
