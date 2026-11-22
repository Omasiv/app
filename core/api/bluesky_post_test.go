package api

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/schema"
)

func TestGraphemes(t *testing.T) {
	for in, want := range map[string]int{
		"hello": 5, "héllo": 5, "héllo": 5, "👍🏽": 1, "👨‍👩‍👧": 1, "🇮🇳🇯🇵": 2, "❤️": 1, "日本語": 3,
	} {
		if got := Graphemes(in); got != want {
			t.Errorf("Graphemes(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestLinkFacets(t *testing.T) {
	text := "Ünïcode first: https://blog.example.com/2026/hello/. Done"
	f := linkFacets(text)
	if len(f) != 1 {
		t.Fatalf("facets = %v", f)
	}
	idx := f[0]["index"].(map[string]any)
	if got := text[idx["byteStart"].(int):idx["byteEnd"].(int)]; got != "https://blog.example.com/2026/hello/" {
		t.Fatalf("facet covers %q", got)
	}
}

func TestPostToBluesky(t *testing.T) {
	main, pds, s, site, _, x, _ := enabled(t, schema.PublishAll)
	ctx := context.Background()
	ref := EntryRef{Collection: "posts", Path: helloPath}
	if _, err := s.PostToBluesky(ctx, site.ID, ref, BlueskyPostInput{Text: "hi"}); !errors.Is(
		err,
		ErrBlueskyOff,
	) {
		t.Fatalf("post with Bluesky off = %v", err)
	}
	if _, err := s.SaveBlueskySettings(ctx, site.ID, blueskyInput(x)); err != nil {
		t.Fatal(err)
	}
	r, err := s.Publish(ctx, site.ID, editHello(t, s, site.ID, "Post me"), PublishOptions{})
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.PreviewBlueskyPost(site.ID, ref)
	// The collection's template decides the text, however short the entry is.
	if err != nil || p.Link != "https://blog.example.com/2026/hello/" ||
		p.Text != "Post me https://blog.example.com/2026/hello/" {
		t.Fatalf("preview = %+v, %v", p, err)
	}
	if _, err := s.PostToBluesky(ctx, site.ID, ref, BlueskyPostInput{Text: strings.Repeat("x", 301)}); err == nil {
		t.Fatal("too long accepted")
	}
	post, err := s.PostToBluesky(
		ctx,
		site.ID,
		ref,
		BlueskyPostInput{Text: p.Text + " " + p.Link, LinkCard: true},
	)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(post.URI, r.Atproto.URI[strings.LastIndex(r.Atproto.URI, "/"):]) {
		t.Fatalf("post key %s is not the document's %s", post.URI, r.Atproto.URI)
	}
	var rec map[string]any
	_ = json.Unmarshal(pds.Record(post.URI), &rec)
	embed := rec["embed"].(map[string]any)["external"].(map[string]any)
	if rec["text"] != p.Text+" "+p.Link || embed["uri"] != p.Link || rec["facets"] == nil {
		t.Fatalf("post record = %v", rec)
	}
	pushHeld(t, s, site.ID)
	if !strings.Contains(main(helloPath), "bluesky:\n") ||
		!strings.Contains(main(helloPath), post.URI) {
		t.Fatalf("entry not updated:\n%s", main(helloPath))
	}
	doc := docRecord(t, pds, r.Atproto.URI)
	if ref, _ := doc["bskyPostRef"].(map[string]any); ref["uri"] != post.URI ||
		ref["cid"] != post.CID {
		t.Fatalf("document = %v", doc)
	}
	if _, err := s.PostToBluesky(ctx, site.ID, ref, BlueskyPostInput{Text: "again"}); !errors.Is(
		err,
		ErrAlreadyPosted,
	) {
		t.Fatalf("second post: %v", err)
	}
	if st, _ := s.GetEntryBluesky(ctx, site.ID, ref); st.State != "posted" ||
		st.Post.URI != post.URI {
		t.Fatalf("state = %+v", st)
	}
	if n := len(pds.Records(collPost)); n != 1 {
		t.Fatalf("%d posts", n)
	}
}

func TestBlueskyWithoutCardAndLongEntries(t *testing.T) {
	_, pds, s, site, _, x, _ := enabled(t, schema.PublishAll)
	ctx := context.Background()
	if _, err := s.SaveBlueskySettings(ctx, site.ID, blueskyInput(x)); err != nil {
		t.Fatal(err)
	}
	ref := EntryRef{Collection: "posts", Path: helloPath}
	e := open(t, s, site.ID, "posts", helloPath)
	long := strings.Repeat("A long sentence about things. ", 20)
	d := save(
		t,
		s,
		site.ID,
		EntryEdit{
			Ref:    e.Ref,
			Base:   e.Base,
			Fields: map[string]any{"title": "Long one", "description": "What it is about"},
			Body:   &long,
		},
	).Draft
	if _, err := s.Publish(ctx, site.ID, d, PublishOptions{}); err != nil {
		t.Fatal(err)
	}
	p, err := s.PreviewBlueskyPost(site.ID, ref)
	if err != nil || p.Text != "Long one https://blog.example.com/2026/hello/" {
		t.Fatalf("preview = %+v, %v", p, err)
	}
	post, err := s.PostToBluesky(ctx, site.ID, ref, BlueskyPostInput{Text: "Just text"})
	if err != nil {
		t.Fatal(err)
	}
	var rec map[string]any
	_ = json.Unmarshal(pds.Record(post.URI), &rec)
	if _, ok := rec["embed"]; ok || rec["facets"] != nil {
		t.Fatalf("post without a card = %v", rec)
	}
	if got := fitGraphemes(strings.Repeat("ab", 200), 300); Graphemes(got) != 300 ||
		!strings.HasSuffix(got, "…") {
		t.Fatalf("fit = %d graphemes", Graphemes(got))
	}
}

// A failed post keeps its record key, so a retry replaces the post instead of
// adding a second one; the key is dropped once the link is on the entry.
func TestBlueskyRetryReusesItsKey(t *testing.T) {
	_, pds, s, site, _, x, _ := enabled(t, schema.PublishExplicit)
	ctx := context.Background()
	ref := EntryRef{Collection: "posts", Path: helloPath}
	if _, err := s.SaveBlueskySettings(ctx, site.ID, blueskyInput(x)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Publish(ctx, site.ID, editHello(t, s, site.ID, "Post me"), PublishOptions{}); err != nil {
		t.Fatal(err)
	}
	in := BlueskyPostInput{Text: "hi"}
	pds.FailNext("com.atproto.repo.putRecord", 1)
	if _, err := s.PostToBluesky(ctx, site.ID, ref, in); err == nil {
		t.Fatal("first post should fail")
	}
	key := s.blueskyPendingKey(site.ID, helloPath)
	if key == "" {
		t.Fatal("the failed post left no key to reuse")
	}
	post, err := s.PostToBluesky(ctx, site.ID, ref, in)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(post.URI, "/"+key) {
		t.Fatalf("retry used %s, want key %s", post.URI, key)
	}
	if got := s.blueskyPendingKey(site.ID, helloPath); got != "" {
		t.Fatalf("key %q kept after the link was saved", got)
	}
	if n := len(pds.Records(collPost)); n != 1 {
		t.Fatalf("%d posts", n)
	}
}

// A collection's own template can use the body and any field, and the body is
// cut so the whole post, link included, fits.
func TestBlueskyTemplateBodyAndFields(t *testing.T) {
	_, _, s, site, _, x, _ := enabled(t, schema.PublishExplicit)
	ctx := context.Background()
	in := blueskyInput(x)
	in.Collections["posts"] = schema.BlueskyCollection{
		Post: schema.BlueskyPostExplicit, URL: "/{year}/{slug}/", LinkCard: true,
		Template: "{body}\n\n{url}",
	}
	if _, err := s.SaveBlueskySettings(ctx, site.ID, in); err != nil {
		t.Fatal(err)
	}
	ref := EntryRef{Collection: "posts", Path: helloPath}
	e := open(t, s, site.ID, "posts", helloPath)
	body := strings.Repeat("A long sentence about things. ", 20)
	d := save(t, s, site.ID, EntryEdit{
		Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Long one"}, Body: &body,
	}).Draft
	if _, err := s.Publish(ctx, site.ID, d, PublishOptions{}); err != nil {
		t.Fatal(err)
	}
	p, err := s.PreviewBlueskyPost(site.ID, ref)
	link := "https://blog.example.com/2026/hello/"
	if err != nil || !strings.HasSuffix(p.Text, "…\n\n"+link) || Graphemes(p.Text) > 300 ||
		Graphemes(p.Text) < 250 {
		t.Fatalf("preview = %q (%d), %v", p.Text, Graphemes(p.Text), err)
	}
}
