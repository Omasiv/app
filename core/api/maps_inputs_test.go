package api

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/maps"
)

const mapConfig = `version: 1
collections:
  - name: posts
    path: content/posts
    fields:
      - {name: title, type: string}
      - {name: tags, type: list}
      - {name: series, type: relation, to: series}
  - name: series
    path: content/series
    fields: [{name: title, type: string}]
  - name: pages
    path: content/pages
    fields: [{name: title, type: string}]
`

// mapSiteFiles is a fresh site: two posts, one series and one page.
func mapSiteFiles() map[string]string {
	return map[string]string{
		"pressroom.yml": mapConfig,
		"content/posts/hello.md": "---\ntitle: Hello\ntags: [Go, notes]\nseries: content/series/go.md\n---\n\n" +
			"See [the series](../series/go.md) and [about](../pages/about.md).\n" +
			"Read [the post](https://ext.test/a).\n",
		"content/posts/other.md": "---\ntitle: Other\n---\n\nBack to [hello](hello.md).\n",
		"content/series/go.md":   "---\ntitle: Go series\n---\n\nSeries.\n",
		"content/pages/about.md": "---\ntitle: About\n---\n\nAbout.\n",
	}
}

// addMapSite seeds a remote with files and adds it to s as a site.
func addMapSite(t *testing.T, s *Service, files map[string]string) SiteSummary {
	t.Helper()
	_, url := seedFiles(t, files)
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatalf("AddSite: %v", err)
	}
	return site
}

func TestMapInputsEntryLinksAndTags(t *testing.T) {
	s := newService(t, t.TempDir())
	site := addMapSite(t, s, mapSiteFiles())
	scope := maps.Scope{
		Sites: []maps.SiteScope{{SiteID: site.ID, Collections: []string{"posts", "series"}}},
	}

	in, titles, warnings, err := s.mapInputs(scope)
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %v", warnings)
	}
	byPath := map[string]maps.EntryInput{}
	for _, e := range in.Entries {
		byPath[e.Path] = e
	}
	if len(in.Entries) != 3 || len(byPath) != 3 {
		t.Fatalf("entries = %+v, want posts/hello, posts/other and series/go", in.Entries)
	}
	pageKey := maps.EntryKey(site.ID, "content/series/go.md")
	aboutKey := maps.EntryKey(site.ID, "content/pages/about.md")
	hello := byPath["content/posts/hello.md"]
	if hello.SiteID != site.ID || hello.Collection != "posts" || hello.Title != "Hello" {
		t.Errorf("hello = %+v", hello)
	}
	if !reflect.DeepEqual(hello.Tags, []string{"Go", "notes"}) {
		t.Errorf("hello tags = %v", hello.Tags)
	}
	if !reflect.DeepEqual(hello.Links, []string{pageKey, aboutKey}) {
		t.Errorf("hello links = %v", hello.Links)
	}
	if !reflect.DeepEqual(hello.External, []string{"https://ext.test/a"}) {
		t.Errorf("hello external = %v", hello.External)
	}
	if !reflect.DeepEqual(hello.Relations, []string{pageKey}) {
		t.Errorf("hello relations = %v", hello.Relations)
	}
	other := byPath["content/posts/other.md"]
	if other.Collection != "posts" || len(other.Tags) != 0 || len(other.Relations) != 0 ||
		!reflect.DeepEqual(
			other.Links,
			[]string{maps.EntryKey(site.ID, "content/posts/hello.md")},
		) {
		t.Errorf("other = %+v", other)
	}
	series := byPath["content/series/go.md"]
	if series.Collection != "series" || series.Title != "Go series" || len(series.Links) != 0 {
		t.Errorf("series = %+v", series)
	}
	// Titles cover the in-scope entries only: the page collection is not scanned.
	wantTitles := maps.Titles{
		maps.EntryKey(site.ID, "content/posts/hello.md"): "Hello",
		maps.EntryKey(site.ID, "content/posts/other.md"): "Other",
		maps.EntryKey(site.ID, "content/series/go.md"):   "Go series",
	}
	if !reflect.DeepEqual(titles, wantTitles) {
		t.Errorf("titles = %v, want %v", titles, wantTitles)
	}
}

func TestMapInputsNoteRelativeLink(t *testing.T) {
	s, _ := noteService(t)
	b, err := s.CreateNote(NoteCreate{Title: "Beta", Body: "Beta body", Tags: []string{"Reading"}})
	if err != nil {
		t.Fatal(err)
	}
	body := fmt.Sprintf(
		"See [b](%s.md), [b2](./%s.md) and [b3](../notes/%s.md#top).\n\n"+
			"Missing [m](0123456789abcdef0123456789abcdef.md).\n\n"+
			"Web: https://example.com/page and [site](https://example.org/x).\n",
		b.ID, b.ID, b.ID,
	)
	a, err := s.CreateNote(NoteCreate{Title: "Alpha", Body: body, Tags: []string{"Work"}})
	if err != nil {
		t.Fatal(err)
	}

	in, titles, warnings, err := s.mapInputs(maps.Scope{Library: maps.LibraryScope{Notes: true}})
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %v", warnings)
	}
	byID := map[string]maps.NoteInput{}
	for _, n := range in.Notes {
		byID[n.ID] = n
	}
	alpha := byID[a.ID]
	if len(in.Notes) != 2 || alpha.Title != "Alpha" ||
		!reflect.DeepEqual(alpha.Tags, []string{"Work"}) {
		t.Fatalf("notes = %+v", in.Notes)
	}
	if !reflect.DeepEqual(alpha.Links, []string{b.ID}) {
		t.Errorf(
			"alpha links = %v, want [%s] (missing and repeated targets dropped)",
			alpha.Links,
			b.ID,
		)
	}
	wantURLs := []string{"https://example.com/page", "https://example.org/x"}
	if !reflect.DeepEqual(alpha.URLs, wantURLs) {
		t.Errorf("alpha urls = %v, want %v", alpha.URLs, wantURLs)
	}
	beta := byID[b.ID]
	if beta.Title != "Beta" || len(beta.Links) != 0 || len(beta.URLs) != 0 ||
		!reflect.DeepEqual(beta.Tags, []string{"Reading"}) {
		t.Errorf("beta = %+v", beta)
	}
	wantTitles := maps.Titles{maps.NoteKey(a.ID): "Alpha", maps.NoteKey(b.ID): "Beta"}
	if !reflect.DeepEqual(titles, wantTitles) {
		t.Errorf("titles = %v, want %v", titles, wantTitles)
	}
}

func TestMapInputsRemovedSiteWarns(t *testing.T) {
	s := newService(t, t.TempDir())
	kept := addMapSite(t, s, mapSiteFiles())
	gone := addMapSite(t, s, mapSiteFiles())
	if err := s.RemoveSite(gone.ID); err != nil {
		t.Fatal(err)
	}
	scope := maps.Scope{Sites: []maps.SiteScope{
		{SiteID: kept.ID},
		{SiteID: gone.ID},
		{SiteID: "no-such-site"},
	}}

	in, _, warnings, err := s.mapInputs(scope)
	if err != nil {
		t.Fatalf("a missing site is not an error: %v", err)
	}
	// Empty Collections selects every collection: 2 posts, 1 series, 1 page.
	if len(in.Entries) != 4 {
		t.Fatalf("entries = %d, want the 4 of the kept site", len(in.Entries))
	}
	for _, e := range in.Entries {
		if e.SiteID != kept.ID {
			t.Errorf("entry from another site: %+v", e)
		}
	}
	if len(warnings) != 2 {
		t.Fatalf("warnings = %v, want one per missing site", warnings)
	}
	for _, id := range []string{gone.ID, "no-such-site"} {
		found := false
		for _, w := range warnings {
			if strings.Contains(w, id) {
				found = true
			}
		}
		if !found {
			t.Errorf("no warning names %s: %v", id, warnings)
		}
	}
}

func TestMapInputsSavedItems(t *testing.T) {
	srv := web(t)
	s, _ := libService(t, srv)
	saved, err := s.SaveItem(context.Background(), SaveItemInput{URL: srv.URL + "/article"})
	if err != nil {
		t.Fatal(err)
	}

	in, titles, warnings, err := s.mapInputs(maps.Scope{Library: maps.LibraryScope{Saved: true}})
	if err != nil || len(warnings) != 0 {
		t.Fatalf("mapInputs = %v, %v", warnings, err)
	}
	want := []maps.SavedInput{{ID: saved.ID, Title: "Fixture Article", URL: srv.URL + "/article"}}
	if !reflect.DeepEqual(in.Saved, want) || len(in.Saved[0].Tags) != 0 {
		t.Errorf("saved = %+v, want %+v", in.Saved, want)
	}
	if len(in.Notes) != 0 || len(in.Entries) != 0 {
		t.Errorf("unrequested inputs: notes %d, entries %d", len(in.Notes), len(in.Entries))
	}
	if titles[maps.SavedKey(saved.ID)] != "Fixture Article" || len(titles) != 1 {
		t.Errorf("titles = %v", titles)
	}

	off, _, _, err := s.mapInputs(maps.Scope{})
	if err != nil || len(off.Saved) != 0 {
		t.Errorf("saved items without the scope: %+v, %v", off.Saved, err)
	}
}

func TestMapInputsNoLibrary(t *testing.T) {
	s := newService(t, t.TempDir())
	_, _, _, err := s.mapInputs(maps.Scope{Library: maps.LibraryScope{Notes: true}})
	if !errors.Is(err, ErrNoLibrary) {
		t.Errorf("err = %v, want ErrNoLibrary", err)
	}
}

func TestMapInputsMakesNoNetworkCalls(t *testing.T) {
	srv, _ := seedFiles(t, mapSiteFiles())
	s := newService(t, t.TempDir())
	site := addMapSite(t, s, mapSiteFiles())
	if _, err := s.CreateLibrary(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateNote(NoteCreate{Title: "Offline", Body: "Body"}); err != nil {
		t.Fatal(err)
	}
	before := srv.Requests()
	scope := maps.Scope{
		Sites:   []maps.SiteScope{{SiteID: site.ID}},
		Library: maps.LibraryScope{Notes: true},
	}
	in, _, warnings, err := s.mapInputs(scope)
	if err != nil || len(warnings) != 0 || len(in.Entries) != 4 || len(in.Notes) != 1 {
		t.Fatalf(
			"mapInputs = %d entries, %d notes, %v, %v",
			len(in.Entries),
			len(in.Notes),
			warnings,
			err,
		)
	}
	if n := srv.Requests() - before; n != 0 {
		t.Fatalf("%d network requests while gathering map inputs", n)
	}
}
