package api

import (
	"context"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/schema"
)

// draftOf saves a draft of the hello entry with the given title and fields.
func draftOf(t *testing.T, s *Service, id, title string, fields map[string]any) DraftRef {
	t.Helper()
	e := open(t, s, id, "posts", helloPath)
	f := map[string]any{"title": title}
	for k, v := range fields {
		f[k] = v
	}
	return save(t, s, id, EntryEdit{Ref: e.Ref, Base: e.Base, Fields: f}).Draft
}

func previewOf(t *testing.T, s *Service, id string, d DraftRef) map[string]CrossPreview {
	t.Helper()
	list, err := s.PreviewCrosspost(context.Background(), id, d)
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]CrossPreview{}
	for _, p := range list {
		m[p.Dest] = p
	}
	return m
}

func TestPreviewCrosspostFromTheDraft(t *testing.T) {
	_, _, _, s, site := crossSite(t, schema.BlueskyPostAuto, schema.FediversePostExplicit)
	d := draftOf(t, s, site.ID, "A brand new title", nil)
	got := previewOf(t, s, site.ID, d)
	for _, id := range []string{"bluesky", "fediverse"} {
		if p := got[id]; !strings.Contains(p.Text, "A brand new title") || p.Count == 0 {
			t.Fatalf("%s preview = %+v", id, p)
		}
	}
	if got["bluesky"].Mode != "auto" || got["fediverse"].Mode != "explicit" ||
		got["bluesky"].Name != "Bluesky" {
		t.Fatalf("modes = %+v", got)
	}
}

func TestCountCrosspostTextFindsTheOverage(t *testing.T) {
	_, _, _, s, _ := crossSite(t, schema.BlueskyPostAuto, schema.FediversePostOff)
	c, err := s.CountCrosspostText("bluesky", strings.Repeat("x", 341))
	if err != nil || c.Limit != 300 || c.Count != 341 || c.Over != 41 {
		t.Fatalf("count = %+v, %v", c, err)
	}
	if c, _ := s.CountCrosspostText("micropub", strings.Repeat("x", 9000)); c.Limit != 0 ||
		c.Over != 0 {
		t.Fatalf("micropub has no limit: %+v", c)
	}
	if _, err := s.CountCrosspostText("nope", "x"); err == nil {
		t.Fatal("an unknown destination counted")
	}
}

func TestPreviewCrosspostListsOnlyDestinationsThatPost(t *testing.T) {
	_, _, _, s, site := crossSite(t, schema.BlueskyPostAuto, schema.FediversePostOff)
	got := previewOf(t, s, site.ID, draftOf(t, s, site.ID, "Long "+strings.Repeat("x ", 400), nil))
	if _, listed := got["fediverse"]; listed || got["bluesky"].Count > got["bluesky"].Limit {
		t.Fatalf("preview = %+v", got)
	}
}

func TestPreviewCrosspostSignedOutAndSkipped(t *testing.T) {
	_, _, masto, s, site := crossSite(t, schema.BlueskyPostExplicit, schema.FediversePostAuto)
	masto.Revoke()
	publishTitle(t, s, site.ID, "Out", nil) // the failed post is how this device finds out
	d := draftOf(
		t,
		s,
		site.ID,
		"Out again",
		map[string]any{"crosspost": map[string]any{"bluesky": false}},
	)
	got := previewOf(t, s, site.ID, d)
	if got["fediverse"].Blocked != "signedout" || !got["bluesky"].Skipped {
		t.Fatalf("preview = %+v", got)
	}
}

func TestPublishUsesTheEditedText(t *testing.T) {
	_, _, masto, s, site := crossSite(t, schema.BlueskyPostOff, schema.FediversePostAuto)
	d := draftOf(t, s, site.ID, "Edited", nil)
	r, err := s.Publish(context.Background(), site.ID, d, PublishOptions{
		CrosspostText: map[string]string{"fediverse": "Hand written"},
	})
	if err != nil || outcomes(r)["fediverse"] != "posted" {
		t.Fatalf("publish = %+v, %v", r, err)
	}
	if posts := masto.Posts(); len(posts) != 1 || posts[0].Text != "Hand written" {
		t.Fatalf("posts = %+v", posts)
	}
	if again := publishTitle(t, s, site.ID, "Again", nil); len(again.Crosspost) != 0 {
		t.Fatalf("posted twice: %+v", again.Crosspost)
	}
}

func TestLinkUnsavedFlag(t *testing.T) {
	_, s, site, _ := micropubSite(t, schema.MicropubPostExplicit, nil)
	publishTitle(t, s, site.ID, "First", nil)
	if d := destOf(t, s, site.ID, "micropub"); d.LinkUnsaved {
		t.Fatalf("nothing is pending: %+v", d)
	}
	if err := s.setMicropubPending(site.ID, helloPath, "https://micro.example.com/p/9"); err != nil {
		t.Fatal(err)
	}
	if d := destOf(t, s, site.ID, "micropub"); !d.LinkUnsaved || d.State != "posted" {
		t.Fatalf("a remembered post: %+v", d)
	}
}

func TestPreviewCrosspostDevtoIsTheWholeArticle(t *testing.T) {
	_, s, site := devtoSite(t, schema.DevtoPostExplicit, nil)
	e := open(t, s, site.ID, "posts", helloPath)
	d := save(t, s, site.ID, EntryEdit{
		Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Long"},
		Body: ptr("intro\n\n{{< youtube abc >}}\n"),
	}).Draft
	p := previewOf(t, s, site.ID, d)["devto"]
	if !p.Whole || p.Limit != 0 || len(p.Warnings) != 1 ||
		!strings.Contains(p.Warnings[0], "youtube") {
		t.Fatalf("preview = %+v", p)
	}
}

func TestPublishPostsAnAskMeDestinationOnlyWhenTicked(t *testing.T) {
	_, _, masto, s, site := crossSite(t, schema.BlueskyPostOff, schema.FediversePostExplicit)
	d := draftOf(t, s, site.ID, "Ask", nil)
	r, err := s.Publish(context.Background(), site.ID, d, PublishOptions{})
	if err != nil || len(r.Crosspost) != 0 || len(masto.Posts()) != 0 {
		t.Fatalf("posted without being ticked: %+v, %v", r.Crosspost, err)
	}
	d = draftOf(t, s, site.ID, "Ask again", nil)
	r, err = s.Publish(context.Background(), site.ID, d, PublishOptions{
		CrosspostAsk: []string{"fediverse"},
	})
	if err != nil || outcomes(r)["fediverse"] != "posted" || len(masto.Posts()) != 1 {
		t.Fatalf("ticked: %+v, %v", r.Crosspost, err)
	}
}

func TestAskedDestinationPostsEvenIfTheEntrySkippedItBefore(t *testing.T) {
	_, _, masto, s, site := crossSite(t, schema.BlueskyPostOff, schema.FediversePostExplicit)
	d := draftOf(t, s, site.ID, "Skipped before", map[string]any{
		"crosspost": map[string]any{"fediverse": false},
	})
	r, err := s.Publish(context.Background(), site.ID, d, PublishOptions{
		CrosspostAsk: []string{"fediverse"},
	})
	if err != nil || outcomes(r)["fediverse"] != "posted" || len(masto.Posts()) != 1 {
		t.Fatalf("an explicit tick was ignored: %+v, %v", r.Crosspost, err)
	}
}
