package api

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/secrets"
)

func TestSavesMakeNoRequestsAndOneSyncSendsThemAll(t *testing.T) {
	srv, _, s, site := contentSite(t)
	before := srv.Requests()
	e := open(t, s, site.ID, "posts", "content/posts/crlf.md")
	r1 := save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "One"}},
	)
	e = open(t, s, site.ID, "posts", e.Ref.Path)
	r2 := save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Two"}},
	)
	h := open(t, s, site.ID, "posts", helloPath)
	save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: h.Ref, Base: h.Base, Fields: map[string]any{"title": "Hello 2"}},
	)
	if got := srv.Requests(); got != before {
		t.Fatalf("three saves made %d requests", got-before)
	}
	if r1.Draft.Name != r2.Draft.Name {
		t.Fatal("the second save did not continue the draft")
	}

	afterSaves := srv.Requests()
	res, err := s.Sync(context.Background(), site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Pushed) != 2 || len(res.Blocked) != 0 {
		t.Fatalf("sync = %+v", res)
	}
	if got := srv.Requests() - afterSaves; got > 6 {
		t.Errorf("one sync of two drafts made %d requests", got)
	}
	// Every save is a commit on the host, so the file's history is kept.
	if n := cli(t, srv.Dir("site"), "rev-list", "--count", draftBranch(r1.Draft.Name), "^main"); n != "2" {
		t.Errorf("commits on the draft branch = %s, want 2", n)
	}

	// Nothing pending: a sync is one fetch and sends nothing.
	idle := srv.Requests()
	res, err = s.Sync(context.Background(), site.ID)
	if err != nil || len(res.Pushed) != 0 || res.Pushed == nil || res.Blocked == nil {
		t.Fatalf("idle sync = %+v, %v", res, err)
	}
	if got := srv.Requests() - idle; got > 2 {
		t.Errorf("an idle sync made %d requests", got)
	}
}

func TestSaveHistorySettingSquashesUnsyncedSaves(t *testing.T) {
	srv, _, s, site := contentSite(t)
	if got := siteByID(t, s, site.ID).SaveHistory; got != "each" {
		t.Fatalf("default = %q, want each", got)
	}
	if err := s.SetSaveHistory(site.ID, "squash"); err != nil {
		t.Fatal(err)
	}
	e := open(t, s, site.ID, "posts", "content/posts/crlf.md")
	r1 := save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "One"}},
	)
	e = open(t, s, site.ID, "posts", e.Ref.Path)
	save(t, s, site.ID, EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Two"}})
	e = open(t, s, site.ID, "posts", e.Ref.Path)
	save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Three"}},
	)
	syncUp(t, s, site.ID)
	if n := cli(t, srv.Dir("site"), "rev-list", "--count", draftBranch(r1.Draft.Name), "^main"); n != "1" {
		t.Fatalf("commits on the draft branch = %s, want 1", n)
	}
	if got := onServer(t, srv, draftBranch(r1.Draft.Name), e.Ref.Path); !strings.Contains(
		got,
		"title: Three",
	) {
		t.Fatalf("host has %q", got)
	}

	// Back to keeping every save.
	if err := s.SetSaveHistory(site.ID, "each"); err != nil {
		t.Fatal(err)
	}
	e = open(t, s, site.ID, "posts", e.Ref.Path)
	save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Four"}},
	)
	e = open(t, s, site.ID, "posts", e.Ref.Path)
	save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Five"}},
	)
	syncUp(t, s, site.ID)
	if n := cli(t, srv.Dir("site"), "rev-list", "--count", draftBranch(r1.Draft.Name), "^main"); n != "3" {
		t.Fatalf("commits on the draft branch = %s, want 3", n)
	}
}

func TestSaveHistorySettingIsKeptAndChecked(t *testing.T) {
	_, _, s, site := contentSite(t)
	if err := s.SetSaveHistory(site.ID, "sideways"); err == nil {
		t.Error("an unknown mode was accepted")
	}
	if err := s.SetSaveHistory("nope", "each"); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown site: %v", err)
	}
	if err := s.SetSaveHistory(site.ID, "squash"); err != nil {
		t.Fatal(err)
	}
	again, err := New(s.dataDir, secrets.NewMemory(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := siteByID(t, again, site.ID).SaveHistory; got != "squash" {
		t.Fatalf("after a restart: %q", got)
	}
}

func siteByID(t *testing.T, s *Service, id string) SiteSummary {
	t.Helper()
	sites, err := s.ListSites()
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range sites {
		if x.ID == id {
			return x
		}
	}
	t.Fatalf("no site %s", id)
	return SiteSummary{}
}
