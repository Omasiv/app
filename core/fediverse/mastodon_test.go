package fediverse

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/repo"
)

func TestInstanceReadsPostLimits(t *testing.T) {
	_, srv := newFakeMasto(t)
	info, err := NewMastodon(srv.URL, testToken, nil).Instance(context.Background())
	if err != nil || info.MaxChars != 500 || info.URLChars != 23 {
		t.Fatalf("Instance = %+v, %v", info, err)
	}
}

func TestVerifyReturnsTheAccount(t *testing.T) {
	_, srv := newFakeMasto(t)
	a, err := NewMastodon(srv.URL, testToken, nil).Verify(context.Background())
	if err != nil || a.ID != "1001" || a.Acct != "alice" {
		t.Fatalf("Verify = %+v, %v", a, err)
	}
}

func TestRefusedTokenIsUnauthorized(t *testing.T) {
	f, srv := newFakeMasto(t)
	f.revoke()
	_, err := NewMastodon(srv.URL, testToken, nil).Verify(context.Background())
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Verify with a revoked token = %v, want ErrUnauthorized", err)
	}
}

func TestPostUploadsImagesAndSendsIdempotencyKey(t *testing.T) {
	f, srv := newFakeMasto(t)
	p := NewMastodon(srv.URL, testToken, nil)
	ctx := context.Background()
	got, err := p.Post(ctx, PostInput{
		Text: "Hello", Visibility: "public", IdempotencyKey: "key-1",
		Media: []Media{{Data: []byte("png"), MIME: "image/png", Alt: "a dog"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	ids, _ := f.lastPostBody["media_ids"].([]any)
	if len(ids) != 1 || got.URL == "" {
		t.Fatalf("post = %+v, media_ids = %v", got, ids)
	}
	if f.lastPostHdrs.Get("Idempotency-Key") != "key-1" {
		t.Fatalf("Idempotency-Key = %q", f.lastPostHdrs.Get("Idempotency-Key"))
	}
	again, err := p.Post(ctx, PostInput{Text: "Hello", Visibility: "public", IdempotencyKey: "key-1"})
	if err != nil || again.ID != got.ID {
		t.Fatalf("retry with the same key = %+v, %v; want the same post %s", again, err, got.ID)
	}
}

func TestUploadMediaWaitsForProcessing(t *testing.T) {
	_, srv := newFakeMasto(t)
	id, err := NewMastodon(srv.URL, testToken, nil).UploadMedia(context.Background(),
		Media{Data: []byte("png"), MIME: "image/png"})
	if err != nil || id == "" {
		t.Fatalf("UploadMedia = %q, %v", id, err)
	}
}

func TestRepliesReadCountsAndThread(t *testing.T) {
	_, srv := newFakeMasto(t)
	th, err := NewMastodon(srv.URL, testToken, nil).Replies(context.Background(), "42")
	if err != nil {
		t.Fatal(err)
	}
	if th.ReplyCount != 1 || th.Favourites != 3 || th.Boosts != 2 || len(th.Replies) != 1 ||
		th.Replies[0].AuthorAcct != "bob@other.example" {
		t.Fatalf("thread = %+v", th)
	}
}

func TestUnknownPostIsNotFound(t *testing.T) {
	_, srv := newFakeMasto(t)
	_, err := NewMastodon(srv.URL, testToken, nil).Replies(context.Background(), "nope")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Replies(unknown) = %v, want ErrNotFound", err)
	}
	if repo.CodeOf(err) != repo.CodeNotFound {
		t.Fatalf("code = %q", repo.CodeOf(err))
	}
}

func TestServerErrorIsNetworkAndKeepsTheTokenOut(t *testing.T) {
	srv := newTeapot(t)
	_, err := NewMastodon(srv.URL, "secret-token", http.DefaultClient).Verify(context.Background())
	if repo.CodeOf(err) != repo.CodeNetwork {
		t.Fatalf("code = %q, want network (%v)", repo.CodeOf(err), err)
	}
	if got := err.Error(); containsAny(got, "secret-token") {
		t.Fatalf("error leaks the token: %s", got)
	}
}

func newTeapot(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
		_, _ = w.Write([]byte("nope"))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
