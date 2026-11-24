package api

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/internal/fakedevto"
	"github.com/webxsid/pressroom/core/schema"
)

// devtoSite is a site that posts its "posts" collection to the fake dev.to.
func devtoSite(
	t *testing.T,
	mode string,
	tweak func(*schema.DevtoCollection),
) (*fakedevto.Server, *Service, SiteSummary) {
	t.Helper()
	_, url := seedFiles(t, contentFiles)
	fake := fakedevto.New()
	s, err := New(t.TempDir(), newFakeStore(), Options{HTTPClient: fake.Client()})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	site, err := s.AddSite(ctx, url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddDevto(ctx, fakedevto.Key, ""); err != nil {
		t.Fatal(err)
	}
	c := schema.DevtoCollection{Post: mode, URL: "/{year}/{slug}/"}
	if tweak != nil {
		tweak(&c)
	}
	if _, err := s.SaveDevtoSettings(ctx, site.ID, DevtoSettingsInput{
		URL:         "https://blog.example.com",
		Collections: map[string]schema.DevtoCollection{"posts": c},
	}); err != nil {
		t.Fatal(err)
	}
	return fake, s, site
}

// publishWithBody publishes the hello entry with a title and body.
func publishWithBody(
	t *testing.T,
	s *Service,
	id, title, body string,
	fields map[string]any,
) PublishResult {
	t.Helper()
	e := open(t, s, id, "posts", helloPath)
	f := map[string]any{"title": title}
	for k, v := range fields {
		f[k] = v
	}
	d := save(t, s, id, EntryEdit{Ref: e.Ref, Base: e.Base, Fields: f, Body: &body}).Draft
	r, err := s.Publish(context.Background(), id, d, PublishOptions{})
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	return r
}

func TestDevtoAccount(t *testing.T) {
	fake := fakedevto.New()
	s, err := New(t.TempDir(), newFakeStore(), Options{HTTPClient: fake.Client()})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := s.AddDevto(ctx, "wrong", ""); err == nil ||
		!strings.Contains(err.Error(), "refused") {
		t.Errorf("a wrong key: %v", err)
	}
	if l, _ := s.ListDevto(); len(l) != 0 {
		t.Fatalf("a refused key was kept: %+v", l)
	}
	x, err := s.AddDevto(ctx, fakedevto.Key, "")
	if err != nil || x.ID == "" {
		t.Fatalf("add = %+v, %v", x, err)
	}
	if again, err := s.AddDevto(ctx, fakedevto.Key, ""); err != nil || again.ID != x.ID {
		t.Fatalf("one account per device: %+v, %v", again, err)
	}
	if err := s.RemoveDevto(x.ID); err != nil {
		t.Fatal(err)
	}
	if l, _ := s.ListDevto(); len(l) != 0 {
		t.Fatalf("after remove: %+v", l)
	}
}

func TestDevtoAutoPostsADraftOnPublishOnce(t *testing.T) {
	fake, s, site := devtoSite(t, schema.DevtoPostAuto, nil)
	r := publishWithBody(t, s, site.ID, "First", "Hello ![i](/img/a.png)", nil)
	if got := outcomes(r); got["devto"] != "posted" {
		t.Fatalf("outcomes = %+v", r.Crosspost)
	}
	a := fake.Articles()
	if len(a) != 1 || a[0].Published || a[0].Title != "First" ||
		a[0].Body != "Hello ![i](https://blog.example.com/img/a.png)" ||
		a[0].Canonical != "https://blog.example.com/2026/hello/" || len(a[0].Tags) != 0 {
		t.Fatalf("articles = %+v", a)
	}
	d := destOf(t, s, site.ID, "devto")
	if d.State != "posted" || d.Post == nil || d.Post.URL != a[0].URL || d.WillAuto {
		t.Fatalf("dest = %+v", d)
	}
	if r := publishWithBody(t, s, site.ID, "Second", "Hello", nil); len(r.Crosspost) != 0 {
		t.Fatalf("republish posted again: %+v", r.Crosspost)
	}
	if n := len(fake.Articles()); n != 1 {
		t.Fatalf("%d articles", n)
	}
	e := open(t, s, site.ID, "posts", helloPath)
	if m, _ := e.Fields["devto"].(map[string]any); m["url"] != a[0].URL ||
		e.Fields["title"] != "Second" {
		t.Fatalf("the link is saved beside the other fields: %+v", e.Fields)
	}
}

func TestDevtoSendsPublishTagsAndCoverWhenAsked(t *testing.T) {
	fake, s, site := devtoSite(t, schema.DevtoPostAuto, func(c *schema.DevtoCollection) {
		c.Publish, c.Tags = true, true
	})
	publishWithBody(t, s, site.ID, "A title", "text", map[string]any{
		"tags": []any{"Go", "film", "web dev", "a", "b"},
	})
	a := fake.Articles()
	if len(a) != 1 || !a[0].Published || strings.Join(a[0].Tags, ",") != "go,film,webdev,a" {
		t.Fatalf("articles = %+v", a)
	}
}

func TestDevtoAskModePostsByHandOnce(t *testing.T) {
	fake, s, site := devtoSite(t, schema.DevtoPostExplicit, nil)
	ctx := context.Background()
	r := publishWithBody(t, s, site.ID, "First", "text", nil)
	if len(r.Crosspost) != 0 || len(fake.Articles()) != 0 {
		t.Fatalf("ask mode posted on publish: %+v", r.Crosspost)
	}
	if d := destOf(t, s, site.ID, "devto"); d.State != "ready" || d.WillAuto {
		t.Fatalf("dest = %+v", d)
	}
	prev, err := s.PreviewDevtoArticle(ctx, site.ID, helloRef)
	if err != nil || prev.Title != "First" || prev.Markdown != "text" || prev.Publish ||
		prev.CanonicalURL != "https://blog.example.com/2026/hello/" {
		t.Fatalf("preview = %+v, %v", prev, err)
	}
	p, err := s.PostEntryToDevto(ctx, site.ID, helloRef)
	if err != nil || p.URL == "" || p.ID != 1 {
		t.Fatalf("post = %+v, %v", p, err)
	}
	if _, err := s.PostEntryToDevto(ctx, site.ID, helloRef); !errors.Is(
		err,
		ErrDevtoAlreadyPosted,
	) {
		t.Fatalf("second post: %v", err)
	}
}

// The server has the article but its link is not on the entry: a retry writes
// only the link, and never posts again.
func TestDevtoRetryWritesOnlyTheLink(t *testing.T) {
	fake, s, site := devtoSite(t, schema.DevtoPostExplicit, nil)
	ctx := context.Background()
	publishWithBody(t, s, site.ID, "First", "text", nil)
	const loc = "https://dev.to/tester/remembered"
	if err := s.setDevtoPending(site.ID, helloPath, loc, 42); err != nil {
		t.Fatal(err)
	}
	if d := destOf(t, s, site.ID, "devto"); d.State != "posted" || d.Post.URL != loc {
		t.Fatalf("a remembered article reads as posted: %+v", d)
	}
	p, err := s.PostEntryToDevto(ctx, site.ID, helloRef)
	if err != nil || p.URL != loc || p.ID != 42 || len(fake.Articles()) != 0 {
		t.Fatalf("post = %+v, %v, server has %d", p, err, len(fake.Articles()))
	}
	if url, _ := s.devtoPending(site.ID, helloPath); url != "" {
		t.Fatalf("pending kept after the link was saved: %q", url)
	}
}

func TestDevtoLostResponseThenRetry(t *testing.T) {
	fake, s, site := devtoSite(t, schema.DevtoPostExplicit, nil)
	ctx := context.Background()
	publishWithBody(t, s, site.ID, "First", "text", nil)
	fake.DropNextResponse()
	if _, err := s.PostEntryToDevto(ctx, site.ID, helloRef); err == nil {
		t.Fatal("a dropped response should be an error")
	}
	if n := len(fake.Articles()); n != 1 {
		t.Fatalf("the server should have the article: %d", n)
	}
}

func TestDevtoSignedOutNeverFailsThePublish(t *testing.T) {
	fake, s, site := devtoSite(t, schema.DevtoPostAuto, nil)
	fake.Revoke()
	r := publishWithBody(t, s, site.ID, "First", "text", nil)
	if got := outcomes(r); got["devto"] != "signedout" {
		t.Fatalf("outcomes = %+v", r.Crosspost)
	}
	if d := destOf(t, s, site.ID, "devto"); d.State != "signedout" {
		t.Fatalf("dest = %+v", d)
	}
}

func TestDevtoPreviewWarnsOnShortcodes(t *testing.T) {
	_, s, site := devtoSite(t, schema.DevtoPostExplicit, nil)
	publishWithBody(t, s, site.ID, "First", "intro\n\n{{< youtube abc >}}\n", nil)
	prev, err := s.PreviewDevtoArticle(context.Background(), site.ID, helloRef)
	if err != nil || len(prev.Warnings) != 1 || !strings.Contains(prev.Warnings[0], "youtube") {
		t.Fatalf("preview = %+v, %v", prev, err)
	}
}

func TestDevtoEmptyBodySendsNothing(t *testing.T) {
	fake, s, site := devtoSite(t, schema.DevtoPostExplicit, nil)
	publishWithBody(t, s, site.ID, "First", "  \n", nil)
	if _, err := s.PostEntryToDevto(context.Background(), site.ID, helloRef); err == nil {
		t.Fatal("an empty body was posted")
	}
	if len(fake.Articles()) != 0 {
		t.Fatal("nothing should reach dev.to")
	}
}

// Two dev.to accounts on one device: the site's settings name the one it posts as.
func TestDevtoTwoAccountsPostsAsTheNamedOne(t *testing.T) {
	fake, s, site := devtoSite(t, schema.DevtoPostExplicit, nil)
	ctx := context.Background()
	fake.AddKey("key-work", "worker")
	work, err := s.AddDevto(ctx, "key-work", "")
	if err != nil {
		t.Fatal(err)
	}
	if l, _ := s.ListDevto(); len(l) != 2 || l[1].Username != "worker" || l[1].Label != "@worker" {
		t.Fatalf("accounts = %+v", l)
	}
	// Saved with one account, the settings named it; now switch to the other.
	st, err := s.GetDevtoSettings(site.ID)
	if err != nil || st.Settings.Account != "tester" || len(st.Identities) != 2 {
		t.Fatalf("status = %+v, %v", st, err)
	}
	st, err = s.SaveDevtoSettings(ctx, site.ID, DevtoSettingsInput{
		Account:     "worker",
		Collections: st.Settings.Collections,
	})
	if err != nil || st.Settings.Account != "worker" || st.Identity == nil ||
		st.Identity.ID != work.ID {
		t.Fatalf("switched = %+v, %v", st, err)
	}
	publishWithBody(t, s, site.ID, "Hello", "Body text.", nil)
	if _, err := s.PostEntryToDevto(ctx, site.ID, EntryRef{Collection: "posts", Path: helloPath}); err != nil {
		t.Fatal(err)
	}
	if a := fake.Articles(); len(a) != 1 || a[0].User != "worker" {
		t.Fatalf("articles = %+v", a)
	}
	// The account the site posts as can't be removed; the other can.
	if err := s.RemoveDevto(work.ID); !errors.Is(err, ErrDevtoInUse) {
		t.Fatalf("remove used = %v", err)
	}
	l, _ := s.ListDevto()
	if err := s.RemoveDevto(l[0].ID); err != nil {
		t.Fatalf("remove unused = %v", err)
	}
}
