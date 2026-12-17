package fediverse

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestRealFediverse checks a real account on a real server. It is opt-in (ADR 0012) and reads by
// default. The token comes from the environment and is never printed:
//
//	OMASIV_REAL_FEDIVERSE=1 OMASIV_FEDIVERSE_INSTANCE=https://mastodon.social \
//	OMASIV_FEDIVERSE_TOKEN=... go test ./fediverse/ -run RealFediverse -v
//
// A post is made only when OMASIV_FEDIVERSE_POST=1 is also set. It is public and cannot be deleted
// from here: the test logs its address so it can be removed by hand.
func TestRealFediverse(t *testing.T) {
	if os.Getenv("OMASIV_REAL_FEDIVERSE") != "1" {
		t.Skip("set OMASIV_REAL_FEDIVERSE=1 to check a real account")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	inst, err := NormalizeInstance(os.Getenv("OMASIV_FEDIVERSE_INSTANCE"))
	if err != nil {
		t.Fatal(err)
	}
	p := NewMastodon(inst, os.Getenv("OMASIV_FEDIVERSE_TOKEN"), nil)
	info, err := p.Instance(ctx)
	if err != nil {
		t.Fatalf("Instance: %v", err)
	}
	acct, err := p.Verify(ctx)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	t.Logf("instance allows %d characters; signed in as %s", info.MaxChars, acct.Acct)
	if os.Getenv("OMASIV_FEDIVERSE_POST") != "1" {
		return
	}
	post, err := p.Post(ctx, PostInput{
		Text:           "omasiv connection check",
		Visibility:     "unlisted",
		IdempotencyKey: "omasiv-check-" + time.Now().UTC().Format("20060102150405"),
	})
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	t.Logf("posted; delete it by hand at %s", post.URL)
}
