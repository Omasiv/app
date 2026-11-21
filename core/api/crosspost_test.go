package api

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/internal/fakemasto"
	"github.com/webxsid/pressroom/core/internal/fakepds"
	"github.com/webxsid/pressroom/core/internal/testgit"
	"github.com/webxsid/pressroom/core/schema"
)

type hostRoute func(*http.Request) (*http.Response, error)

func (f hostRoute) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// crossSite is a site that posts to Bluesky and the fediverse, with the
// given mode on the posts collection of each.
func crossSite(
	t *testing.T,
	bsky, fedi string,
) (*testgit.Server, *fakepds.Server, *fakemasto.Server, *Service, SiteSummary) {
	t.Helper()
	return crossSitePaced(t, bsky, fedi, 5*time.Millisecond)
}

// crossSitePaced is crossSite with the Outbox's wait between two posts to one destination.
func crossSitePaced(
	t *testing.T,
	bsky, fedi string,
	pace time.Duration,
) (*testgit.Server, *fakepds.Server, *fakemasto.Server, *Service, SiteSummary) {
	t.Helper()
	srv, url := seedFiles(t, contentFiles)
	pds, masto := fakepds.New(), fakemasto.New()
	mc, pc := masto.Client(), pds.Client()
	client := &http.Client{
		Transport: hostRoute(func(r *http.Request) (*http.Response, error) {
			if r.URL.Hostname() == "masto.example.com" {
				return mc.Transport.RoundTrip(r)
			}
			return pc.Transport.RoundTrip(r)
		}),
		CheckRedirect: pc.CheckRedirect,
	}
	s, err := New(
		t.TempDir(),
		newFakeStore(),
		Options{
			HTTPClient: client, LookupTXT: pds.LookupTXT,
			OutboxPace: pace, OutboxRateWait: 80 * time.Millisecond,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	site, err := s.AddSite(ctx, url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	ax, fx := signInAtproto(t, s, pds), signInFediverse(t, s, masto)
	bi := blueskyInput(ax)
	bi.Collections["posts"] = schema.BlueskyCollection{
		Post:     bsky,
		URL:      "/{year}/{slug}/",
		LinkCard: true,
	}
	if _, err := s.SaveBlueskySettings(ctx, site.ID, bi); err != nil {
		t.Fatal(err)
	}
	fi := fediverseInput(fx)
	fi.Collections["posts"] = schema.FediverseCollection{
		Post:       fedi,
		URL:        "/posts/{slug}/",
		Visibility: "unlisted",
	}
	if _, err := s.SaveFediverseSettings(ctx, site.ID, fi); err != nil {
		t.Fatal(err)
	}
	return srv, pds, masto, s, site
}

func outcomes(r PublishResult) map[string]string {
	m := map[string]string{}
	for _, o := range r.Crosspost {
		m[o.Dest] = o.State
	}
	return m
}

func publishTitle(t *testing.T, s *Service, id, title string, fields map[string]any) PublishResult {
	t.Helper()
	e := open(t, s, id, "posts", helloPath)
	f := map[string]any{"title": title}
	for k, v := range fields {
		f[k] = v
	}
	d := save(t, s, id, EntryEdit{Ref: e.Ref, Base: e.Base, Fields: f}).Draft
	r, err := s.Publish(context.Background(), id, d, PublishOptions{})
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	return r
}

func destOf(t *testing.T, s *Service, id, dest string) CrossDest {
	t.Helper()
	ec, err := s.GetEntryCrosspost(context.Background(), id, helloRef)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range ec.Destinations {
		if d.ID == dest {
			return d
		}
	}
	t.Fatalf("no %s in %+v", dest, ec)
	return CrossDest{}
}

func TestPublishPostsToAutoDestinationsOnce(t *testing.T) {
	_, _, _, s, site := crossSite(t, schema.BlueskyPostAuto, schema.FediversePostAuto)
	r := publishTitle(t, s, site.ID, "First", nil)
	if got := outcomes(r); got["bluesky"] != "posted" || got["fediverse"] != "posted" {
		t.Fatalf("outcomes = %+v", r.Crosspost)
	}
	b, f := destOf(t, s, site.ID, "bluesky"), destOf(t, s, site.ID, "fediverse")
	if b.State != "posted" || b.Post == nil || f.State != "posted" || f.Post == nil || b.WillAuto ||
		f.WillAuto {
		t.Fatalf("after posting: %+v %+v", b, f)
	}
	r = publishTitle(t, s, site.ID, "Second", nil)
	if len(r.Crosspost) != 0 {
		t.Fatalf("republish posted again: %+v", r.Crosspost)
	}
	if again := destOf(t, s, site.ID, "fediverse"); again.Post.URL != f.Post.URL {
		t.Fatalf("post changed: %s -> %s", f.Post.URL, again.Post.URL)
	}
}

func TestSkipIsPersistentPerDestination(t *testing.T) {
	_, _, _, s, site := crossSite(t, schema.BlueskyPostAuto, schema.FediversePostAuto)
	skip := map[string]any{"crosspost": map[string]any{"bluesky": false}}
	if b := destOf(t, s, site.ID, "bluesky"); b.Skipped || !b.WillAuto {
		t.Fatalf("before: %+v", b)
	}
	r := publishTitle(t, s, site.ID, "Skip", skip)
	if got := outcomes(r); got["fediverse"] != "posted" || got["bluesky"] != "" {
		t.Fatalf("outcomes = %+v", r.Crosspost)
	}
	if b := destOf(t, s, site.ID, "bluesky"); !b.Skipped || b.WillAuto || b.State != "ready" {
		t.Fatalf("after skip: %+v", b)
	}
	// The skip lasts: a later publish still leaves Bluesky alone.
	if r := publishTitle(t, s, site.ID, "Later", nil); len(r.Crosspost) != 0 {
		t.Fatalf("later publish posted: %+v", r.Crosspost)
	}
}

func TestSignedOutAccountNeverFailsThePublish(t *testing.T) {
	_, _, masto, s, site := crossSite(t, schema.BlueskyPostOff, schema.FediversePostAuto)
	masto.Revoke()
	r := publishTitle(t, s, site.ID, "Out", nil)
	if r.MainRev == "" || outcomes(r)["fediverse"] != "signedout" {
		t.Fatalf("result = %+v", r)
	}
	if d := destOf(t, s, site.ID, "fediverse"); d.State != "signedout" {
		t.Fatalf("state = %+v", d)
	}
	masto.Restore() // signing in again, then Cross-post… retries
}

func TestAskAndOffAreListedButNotAutoPosted(t *testing.T) {
	_, _, _, s, site := crossSite(t, schema.BlueskyPostExplicit, schema.FediversePostOff)
	if r := publishTitle(t, s, site.ID, "Ask", nil); len(r.Crosspost) != 0 {
		t.Fatalf("posted without being asked: %+v", r.Crosspost)
	}
	b, f := destOf(t, s, site.ID, "bluesky"), destOf(t, s, site.ID, "fediverse")
	if b.Mode != "explicit" || b.State != "ready" || b.WillAuto || f.Mode != "off" ||
		f.State != "off" {
		t.Fatalf("destinations: %+v %+v", b, f)
	}
}

func TestQueuedPublishPostsWhenTheSyncRunsIt(t *testing.T) {
	srv, _, _, s, site := crossSite(t, schema.BlueskyPostOff, schema.FediversePostAuto)
	ctx := context.Background()
	e := open(t, s, site.ID, "posts", helloPath)
	d := save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Queued"}},
	).Draft
	srv.Stop()
	if r, err := s.Publish(ctx, site.ID, d, PublishOptions{}); err != nil || !r.Queued {
		t.Fatalf("offline publish = %+v, %v", r, err)
	}
	srv.Restart()
	if _, err := s.Sync(ctx, site.ID); err != nil {
		t.Fatal(err)
	}
	if f := destOf(t, s, site.ID, "fediverse"); f.State != "posted" {
		t.Fatalf("the replayed publish did not post: %+v", f)
	}
}

func TestPublishingADeletionPostsNothing(t *testing.T) {
	_, _, _, s, site := crossSite(t, schema.BlueskyPostAuto, schema.FediversePostAuto)
	ctx := context.Background()
	e := open(t, s, site.ID, "posts", helloPath)
	d, err := s.DeleteEntry(ctx, site.ID, e.Ref, e.Base)
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.Publish(ctx, site.ID, d, PublishOptions{})
	if err != nil || r.MainRev == "" {
		t.Fatalf("publish the deletion = %+v, %v", r, err)
	}
	if len(r.Crosspost) != 0 {
		t.Fatalf("a deleted entry was cross-posted: %+v", r.Crosspost)
	}
}

func TestADuplicateOfAPostedEntryIsNotPosted(t *testing.T) {
	_, _, _, s, site := crossSite(t, schema.BlueskyPostAuto, schema.FediversePostAuto)
	ctx := context.Background()
	publishTitle(t, s, site.ID, "Original", nil) // posts to both
	d, err := s.DuplicateEntry(ctx, site.ID, helloRef, "hello copy")
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.GetEntry(site.ID, d.Entry)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"bluesky", "fediverse"} {
		if _, ok := got.Fields[k]; ok {
			t.Errorf("the copy kept the original's %s post link", k)
		}
	}
	r, err := s.Publish(ctx, site.ID, d, PublishOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got := outcomes(r); got["bluesky"] != "posted" || got["fediverse"] != "posted" {
		t.Fatalf("the copy is its own entry and posts on its own: %+v", r.Crosspost)
	}
}
