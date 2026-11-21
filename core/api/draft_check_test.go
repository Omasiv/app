package api

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/internal/testgit"
	"github.com/webxsid/pressroom/core/secrets"
)

const draftCheckConfig = `version: 1
collections:
  - name: posts
    path: content/posts
    url: /posts/{slug}/
    fields:
      - {name: title, type: string}
      - {name: description, type: text}
      - {name: series, type: relation, to: series}
      - {name: body, type: markdown}
  - name: series
    path: content/series
    fields: [{name: title, type: string}]
`

func draftCheckSite(t *testing.T) (*Service, SiteSummary) {
	t.Helper()
	_, s, site := draftCheckServer(t)
	return s, site
}

// draftCheckServer is draftCheckSite that also hands back the git server.
func draftCheckServer(t *testing.T) (*testgit.Server, *Service, SiteSummary) {
	t.Helper()
	srv, url := seedFiles(t, map[string]string{
		"pressroom.yml":        draftCheckConfig,
		"content/posts/a.md":   "---\ntitle: Alpha\ndescription: Fine\n---\nBody\n",
		"content/posts/b.md":   "---\ntitle: Beta\n---\nA [broken](/posts/gone/) link in an entry nobody is publishing.\n",
		"content/series/go.md": "---\ntitle: Go\n---\n",
	})
	s, err := New(t.TempDir(), secrets.NewMemory(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	return srv, s, site
}

func saveDraftOf(
	t *testing.T,
	s *Service,
	siteID, path string,
	fields map[string]any,
	body string,
) DraftRef {
	t.Helper()
	e := open(t, s, siteID, "posts", path)
	return save(
		t,
		s,
		siteID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: fields, Body: &body},
	).Draft
}

func TestCheckDraftFindsWhatIsWrongInTheChangedEntry(t *testing.T) {
	s, site := draftCheckSite(t)
	d := saveDraftOf(t, s, site.ID, "content/posts/a.md",
		map[string]any{"description": "", "series": "content/series/gone.md"},
		"See [setup](/posts/b/#nope), [gone](/posts/missing/) and [fine](/posts/b/).\n")
	got, err := s.CheckDraft(context.Background(), site.ID, d)
	if err != nil {
		t.Fatal(err)
	}
	byCheck := map[string][]DraftIssue{}
	for _, i := range got.Issues {
		if i.Ref.Path != "content/posts/a.md" || i.Title != "Alpha" {
			t.Errorf("an issue outside the draft: %+v", i)
		}
		byCheck[i.Check] = append(byCheck[i.Check], i)
	}
	links := byCheck["link"]
	if len(links) != 2 || links[0].URL != "/posts/b/#nope" || links[0].Line != 1 ||
		links[0].Detail != "Heading #nope not found" ||
		links[1].URL != "/posts/missing/" ||
		links[1].Detail != "Entry not found" {
		t.Errorf("links = %+v", links)
	}
	if d := byCheck["description"]; len(d) != 1 || d[0].Detail != "No description" {
		t.Errorf("description = %+v", d)
	}
	if r := byCheck["relation"]; len(r) != 1 ||
		!strings.Contains(r[0].Detail, "content/series/gone.md not found") {
		t.Errorf("relation = %+v", r)
	}
	if got.Entries != 1 {
		t.Errorf("entries = %d", got.Entries)
	}
}

func TestCheckDraftIsCleanWhenNothingIsWrong(t *testing.T) {
	s, site := draftCheckSite(t)
	d := saveDraftOf(
		t,
		s,
		site.ID,
		"content/posts/a.md",
		map[string]any{"series": "content/series/go.md"},
		"All [good](/posts/b/).\n",
	)
	got, err := s.CheckDraft(context.Background(), site.ID, d)
	if err != nil || got.Issues == nil || len(got.Issues) != 0 || got.Entries != 1 {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestCheckDraftLongDescription(t *testing.T) {
	s, site := draftCheckSite(t)
	d := saveDraftOf(
		t,
		s,
		site.ID,
		"content/posts/a.md",
		map[string]any{"description": strings.Repeat("word ", 40)},
		"Body\n",
	)
	got, _ := s.CheckDraft(context.Background(), site.ID, d)
	if len(got.Issues) != 1 || got.Issues[0].Check != "description" ||
		!strings.Contains(got.Issues[0].Detail, "160") {
		t.Errorf("%+v", got.Issues)
	}
}

func TestCheckDraftLinkToAnEntryThatDoesNotExistYet(t *testing.T) {
	// Nothing at that address in the draft's tree, so it is reported.
	s, site := draftCheckSite(t)
	body := "Next: [fresh](/posts/fresh/).\n"
	d := saveDraftOf(t, s, site.ID, "content/posts/a.md", nil, body)
	got, _ := s.CheckDraft(context.Background(), site.ID, d)
	if len(got.Issues) != 1 || got.Issues[0].URL != "/posts/fresh/" {
		t.Fatalf("before the new entry exists: %+v", got.Issues)
	}
}

func TestCheckDraftUsesCachedExternalResults(t *testing.T) {
	s, site := draftCheckSite(t)
	if err := openLinkStore(s.dataDir, site.ID).Put("https://dead.test/x", linkResult{Status: "broken", Detail: "404", Checked: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := openLinkStore(s.dataDir, site.ID).Put("https://fine.test/", linkResult{Status: "ok", Checked: time.Now()}); err != nil {
		t.Fatal(err)
	}
	d := saveDraftOf(
		t,
		s,
		site.ID,
		"content/posts/a.md",
		nil,
		"[a](https://dead.test/x) [b](https://fine.test/) [c](https://never-checked.test/)\n",
	)
	got, _ := s.CheckDraft(context.Background(), site.ID, d)
	if len(got.Issues) != 1 || got.Issues[0].URL != "https://dead.test/x" ||
		got.Issues[0].Detail != "404" {
		t.Fatalf("%+v", got.Issues)
	}
	if err := s.IgnoreLink(site.ID, "https://dead.test/x", true); err != nil {
		t.Fatal(err)
	}
	got, _ = s.CheckDraft(context.Background(), site.ID, d)
	if len(got.Issues) != 0 {
		t.Errorf("an ignored link was reported: %+v", got.Issues)
	}
}

func TestCheckDraftErrors(t *testing.T) {
	s, site := draftCheckSite(t)
	d := saveDraftOf(t, s, site.ID, "content/posts/a.md", nil, "x\n")
	if _, err := s.CheckDraft(context.Background(), "nope", d); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown site: %v", err)
	}
	gone := d
	gone.Name = "posts/never"
	if _, err := s.CheckDraft(context.Background(), site.ID, gone); !errors.Is(err, ErrConflict) {
		t.Errorf("a draft that is gone is a stale conflict: %v", err)
	}
}
