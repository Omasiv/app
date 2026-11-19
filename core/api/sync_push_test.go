package api

import (
	"context"
	"testing"
)

func TestSavesMakeNoRequestsAndOneSyncSendsThemAll(t *testing.T) {
	srv, _, s, site := contentSite(t)
	before := srv.Requests()
	e := open(t, s, site.ID, "posts", "content/posts/crlf.md")
	r1 := save(t, s, site.ID, EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "One"}})
	e = open(t, s, site.ID, "posts", e.Ref.Path)
	r2 := save(t, s, site.ID, EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Two"}})
	h := open(t, s, site.ID, "posts", helloPath)
	save(t, s, site.ID, EntryEdit{Ref: h.Ref, Base: h.Base, Fields: map[string]any{"title": "Hello 2"}})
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
