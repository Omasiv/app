package api

import (
	"context"
	"testing"

	"github.com/webxsid/pressroom/core/gitsync"
)

func TestGetDraftChangesLists(t *testing.T) {
	_, url, s, site := contentSite(t)
	ctx := context.Background()
	other := otherDevice(t, url)
	lfs := "version https://git-lfs.github.com/spec/v1\noid sha256:abc\nsize 212000\n"
	if _, err := savePushed(other, ctx, "posts/hello", gitsync.Change{Message: "d", From: mustMain(t, other), Files: map[string][]byte{
		helloPath:                 []byte("---\ntitle: Changed\n---\nbody\n"),
		"static/images/desk.jpg":  []byte(lfs),
		"static/images/small.jpg": []byte("jpegbytes"),
		"content/posts/crlf.md":   nil,
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Sync(ctx, site.ID); err != nil {
		t.Fatal(err)
	}
	ds, err := s.ListDrafts(site.ID)
	if err != nil || len(ds) != 1 {
		t.Fatalf("ListDrafts = %+v, %v", ds, err)
	}
	got, err := s.GetDraftChanges(ctx, site.ID, ds[0].Draft)
	if err != nil {
		t.Fatalf("GetDraftChanges: %v", err)
	}
	want := map[string]FileChange{
		helloPath: {Path: helloPath, Kind: "changed"},
		"static/images/desk.jpg": {
			Path: "static/images/desk.jpg",
			Kind: "added",
			Size: 212000,
			LFS:  true,
		},
		"static/images/small.jpg": {Path: "static/images/small.jpg", Kind: "added", Size: 9},
		"content/posts/crlf.md":   {Path: "content/posts/crlf.md", Kind: "deleted"},
	}
	if len(got.Files) != len(want) || got.Behind {
		t.Fatalf("changes = %+v", got)
	}
	for _, f := range got.Files {
		w := want[f.Path]
		if f.Kind != w.Kind || f.LFS != w.LFS || (w.Size != 0 && f.Size != w.Size) ||
			(f.Kind == "changed" && f.Size == 0) {
			t.Errorf("%s = %+v, want %+v", f.Path, f, w)
		}
	}
}

func TestGetDraftChangesBehind(t *testing.T) {
	_, url, s, site := contentSite(t)
	ctx := context.Background()
	d := editHello(t, s, site.ID, "Mine")
	if got, err := s.GetDraftChanges(ctx, site.ID, d); err != nil || got.Behind {
		t.Fatalf("fresh draft = %+v, %v; want not behind", got, err)
	}
	other := otherDevice(t, url)
	// A change to a file the draft does not touch does not put it behind.
	if _, err := other.CommitToMain(ctx, gitChangeOn(t, other, "content/pages/about.md", "---\ntitle: A\n---\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Sync(ctx, site.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.GetDraftChanges(ctx, site.ID, d); got.Behind {
		t.Fatal("behind after an unrelated change")
	}
	if _, err := other.CommitToMain(ctx, gitChangeOn(t, other, helloPath, "---\ntitle: Theirs\n---\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Sync(ctx, site.ID); err != nil {
		t.Fatal(err)
	}
	if got, err := s.GetDraftChanges(ctx, site.ID, d); err != nil || !got.Behind {
		t.Fatalf("after their change = %+v, %v; want behind", got, err)
	}
}

func TestGetDraftChangesUnknownDraft(t *testing.T) {
	_, _, s, site := contentSite(t)
	if _, err := s.GetDraftChanges(context.Background(), site.ID, DraftRef{Name: "posts/nope", Rev: "0000000000000000000000000000000000000000"}); err == nil {
		t.Fatal("unknown draft accepted")
	}
}

func TestEntryReadOnlyReason(t *testing.T) {
	_, _, s, site := contentSite(t)
	mdx, err := s.GetEntry(site.ID, EntryRef{Collection: "posts", Path: "content/posts/comp.mdx"})
	if err != nil || mdx.ReadOnlyReason != "MDX file" {
		t.Fatalf("mdx = %q, %v", mdx.ReadOnlyReason, err)
	}
	if e := open(t, s, site.ID, "posts", helloPath); e.ReadOnly || e.ReadOnlyReason != "" {
		t.Fatalf("hello = %v %q", e.ReadOnly, e.ReadOnlyReason)
	}
}
