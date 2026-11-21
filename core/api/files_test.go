package api

import (
	"context"
	"errors"
	"testing"
)

var jekyllFiles = map[string]string{
	"_config.yml":            "# My site\ntitle: Old title # keep\ntheme: minima\nplugins:\n  - jekyll-feed\n",
	"_data/nav.yml":          "links:\n  - Home\n  - About\nshow: true\n",
	"_posts/2026-01-05-a.md": "---\ntitle: A\n---\nA.\n",
}

func TestSingleFileDraftAndPublish(t *testing.T) {
	srv, url := seedFiles(t, jekyllFiles)
	s, site := siteOn(t, url)
	ctx := context.Background()

	sc, err := s.GetSchema(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, f := range sc.Files {
		names[f.Name] = true
	}
	if !names["site"] || !names["data/nav"] {
		t.Fatalf("files = %+v", sc.Files)
	}

	f, err := s.GetFile(site.ID, "site")
	if err != nil || f.Fields["title"] != "Old title" || f.Source != "main" || f.ReadOnly {
		t.Fatalf("file = %+v, %v", f, err)
	}
	r, err := s.SaveFile(
		ctx,
		site.ID,
		FileEdit{Name: "site", Base: f.Base, Fields: map[string]any{"title": "New title"}},
	)
	if err != nil || !r.Changed {
		t.Fatalf("save = %+v, %v", r, err)
	}
	got, _ := s.GetFile(site.ID, "site")
	if got.Source != "draft" || got.Fields["title"] != "New title" {
		t.Fatalf("draft = %+v", got)
	}
	// A save from the old base is stale.
	if _, err := s.SaveFile(ctx, site.ID, FileEdit{Name: "site", Base: f.Base, Fields: map[string]any{"title": "X"}}); !errors.Is(
		err,
		ErrConflict,
	) {
		t.Fatalf("stale save: %v", err)
	}
	ds, _ := s.ListDrafts(site.ID)
	if len(ds) != 1 || ds[0].File != "site" || ds[0].Title != "Site" {
		t.Fatalf("drafts = %+v", ds)
	}
	if _, err := s.Publish(ctx, site.ID, ds[0].Draft, PublishOptions{}); err != nil {
		t.Fatal(err)
	}
	if got := onServer(t, srv, "main", "_config.yml"); got != "# My site\ntitle: New title # keep\ntheme: minima\nplugins:\n  - jekyll-feed\n" {
		t.Fatalf("published = %q", got)
	}

	nav, _ := s.GetFile(site.ID, "data/nav")
	if _, err := s.SaveFile(ctx, site.ID, FileEdit{Name: "data/nav", Base: nav.Base, Fields: map[string]any{"links": []any{"Home", "About", "Blog"}}, Delete: []string{"show"}}); err != nil {
		t.Fatal(err)
	}
	nav, _ = s.GetFile(site.ID, "data/nav")
	if l, _ := nav.Fields["links"].([]any); len(l) != 3 || nav.Fields["show"] != nil {
		t.Fatalf("nav = %+v", nav.Fields)
	}
}

func TestSingleFileSectionFromConfig(t *testing.T) {
	srv, url := seedFiles(t, map[string]string{
		"pressroom.yml":      "version: 1\ncollections:\n  - name: posts\n    path: content/posts\n    fields: [{name: title, type: string}]\nfiles:\n  - name: params\n    label: Params\n    path: hugo.toml\n    section: params\n  - name: about\n    path: content/about.md\n",
		"hugo.toml":          "title = 'x'\n\n[params]\n  author = 'Sid'\n",
		"content/posts/a.md": "---\ntitle: A\n---\n",
	})
	s, site := siteOn(t, url)
	ctx := context.Background()
	f, err := s.GetFile(site.ID, "params")
	if err != nil || f.Fields["author"] != "Sid" {
		t.Fatalf("params = %+v, %v", f, err)
	}
	r, err := s.SaveFile(
		ctx,
		site.ID,
		FileEdit{Name: "params", Base: f.Base, Fields: map[string]any{"author": "Sam"}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Publish(ctx, site.ID, r.Draft, PublishOptions{}); err != nil {
		t.Fatal(err)
	}
	if got := onServer(t, srv, "main", "hugo.toml"); got != "title = 'x'\n\n[params]\n  author = 'Sam'\n" {
		t.Fatalf("hugo.toml = %q", got)
	}
	// A page the site doesn't have yet is created by its first save.
	about, err := s.GetFile(site.ID, "about")
	if err != nil || about.Exists {
		t.Fatalf("about = %+v, %v", about, err)
	}
	body := "Hi.\n"
	if _, err := s.SaveFile(ctx, site.ID, FileEdit{Name: "about", Base: about.Base, Fields: map[string]any{"title": "About"}, Body: &body}); err != nil {
		t.Fatal(err)
	}
	about, _ = s.GetFile(site.ID, "about")
	if !about.Exists || about.Body != body || about.Fields["title"] != "About" {
		t.Fatalf("about = %+v", about)
	}
}

func siteOn(t *testing.T, url string) (*Service, SiteSummary) {
	t.Helper()
	s := newService(t, t.TempDir())
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatalf("AddSite: %v", err)
	}
	return s, site
}

func TestCollectionsEditorKeepsDecapFiles(t *testing.T) {
	_, url := seedFiles(t, map[string]string{
		"admin/config.yml":   "collections:\n  - name: posts\n    folder: content/posts\n    fields: [{name: title, widget: string}]\n  - name: pages\n    files:\n      - {name: about, label: About us, file: content/about.md, fields: [{name: title, widget: string}]}\n",
		"content/posts/a.md": "---\ntitle: A\n---\n",
		"content/about.md":   "---\ntitle: About\n---\nHi.\n",
	})
	s, site := siteOn(t, url)
	sc, err := s.GetSchema(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.SaveCollections(
		context.Background(),
		site.ID,
		CollectionsEdit{Seen: sc.Collections, Collections: edits(sc.Collections)},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Files) != 1 || got.Files[0].Name != "pages/about" ||
		got.Files[0].Label != "About us" {
		t.Fatalf("files = %+v", got.Files)
	}
}

func TestSharedPathDraftIsNamedByItsFile(t *testing.T) {
	_, url := seedFiles(t, map[string]string{
		"pressroom.yml": "version: 1\ncollections:\n  - name: posts\n    path: posts\n    fields: [{name: title, type: string}]\nfiles:\n  - {name: site, label: Site, path: hugo.toml}\n  - {name: params, label: Params, path: hugo.toml, section: params}\n",
		"hugo.toml":     "title = 'x'\n\n[params]\n  author = 'Sid'\n",
		"posts/a.md":    "---\ntitle: A\n---\n",
	})
	s, site := siteOn(t, url)
	f, _ := s.GetFile(site.ID, "params")
	if _, err := s.SaveFile(context.Background(), site.ID, FileEdit{Name: "params", Base: f.Base, Fields: map[string]any{"author": "Sam"}}); err != nil {
		t.Fatal(err)
	}
	ds, _ := s.ListDrafts(site.ID)
	if len(ds) != 1 || ds[0].File != "params" || ds[0].Title != "Params" {
		t.Fatalf("drafts = %+v", ds)
	}
	whole, _ := s.GetFile(site.ID, "site")
	if whole.Source != "draft" || len(whole.Notes) == 0 {
		t.Fatalf("site = %+v", whole)
	}
}
