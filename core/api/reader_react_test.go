package api

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/internal/fakepds"
	"github.com/webxsid/pressroom/core/reader"
)

// reactService is signed in to the fake PDS, which also answers as the AppView.
func reactService(t *testing.T) (*Service, *fakepds.Server) {
	t.Helper()
	pds := fakepds.New()
	s, err := New(
		t.TempDir(),
		newFakeStore(),
		Options{HTTPClient: pds.Client(), LookupTXT: pds.LookupTXT, AppViewBase: fakepds.PDS},
	)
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
		"root": map[string]any{
			"uri": rootURI,
			"cid": rootCID,
		}, "parent": map[string]any{"uri": rootURI, "cid": rootCID},
	}})
	put(
		t,
		s,
		"site.standard.document",
		"d1",
		map[string]any{
			"title":       "Linked",
			"bskyPostRef": map[string]any{"uri": rootURI, "cid": rootCID},
		},
	)
	put(t, s, "site.standard.document", "d2", map[string]any{"title": "Unlinked"})
	at := func(coll, rkey string) string { return "at://" + fakepds.DID + "/" + coll + "/" + rkey }

	// A Bluesky post is its own root.
	got, reason, err := s.reactionTarget(
		ctx,
		reader.Source{Kind: reader.KindBluesky},
		reader.Item{ID: at("app.bsky.feed.post", "p1"), Ref: at("app.bsky.feed.post", "p1")},
	)
	if err != nil || reason != "" || got.URI != rootURI || got.CID != rootCID ||
		got.RootURI != rootURI {
		t.Fatalf("post: %+v %q %v", got, reason, err)
	}
	// A reply points at its thread's root, with itself as the parent.
	got, _, err = s.reactionTarget(
		ctx,
		reader.Source{Kind: reader.KindBluesky},
		reader.Item{ID: at("app.bsky.feed.post", "p2"), Ref: at("app.bsky.feed.post", "p2")},
	)
	if err != nil || got.URI != at("app.bsky.feed.post", "p2") || got.RootURI != rootURI ||
		got.RootCID != rootCID {
		t.Fatalf("reply: %+v %v", got, err)
	}
	// A Standard.site document reacts through its linked Bluesky post.
	got, reason, err = s.reactionTarget(
		ctx,
		reader.Source{Kind: reader.KindStandard},
		reader.Item{
			ID:  at("site.standard.document", "d1"),
			Ref: at("site.standard.document", "d1"),
		},
	)
	if err != nil || reason != "" || got.URI != rootURI {
		t.Fatalf("linked document: %+v %q %v", got, reason, err)
	}
	// Without the link there is nothing to react to, and no error.
	if _, reason, err = s.reactionTarget(ctx, reader.Source{Kind: reader.KindStandard}, reader.Item{ID: at("site.standard.document", "d2"), Ref: at("site.standard.document", "d2")}); err != nil ||
		reason != reasonNoBskyPost {
		t.Fatalf("unlinked document: %q %v", reason, err)
	}
	// RSS has no reactions.
	if _, reason, err = s.reactionTarget(ctx, reader.Source{Kind: reader.KindFeed}, reader.Item{ID: "x", Ref: "x"}); err != nil ||
		reason != reasonNotAtproto {
		t.Fatalf("rss: %q %v", reason, err)
	}
	// A post that does not exist is an error, not a reason.
	if _, _, err = s.reactionTarget(ctx, reader.Source{Kind: reader.KindBluesky}, reader.Item{ID: at("app.bsky.feed.post", "nope"), Ref: at("app.bsky.feed.post", "nope")}); err == nil {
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

// follow adds a source and its items, without fetching.
func follow(t *testing.T, s *Service, kind reader.Kind, addr string, items ...reader.Item) string {
	t.Helper()
	typ := map[reader.Kind]string{reader.KindFeed: "rss", reader.KindBluesky: "bluesky", reader.KindStandard: "standard-site"}[kind]
	if _, err := s.ImportSubscriptions(context.Background(), `<opml version="2.0"><body><outline type="`+typ+`" text="S" xmlUrl="`+addr+`"/></body></opml>`); err != nil {
		t.Fatal(err)
	}
	id := reader.SourceID(kind, addr)
	for i := range items {
		items[i].SourceID = id
		items[i].Published = time.Now()
	}
	if _, err := s.feedStore().Merge(id, items); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestLikeAndUnlike(t *testing.T) {
	s, pds := reactService(t)
	ctx := context.Background()
	uri, cid, _ := cut(put(t, s, "app.bsky.feed.post", "p1", map[string]any{"text": "hello"}))
	src := follow(
		t,
		s,
		reader.KindBluesky,
		"at://alice.example.com",
		reader.Item{ID: uri, Ref: uri, SourceID: "", Title: "hello"},
	)

	st, err := s.GetReactions(ctx, src, uri)
	if err != nil || !st.Available || st.Liked || !st.CanReact || len(st.Identities) != 1 {
		t.Fatalf("before: %+v %v", st, err)
	}
	st, err = s.LikeFeedItem(ctx, src, uri, "", true)
	if err != nil || !st.Liked {
		t.Fatalf("like: %+v %v", st, err)
	}
	likes := pds.Records("app.bsky.feed.like")
	if len(likes) != 1 {
		t.Fatalf("want one like record, got %v", likes)
	}
	var rec struct {
		Subject struct{ URI, CID string }
		Type    string `json:"$type"`
	}
	_ = json.Unmarshal(pds.Record(likes[0]), &rec)
	if rec.Type != "app.bsky.feed.like" || rec.Subject.URI != uri || rec.Subject.CID != cid {
		t.Fatalf("like record = %s", pds.Record(likes[0]))
	}
	// Liking again changes nothing; the state survives a fresh read.
	if _, err := s.LikeFeedItem(ctx, src, uri, "", true); err != nil ||
		len(pds.Records("app.bsky.feed.like")) != 1 {
		t.Fatalf("second like: %v %v", err, pds.Records("app.bsky.feed.like"))
	}
	if st, _ := s.GetReactions(ctx, src, uri); !st.Liked {
		t.Fatal("the like was forgotten")
	}
	st, err = s.LikeFeedItem(ctx, src, uri, "", false)
	if err != nil || st.Liked || len(pds.Records("app.bsky.feed.like")) != 0 {
		t.Fatalf("unlike: %+v %v %v", st, err, pds.Records("app.bsky.feed.like"))
	}
	// Unliking what was never liked is fine.
	if _, err := s.LikeFeedItem(ctx, src, uri, "", false); err != nil {
		t.Fatalf("unlike again: %v", err)
	}
}

func TestLikeRefusals(t *testing.T) {
	s, pds := reactService(t)
	ctx := context.Background()
	uri, _, _ := cut(put(t, s, "app.bsky.feed.post", "p1", map[string]any{"text": "hello"}))
	src := follow(
		t,
		s,
		reader.KindBluesky,
		"at://alice.example.com",
		reader.Item{ID: uri, Ref: uri},
	)
	rss := follow(t, s, reader.KindFeed, "https://a.example/feed", reader.Item{ID: "g1"})

	if _, err := s.LikeFeedItem(ctx, rss, "g1", "", true); err == nil {
		t.Fatal("an RSS item was liked")
	}
	if st, _ := s.GetReactions(ctx, rss, "g1"); st.Available || st.Reason == "" {
		t.Fatalf("rss state = %+v", st)
	}
	// A session from before likes existed.
	list, _ := s.ListAtproto()
	v, _ := s.store.Get(atprotoSecretKey(list[0].ID))
	var sec atprotoSecret
	_ = json.Unmarshal([]byte(v), &sec)
	good := v
	sec.Credentials.Scope = "atproto repo:app.bsky.feed.post?action=create"
	b, _ := json.Marshal(sec)
	_ = s.store.Set(atprotoSecretKey(list[0].ID), string(b))
	if _, err := s.LikeFeedItem(ctx, src, uri, "", true); !errors.Is(err, ErrNeedReactAllowed) {
		t.Fatalf("old session: %v", err)
	}
	_ = s.store.Set(atprotoSecretKey(list[0].ID), good)
	// Two accounts and none chosen: no guess.
	s.mu.Lock()
	s.atproto["second"] = AtprotoIdentity{
		ID:     "second",
		DID:    "did:plc:second",
		Handle: "b.example.com",
	}
	s.mu.Unlock()
	if _, err := s.LikeFeedItem(ctx, src, uri, "", true); !errors.Is(err, ErrChooseIdentity) {
		t.Fatalf("two accounts: %v", err)
	}
	if len(pds.Records("app.bsky.feed.like")) != 0 {
		t.Fatal("a refused like wrote a record")
	}
}

func TestReplyToFeedItem(t *testing.T) {
	s, pds := reactService(t)
	ctx := context.Background()
	rootURI, rootCID, _ := cut(
		put(t, s, "app.bsky.feed.post", "p1", map[string]any{"text": "root"}),
	)
	replyURI, replyCID, _ := cut(
		put(t, s, "app.bsky.feed.post", "p2", map[string]any{"text": "mid", "reply": map[string]any{
			"root": map[string]any{
				"uri": rootURI,
				"cid": rootCID,
			}, "parent": map[string]any{"uri": rootURI, "cid": rootCID},
		}}),
	)
	src := follow(
		t,
		s,
		reader.KindBluesky,
		"at://alice.example.com",
		reader.Item{ID: replyURI, Ref: replyURI},
	)
	before := len(pds.Records("app.bsky.feed.post"))

	for _, bad := range []string{"", "   ", strings.Repeat("x", 301)} {
		if _, err := s.ReplyToFeedItem(ctx, src, replyURI, "", bad); err == nil {
			t.Fatalf("accepted %d characters", len(bad))
		}
	}
	if len(pds.Records("app.bsky.feed.post")) != before {
		t.Fatal("a refused reply wrote a record")
	}
	res, err := s.ReplyToFeedItem(ctx, src, replyURI, "", "  Nice one  ")
	if err != nil || !strings.HasPrefix(res.URL, "https://bsky.app/profile/"+fakepds.DID+"/post/") {
		t.Fatalf("reply: %+v %v", res, err)
	}
	var rec struct {
		Text  string
		Reply struct {
			Root, Parent struct{ URI, CID string }
		}
	}
	_ = json.Unmarshal(pds.Record(res.URI), &rec)
	if rec.Text != "Nice one" || rec.Reply.Root.URI != rootURI || rec.Reply.Root.CID != rootCID ||
		rec.Reply.Parent.URI != replyURI ||
		rec.Reply.Parent.CID != replyCID {
		t.Fatalf("reply record = %s", pds.Record(res.URI))
	}
}
