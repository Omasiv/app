package api

import (
	"context"
	"testing"
)

// The overview counts drafts, and the drafts whose files the publish branch changed since they
// began (conflicts), across every draft at once.
func TestSiteOverviewCountsDraftsAndConflicts(t *testing.T) {
	_, url, s, site := contentSite(t)
	ctx := context.Background()
	editHello(t, s, site.ID, "Mine")
	e := open(t, s, site.ID, "posts", "content/posts/crlf.md")
	save(t, s, site.ID, EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Second"}})

	got, err := s.SiteOverview(site.ID)
	if err != nil || got.DraftCount != 2 || got.ConflictCount != 0 {
		t.Fatalf("before their change = %+v, %v; want 2 drafts, no conflicts", got, err)
	}
	other := otherDevice(t, url)
	if _, err := other.CommitToMain(ctx, gitChangeOn(t, other, helloPath, "---\ntitle: Theirs\n---\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Sync(ctx, site.ID); err != nil {
		t.Fatal(err)
	}
	got, err = s.SiteOverview(site.ID)
	if err != nil || got.DraftCount != 2 || got.ConflictCount != 1 {
		t.Fatalf("after their change = %+v, %v; want 2 drafts, 1 conflict", got, err)
	}
}
