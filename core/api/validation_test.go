package api

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/secrets"
)

const validationConfig = `version: 1
collections:
  - name: posts
    path: content/posts
    fields:
      - {name: title, label: Title, type: string, required: true, max: 20}
      - {name: slug, label: Slug, type: string, pattern: "[a-z0-9-]+", unique: true}
      - {name: summary, label: Summary, type: text, max: 250}
      - {name: body, type: markdown}
  - name: notes
    path: content/notes
    fields: [{name: title, type: string}]
`

func validationSite(t *testing.T, extra map[string]string) (*Service, SiteSummary) {
	t.Helper()
	files := map[string]string{
		"pressroom.yml":      validationConfig,
		"content/posts/a.md": "---\ntitle: Alpha\nslug: alpha\n---\nA\n",
		"content/posts/b.md": "---\ntitle: Beta\nslug: beta\n---\nB\n",
		"content/notes/n.md": "---\ntitle: A note\n---\nN\n",
	}
	for k, v := range extra {
		files[k] = v
	}
	_, url := seedFiles(t, files)
	s := newServiceWith(t, t.TempDir(), secrets.NewMemory())
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	return s, site
}

func messages(is []FieldIssue) map[string]string {
	out := map[string]string{}
	for _, i := range is {
		out[i.Field+":"+i.Rule] = i.Message
	}
	return out
}

func TestValidateEntryChecksTheEntryAsItWouldBeAfterTheEdit(t *testing.T) {
	s, site := validationSite(t, nil)
	e := open(t, s, site.ID, "posts", "content/posts/a.md")
	got, err := s.ValidateEntry(
		site.ID,
		EntryEdit{
			Ref:    e.Ref,
			Base:   e.Base,
			Fields: map[string]any{"title": "", "slug": "Bad Slug"},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	m := messages(got)
	if m["title:required"] != "Title is required" ||
		!strings.Contains(m["slug:pattern"], "Slug doesn't match") ||
		len(m) != 2 {
		t.Fatalf("issues = %+v", got)
	}
	// An edit that leaves the rest alone keeps what is already fine.
	got, _ = s.ValidateEntry(
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Alpha 2"}},
	)
	if len(got) != 0 {
		t.Fatalf("a good edit: %+v", got)
	}
	// Nothing was saved.
	if ds, _ := s.ListDrafts(site.ID); len(ds) != 0 {
		t.Errorf("drafts = %+v", ds)
	}
	if got == nil {
		t.Error("issues must not be null")
	}
}

func TestValidateEntryUniqueSeesOtherEntriesAndDrafts(t *testing.T) {
	s, site := validationSite(t, nil)
	b := open(t, s, site.ID, "posts", "content/posts/b.md")
	got, _ := s.ValidateEntry(
		site.ID,
		EntryEdit{Ref: b.Ref, Base: b.Base, Fields: map[string]any{"slug": "alpha"}},
	)
	if m := messages(got); m["slug:unique"] != "Slug is already used by content/posts/a.md" {
		t.Fatalf("a published clash: %+v", got)
	}
	// A new entry that only exists in a draft counts too.
	save(
		t,
		s,
		site.ID,
		EntryEdit{
			Ref:    EntryRef{Collection: "posts"},
			New:    true,
			Slug:   "fresh",
			Fields: map[string]any{"title": "Fresh", "slug": "fresh-slug"},
		},
	)
	got, _ = s.ValidateEntry(
		site.ID,
		EntryEdit{Ref: b.Ref, Base: b.Base, Fields: map[string]any{"slug": "fresh-slug"}},
	)
	if m := messages(got); !strings.Contains(m["slug:unique"], "fresh") {
		t.Fatalf("a draft-only clash: %+v", got)
	}
	// The entry is not a duplicate of itself.
	got, _ = s.ValidateEntry(
		site.ID,
		EntryEdit{Ref: b.Ref, Base: b.Base, Fields: map[string]any{"slug": "beta"}},
	)
	if len(got) != 0 {
		t.Fatalf("itself: %+v", got)
	}
}

func TestValidateEntryForANewEntry(t *testing.T) {
	s, site := validationSite(t, nil)
	got, err := s.ValidateEntry(
		site.ID,
		EntryEdit{
			Ref:    EntryRef{Collection: "posts"},
			New:    true,
			Slug:   "x",
			Fields: map[string]any{"slug": "alpha"},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	m := messages(got)
	if m["title:required"] == "" || m["slug:unique"] == "" {
		t.Fatalf("issues = %+v", got)
	}
}

func TestValidateEntryErrors(t *testing.T) {
	s, site := validationSite(t, nil)
	if _, err := s.ValidateEntry(site.ID, EntryEdit{Ref: EntryRef{Collection: "nope", Path: "x.md"}}); !errors.Is(
		err,
		ErrNotFound,
	) {
		t.Errorf("unknown collection: %v", err)
	}
	if _, err := s.ValidateEntry("nope", EntryEdit{}); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown site: %v", err)
	}
	if _, err := s.ValidateEntry(site.ID, EntryEdit{Ref: EntryRef{Collection: "posts", Path: "../x.md"}}); err == nil {
		t.Error("a path outside the collection")
	}
}

func TestHealthReportsValidationIssuesFromTheFiles(t *testing.T) {
	long := strings.Repeat("word ", 60) // 300 characters: more than the list summaries keep
	s, site := validationSite(t, map[string]string{
		"content/posts/c.md": "---\nslug: alpha\nsummary: " + long + "\n---\nC\n",                 // no title, a clash, a long summary
		"content/posts/d.md": "---\ntitle: A title that is much too long\nslug: Not Ok\n---\nD\n", // too long, bad slug
	})
	rep, err := s.CheckHealth(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	byPath := map[string][]string{}
	for _, i := range rep.Issues {
		if i.Check == "validation" {
			if i.Ref == nil || i.Title == "" {
				t.Fatalf("issue = %+v", i)
			}
			byPath[i.Ref.Path] = append(byPath[i.Ref.Path], i.Detail)
		}
	}
	if len(byPath["content/posts/a.md"]) != 1 ||
		!strings.Contains(byPath["content/posts/a.md"][0], "already used by") {
		t.Errorf("a clash is reported on both entries: %+v", byPath)
	}
	c := strings.Join(byPath["content/posts/c.md"], "|")
	for _, want := range []string{"Title is required", "Summary is 299 characters; at most 250", "Slug is already used by"} {
		if !strings.Contains(c, want) {
			t.Errorf("c.md lacks %q: %s", want, c)
		}
	}
	d := strings.Join(byPath["content/posts/d.md"], "|")
	if !strings.Contains(d, "Title is 29 characters; at most 20") ||
		!strings.Contains(d, "Slug doesn't match") {
		t.Errorf("d.md: %s", d)
	}
	if len(byPath["content/posts/b.md"]) != 0 || len(byPath["content/notes/n.md"]) != 0 {
		t.Errorf("clean entries were reported: %+v", byPath)
	}
}

func TestCheckDraftReportsValidationOnlyForTheChangedEntries(t *testing.T) {
	s, site := validationSite(
		t,
		map[string]string{"content/posts/c.md": "---\nslug: gamma\n---\nC\n"},
	) // c has no title already
	e := open(t, s, site.ID, "posts", "content/posts/a.md")
	d := save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "", "slug": "beta"}},
	).Draft
	got, err := s.CheckDraft(context.Background(), site.ID, d)
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	for _, i := range got.Issues {
		if i.Check != "validation" {
			continue
		}
		if i.Ref.Path != "content/posts/a.md" {
			t.Errorf("another entry's issue: %+v", i)
		}
		found = append(found, i.Detail)
	}
	joined := strings.Join(found, "|")
	if !strings.Contains(joined, "Title is required") ||
		!strings.Contains(joined, "Slug is already used by content/posts/b.md") {
		t.Errorf("validation = %s", joined)
	}
}

func TestTestPattern(t *testing.T) {
	for _, c := range []struct {
		pattern, sample string
		valid, matches  bool
	}{
		{"[a-z]+", "abc", true, true},
		{"[a-z]+", "abc1", true, false}, // the whole value, as the rule treats it
		{`^\d{4}$`, "2026", true, true},
		{"[a-z]+", "", true, false},
		{"[a-", "x", false, false},
		{"(?<=a)b", "ab", false, false}, // not RE2
	} {
		got := TestPattern(c.pattern, c.sample)
		if got.Valid != c.valid || got.Matches != c.matches || (!c.valid && got.Error == "") ||
			(c.valid && got.Error != "") {
			t.Errorf("TestPattern(%q, %q) = %+v", c.pattern, c.sample, got)
		}
	}
}

// A markdown field named "body" is the file body: a required one is satisfied
// by the text under the front matter, and missing only when that is empty.
func TestValidationValuesCountTheFileBody(t *testing.T) {
	with, err := validationValues([]byte("---\ntitle: A\n---\nHello\n"))
	if err != nil || with["body"] != "Hello\n" {
		t.Fatalf("with body = %v, %v", with, err)
	}
	without, err := validationValues([]byte("---\ntitle: A\n---\n"))
	if err != nil || without["body"] != "" || without["title"] != "A" {
		t.Fatalf("without body = %v, %v", without, err)
	}
}
