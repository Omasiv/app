package api

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/fediverse"
	"github.com/webxsid/pressroom/core/secrets"
)

// TestRealFediverseSignIn signs in to a real fediverse account (a
// Mastodon-API server) through the app's own sign-in and reads its limits. It
// is opt-in (hard rule 7) because it needs the network and a person at a
// browser:
//
//	PRESSROOM_REAL_FEDIVERSE=1 PRESSROOM_FEDIVERSE_INSTANCE=mastodon.social \
//	[PRESSROOM_FEDIVERSE_WRITE=1] \
//	go test ./core/api/ -run RealFediverse -v -timeout 15m
//
// With PRESSROOM_FEDIVERSE_WRITE=1 it also sends one unlisted post and reads
// its replies. The app has no way to delete a post, so the post's address is
// logged: delete it by hand. The session stays in memory; only the
// authorization URL is printed, which is not a secret. The log says whether
// the server took the loopback redirect or needed the pasted code (ADR 0054).
func TestRealFediverseSignIn(t *testing.T) {
	if os.Getenv("PRESSROOM_REAL_FEDIVERSE") != "1" {
		t.Skip("set PRESSROOM_REAL_FEDIVERSE=1 to sign in to a real fediverse account")
	}
	instance := os.Getenv("PRESSROOM_FEDIVERSE_INSTANCE")
	if instance == "" {
		t.Fatal("set PRESSROOM_FEDIVERSE_INSTANCE, e.g. mastodon.social")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 14*time.Minute)
	defer cancel()
	s, err := New(t.TempDir(), secrets.NewMemory(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	si, err := s.StartFediverseSignIn(ctx, instance)
	if err != nil {
		t.Fatal(err)
	}
	if si.NeedsCode {
		// The app handles this (Settings > Services); this check only records which flow the server needs.
		s.CancelFediverseSignIn(si.ID)
		t.Skip(
			"this server refused the loopback redirect, so it needs the pasted-code flow: try that through the app",
		)
	}
	t.Logf("this server took the loopback redirect")
	t.Logf("open in a browser and approve:\n%s", si.AuthURL)
	x, err := s.WaitFediverseSignIn(ctx, si.ID)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("signed in as %s on %s", x.Acct, x.Instance)
	_, p, err := s.fediverseProvider(x.Acct)
	if err != nil {
		t.Fatal(err)
	}
	info, err := p.Instance(ctx)
	if err != nil || info.MaxChars <= 0 {
		t.Fatalf("instance limits = %+v, %v", info, err)
	}
	t.Logf("limit %d characters, links count as %d", info.MaxChars, info.URLChars)
	if os.Getenv("PRESSROOM_FEDIVERSE_WRITE") != "1" {
		return
	}
	post, err := p.Post(
		ctx,
		fediverse.PostInput{
			Text:           "Scratch check from a test (delete me)",
			Visibility:     "unlisted",
			IdempotencyKey: "pressroom-real-check-" + time.Now().Format("20060102150405"),
		},
	)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	t.Logf("posted %s: delete it by hand", post.URL)
	th, err := p.Replies(ctx, post.ID)
	if err != nil {
		t.Fatalf("replies: %v", err)
	}
	t.Logf("replies %d, favourites %d, boosts %d", th.ReplyCount, th.Favourites, th.Boosts)
}
