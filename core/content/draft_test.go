package content

import (
	"errors"
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Omasiv/app/core/frontmatter"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/site"
	"github.com/go-git/go-git/v5/plumbing"
)

const (
	revMain  = "1111111111111111111111111111111111111111"
	revOld   = "2222222222222222222222222222222222222222"
	revDraft = "3333333333333333333333333333333333333333"
	revNew   = "4444444444444444444444444444444444444444"
)

var author = repo.Signature{Name: "Test", Email: "test@example.invalid", When: time.Unix(1700000000, 0)}

// fakeStore records the drafts saves go to, and serves the revisions it was given.
type fakeStore struct {
	revs  map[string]fs.FS
	calls []saveCall
}

type saveCall struct {
	name    string
	changes []repo.Change
}

func (f *fakeStore) Save(name string, changes []repo.Change, _ repo.Signature) (plumbing.Hash, error) {
	f.calls = append(f.calls, saveCall{name, changes})
	return plumbing.NewHash(revNew), nil
}

func (f *fakeStore) Revision(rev string) (fs.FS, error) {
	if v, ok := f.revs[rev]; ok {
		return v, nil
	}
	return nil, repo.ErrNotFound
}

// blog is the published site: one post, one bundle, one draft-free entry.
func blog() fstest.MapFS {
	return fstest.MapFS{
		"omasiv.yml":                  {Data: []byte(blogConfig)},
		"content/posts/hello.md":      {Data: []byte("---\ntitle: Hello\ndate: 2026-01-01\ntags: [go]\n---\nOld body\n")},
		"content/posts/gone.md":       {Data: []byte("---\ntitle: Gone\n---\n")},
		"content/posts/trip/index.md": {Data: []byte("---\ntitle: Trip\n---\n")},
		"content/posts/trip/a.jpg":    {Data: []byte("jpg")},
	}
}

// draftOf builds a draft view over files, touching the given paths.
func draftOf(name string, tip string, touched []string, files fstest.MapFS) site.View {
	return site.View{
		Name: name, Tip: plumbing.NewHash(tip), Touched: touched,
		When: time.Date(2026, 6, 1, 9, 0, 0, 0, time.UTC), FS: files,
	}
}

func snapOf(main fs.FS, drafts ...site.View) Snapshot {
	return Snapshot{Main: main, Rev: revMain, Drafts: drafts}
}

func TestListShowsDraftsDraftOnlyAndPendingDeletes(t *testing.T) {
	main := blog()
	drafts := []site.View{
		// Edits hello, deletes gone, creates new.
		draftOf("posts/hello", revDraft, []string{"content/posts/hello.md", "content/posts/gone.md", "content/posts/new.md"},
			fstest.MapFS{
				"content/posts/hello.md": {Data: []byte("---\ntitle: Hello again\n---\n")},
				"content/posts/new.md":   {Data: []byte("---\ntitle: New\n---\n")},
			}),
	}
	c := mustCollection(t, main)
	list, err := Entries(snapOf(main, drafts...), c, 0)
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]Summary{}
	for _, e := range list.Entries {
		by[e.Ref.Path] = e
	}
	if h := by["content/posts/hello.md"]; h.Title != "Hello again" || !h.HasDraft || h.DraftOnly || h.EditedAt == "" {
		t.Fatalf("hello row = %+v", h)
	}
	if g := by["content/posts/gone.md"]; g.Pending != "delete" || g.Title != "Gone" || !g.HasDraft {
		t.Fatalf("gone row = %+v", g)
	}
	if n := by["content/posts/new.md"]; !n.DraftOnly || !n.HasDraft || n.Title != "New" {
		t.Fatalf("new row = %+v", n)
	}
	if tr := by["content/posts/trip/index.md"]; tr.HasDraft {
		t.Fatalf("an untouched bundle has no draft: %+v", tr)
	}
}

func TestOpenReadsTheDraftAndMarksDeletesReadOnly(t *testing.T) {
	main := blog()
	drafts := []site.View{
		draftOf("posts/hello", revDraft, []string{"content/posts/hello.md", "content/posts/gone.md"},
			fstest.MapFS{"content/posts/hello.md": {Data: []byte("---\ntitle: Draft title\n---\nDraft body\n")}}),
	}
	c := mustCollection(t, main)
	e, err := Open(snapOf(main, drafts...), c, "content/posts/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	if e.Source != "draft" || e.Base != revDraft || e.Fields["title"] != "Draft title" || e.Body != "Draft body\n" {
		t.Fatalf("draft open = %+v", e)
	}
	g, err := Open(snapOf(main, drafts...), c, "content/posts/gone.md")
	if err != nil {
		t.Fatal(err)
	}
	if g.Pending != "delete" || !g.ReadOnly || g.Source != "main" || g.Base != revMain {
		t.Fatalf("pending delete open = %+v", g)
	}
	plain, err := Open(snapOf(main), c, "content/posts/gone.md")
	if err != nil || plain.Source != "main" || plain.Base != revMain || plain.ReadOnly {
		t.Fatalf("main open = %+v, %v", plain, err)
	}
}

func TestSaveStartsADraftFromThePublishBranch(t *testing.T) {
	main := blog()
	c := mustCollection(t, main)
	store := &fakeStore{}
	title := "Hello, edited"
	got, err := Save(store, snapOf(main), c, Edit{
		Ref: Ref{Collection: "posts", Path: "content/posts/hello.md"}, Base: revMain,
		Fields: map[string]any{"title": title, "date": "2026-02-02"},
		Body:   strPtr("New body\n"),
	}, author)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Changed || got.Draft != "posts/hello" || got.Rev != revNew {
		t.Fatalf("saved = %+v", got)
	}
	if len(store.calls) != 1 || store.calls[0].name != "posts/hello" || store.calls[0].changes[0].Path != "content/posts/hello.md" {
		t.Fatalf("calls = %+v", store.calls)
	}
	doc, err := frontmatter.Parse(store.calls[0].changes[0].Content)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Fields()["title"] != title || string(doc.Body()) != "New body\n" {
		t.Fatalf("written = %q", store.calls[0].changes[0].Content)
	}
	if !reflect.DeepEqual(doc.Fields()["tags"], []any{"go"}) {
		t.Fatalf("a field not edited was changed: %v", doc.Fields()["tags"])
	}
}

func TestSaveGoesToTheExistingDraftAndNeedsItsTip(t *testing.T) {
	main := blog()
	c := mustCollection(t, main)
	drafts := []site.View{draftOf("posts/hello", revDraft, []string{"content/posts/hello.md"},
		fstest.MapFS{"content/posts/hello.md": {Data: []byte("---\ntitle: D\n---\n")}})}
	store := &fakeStore{}
	edit := Edit{Ref: Ref{Path: "content/posts/hello.md"}, Fields: map[string]any{"title": "E"}}

	edit.Base = revMain // opened before the draft existed
	_, err := Save(store, snapOf(main, drafts...), c, edit, author)
	var ce *ConflictError
	if !errors.As(err, &ce) || ce.Kind != ConflictStale {
		t.Fatalf("stale base = %v, want a stale conflict", err)
	}
	edit.Base = revDraft
	got, err := Save(store, snapOf(main, drafts...), c, edit, author)
	if err != nil || got.Draft != "posts/hello" || len(store.calls) != 1 {
		t.Fatalf("save to the draft = %+v, %v (calls %d)", got, err, len(store.calls))
	}
}

func TestSaveRefusesWhatItCannotSafelyWrite(t *testing.T) {
	main := blog()
	main["content/posts/data.md"] = &fstest.MapFile{Data: []byte("{\"title\": \"j\"}\nbody\n")}
	main["content/posts/x.mdx"] = &fstest.MapFile{Data: []byte("---\ntitle: x\n---\n")}
	c := mustCollection(t, main)
	store := &fakeStore{}
	base := Edit{Ref: Ref{Path: "content/posts/hello.md"}, Base: revMain, Fields: map[string]any{"title": "x"}}

	noBase := base
	noBase.Base = ""
	if _, err := Save(store, snapOf(main), c, noBase, author); !errors.Is(err, repo.ErrInvalid) {
		t.Fatalf("no base = %v", err)
	}
	if _, err := Save(store, snapOf(main), c, Edit{Ref: Ref{Path: "content/posts/data.md"}, Base: revMain, Fields: map[string]any{"title": "x"}}, author); !errors.Is(err, ErrReadOnly) {
		t.Fatalf("JSON = %v", err)
	}
	if _, err := Save(store, snapOf(main), c, Edit{Ref: Ref{Path: "content/posts/x.mdx"}, Base: revMain}, author); !errors.Is(err, ErrReadOnly) {
		t.Fatalf("MDX = %v", err)
	}
	if len(store.calls) != 0 {
		t.Fatalf("a refused edit wrote %d drafts", len(store.calls))
	}
}

func TestSaveWritesNothingWhenNothingChanged(t *testing.T) {
	main := blog()
	c := mustCollection(t, main)
	store := &fakeStore{}
	got, err := Save(store, snapOf(main), c, Edit{
		Ref: Ref{Path: "content/posts/hello.md"}, Base: revMain,
		Fields: map[string]any{"title": "Hello"},
	}, author)
	if err != nil || got.Changed || len(store.calls) != 0 {
		t.Fatalf("no-op save = %+v, %v (calls %d)", got, err, len(store.calls))
	}
}

func TestSaveRefusesWhenThePublishedFileChangedSinceOpened(t *testing.T) {
	main := blog()
	c := mustCollection(t, main)
	old := fstest.MapFS{"content/posts/hello.md": {Data: []byte("---\ntitle: Earlier\n---\n")}}
	store := &fakeStore{revs: map[string]fs.FS{revOld: old}}
	_, err := Save(store, Snapshot{Main: main, Rev: revMain}, c, Edit{
		Ref: Ref{Path: "content/posts/hello.md"}, Base: revOld, Fields: map[string]any{"title": "x"},
	}, author)
	var ce *ConflictError
	if !errors.As(err, &ce) || ce.Kind != ConflictPath {
		t.Fatalf("changed on the publish branch = %v, want a path conflict", err)
	}
}

func TestSaveRefusesAnEntryADraftDeletes(t *testing.T) {
	main := blog()
	c := mustCollection(t, main)
	drafts := []site.View{draftOf("posts/gone", revDraft, []string{"content/posts/gone.md"}, fstest.MapFS{})}
	_, err := Save(&fakeStore{}, snapOf(main, drafts...), c, Edit{
		Ref: Ref{Path: "content/posts/gone.md"}, Base: revDraft, Fields: map[string]any{"title": "x"},
	}, author)
	var ce *ConflictError
	if !errors.As(err, &ce) || ce.Kind != ConflictPending {
		t.Fatalf("edit of a deleted entry = %v, want a pending conflict", err)
	}
}

func TestDeleteDeletesAnEntryInADraft(t *testing.T) {
	main := blog()
	c := mustCollection(t, main)
	store := &fakeStore{}
	got, err := Delete(store, snapOf(main), c, Ref{Path: "content/posts/gone.md"}, revMain, author)
	if err != nil || !got.Changed || got.Draft != "posts/gone" {
		t.Fatalf("Delete = %+v, %v", got, err)
	}
	if len(store.calls) != 1 || !reflect.DeepEqual(store.calls[0].changes, []repo.Change{{Path: "content/posts/gone.md", Delete: true}}) {
		t.Fatalf("calls = %+v", store.calls)
	}
}

func TestDeleteTakesABundlesFolder(t *testing.T) {
	main := blog()
	c := mustCollection(t, main)
	store := &fakeStore{}
	if _, err := Delete(store, snapOf(main), c, Ref{Path: "content/posts/trip/index.md"}, revMain, author); err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, ch := range store.calls[0].changes {
		paths = append(paths, ch.Path)
		if !ch.Delete {
			t.Fatalf("%s is not deleted", ch.Path)
		}
	}
	if !reflect.DeepEqual(paths, []string{"content/posts/trip/a.jpg", "content/posts/trip/index.md"}) {
		t.Fatalf("bundle deletes = %v", paths)
	}
}

func TestDeleteRefusesAnEntryThatHasADraft(t *testing.T) {
	main := blog()
	c := mustCollection(t, main)
	drafts := []site.View{draftOf("posts/hello", revDraft, []string{"content/posts/hello.md"}, fstest.MapFS{})}
	_, err := Delete(&fakeStore{}, snapOf(main, drafts...), c, Ref{Path: "content/posts/hello.md"}, revMain, author)
	var ce *ConflictError
	if !errors.As(err, &ce) || ce.Kind != ConflictHasDraft {
		t.Fatalf("delete with a draft = %v", err)
	}
	if !strings.Contains(ce.Msg, "posts/hello") {
		t.Fatalf("the message should name the draft: %q", ce.Msg)
	}
}

func strPtr(s string) *string { return &s }
