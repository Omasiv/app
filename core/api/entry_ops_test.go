package api

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/webxsid/pressroom/core/schema"
)

func TestDeleteEntry(t *testing.T) {
	srv, _, s, site := contentSite(t)
	ctx := context.Background()
	ref := EntryRef{Collection: "posts", Path: helloPath}
	e, err := s.GetEntry(site.ID, ref)
	if err != nil {
		t.Fatal(err)
	}
	d, err := s.DeleteEntry(ctx, site.ID, ref, e.Base)
	if err != nil {
		t.Fatal(err)
	}
	// Not deleted yet: the entry shows as pending, read-only, as on main.
	got, err := s.GetEntry(site.ID, ref)
	if err != nil || got.Pending != "delete" || !got.ReadOnly || got.Source != "draft" ||
		got.Fields["title"] != "Hello" {
		t.Fatalf("entry = %+v, %v", got, err)
	}
	list, _ := s.ListEntries(site.ID, "posts")
	if e := find(list, helloPath); e == nil || e.Pending != "delete" {
		t.Fatalf("list = %+v", e)
	}
	ds, _ := s.ListDrafts(site.ID)
	if len(ds) != 1 || ds[0].Action != "delete" || ds[0].Title != "Hello" {
		t.Fatalf("drafts = %+v", ds)
	}
	if onServer(t, srv, "main", helloPath) == "" {
		t.Fatal("deleted before publishing")
	}
	// A second delete is refused: the entry has a draft.
	if _, err := s.DeleteEntry(ctx, site.ID, ref, e.Base); err == nil {
		t.Fatal("deleted twice")
	} else {
		wantConflict(t, err, ConflictHasDraft)
	}
	if _, err := s.Publish(ctx, site.ID, d, PublishOptions{}); err != nil {
		t.Fatal(err)
	}
	if onServer(t, srv, "main", helloPath) != "" {
		t.Fatal("still on main after publishing")
	}
}

func find(l EntryList, p string) *EntrySummary {
	for i := range l.Entries {
		if l.Entries[i].Ref.Path == p {
			return &l.Entries[i]
		}
	}
	return nil
}

func TestDeleteBundleTakesItsFolder(t *testing.T) {
	srv, _, s, site := contentSite(t)
	ctx := context.Background()
	ref := EntryRef{Collection: "posts", Path: "content/posts/trip/index.md"}
	e, _ := s.GetEntry(site.ID, ref)
	d, err := s.DeleteEntry(ctx, site.ID, ref, e.Base)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Publish(ctx, site.ID, d, PublishOptions{}); err != nil {
		t.Fatal(err)
	}
	if onServer(t, srv, "main", "content/posts/trip/photo.jpg") != "" {
		t.Fatal("the bundle's photo was left behind")
	}
}

func TestRenameEntry(t *testing.T) {
	srv, _, s, site := contentSite(t)
	ctx := context.Background()
	ref := EntryRef{Collection: "posts", Path: helloPath}
	e, _ := s.GetEntry(site.ID, ref)
	d, err := s.RenameEntry(ctx, site.ID, ref, e.Base, MoveEntry{Slug: "Hello Again"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(d.Entry.Path, "-hello-again.md") {
		t.Fatalf("new path %s", d.Entry.Path)
	}
	old, _ := s.GetEntry(site.ID, ref)
	if old.Pending != "move" || old.MovedTo == nil || old.MovedTo.Path != d.Entry.Path {
		t.Fatalf("old = %+v", old)
	}
	moved, err := s.GetEntry(site.ID, d.Entry)
	if err != nil || moved.Source != "draft" || moved.Pending != "" {
		t.Fatalf("moved = %+v, %v", moved, err)
	}
	ds, _ := s.ListDrafts(site.ID)
	if len(ds) != 1 || ds[0].Action != "move" || ds[0].Draft.Entry.Path != d.Entry.Path {
		t.Fatalf("drafts = %+v", ds)
	}
	if _, err := s.Publish(ctx, site.ID, d, PublishOptions{}); err != nil {
		t.Fatal(err)
	}
	if onServer(t, srv, "main", helloPath) != "" ||
		onServer(t, srv, "main", d.Entry.Path) != contentFiles[helloPath] {
		t.Fatal("not moved byte for byte")
	}
}

func TestRenameBundleAndAcrossCollections(t *testing.T) {
	srv, _, s, site := contentSite(t)
	ctx := context.Background()
	ref := EntryRef{Collection: "posts", Path: "content/posts/trip/index.md"}
	e, _ := s.GetEntry(site.ID, ref)
	d, err := s.RenameEntry(ctx, site.ID, ref, e.Base, MoveEntry{Slug: "voyage"})
	if err != nil {
		t.Fatal(err)
	}
	if d.Entry.Path != "content/posts/voyage/index.md" {
		t.Fatalf("path %s", d.Entry.Path)
	}
	if _, err := s.Publish(ctx, site.ID, d, PublishOptions{}); err != nil {
		t.Fatal(err)
	}
	if onServer(t, srv, "main", "content/posts/voyage/photo.jpg") != "jpg" ||
		onServer(t, srv, "main", "content/posts/trip/photo.jpg") != "" {
		t.Fatal("bundle files not moved")
	}
	// Into another collection.
	ref = EntryRef{Collection: "posts", Path: "content/posts/nodate.md"}
	e, _ = s.GetEntry(site.ID, ref)
	d, err = s.RenameEntry(
		ctx,
		site.ID,
		ref,
		e.Base,
		MoveEntry{Collection: "pages", Slug: "undated"},
	)
	if err != nil || d.Entry.Collection != "pages" ||
		!strings.HasPrefix(d.Entry.Path, "content/pages/") {
		t.Fatalf("across = %+v, %v", d, err)
	}
	// Stale: opened before someone else changed it.
	if _, err := s.RenameEntry(ctx, site.ID, EntryRef{Collection: "posts", Path: "content/posts/crlf.md"}, "0000000000000000000000000000000000000000", MoveEntry{Slug: "x"}); err == nil {
		t.Fatal("stale base accepted")
	}
}

func TestDuplicateEntry(t *testing.T) {
	_, _, s, site := contentSite(t)
	ctx := context.Background()
	ref := EntryRef{Collection: "posts", Path: helloPath}
	d, err := s.DuplicateEntry(ctx, site.ID, ref, "hello copy")
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.GetEntry(site.ID, d.Entry)
	if err != nil || got.Fields["title"] != "Hello" || got.Body != "\nHello body.\n" {
		t.Fatalf("copy = %+v, %v", got, err)
	}
	// The original is untouched and has no draft.
	if l, _ := s.ListEntries(site.ID, "posts"); find(l, helloPath).HasDraft {
		t.Fatal("the original got a draft")
	}
	if _, err := s.DuplicateEntry(ctx, site.ID, ref, "hello copy"); !errors.Is(err, ErrExists) {
		t.Fatalf("same slug again: %v", err)
	}
}

func TestDeletePublishDeletesAtprotoRecord(t *testing.T) {
	_, pds, s, site, _, _, _ := enabled(t, schema.PublishAll)
	ctx := context.Background()
	ref := EntryRef{Collection: "posts", Path: helloPath}
	e, _ := s.GetEntry(site.ID, ref)
	// Publish once so the entry has a record.
	r, err := s.SaveDraft(
		ctx,
		site.ID,
		EntryEdit{Ref: ref, Base: e.Base, Fields: map[string]any{"title": "Hello!"}},
	)
	if err != nil {
		t.Fatal(err)
	}
	pr, err := s.Publish(ctx, site.ID, r.Draft, PublishOptions{})
	if err != nil || pr.Atproto == nil || pr.Atproto.State != AtprotoPublished {
		t.Fatalf("publish = %+v, %v", pr, err)
	}
	uri := pr.Atproto.URI
	// Duplicating drops the link; moving keeps the record.
	c, err := s.DuplicateEntry(ctx, site.ID, ref, "copy")
	if err != nil {
		t.Fatal(err)
	}
	if cp, _ := s.GetEntry(site.ID, c.Entry); cp.Fields["atproto"] != nil {
		t.Fatalf("copy kept the link: %v", cp.Fields)
	}
	e, _ = s.GetEntry(site.ID, ref)
	d, err := s.DeleteEntry(ctx, site.ID, ref, e.Base)
	if err != nil {
		t.Fatal(err)
	}
	pr, err = s.Publish(ctx, site.ID, d, PublishOptions{})
	if err != nil || pr.Atproto == nil || pr.Atproto.State != AtprotoDeleted ||
		pr.Atproto.URI != uri {
		t.Fatalf("delete publish = %+v, %v", pr.Atproto, err)
	}
	if pds.Record(uri) != nil {
		t.Fatal("record still there")
	}
}

func TestEntryFilesRootCollection(t *testing.T) {
	site := fstest.MapFS{
		"index.md": {Data: []byte("home")}, "about.md": {Data: []byte("a")},
		"trip/index.md": {Data: []byte("t")}, "trip/a.jpg": {Data: []byte("j")},
		"deep/x/index.md": {Data: []byte("d")},
	}
	for _, c := range []struct {
		col, p string
		want   []string
	}{
		{"", "index.md", []string{"index.md"}},
		{".", "index.md", []string{"index.md"}},
		{"", "trip/index.md", []string{"trip/a.jpg", "trip/index.md"}},
		{"", "deep/x/index.md", []string{"deep/x/index.md"}},
	} {
		_, files, err := entryFiles(schema.Collection{Path: c.col}, site, c.p)
		if err != nil || strings.Join(files, ",") != strings.Join(c.want, ",") {
			t.Errorf("%q %s: %v, %v", c.col, c.p, files, err)
		}
	}
}

func TestSectionIndexIsNotMoved(t *testing.T) {
	_, _, s, site := contentSite(t)
	ref := EntryRef{Collection: "posts", Path: "content/posts/trip/_index.md"}
	if _, err := s.RenameEntry(context.Background(), site.ID, ref, "", MoveEntry{Slug: "x"}); err == nil ||
		!strings.Contains(err.Error(), "_index") {
		t.Fatalf("err = %v", err)
	}
	if _, err := s.DuplicateEntry(context.Background(), site.ID, ref, "x"); err == nil {
		t.Fatal("duplicated a section index")
	}
}
