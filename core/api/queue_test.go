package api

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/gitsync"
)

func queueOf(t *testing.T, s *Service, siteID string) QueueStatus {
	t.Helper()
	q, err := s.ListQueue(siteID)
	if err != nil {
		t.Fatalf("ListQueue: %v", err)
	}
	if q.Items == nil {
		t.Fatal("Items is null")
	}
	return q
}

func TestQueueListsUnsyncedSavesAndEmptiesAfterASync(t *testing.T) {
	_, _, s, site := contentSite(t)
	if q := queueOf(t, s, site.ID); len(q.Items) != 0 {
		t.Fatalf("queue = %+v", q)
	}
	d := editHello(t, s, site.ID, "Queued title")
	q := queueOf(t, s, site.ID)
	if len(q.Items) != 1 {
		t.Fatalf("queue = %+v", q)
	}
	it := q.Items[0]
	if it.Kind != "save" || it.State != "waiting" || it.Draft != d.Name || it.Entry != d.Entry ||
		it.Title != "Queued title" ||
		it.ID != "save:"+d.Name {
		t.Fatalf("item = %+v", it)
	}
	if n, _ := s.QueueCount(site.ID); n != 1 {
		t.Errorf("count = %d", n)
	}
	syncUp(t, s, site.ID)
	if n, _ := s.QueueCount(site.ID); n != 0 {
		t.Errorf("count after sync = %d", n)
	}
	if _, err := s.ListQueue("nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown site: %v", err)
	}
}

func TestPublishOfflineBecomesARequestAndRunsOnTheNextSync(t *testing.T) {
	srv, _, s, site := contentSite(t)
	ctx := context.Background()
	d := editHello(t, s, site.ID, "Published later")
	srv.Stop()
	res, err := s.Publish(ctx, site.ID, d, PublishOptions{Message: "Fix the title"})
	if err != nil || !res.Queued || res.MainRev != "" || res.Entry != d.Entry {
		t.Fatalf("offline publish = %+v, %v", res, err)
	}
	q := queueOf(t, s, site.ID)
	if len(q.Items) != 1 || q.Items[0].Kind != "publish" || q.Items[0].State != "waiting" ||
		q.Items[0].ID != "publish:"+d.Name {
		t.Fatalf("queue = %+v", q)
	}
	// Asking again replaces the request; it does not double it.
	if res, err := s.Publish(ctx, site.ID, d, PublishOptions{Message: "Fix the title again"}); err != nil ||
		!res.Queued {
		t.Fatalf("again: %+v %v", res, err)
	}
	if n, _ := s.QueueCount(site.ID); n != 1 {
		t.Fatalf("count = %d", n)
	}
	// Still offline: a sync fails and keeps the request.
	if _, err := s.Sync(ctx, site.ID); !errors.Is(err, ErrOffline) {
		t.Fatalf("sync offline = %v", err)
	}
	if n, _ := s.QueueCount(site.ID); n != 1 {
		t.Fatalf("the request was lost: %d", n)
	}
	if !queueOf(t, s, site.ID).Offline {
		t.Error("the queue does not say it is offline")
	}

	srv.Restart()
	sr, err := s.Sync(ctx, site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(sr.Published) != 1 || sr.Published[0] != d.Name {
		t.Fatalf("sync = %+v", sr)
	}
	if got := onServer(t, srv, "main", helloPath); !strings.Contains(got, "Published later") {
		t.Fatalf("main = %q", got)
	}
	if got := commitSubject(t, srv, "main"); got != "Fix the title again" {
		t.Fatalf("commit message = %q", got)
	}
	if n, _ := s.QueueCount(site.ID); n != 0 {
		t.Fatalf("count after = %d", n)
	}
	if queueOf(t, s, site.ID).Offline {
		t.Error("still offline after a good sync")
	}
}

func TestQueuedPublishRunsTheDraftCheckFirst(t *testing.T) {
	srv, s, site := draftCheckServer(t)
	d := saveDraftOf(
		t,
		s,
		site.ID,
		"content/posts/a.md",
		map[string]any{"description": "Fine"},
		"A [broken](/posts/gone/) link.\n",
	)
	ctx := context.Background()
	srv.Stop()
	if res, err := s.Publish(ctx, site.ID, d, PublishOptions{}); err != nil || !res.Queued {
		t.Fatalf("%+v %v", res, err)
	}
	srv.Restart()
	sr, err := s.Sync(ctx, site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(sr.Published) != 0 {
		t.Fatalf("published despite the check: %+v", sr)
	}
	q := queueOf(t, s, site.ID)
	if len(q.Items) != 1 || q.Items[0].Kind != "publish" || q.Items[0].State != "blocked" ||
		!strings.Contains(q.Items[0].Reason, "1 thing to fix") {
		t.Fatalf("queue = %+v", q)
	}
	if got := onServer(t, srv, "main", "content/posts/a.md"); strings.Contains(got, "broken") {
		t.Fatal("the entry was published")
	}
	// The user fixes the entry and publishes again: the old request is replaced and everything goes through.
	fixed := saveDraftOf(t, s, site.ID, "content/posts/a.md", nil, "A fine link.\n")
	res, err := s.Publish(ctx, site.ID, fixed, PublishOptions{})
	if err != nil || res.Queued || res.MainRev == "" {
		t.Fatalf("publish online = %+v, %v", res, err)
	}
	if n, _ := s.QueueCount(site.ID); n != 0 {
		t.Fatalf("a stale request is left: %+v", queueOf(t, s, site.ID))
	}
}

func TestQueuedPublishOfADraftThatChangedIsBlocked(t *testing.T) {
	srv, _, s, site := contentSite(t)
	ctx := context.Background()
	d := editHello(t, s, site.ID, "First")
	srv.Stop()
	if res, err := s.Publish(ctx, site.ID, d, PublishOptions{}); err != nil || !res.Queued {
		t.Fatal(res, err)
	}
	// Edited again after asking to publish: that is not what was asked for.
	e := open(t, s, site.ID, "posts", helloPath)
	save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Second"}},
	)
	srv.Restart()
	sr, err := s.Sync(ctx, site.ID)
	if err != nil || len(sr.Published) != 0 {
		t.Fatalf("%+v %v", sr, err)
	}
	q := queueOf(t, s, site.ID)
	if len(q.Items) != 1 || q.Items[0].State != "blocked" ||
		!strings.Contains(q.Items[0].Reason, "changed since") {
		t.Fatalf("queue = %+v", q)
	}
}

func TestDiscardQueuedPublishKeepsTheDraft(t *testing.T) {
	srv, _, s, site := contentSite(t)
	d := editHello(t, s, site.ID, "Keep me")
	srv.Stop()
	s.Publish(context.Background(), site.ID, d, PublishOptions{})
	if err := s.DiscardQueued(context.Background(), site.ID, "publish:"+d.Name); err != nil {
		t.Fatal(err)
	}
	q := queueOf(t, s, site.ID)
	if len(q.Items) != 1 || q.Items[0].Kind != "save" { // the draft is still unsynced
		t.Fatalf("queue = %+v", q)
	}
	if err := s.DiscardQueued(context.Background(), site.ID, "publish:"+d.Name); !errors.Is(
		err,
		ErrNotFound,
	) {
		t.Errorf("discarding twice: %v", err)
	}
}

func TestDiscardQueuedSaveDropsTheLocalWork(t *testing.T) {
	_, _, s, site := contentSite(t)
	d := editHello(t, s, site.ID, "Throw away")
	if err := s.DiscardQueued(context.Background(), site.ID, "save:"+d.Name); err != nil {
		t.Fatal(err)
	}
	if n, _ := s.QueueCount(site.ID); n != 0 {
		t.Fatalf("count = %d", n)
	}
	if e := open(t, s, site.ID, "posts", helloPath); e.Source != "main" ||
		e.Fields["title"] != "Hello" {
		t.Fatalf("entry = %+v", e)
	}
}

func blockedSave(t *testing.T) (*Service, SiteSummary, DraftRef, string) {
	t.Helper()
	srv, url, s, site := contentSite(t)
	_ = srv
	ctx := context.Background()
	d := editHello(t, s, site.ID, "Mine 1")
	syncUp(t, s, site.ID)
	other := otherDevice(t, url)
	if err := other.Fetch(ctx); err != nil {
		t.Fatal(err)
	}
	theirs := "---\ntitle: Theirs\ndate: 2026-01-05\n---\n\nTheir body.\n"
	if _, err := savePushed(other, ctx, d.Name, gitsync.Change{Base: d.Rev, Message: "draft", Files: map[string][]byte{helloPath: []byte(theirs)}}); err != nil {
		t.Fatal(err)
	}
	e := open(t, s, site.ID, "posts", helloPath)
	r := save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Mine 2"}},
	)
	sr, err := s.Sync(ctx, site.ID)
	if err != nil || len(sr.Blocked) != 1 {
		t.Fatalf("sync = %+v %v", sr, err)
	}
	return s, site, r.Draft, theirs
}

func TestBlockedDraftIsInTheQueueWithItsReason(t *testing.T) {
	s, site, d, _ := blockedSave(t)
	q := queueOf(t, s, site.ID)
	if len(q.Items) != 1 || q.Items[0].State != "blocked" || q.Items[0].ID != "save:"+d.Name ||
		!strings.Contains(q.Items[0].Reason, "another device") {
		t.Fatalf("queue = %+v", q)
	}
}

func TestResolveDraftTheirsDropsMyWork(t *testing.T) {
	s, site, d, _ := blockedSave(t)
	if err := s.ResolveDraft(context.Background(), site.ID, d.Name, "theirs"); err != nil {
		t.Fatal(err)
	}
	if n, _ := s.QueueCount(site.ID); n != 0 {
		t.Fatalf("count = %d", n)
	}
	if e := open(t, s, site.ID, "posts", helloPath); e.Fields["title"] != "Theirs" {
		t.Fatalf("entry = %v", e.Fields)
	}
}

func TestResolveDraftMineKeepsMyWorkAndTheNextSyncSendsIt(t *testing.T) {
	s, site, d, _ := blockedSave(t)
	ctx := context.Background()
	if err := s.ResolveDraft(ctx, site.ID, d.Name, "mine"); err != nil {
		t.Fatal(err)
	}
	q := queueOf(t, s, site.ID)
	if len(q.Items) != 1 || q.Items[0].State != "waiting" {
		t.Fatalf("queue after resolving = %+v", q)
	}
	if e := open(t, s, site.ID, "posts", helloPath); e.Fields["title"] != "Mine 2" {
		t.Fatalf("my work: %v", e.Fields)
	}
	syncUp(t, s, site.ID)
	if n, _ := s.QueueCount(site.ID); n != 0 {
		t.Fatal("still queued after the sync")
	}
	if err := s.ResolveDraft(ctx, site.ID, d.Name, "sideways"); err == nil {
		t.Error("an unknown choice was accepted")
	}
	if err := s.ResolveDraft(ctx, site.ID, "posts/none", "mine"); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown draft: %v", err)
	}
}

func TestRetryQueuedSyncsAndReturnsTheResult(t *testing.T) {
	srv, _, s, site := contentSite(t)
	d := editHello(t, s, site.ID, "Retry me")
	srv.Stop()
	if _, err := s.Sync(context.Background(), site.ID); !errors.Is(err, ErrOffline) {
		t.Fatal(err)
	}
	srv.Restart()
	res, err := s.RetryQueued(context.Background(), site.ID, "save:"+d.Name)
	if err != nil || len(res.Pushed) != 1 {
		t.Fatalf("%+v %v", res, err)
	}
	if _, err := s.RetryQueued(context.Background(), site.ID, "save:nope"); !errors.Is(
		err,
		ErrNotFound,
	) {
		t.Errorf("unknown item: %v", err)
	}
}

func TestRemoveSiteForgetsItsRequests(t *testing.T) {
	srv, _, s, site := contentSite(t)
	d := editHello(t, s, site.ID, "x")
	srv.Stop()
	s.Publish(context.Background(), site.ID, d, PublishOptions{})
	if err := s.RemoveSite(site.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListQueue(site.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("%v", err)
	}
}
