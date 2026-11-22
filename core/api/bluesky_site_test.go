package api

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/schema"
)

func blueskyInput(x AtprotoIdentity) BlueskySettingsInput {
	return BlueskySettingsInput{
		IdentityID: x.ID, URL: "https://blog.example.com/",
		Collections: map[string]schema.BlueskyCollection{
			"posts": {Post: schema.BlueskyPostExplicit, URL: "/{year}/{slug}/", LinkCard: true},
		},
	}
}

func TestBlueskySaveWritesFileOnce(t *testing.T) {
	srv, _, s, site, x := atprotoSite(t)
	ctx := context.Background()
	st, err := s.GetBlueskySettings(site.ID)
	if err != nil || st.On || st.Suggestion.Collections["posts"].URL != "/posts/{slug}/" ||
		st.Suggestion.Collections["posts"].Post != schema.BlueskyPostOff {
		t.Fatalf("status off: %+v, %v", st, err)
	}
	before := commitCount(t, srv)
	st, err = s.SaveBlueskySettings(ctx, site.ID, blueskyInput(x))
	if err != nil {
		t.Fatal(err)
	}
	pushHeld(t, s, site.ID)
	if got := commitCount(t, srv); got != before+1 {
		t.Fatalf("commits %d -> %d, want one", before, got)
	}
	file := onServer(t, srv, "main", schema.BlueskyFile)
	for _, want := range []string{"did: " + x.DID, "url: https://blog.example.com\n", "key: bluesky\n", "post: explicit", "linkCard: true"} {
		if !strings.Contains(file, want) {
			t.Fatalf("file lacks %q:\n%s", want, file)
		}
	}
	if !st.On || st.Settings.DID != x.DID || st.Identity == nil || st.Identity.ID != x.ID {
		t.Fatalf("status = %+v", st)
	}
	// Saving the same thing again commits nothing.
	if _, err := s.SaveBlueskySettings(ctx, site.ID, blueskyInput(x)); err != nil {
		t.Fatal(err)
	}
	if got := commitCount(t, srv); got != before+1 {
		t.Fatalf("a no-op save committed: %d", got)
	}
	// It needs no Standard.site settings.
	if sc, _ := s.AtprotoStatus(ctx, site.ID); sc.Settings != nil {
		t.Fatal("saving Bluesky settings turned Standard.site on")
	}
}

func TestBlueskySaveRefusals(t *testing.T) {
	_, _, s, site, x := atprotoSite(t)
	ctx := context.Background()
	for name, in := range map[string]BlueskySettingsInput{
		"no account":   {URL: "https://blog.example.com", Collections: blueskyInput(x).Collections},
		"unknown":      {IdentityID: "nope", URL: "https://blog.example.com"},
		"no address":   {IdentityID: x.ID},
		"http address": {IdentityID: x.ID, URL: "http://blog.example.com"},
		"bad token":    {IdentityID: x.ID, URL: "https://blog.example.com", Collections: map[string]schema.BlueskyCollection{"posts": {Post: "explicit", URL: "/{slug}/", Template: "{title} {nope}"}}},
	} {
		if _, err := s.SaveBlueskySettings(ctx, site.ID, in); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	// The key is fixed once on, and may not be another service's.
	if _, err := s.SaveBlueskySettings(ctx, site.ID, blueskyInput(x)); err != nil {
		t.Fatal(err)
	}
	in := blueskyInput(x)
	in.Key = "other"
	if _, err := s.SaveBlueskySettings(ctx, site.ID, in); err == nil {
		t.Error("changed the key once on")
	}
}

func TestBlueskyPostsWithoutStandardSite(t *testing.T) {
	srv, pds, s, site, x := atprotoSite(t)
	ctx := context.Background()
	ref := EntryRef{Collection: "posts", Path: helloPath}
	if _, err := s.PostToBluesky(ctx, site.ID, ref, BlueskyPostInput{Text: "hi"}); !errors.Is(
		err,
		ErrBlueskyOff,
	) {
		t.Fatalf("post with Bluesky off = %v, want ErrBlueskyOff", err)
	}
	if st, _ := s.GetEntryBluesky(ctx, site.ID, ref); st.State != "off" {
		t.Fatalf("state off = %+v", st)
	}
	if _, err := s.SaveBlueskySettings(ctx, site.ID, blueskyInput(x)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Publish(ctx, site.ID, editHello(t, s, site.ID, "Post me"), PublishOptions{}); err != nil {
		t.Fatal(err)
	}
	if st, _ := s.GetEntryBluesky(ctx, site.ID, ref); st.State != "ready" {
		t.Fatalf("state ready = %+v", st)
	}
	p, err := s.PreviewBlueskyPost(site.ID, ref)
	if err != nil || p.Link != "https://blog.example.com/2026/hello/" ||
		p.Text != "Post me https://blog.example.com/2026/hello/" {
		t.Fatalf("preview = %+v, %v", p, err)
	}
	post, err := s.PostToBluesky(
		ctx,
		site.ID,
		ref,
		BlueskyPostInput{Text: p.Text + " " + p.Link, LinkCard: true},
	)
	if err != nil {
		t.Fatalf("post without Standard.site: %v", err)
	}
	if n := len(pds.Records(collDocument)); n != 0 {
		t.Fatalf("%d document records written; Bluesky posting must not write any", n)
	}
	if n := len(pds.Records(collPost)); n != 1 {
		t.Fatalf("%d posts", n)
	}
	pushHeld(t, s, site.ID)
	entry := onServer(t, srv, "main", helloPath)
	if !strings.Contains(entry, "bluesky:\n") || !strings.Contains(entry, post.URI) {
		t.Fatalf("entry lacks its own bluesky link:\n%s", entry)
	}
	if _, err := s.PostToBluesky(ctx, site.ID, ref, BlueskyPostInput{Text: "again"}); !errors.Is(
		err,
		ErrAlreadyPosted,
	) {
		t.Fatalf("second post: %v", err)
	}
	if st, _ := s.GetEntryBluesky(ctx, site.ID, ref); st.State != "posted" || st.Post == nil ||
		st.Post.URI != post.URI ||
		st.Post.URL != post.URL {
		t.Fatalf("state posted = %+v", st)
	}
}

func TestBlueskyCollectionOffIsRefused(t *testing.T) {
	_, _, s, site, x := atprotoSite(t)
	ctx := context.Background()
	in := blueskyInput(x)
	in.Collections["posts"] = schema.BlueskyCollection{Post: schema.BlueskyPostOff, URL: "/{slug}/"}
	if _, err := s.SaveBlueskySettings(ctx, site.ID, in); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Publish(ctx, site.ID, editHello(t, s, site.ID, "Post me"), PublishOptions{}); err != nil {
		t.Fatal(err)
	}
	ref := EntryRef{Collection: "posts", Path: helloPath}
	if _, err := s.PostToBluesky(ctx, site.ID, ref, BlueskyPostInput{Text: "hi"}); !errors.Is(
		err,
		ErrBlueskyCollectionOff,
	) {
		t.Fatalf("post from an off collection = %v", err)
	}
}

func TestBlueskyAlsoLinksTheStandardSiteDocument(t *testing.T) {
	main, pds, s, site, _, x, _ := enabled(t, schema.PublishAll)
	ctx := context.Background()
	if _, err := s.SaveBlueskySettings(ctx, site.ID, blueskyInput(x)); err != nil {
		t.Fatal(err)
	}
	r, err := s.Publish(ctx, site.ID, editHello(t, s, site.ID, "Post me"), PublishOptions{})
	if err != nil {
		t.Fatal(err)
	}
	ref := EntryRef{Collection: "posts", Path: helloPath}
	post, err := s.PostToBluesky(
		ctx,
		site.ID,
		ref,
		BlueskyPostInput{Text: "Hello https://blog.example.com/2026/hello/"},
	)
	if err != nil {
		t.Fatal(err)
	}
	// The post shares the document's key, so a retry replaces it.
	if !strings.HasSuffix(post.URI, r.Atproto.URI[strings.LastIndex(r.Atproto.URI, "/"):]) {
		t.Fatalf("post key %s is not the document's %s", post.URI, r.Atproto.URI)
	}
	doc := docRecord(t, pds, r.Atproto.URI)
	if ref, _ := doc["bskyPostRef"].(map[string]any); ref["uri"] != post.URI ||
		ref["cid"] != post.CID {
		t.Fatalf("document = %v", doc)
	}
	// The link lives under Bluesky's key, not inside Standard.site's.
	pushHeld(t, s, site.ID)
	entry := main(helloPath)
	if i := strings.Index(entry, "atproto:"); i >= 0 &&
		strings.Contains(entry[i:], "bluesky:\n    uri") {
		t.Fatalf("the link is still nested in the atproto key:\n%s", entry)
	}
	if !strings.Contains(entry, "bluesky:") || !strings.Contains(entry, post.URI) {
		t.Fatalf("entry lacks the bluesky key:\n%s", entry)
	}
}

func TestBlueskyStateWhenTheAccountIsNotOnThisDevice(t *testing.T) {
	_, _, s, site, x := atprotoSite(t)
	ctx := context.Background()
	if _, err := s.SaveBlueskySettings(ctx, site.ID, blueskyInput(x)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Publish(ctx, site.ID, editHello(t, s, site.ID, "Post me"), PublishOptions{}); err != nil {
		t.Fatal(err)
	}
	// A site that posts as the account keeps it on this device.
	if err := s.RemoveAtproto(x.ID); !errors.Is(err, ErrAtprotoInUse) {
		t.Fatalf("removed an account a site posts as: %v", err)
	}
	// Another device has the site but not the account.
	s.mu.Lock()
	delete(s.atproto, x.ID)
	s.mu.Unlock()
	if st, _ := s.GetEntryBluesky(ctx, site.ID, EntryRef{Collection: "posts", Path: helloPath}); st.State != "signedout" {
		t.Fatalf("state = %+v", st)
	}
}

func TestDisableBlueskyTurnsPostingOff(t *testing.T) {
	_, _, s, site, x := atprotoSite(t)
	ctx := context.Background()
	if _, err := s.SaveBlueskySettings(ctx, site.ID, blueskyInput(x)); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableBluesky(ctx, site.ID); err != nil {
		t.Fatal(err)
	}
	if st, _ := s.GetBlueskySettings(site.ID); st.On {
		t.Fatalf("still on: %+v", st)
	}
	if err := s.DisableBluesky(ctx, site.ID); !errors.Is(err, ErrBlueskyOff) {
		t.Fatalf("turning off twice = %v", err)
	}
	if err := s.RemoveAtproto(x.ID); err != nil {
		t.Fatalf("the account is free again: %v", err)
	}
}
