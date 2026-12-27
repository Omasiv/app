package fediverse

import (
	"context"
	"encoding/json"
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

func TestAPostAndItsThreadAreReadAsTheServerGivesThem(t *testing.T) {
	_, srv := newFakeMasto(t)
	p := NewMastodon(srv.URL, testToken, nil)
	var post struct {
		Favourites int `json:"favourites_count"`
	}
	var thread struct {
		Descendants []json.RawMessage `json:"descendants"`
	}
	if err := p.Status(context.Background(), "42", &post); err != nil || post.Favourites != 3 {
		t.Fatalf("status = %+v, %v", post, err)
	}
	if err := p.Context(context.Background(), "42", &thread); err != nil || len(thread.Descendants) != 1 {
		t.Fatalf("context = %+v, %v", thread, err)
	}
	err := p.Status(context.Background(), "nope", &post)
	if !errors.Is(err, ErrNotFound) || repo.CodeOf(err) != repo.CodeNotFound {
		t.Fatalf("an unknown post = %v, want ErrNotFound", err)
	}
}

func TestAnOldSignInCannotLike(t *testing.T) {
	var asked []string
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.Method+" "+r.URL.Path)
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	p := NewMastodon(srv.URL, testToken, nil)
	for _, on := range []bool{true, false} {
		if err := p.Favourite(context.Background(), "42", on); err != nil {
			t.Fatal(err)
		}
	}
	if len(asked) != 2 || asked[0] != "POST /api/v1/statuses/42/favourite" || asked[1] != "POST /api/v1/statuses/42/unfavourite" {
		t.Fatalf("asked = %v", asked)
	}
	status = http.StatusForbidden
	if err := p.Favourite(context.Background(), "42", true); !errors.Is(err, ErrNoLikeScope) {
		t.Fatalf("without the permission = %v", err)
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
