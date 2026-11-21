package api

import (
	"context"
	"os"
	"testing"

	"github.com/webxsid/pressroom/core/secrets"
)

func TestActivityPersistsSiteAddition(t *testing.T) {
	_, s, site, _, _ := mediaSiteServer(t, repoMediaYAML, nil)
	page, err := s.ListActivity(ActivityQuery{SiteID: site.ID})
	if err != nil || len(page.Items) != 1 || page.Items[0].Kind != "site-added" {
		t.Fatalf("activity=%+v err=%v", page, err)
	}
	reopened, err := New(s.dataDir, secrets.NewMemory(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	page, err = reopened.ListActivity(ActivityQuery{SiteID: site.ID})
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("reopened activity=%+v err=%v", page, err)
	}
}

func TestActivityRemovedSiteDoesNotRemain(t *testing.T) {
	_, s, site, _, _ := mediaSiteServer(t, repoMediaYAML, nil)
	if err := s.RemoveSite(site.ID); err != nil {
		t.Fatal(err)
	}
	page, err := s.ListActivity(ActivityQuery{})
	if err != nil || len(page.Items) != 0 {
		t.Fatalf("activity=%+v err=%v", page, err)
	}
	f, err := s.loadActivity()
	if err != nil || len(f.Items) != 0 {
		t.Fatalf("stored activity=%+v err=%v", f, err)
	}
}

func TestActivitySaveDiscard(t *testing.T) {
	_, s, site, _, _ := mediaSiteServer(t, repoMediaYAML, nil)
	e := open(t, s, site.ID, "posts", helloPath)
	body := "Activity change"
	saved := save(t, s, site.ID, EntryEdit{Ref: e.Ref, Base: e.Base, Body: &body})
	if err := s.DiscardDraft(context.Background(), site.ID, saved.Draft); err != nil {
		t.Fatal(err)
	}
	page, err := s.ListActivity(ActivityQuery{SiteID: site.ID})
	if err != nil || len(page.Items) != 3 {
		t.Fatalf("activity=%+v err=%v", page, err)
	}
}

func TestActivityPaginationAndRetention(t *testing.T) {
	_, s, site, _, _ := mediaSiteServer(t, repoMediaYAML, nil)
	for i := 0; i < 1002; i++ {
		s.recordActivity(site.ID, "save", nil, "", 1)
	}
	s.activityMu.Lock()
	f, err := s.loadActivity()
	s.activityMu.Unlock()
	if err != nil || len(f.Items) != 1000 {
		t.Fatalf("retained %d events, %v", len(f.Items), err)
	}
	first, err := s.ListActivity(ActivityQuery{SiteID: site.ID, Limit: 10})
	if err != nil || len(first.Items) != 10 || first.NextCursor == "" {
		t.Fatalf("first=%+v %v", first, err)
	}
	second, err := s.ListActivity(
		ActivityQuery{SiteID: site.ID, Limit: 10, Cursor: first.NextCursor},
	)
	if err != nil || len(second.Items) != 10 || first.Items[9].ID == second.Items[0].ID {
		t.Fatalf("second=%+v %v", second, err)
	}
	if _, err = s.ListActivity(ActivityQuery{Cursor: first.NextCursor}); err == nil {
		t.Fatal("cursor accepted with a different filter")
	}
}

func TestActivityWriteFailureDoesNotFailSave(t *testing.T) {
	_, s, site, _, _ := mediaSiteServer(t, repoMediaYAML, nil)
	if err := os.Remove(s.activityPath()); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(s.activityPath(), 0o700); err != nil {
		t.Fatal(err)
	}
	e := open(t, s, site.ID, "posts", helloPath)
	body := "saved despite activity failure"
	result, err := s.SaveDraft(
		context.Background(),
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Body: &body},
	)
	if err != nil || !result.Changed {
		t.Fatalf("save=%+v %v", result, err)
	}
	page, err := s.ListActivity(ActivityQuery{})
	if err != nil || page.Available {
		t.Fatalf("activity=%+v %v", page, err)
	}
}

func TestActivityDirectSaveAndEmptySync(t *testing.T) {
	_, s, site, _, _ := mediaSiteServer(t, repoMediaYAML, nil)
	ctx := context.Background()
	if _, err := s.Sync(ctx, site.ID); err != nil {
		t.Fatal(err)
	}
	before, err := s.ListActivity(ActivityQuery{SiteID: site.ID})
	if err != nil || len(before.Items) != 1 {
		t.Fatalf("empty sync activity=%+v %v", before, err)
	}
	entry := open(t, s, site.ID, "posts", helloPath)
	body := "published directly"
	result, err := s.SaveDirect(
		ctx,
		site.ID,
		EntryEdit{Ref: entry.Ref, Base: entry.Base, Body: &body},
	)
	if err != nil || !result.Changed {
		t.Fatalf("direct save=%+v %v", result, err)
	}
	after, err := s.ListActivity(ActivityQuery{SiteID: site.ID})
	if err != nil || len(after.Items) != 2 || after.Items[0].Kind != "save" {
		t.Fatalf("activity=%+v %v", after, err)
	}
}
