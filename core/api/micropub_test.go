package api

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/internal/fakemicropub"
	"github.com/webxsid/pressroom/core/schema"
)

// micropubSite is a site that posts its "posts" collection to the fake Micropub endpoint.
func micropubSite(
	t *testing.T,
	mode string,
	tweak func(*schema.MicropubCollection),
) (*fakemicropub.Server, *Service, SiteSummary, MicropubIdentity) {
	t.Helper()
	_, url := seedFiles(t, contentFiles)
	fake := fakemicropub.New()
	s, err := New(t.TempDir(), newFakeStore(), Options{HTTPClient: fake.Client()})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	site, err := s.AddSite(ctx, url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	x, err := s.AddMicropub(ctx, fakemicropub.URL, fakemicropub.Token)
	if err != nil {
		t.Fatal(err)
	}
	c := schema.MicropubCollection{Post: mode, URL: "/{year}/{slug}/", Template: "{title} {url}"}
	if tweak != nil {
		tweak(&c)
	}
	if _, err := s.SaveMicropubSettings(ctx, site.ID, MicropubSettingsInput{
		IdentityID:  x.ID,
		URL:         "https://blog.example.com",
		Collections: map[string]schema.MicropubCollection{"posts": c},
	}); err != nil {
		t.Fatal(err)
	}
	return fake, s, site, x
}

func TestMicropubAccounts(t *testing.T) {
	fake := fakemicropub.New()
	s, err := New(t.TempDir(), newFakeStore(), Options{HTTPClient: fake.Client()})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := s.AddMicropub(ctx, "http://micro.example.com/micropub", "x"); err == nil {
		t.Error("an http endpoint was accepted")
	}
	if _, err := s.AddMicropub(ctx, fakemicropub.URL, "wrong"); err == nil ||
		!strings.Contains(err.Error(), "refused") {
		t.Errorf("a wrong token: %v", err)
	}
	if l, _ := s.ListMicropub(); len(l) != 0 {
		t.Fatalf("a refused token was kept: %+v", l)
	}
	x, err := s.AddMicropub(ctx, fakemicropub.URL, fakemicropub.Token)
	if err != nil || x.Label != fakemicropub.Host {
		t.Fatalf("add = %+v, %v", x, err)
	}
	again, err := s.AddMicropub(ctx, fakemicropub.URL, fakemicropub.Token)
	if err != nil || again.ID != x.ID {
		t.Fatalf("the same endpoint is one account: %+v, %v", again, err)
	}
	if err := s.RemoveMicropub(x.ID); err != nil {
		t.Fatal(err)
	}
	if l, _ := s.ListMicropub(); len(l) != 0 {
		t.Fatalf("after remove: %+v", l)
	}
}

func TestMicropubAutoPostsOnPublishOnce(t *testing.T) {
	fake, s, site, _ := micropubSite(t, schema.MicropubPostAuto, nil)
	r := publishTitle(t, s, site.ID, "First", nil)
	if got := outcomes(r); got["micropub"] != "posted" {
		t.Fatalf("outcomes = %+v", r.Crosspost)
	}
	p := fake.Posts()
	if len(p) != 1 || p[0].Content != "First https://blog.example.com/2026/hello/" ||
		p[0].Name != "" || len(p[0].Categories) != 0 {
		t.Fatalf("posts = %+v", p)
	}
	d := destOf(t, s, site.ID, "micropub")
	if d.State != "posted" || d.Post == nil || d.Post.URL != p[0].Location || d.WillAuto {
		t.Fatalf("dest = %+v", d)
	}
	if r := publishTitle(t, s, site.ID, "Second", nil); len(r.Crosspost) != 0 {
		t.Fatalf("republish posted again: %+v", r.Crosspost)
	}
	if n := len(fake.Posts()); n != 1 {
		t.Fatalf("%d posts", n)
	}
}

func TestMicropubSendsTitleAndTagsWhenAsked(t *testing.T) {
	fake, s, site, _ := micropubSite(
		t,
		schema.MicropubPostAuto,
		func(c *schema.MicropubCollection) {
			c.Title, c.Tags, c.Template = true, true, "{body}"
		},
	)
	publishTitle(t, s, site.ID, "A title", map[string]any{"tags": []any{"go", "film"}})
	p := fake.Posts()
	if len(p) != 1 || p[0].Name != "A title" || strings.Join(p[0].Categories, ",") != "go,film" {
		t.Fatalf("posts = %+v", p)
	}
}

func TestMicropubAskModePostsByHandOnce(t *testing.T) {
	fake, s, site, _ := micropubSite(t, schema.MicropubPostExplicit, nil)
	ctx := context.Background()
	r := publishTitle(t, s, site.ID, "First", nil)
	if len(r.Crosspost) != 0 || len(fake.Posts()) != 0 {
		t.Fatalf("ask mode posted on publish: %+v", r.Crosspost)
	}
	if d := destOf(t, s, site.ID, "micropub"); d.State != "ready" || d.WillAuto {
		t.Fatalf("dest = %+v", d)
	}
	prev, err := s.PreviewMicropubPost(ctx, site.ID, helloRef)
	if err != nil || prev.Text != "First https://blog.example.com/2026/hello/" || prev.Limit != 0 {
		t.Fatalf("preview = %+v, %v", prev, err)
	}
	p, err := s.PostEntryToMicropub(ctx, site.ID, helloRef, MicropubPostInput{Text: "Hand written"})
	if err != nil || p.URL == "" || fake.Posts()[0].Content != "Hand written" {
		t.Fatalf("post = %+v, %v", p, err)
	}
	if _, err := s.PostEntryToMicropub(ctx, site.ID, helloRef, MicropubPostInput{Text: "again"}); !errors.Is(
		err,
		ErrMicropubAlreadyPosted,
	) {
		t.Fatalf("second post: %v", err)
	}
}

// The server has the post but its link is not on the entry: a retry writes
// only the link, and never posts again.
func TestMicropubRetryWritesOnlyTheLink(t *testing.T) {
	fake, s, site, _ := micropubSite(t, schema.MicropubPostExplicit, nil)
	ctx := context.Background()
	publishTitle(t, s, site.ID, "First", nil)
	const loc = "https://micro.example.com/2026/11/22/9"
	if err := s.setMicropubPending(site.ID, helloPath, loc); err != nil {
		t.Fatal(err)
	}
	if d := destOf(t, s, site.ID, "micropub"); d.State != "posted" || d.Post.URL != loc {
		t.Fatalf("a remembered post reads as posted: %+v", d)
	}
	p, err := s.PostEntryToMicropub(ctx, site.ID, helloRef, MicropubPostInput{Text: "x"})
	if err != nil || p.URL != loc || len(fake.Posts()) != 0 {
		t.Fatalf("post = %+v, %v, server has %d", p, err, len(fake.Posts()))
	}
	if got := s.micropubPendingURL(site.ID, helloPath); got != "" {
		t.Fatalf("pending kept after the link was saved: %q", got)
	}
	if d := destOf(t, s, site.ID, "micropub"); d.State != "posted" || d.Post.URL != loc {
		t.Fatalf("dest = %+v", d)
	}
}

func TestMicropubSignedOutNeverFailsThePublish(t *testing.T) {
	fake, s, site, _ := micropubSite(t, schema.MicropubPostAuto, nil)
	fake.Revoke()
	r := publishTitle(t, s, site.ID, "First", nil)
	if got := outcomes(r); got["micropub"] != "signedout" {
		t.Fatalf("outcomes = %+v", r.Crosspost)
	}
	if d := destOf(t, s, site.ID, "micropub"); d.State != "signedout" {
		t.Fatalf("dest = %+v", d)
	}
}

func TestMicropubPostTextHasNoLimit(t *testing.T) {
	_, s, site, _ := micropubSite(t, schema.MicropubPostExplicit, nil)
	e := open(t, s, site.ID, "posts", helloPath)
	body := strings.Repeat("A long sentence about things. ", 40)
	d := save(t, s, site.ID, EntryEdit{
		Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Long", "date": "2030-01-02"}, Body: &body,
	}).Draft
	if _, err := s.Publish(context.Background(), site.ID, d, PublishOptions{}); err != nil {
		t.Fatal(err)
	}
	p, err := s.PreviewPostTemplate(context.Background(), site.ID, PostTemplateInput{
		Kind: "micropub", Collection: "posts", Template: "{body}\n\n{url}",
		SiteURL: "https://blog.example.com", URLPattern: "/{year}/{slug}/",
	})
	if err != nil || p.Limit != 0 || strings.Contains(p.Text, "…") ||
		!strings.Contains(p.Text, strings.TrimSpace(body)) {
		t.Fatalf("preview = %+v, %v", p, err)
	}
}
