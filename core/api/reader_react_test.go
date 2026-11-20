package api

import (
	"context"
	"testing"

	"github.com/webxsid/pressroom/core/internal/fakepds"
	"github.com/webxsid/pressroom/core/reader"
)

// reactService is signed in to the fake PDS, which also answers as the AppView.
func reactService(t *testing.T) (*Service, *fakepds.Server) {
	t.Helper()
	pds := fakepds.New()
	s, err := New(t.TempDir(), newFakeStore(), Options{HTTPClient: pds.Client(), LookupTXT: pds.LookupTXT, AppViewBase: fakepds.PDS})
	if err != nil {
		t.Fatal(err)
	}
	signInAtproto(t, s, pds)
	return s, pds
}

func put(t *testing.T, s *Service, collection, rkey string, rec map[string]any) string {
	t.Helper()
	sess, xc, err := s.atprotoSession(context.Background(), fakepds.DID)
	if err != nil {
		t.Fatal(err)
	}
	r, err := xc.PutRecord(context.Background(), sess, collection, rkey, rec)
	if err != nil {
		t.Fatal(err)
	}
	return r.URI + "|" + r.CID
}

func TestReactionTargets(t *testing.T) {
	s, _ := reactService(t)
	ctx := context.Background()
	root := put(t, s, "app.bsky.feed.post", "p1", map[string]any{"text": "root"})
	rootURI, rootCID, _ := cut(root)
	put(t, s, "app.bsky.feed.post", "p2", map[string]any{"text": "a reply", "reply": map[string]any{
		"root": map[string]any{"uri": rootURI, "cid": rootCID}, "parent": map[string]any{"uri": rootURI, "cid": rootCID},
	}})
	put(t, s, "site.standard.document", "d1", map[string]any{"title": "Linked", "bskyPostRef": map[string]any{"uri": rootURI, "cid": rootCID}})
	put(t, s, "site.standard.document", "d2", map[string]any{"title": "Unlinked"})
	at := func(coll, rkey string) string { return "at://" + fakepds.DID + "/" + coll + "/" + rkey }

	// A Bluesky post is its own root.
	got, reason, err := s.reactionTarget(ctx, reader.Source{Kind: reader.KindBluesky}, reader.Item{ID: at("app.bsky.feed.post", "p1")})
	if err != nil || reason != "" || got.URI != rootURI || got.CID != rootCID || got.RootURI != rootURI {
		t.Fatalf("post: %+v %q %v", got, reason, err)
	}
	// A reply points at its thread's root, with itself as the parent.
	got, _, err = s.reactionTarget(ctx, reader.Source{Kind: reader.KindBluesky}, reader.Item{ID: at("app.bsky.feed.post", "p2")})
	if err != nil || got.URI != at("app.bsky.feed.post", "p2") || got.RootURI != rootURI || got.RootCID != rootCID {
		t.Fatalf("reply: %+v %v", got, err)
	}
	// A Standard.site document reacts through its linked Bluesky post.
	got, reason, err = s.reactionTarget(ctx, reader.Source{Kind: reader.KindStandard}, reader.Item{ID: at("site.standard.document", "d1")})
	if err != nil || reason != "" || got.URI != rootURI {
		t.Fatalf("linked document: %+v %q %v", got, reason, err)
	}
	// Without the link there is nothing to react to, and no error.
	if _, reason, err = s.reactionTarget(ctx, reader.Source{Kind: reader.KindStandard}, reader.Item{ID: at("site.standard.document", "d2")}); err != nil || reason != reasonNoBskyPost {
		t.Fatalf("unlinked document: %q %v", reason, err)
	}
	// RSS has no reactions.
	if _, reason, err = s.reactionTarget(ctx, reader.Source{Kind: reader.KindFeed}, reader.Item{ID: "x"}); err != nil || reason != reasonNotAtproto {
		t.Fatalf("rss: %q %v", reason, err)
	}
	// A post that does not exist is an error, not a reason.
	if _, _, err = s.reactionTarget(ctx, reader.Source{Kind: reader.KindBluesky}, reader.Item{ID: at("app.bsky.feed.post", "nope")}); err == nil {
		t.Fatal("a missing post must fail")
	}
}

func cut(s string) (string, string, bool) {
	for i := 0; i < len(s); i++ {
		if s[i] == '|' {
			return s[:i], s[i+1:], true
		}
	}
	return s, "", false
}
