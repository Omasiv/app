package api

import (
	"context"
	"errors"
	"testing"
)

// What works with no connection and what waits for one (ADR 0032): edits to a
// draft are local, whatever the screen; anything that reads the host's history
// or writes to the publish branch needs it, and says so with ErrOffline.

func TestEditsAndMediaWorkOffline(t *testing.T) {
	srv, s, site, _, _ := mediaSiteServer(t, repoMediaYAML, nil)
	ctx := context.Background()
	e := open(t, s, site.ID, "posts", helloPath)
	srv.Stop()

	if r, err := s.AddMedia(ctx, site.ID, MediaUpload{Entry: e.Ref, Base: e.Base, Name: "Offline.jpg", Data: jpegBytes(t, 30, 20)}); err != nil ||
		r.Draft == nil {
		t.Fatalf("AddMedia (repository target) offline: %+v, %v", r, err)
	}
	dup, err := s.DuplicateEntry(
		ctx,
		site.ID,
		EntryRef{Collection: "posts", Path: "content/posts/crlf.md"},
		"copy",
	)
	if err != nil || dup.Name == "" {
		t.Fatalf("DuplicateEntry offline: %+v, %v", dup, err)
	}
	crlf := open(t, s, site.ID, "posts", "content/posts/crlf.md")
	if _, err := s.RenameEntry(ctx, site.ID, crlf.Ref, crlf.Base, MoveEntry{Slug: "windows"}); err != nil {
		t.Fatalf("RenameEntry offline: %v", err)
	}
	nodate := open(t, s, site.ID, "posts", "content/posts/nodate.md")
	if _, err := s.DeleteEntry(ctx, site.ID, nodate.Ref, nodate.Base); err != nil {
		t.Fatalf("DeleteEntry offline: %v", err)
	}
	if n, _ := s.QueueCount(site.ID); n < 3 {
		t.Errorf("the offline work is not in the queue: %d", n)
	}
}

func TestWhatNeedsAConnectionSaysOffline(t *testing.T) {
	srv, _, s, site := contentSite(t)
	ctx := context.Background()
	sch, err := s.GetSchema(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	edit := CollectionsEdit{Seen: sch.Collections}
	for _, c := range sch.Collections {
		c.Label = c.Label + " (renamed)"
		edit.Collections = append(edit.Collections, CollectionEdit{Was: c.Name, Collection: c})
	}
	e := open(t, s, site.ID, "posts", helloPath)
	d := save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Pushed"}},
	).Draft
	syncUp(t, s, site.ID) // the draft is on the host now
	h := open(t, s, site.ID, "posts", "content/posts/crlf.md")
	srv.Stop()

	offline := func(name string, err error) {
		t.Helper()
		if !errors.Is(err, ErrOffline) {
			t.Errorf("%s offline = %v, want ErrOffline", name, err)
		}
	}
	// Direct and settings saves wait on this device (ADR 0062).
	if _, err = s.SaveDirect(
		ctx,
		site.ID,
		EntryEdit{Ref: h.Ref, Base: h.Base, Fields: map[string]any{"title": "Direct"}},
	); err != nil {
		t.Errorf("SaveDirect offline = %v, want it held", err)
	}
	offline("DiscardDraft of a pushed draft", s.DiscardDraft(ctx, site.ID, d))
	_, err = s.GetEntryAt(ctx, site.ID, h.Ref, "0123456789012345678901234567890123456789")
	offline("GetEntryAt", err)
	if _, err = s.SaveCollections(ctx, site.ID, edit); err != nil {
		t.Errorf("SaveCollections offline = %v, want it held", err)
	}
	_, err = s.PushHeld(ctx, site.ID)
	offline("PushHeld", err)
	// And a publish waits instead of failing.
	if res, err := s.Publish(ctx, site.ID, d, PublishOptions{}); err != nil || !res.Queued {
		t.Errorf("Publish offline = %+v, %v", res, err)
	}
}

func TestAddMediaToObjectStorageSaysOfflineWhenItCannotBeReached(t *testing.T) {
	var puts []string
	srv := s3Server(t, &puts)
	endpoint := srv.URL
	s, site, _, _ := mediaSite(
		t,
		"media:\n  storage: s3\n  s3:\n    endpoint: "+endpoint+"\n    bucket: site\n    publicUrl: https://img.example.com\n",
		nil,
	)
	if _, err := s.AddStorage(AddStorageRequest{Label: "Test", Endpoint: endpoint, AccessKey: "AK", Secret: "s"}); err != nil {
		t.Fatal(err)
	}
	e := open(t, s, site.ID, "posts", helloPath)
	srv.Close() // the storage is unreachable
	_, err := s.AddMedia(
		context.Background(),
		site.ID,
		MediaUpload{Entry: e.Ref, Base: e.Base, Name: "Cover.jpg", Data: jpegBytes(t, 8, 8)},
	)
	if !errors.Is(err, ErrOffline) {
		t.Fatalf("an unreachable storage = %v, want ErrOffline", err)
	}
}
