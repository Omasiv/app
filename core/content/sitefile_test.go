package content

import (
	"errors"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/frontmatter"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

const navYAML = "# The menu\ntitle: Blog # name\nnav:\n  - title: Home\n    href: /\n"

var (
	aboutFile = schema.File{
		Name: "about", Path: "content/about.md", Format: schema.YAMLFrontmatter,
		Fields: []schema.Field{{Name: "title", Type: schema.String}, {Name: "body", Type: schema.Markdown}},
	}
	navFile = schema.File{
		Name: "data/nav", Path: "data/nav.yml", Format: schema.YAMLData,
		Fields: []schema.Field{{Name: "title", Type: schema.String}, {Name: "nav", Type: schema.List, Of: schema.Object}},
	}
)

func fileSite() fstest.MapFS {
	m := blog()
	m["content/about.md"] = &fstest.MapFile{Data: []byte("---\ntitle: About\nextra: 1\n---\nMe.\n")}
	m["data/nav.yml"] = &fstest.MapFile{Data: []byte(navYAML)}
	return m
}

func TestOpenSiteFileReadsPagesAndData(t *testing.T) {
	snap := snapOf(fileSite())
	page, err := OpenSiteFile(snap, aboutFile)
	if err != nil {
		t.Fatal(err)
	}
	if page.Body != "Me.\n" || page.Fields["title"] != "About" || page.Base != revMain || page.Source != "main" || page.ReadOnly || page.Ref.Collection != "" {
		t.Fatalf("page = %+v", page)
	}
	nav, err := OpenSiteFile(snap, navFile)
	if err != nil {
		t.Fatal(err)
	}
	if nav.Body != "" || nav.Fields["title"] != "Blog" || nav.ReadOnly || len(nav.Locked) != 0 {
		t.Fatalf("nav = %+v", nav)
	}
	gone, err := OpenSiteFile(snap, schema.File{Name: "x", Path: "data/x.yml", Format: schema.YAMLData})
	if err != nil || !gone.ReadOnly || gone.ReadOnlyReason == "" {
		t.Fatalf("a missing file = %+v, %v", gone, err)
	}
}

func TestOpenSiteFileShowsItsDraft(t *testing.T) {
	changed := fileSite()
	changed["data/nav.yml"] = &fstest.MapFile{Data: []byte("title: Draft\n")}
	got, err := OpenSiteFile(snapOf(fileSite(), draftOf("_files/data-nav", revDraft, []string{"data/nav.yml"}, changed)), navFile)
	if err != nil || got.Source != "draft" || got.Base != revDraft || got.Fields["title"] != "Draft" {
		t.Fatalf("got %+v, %v", got, err)
	}
	deleted := fileSite()
	delete(deleted, "data/nav.yml")
	got, err = OpenSiteFile(snapOf(fileSite(), draftOf("d", revDraft, []string{"data/nav.yml"}, deleted)), navFile)
	if err != nil || got.Pending != "delete" || !got.ReadOnly || got.Fields["title"] != "Blog" {
		t.Fatalf("deleted: %+v, %v", got, err)
	}
}

func TestSaveSiteFileChangesOnlyWhatWasEdited(t *testing.T) {
	body := "You.\n"
	for _, c := range []struct {
		name  string
		file  schema.File
		edit  Edit
		draft string
		want  string
	}{
		{"page", aboutFile, Edit{Fields: map[string]any{"title": "Hi"}, Body: &body}, "_files/about", "---\ntitle: Hi\nextra: 1\n---\nYou.\n"},
		{"data", navFile, Edit{Fields: map[string]any{"title": "Site"}}, "_files/data-nav", "# The menu\ntitle: Site # name\nnav:\n  - title: Home\n    href: /\n"},
		{"records", navFile, Edit{Fields: map[string]any{"nav": []any{map[string]any{"href": "/a", "title": "A"}}}}, "_files/data-nav",
			"# The menu\ntitle: Blog # name\nnav:\n  - title: A\n    href: /a\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			store := &fakeStore{}
			c.edit.Base = revMain
			saved, err := SaveSiteFile(store, snapOf(fileSite()), c.file, c.edit, author)
			if err != nil {
				t.Fatal(err)
			}
			if saved.Draft != c.draft || saved.Rev != revNew || !saved.Changed || len(store.calls) != 1 || len(store.calls[0].changes) != 1 {
				t.Fatalf("saved = %+v, calls = %+v", saved, store.calls)
			}
			if ch := store.calls[0].changes[0]; ch.Path != c.file.Path || string(ch.Content) != c.want {
				t.Fatalf("wrote %s:\n%s", ch.Path, ch.Content)
			}
		})
	}
}

func TestSaveSiteFileRefusals(t *testing.T) {
	store := &fakeStore{}
	same := Edit{Base: revMain, Fields: map[string]any{"title": "Blog"}}
	if s, err := SaveSiteFile(store, snapOf(fileSite()), navFile, same, author); err != nil || s.Changed {
		t.Fatalf("an edit that changes nothing: %+v, %v", s, err)
	}
	edit := Edit{Base: revMain, Fields: map[string]any{"title": "x"}}
	draft := draftOf("_files/data-nav", revDraft, []string{"data/nav.yml"}, fileSite())
	var conflict *ConflictError
	if _, err := SaveSiteFile(store, snapOf(fileSite(), draft), navFile, edit, author); !errors.As(err, &conflict) || conflict.Kind != ConflictStale {
		t.Fatalf("an old base: %v", err)
	}
	if _, err := SaveSiteFile(store, snapOf(blog()), navFile, edit, author); !errors.Is(err, repo.ErrNotFound) {
		t.Fatalf("a missing file: %v", err)
	}
	odd := fileSite()
	odd["data/nav.json"] = &fstest.MapFile{Data: []byte("{\"title\":   \"x\", \"a\": 1 }")}
	js := schema.File{Name: "nav", Path: "data/nav.json", Format: schema.JSONData}
	if _, err := SaveSiteFile(store, snapOf(odd), js, edit, author); !errors.Is(err, ErrReadOnly) {
		t.Fatalf("a read-only file: %v", err)
	}
	commented := fileSite()
	commented["data/nav.yml"] = &fstest.MapFile{Data: []byte("nav:\n  # home\n  - title: Home\n")}
	got, err := OpenSiteFile(snapOf(commented), navFile)
	if err != nil || got.Locked["nav"] != frontmatter.LockedComments {
		t.Fatalf("locked = %v, %v", got.Locked, err)
	}
	if _, err := SaveSiteFile(store, snapOf(commented), navFile, Edit{Base: revMain, Fields: map[string]any{"nav": []any{}}}, author); err == nil {
		t.Fatal("a list with a comment in it was rewritten")
	}
	if len(store.calls) != 0 {
		t.Fatalf("something was written: %+v", store.calls)
	}
}
