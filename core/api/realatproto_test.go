package api

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/atproto"
	"github.com/webxsid/pressroom/core/secrets"
)

// TestRealAtprotoSignIn signs in to a real atproto account through the
// development localhost client and reads from its repo. It is opt-in (hard
// rule 7) because it needs the network and a person at a browser:
//
//	PRESSROOM_REAL_ATPROTO=1 PRESSROOM_ATPROTO_HANDLE=<you>.bsky.social \
//	[PRESSROOM_ATPROTO_WRITE=1] \
//	go test ./core/api/ -run RealAtproto -v -timeout 15m
//
// With PRESSROOM_ATPROTO_WRITE=1 it also writes a scratch
// site.standard.publication record and deletes it again. The session stays
// in memory; only the authorization URL is printed, which is not a secret.
func TestRealAtprotoSignIn(t *testing.T) {
	if os.Getenv("PRESSROOM_REAL_ATPROTO") != "1" {
		t.Skip("set PRESSROOM_REAL_ATPROTO=1 to sign in to a real atproto account")
	}
	handle := os.Getenv("PRESSROOM_ATPROTO_HANDLE")
	if handle == "" {
		t.Fatal("set PRESSROOM_ATPROTO_HANDLE")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 14*time.Minute)
	defer cancel()
	s, err := New(t.TempDir(), secrets.NewMemory(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	si, err := s.StartAtprotoSignIn(ctx, handle)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("open in a browser and approve:\n%s", si.AuthURL)
	x, err := s.WaitAtprotoSignIn(ctx, si.ID)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("signed in as @%s (%s) on %s", x.Handle, x.DID, x.PDS)
	sess, xc, err := s.atprotoSession(ctx, x.DID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := xc.GetRecord(ctx, sess, x.DID, collDocument, "2222222222222"); !errors.Is(
		err,
		atproto.ErrRecordNotFound,
	) {
		t.Fatalf("missing record: %v", err)
	}
	if os.Getenv("PRESSROOM_ATPROTO_WRITE") != "1" {
		return
	}
	rkey := s.tids.Next(time.Now())
	if _, err := xc.PutRecord(ctx, sess, collPublication, rkey, map[string]any{
		"$type": collPublication, "url": "https://example.com", "name": "Scratch check (deleted at once)",
	}); err != nil {
		t.Fatalf("put: %v", err)
	}
	if _, err := xc.GetRecord(ctx, sess, x.DID, collPublication, rkey); err != nil {
		t.Fatalf("get: %v", err)
	}
	if err := xc.DeleteRecord(ctx, sess, collPublication, rkey); err != nil {
		t.Fatalf("delete: %v", err)
	}
}
