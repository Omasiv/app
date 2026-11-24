package api

import (
	"context"
	"testing"

	"github.com/webxsid/pressroom/core/internal/fakepds"
	"github.com/webxsid/pressroom/core/internal/testgit"
	"github.com/webxsid/pressroom/core/schema"
)

// localCrossSite is the content fixture as a local site, signed in to the fake PDS, with
// Bluesky set to post automatically and Standard.site on for posts.
func localCrossSite(t *testing.T) (*Service, SiteSummary, *fakepds.Server) {
	t.Helper()
	dir, commit := testgit.NewCheckout(t)
	commit(contentFiles, "site")
	pds := fakepds.New()
	lg := &fakeLocalGit{
		folder: LocalFolder{RepoDir: dir, Branch: "main", Branches: []string{"main"}},
	}
	s, err := New(t.TempDir(), newFakeStore(), Options{
		HTTPClient: pds.Client(), LookupTXT: pds.LookupTXT, LocalGit: lg,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	site, err := s.AddLocalSite(ctx, dir, "main", false)
	if err != nil {
		t.Fatal(err)
	}
	ax := signInAtproto(t, s, pds)
	bi := blueskyInput(ax)
	bi.Collections["posts"] = schema.BlueskyCollection{
		Post: schema.BlueskyPostAuto, URL: "/{year}/{slug}/", LinkCard: true,
	}
	if _, err := s.SaveBlueskySettings(ctx, site.ID, bi); err != nil {
		t.Fatal(err)
	}
	if _, err := s.EnableAtproto(ctx, site.ID, enableInput(ax)); err != nil {
		t.Fatal(err)
	}
	return s, site, pds
}

func TestLocalPublishDoesNotAutoPost(t *testing.T) {
	s, site, _ := localCrossSite(t)
	b := destOf(t, s, site.ID, "bluesky")
	if b.Mode != schema.BlueskyPostExplicit || !b.LiveOnPush || b.WillAuto {
		t.Fatalf("destination = %+v", b)
	}
	r := publishTitle(t, s, site.ID, "Quiet", nil)
	if len(r.Crosspost) != 0 {
		t.Fatalf("posted without being asked: %+v", r.Crosspost)
	}
	if o, err := s.GetOutbox(site.ID); err != nil || len(o.Jobs) != 0 {
		t.Fatalf("outbox = %+v, %v", o, err)
	}
}

func TestLocalPublishPostsWhenAsked(t *testing.T) {
	s, site, _ := localCrossSite(t)
	e := open(t, s, site.ID, "posts", helloPath)
	d := save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Asked"}},
	).Draft
	r, err := s.Publish(
		context.Background(),
		site.ID,
		d,
		PublishOptions{CrosspostAsk: []string{"bluesky"}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if outcomes(r)["bluesky"] != "posted" {
		t.Fatalf("outcomes = %+v", r.Crosspost)
	}
}

func TestLocalPublishNoStandardSiteUnlessAsked(t *testing.T) {
	s, site, _ := localCrossSite(t)
	if r := publishTitle(t, s, site.ID, "No doc", nil); r.Atproto != nil {
		t.Fatalf("a document was written without being asked: %+v", r.Atproto)
	}
	if e := open(t, s, site.ID, "posts", helloPath); e.Fields["atproto"] != nil {
		t.Fatalf("publishing without asking wrote %v into the entry", e.Fields["atproto"])
	}
	on := true
	e := open(t, s, site.ID, "posts", helloPath)
	d := save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Doc"}},
	).Draft
	r, err := s.Publish(context.Background(), site.ID, d, PublishOptions{Atproto: &on})
	if err != nil {
		t.Fatal(err)
	}
	if r.Atproto == nil || r.Atproto.URI == "" {
		t.Fatalf("asked for a document: %+v", r.Atproto)
	}
}
