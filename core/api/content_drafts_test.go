package api

import (
	"context"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/gitsync"
)

func TestListDrafts(t *testing.T) {
	_, url, s, site := contentSite(t)
	if got, err := s.ListDrafts(site.ID); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("no drafts = %#v, %v; want an empty, non-nil list", got, err)
	}
	s.now = func() time.Time { return time.Unix(1_800_000_000, 0) }
	e := open(t, s, site.ID, "posts", "content/posts/crlf.md")
	edited := save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Edited"}},
	)
	s.now = func() time.Time { return time.Unix(1_800_000_100, 0) }
	created := save(
		t,
		s,
		site.ID,
		EntryEdit{
			Ref:    EntryRef{Collection: "pages"},
			New:    true,
			Slug:   "contact",
			Fields: map[string]any{"title": "Contact"},
		},
	)

	// A draft from elsewhere touching a file outside every collection.
	other := otherDevice(t, url)
	if _, err := savePushed(other, context.Background(), "misc/config", gitsync.Change{
		Message: "draft",
		Author:  gitsync.Author{Name: "x", Email: "x@example.com", When: time.Unix(1_799_000_000, 0)},
		Files:   map[string][]byte{"hugo.toml": []byte("title = 'x'\n")},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Sync(context.Background(), site.ID); err != nil {
		t.Fatal(err)
	}

	got, err := s.ListDrafts(site.ID)
	if err != nil || len(got) != 3 {
		t.Fatalf("ListDrafts = %+v, %v", got, err)
	}
	c, ed, foreign := got[0], got[1], got[2]
	if c.Draft != created.Draft || c.Collection != "pages" || c.Title != "Contact" || !c.New ||
		!c.UpdatedAt.Equal(time.Unix(1_800_000_100, 0)) {
		t.Errorf("newest = %+v, want the new contact page", c)
	}
	if ed.Draft != edited.Draft || ed.Collection != "posts" || ed.Title != "Edited" || ed.New {
		t.Errorf("second = %+v, want the edited post", ed)
	}
	if foreign.Collection != "" || foreign.Title != "hugo.toml" ||
		foreign.Draft.Entry.Path != "hugo.toml" ||
		foreign.Draft.Name != "misc/config" {
		t.Errorf("foreign draft = %+v", foreign)
	}
}

// A broken config does not hide drafts: they are listed by file.
func TestListDraftsWithBrokenConfig(t *testing.T) {
	_, url := seedFiles(
		t,
		map[string]string{
			"pressroom.yml": "version: 1\ncollections: [{name: x, path: x, filename: [bad]}]\n",
			"x/a.md":        "---\ntitle: A\n---\n",
		},
	)
	s := newService(t, t.TempDir())
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := savePushed(otherDevice(t, url), context.Background(), "x/a", gitsync.Change{Message: "d", Files: map[string][]byte{"x/a.md": []byte("---\ntitle: B\n---\n")}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Sync(context.Background(), site.ID); err != nil {
		t.Fatal(err)
	}
	got, err := s.ListDrafts(site.ID)
	if err != nil || len(got) != 1 || got[0].Draft.Entry.Path != "x/a.md" ||
		got[0].Collection != "" {
		t.Fatalf("ListDrafts = %+v, %v", got, err)
	}
}
