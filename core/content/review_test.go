package content

import (
	"context"
	"errors"
	"io/fs"
	"testing"

	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
)

// review reads a draft of the fixture's site as it is now.
func review(t *testing.T, s *site.Site, sch schema.Schema, draft string) Review {
	t.Helper()
	snap, err := Current(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	r, err := ReviewDraft(context.Background(), s, snap, sch, draft)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func saveDraft(t *testing.T, s *site.Site, name string, changes ...repo.Change) {
	t.Helper()
	if _, err := s.Save(name, changes, validateAuthor); err != nil {
		t.Fatal(err)
	}
}

func TestReviewShowsAnEntryBeforeAndAfterWithTheDraftsOtherFiles(t *testing.T) {
	s, _, sch := publishFixture(t)
	saveDraft(t, s, "posts/hello",
		repo.Change{Path: "content/posts/hello.md", Content: []byte("---\ntitle: New name\n---\nNew text.\n")},
		repo.Change{Path: "static/beach.jpg", Content: []byte("12345")},
		repo.Change{Path: "data/site.json", Content: []byte("{}\n")})
	r := review(t, s, sch, "posts/hello")
	if len(r.Entries) != 1 || len(r.Files) != 2 {
		t.Fatalf("review = %+v", r)
	}
	e := r.Entries[0]
	if e.Change.Kind != site.Changed || e.Was == nil || e.Now == nil || e.Now.Body != "New text.\n" || e.Was.Body == e.Now.Body {
		t.Fatalf("entry = %+v", e)
	}
	data, pic := r.Files[0], r.Files[1]
	if !data.IsText || data.Now != "{}\n" || data.Was != "" || data.Change.Kind != site.Added {
		t.Fatalf("data = %+v; a settings file's text is shown", data)
	}
	if pic.IsText || pic.Change.Size != 5 || pic.Change.Clashes {
		t.Fatalf("picture = %+v", pic)
	}
}

func TestReviewNamesTheRulesTheDraftBreaks(t *testing.T) {
	s, _, sch := publishFixture(t)
	saveDraft(t, s, "posts/hello", repo.Change{Path: "content/posts/hello.md", Content: []byte("---\ndraft: true\n---\nText.\n")})
	if r := review(t, s, sch, "posts/hello"); len(r.Rules) != 1 || len(r.Rules[0].Issues) == 0 {
		t.Fatalf("rules = %+v; the title is required", r.Rules)
	}
}

func TestReviewShowsADeletionAndARename(t *testing.T) {
	s, snap, sch := publishFixture(t)
	const old = "content/posts/hello.md"
	saveDraft(t, s, "posts/gone", repo.Change{Path: old, Delete: true})
	r := review(t, s, sch, "posts/gone")
	if len(r.Entries) != 1 || r.Entries[0].Change.Kind != site.Deleted || r.Entries[0].Now != nil || len(r.Rules) != 0 {
		t.Fatalf("deletion = %+v", r)
	}
	text, err := fs.ReadFile(snap.Main, old)
	if err != nil {
		t.Fatal(err)
	}
	saveDraft(t, s, "posts/moved", repo.Change{Path: old, Delete: true}, repo.Change{Path: "content/posts/moved.md", Content: text})
	r = review(t, s, sch, "posts/moved")
	if len(r.Entries) != 1 || r.Entries[0].Was.Ref.Path != old || r.Entries[0].Now.Ref.Path != "content/posts/moved.md" {
		t.Fatalf("rename = %+v; it is one change", r.Entries)
	}
}

func TestReviewOfAMissingDraftSaysSo(t *testing.T) {
	s, snap, sch := publishFixture(t)
	if _, err := ReviewDraft(context.Background(), s, snap, sch, "posts/none"); !errors.Is(err, site.ErrNoDraft) {
		t.Fatalf("err = %v", err)
	}
}
