package gitsync_test

import (
	"context"
	"errors"
	"io/fs"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/gitsync"
)

func rootDevice(t *testing.T, url, root string) *gitsync.Repo {
	t.Helper()
	r, err := gitsync.Clone(context.Background(), t.TempDir(), gitsync.Options{
		URL: url, Branch: "main", DraftPrefix: prefix + "/roots/" + root, BlobLimit: 1 << 10, Root: root,
	})
	if err != nil {
		t.Fatalf("Clone: %v", err)
	}
	return r
}

func TestRootScopesEveryPath(t *testing.T) {
	srv, url := seed(t)
	ctx := context.Background()
	r := rootDevice(t, url, "content")
	main := mustRev(t)(r.MainRev())

	view, err := r.FS(main)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fs.Stat(view, "posts/post-3.md"); err != nil {
		t.Fatalf("view: %v", err)
	}
	if _, err := fs.Stat(view, "static"); err == nil {
		t.Fatal("view shows files outside the root")
	}
	// A blob left out of the partial clone can still be stat'ed under a root.
	if st, err := fs.Stat(view, "../static/images/big.jpg"); err == nil {
		t.Fatalf("view escapes the root: %v", st)
	}
	if _, err := r.ReadFile(main, "nope.md"); err == nil ||
		!strings.Contains(err.Error(), ": nope.md") ||
		strings.Contains(err.Error(), "content/") {
		t.Fatalf("read error names a repository path: %v", err)
	}
	if b, err := r.ReadFile(main, "posts/post-3.md"); err != nil || len(b) == 0 {
		t.Fatalf("ReadFile: %v", err)
	}

	rev, err := r.CommitToMain(
		ctx,
		gitsync.Change{
			Base:    main,
			Files:   map[string][]byte{"posts/new.md": []byte("new\n")},
			Message: "m",
			Author:  who("a"),
		},
	)
	if err != nil || !strings.HasPrefix(serverFile(t, srv, rev, "content/posts/new.md"), "new") {
		t.Fatalf("CommitToMain: %v", err)
	}
	if _, err := r.SaveDraft(ctx, "posts/d", gitsync.Change{Files: map[string][]byte{"posts/post-3.md": []byte("draft\n")}, Message: "d", Author: who("a")}); err != nil {
		t.Fatal(err)
	}
	ds, err := r.ListDrafts()
	if err != nil || len(ds) != 1 || len(ds[0].Touched) != 1 ||
		ds[0].Touched[0] != "posts/post-3.md" {
		t.Fatalf("drafts = %+v, %v", ds, err)
	}
	// A conflict names the path relative to the root.
	other := rootDevice(t, url, "content")
	if _, err := other.CommitToMain(ctx, gitsync.Change{Base: mustRev(t)(other.MainRev()), Files: map[string][]byte{"posts/post-3.md": []byte("theirs\n")}, Message: "t", Author: who("b")}); err != nil {
		t.Fatal(err)
	}
	if err := r.Fetch(ctx); err != nil {
		t.Fatal(err)
	}
	_, err = r.Publish(ctx, "posts/d", ds[0].Rev, "p", who("a"))
	var ce *gitsync.ConflictError
	if !errors.As(err, &ce) || ce.Path != "posts/post-3.md" {
		t.Fatalf("publish conflict = %v", err)
	}
	// Another site in the same repo never sees this one's drafts.
	if ds, _ := rootDevice(t, url, "static").ListDrafts(); len(ds) != 0 {
		t.Fatalf("other root sees %+v", ds)
	}
	if _, err := rootDevice(t, url, "nope").FS(main); !errors.Is(err, gitsync.ErrNotFound) {
		t.Fatalf("missing root: %v", err)
	}
}

func TestRootStatsLargeFiles(t *testing.T) {
	_, url := seed(t)
	r := rootDevice(t, url, "static")
	view, err := r.FS(mustRev(t)(r.MainRev()))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fs.Stat(view, "images/big.jpg"); err != nil {
		t.Fatalf("stat of a file left out of the clone: %v", err)
	}
}
