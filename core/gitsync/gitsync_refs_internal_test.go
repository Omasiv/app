package gitsync

import "testing"

func TestRefNamesClone(t *testing.T) {
	r := newRepo(
		nil,
		Options{URL: "https://example.com/x.git", Branch: "main", DraftPrefix: "pressroom"},
	)
	if got := r.ownRef("local/x"); got != "refs/pressroom/local/x" {
		t.Fatalf("ownRef = %s", got)
	}
	if got := r.trackingRef("main"); got != "refs/remotes/origin/main" {
		t.Fatalf("trackingRef = %s", got)
	}
}

func TestRefNamesCheckout(t *testing.T) {
	r := newRepo(nil, Options{
		Branch: "main", DraftPrefix: "pressroom",
		Checkout: &Checkout{Namespace: "s1"},
	})
	if got := r.ownRef("local/x"); got != "refs/pressroom/s1/local/x" {
		t.Fatalf("ownRef = %s", got)
	}
	if got := r.trackingRef("main"); got != "refs/heads/main" {
		t.Fatalf("trackingRef(main) = %s", got)
	}
	if got := r.trackingRef("pressroom/drafts/posts/a"); got != "refs/pressroom/s1/drafts/pressroom/drafts/posts/a" {
		t.Fatalf("trackingRef(draft) = %s", got)
	}
}
