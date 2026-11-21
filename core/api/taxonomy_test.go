package api

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestTaxonomyCountsAndMerge(t *testing.T) {
	s, site, _, read := mediaSite(t, repoMediaYAML, map[string]string{
		helloPath: "---\ntitle: Hello\n# keep me\ntags: [Go, Go, go, other]\n---\nHello.\n",
	})
	got, err := s.ListTerms(site.ID, "posts", "tags")
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, term := range got.Terms {
		counts[term.Value] = term.Count
	}
	for _, value := range []string{"Go", "go", "other"} {
		if counts[value] != 1 {
			t.Fatalf("counts = %+v", counts)
		}
	}
	ctx := context.Background()
	d, err := s.MergeTerms(
		ctx,
		site.ID,
		TermEdit{
			Collection: "posts",
			Field:      "tags",
			Base:       got.Rev,
			Sources:    []string{"Go"},
			Target:     "go",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	entry := open(t, s, site.ID, "posts", helloPath)
	if !reflect.DeepEqual(entry.Fields["tags"], []any{"go", "other"}) {
		t.Fatalf("tags = %#v", entry.Fields["tags"])
	}
	if _, err := s.Publish(ctx, site.ID, d, PublishOptions{}); err != nil {
		t.Fatal(err)
	}
	if want := "---\ntitle: Hello\n# keep me\ntags: [go, other]\n---\nHello.\n"; read(
		"main",
		helloPath,
	) != want {
		t.Fatalf("published = %q", read("main", helloPath))
	}
}

func TestTaxonomyDraftIsAtomic(t *testing.T) {
	const second = "content/posts/hugo.md"
	const firstData = "---\ntitle: Hello\ntags: [old, untouched]\n---\nFirst body.\n"
	const secondData = "+++\ntitle = \"Hugo\"\n# Keep TOML comment\ntags = \"old\"\n+++\nSecond body.\n"
	s, site, _, read := mediaSite(
		t,
		repoMediaYAML,
		map[string]string{helloPath: firstData, second: secondData},
	)
	ctx := context.Background()
	terms, err := s.ListTerms(site.ID, "posts", "tags")
	if err != nil {
		t.Fatal(err)
	}
	edit := TermEdit{
		Collection: "posts",
		Field:      "tags",
		Base:       terms.Rev,
		Sources:    []string{"old"},
		Target:     "new",
	}
	entry := open(t, s, site.ID, "posts", helloPath)
	body := "A pending edit."
	pending := save(t, s, site.ID, EntryEdit{Ref: entry.Ref, Base: entry.Base, Body: &body})
	if _, err := s.RenameTerm(ctx, site.ID, edit); !errors.Is(err, ErrConflict) {
		t.Fatalf("overlapping edit = %v", err)
	}
	if ds, err := s.ListDrafts(site.ID); err != nil || len(ds) != 1 ||
		ds[0].Draft.Name != pending.Draft.Name {
		t.Fatalf("unexpected drafts after conflict: %+v, %v", ds, err)
	}
	if err := s.DiscardDraft(ctx, site.ID, pending.Draft); err != nil {
		t.Fatal(err)
	}
	draft, err := s.RenameTerm(ctx, site.ID, edit)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.RestartDraft(ctx, site.ID, draft, terms.Rev); err == nil {
		t.Fatal("single-entry restart accepted a bulk draft")
	}
	if err := s.ResolveDraft(ctx, site.ID, draft.Name, "mine"); err == nil {
		t.Fatal("single-entry keep-mine accepted a bulk draft")
	}
	changes, err := s.GetDraftChanges(ctx, site.ID, draft)
	if err != nil || len(changes.Files) != 2 {
		t.Fatalf("expected two files in one draft, got %+v, %v", changes, err)
	}
	if read("main", helloPath) != firstData || read("main", second) != secondData {
		t.Fatal("save changed published files")
	}
	if err := s.DiscardDraft(ctx, site.ID, draft); err != nil {
		t.Fatal(err)
	}
	if ds, err := s.ListDrafts(site.ID); err != nil || len(ds) != 0 {
		t.Fatalf("drafts after bulk discard = %+v, %v", ds, err)
	}
	draft, err = s.RenameTerm(ctx, site.ID, edit)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Publish(ctx, site.ID, draft, PublishOptions{}); err != nil {
		t.Fatal(err)
	}
	if read("main", second) != strings.Replace(secondData, "tags = \"old\"", "tags = \"new\"", 1) {
		t.Fatalf("TOML patch = %q", read("main", second))
	}
	if _, err := s.RenameTerm(ctx, site.ID, edit); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale edit = %v", err)
	}
}

func TestTaxonomyRefusesReadOnlyJSON(t *testing.T) {
	const name = "content/posts/data.md"
	const data = "{\n  \"title\": \"JSON\",\n  \"tags\": [\"old\"]\n}\nBody.\n"
	s, site, _, read := mediaSite(t, repoMediaYAML, map[string]string{name: data})
	list, err := s.ListTerms(site.ID, "posts", "tags")
	if err != nil {
		t.Fatal(err)
	}
	edit := TermEdit{
		Collection: "posts",
		Field:      "tags",
		Base:       list.Rev,
		Sources:    []string{"old"},
		Target:     "new",
	}
	if _, err := s.RenameTerm(context.Background(), site.ID, edit); !errors.Is(err, ErrReadOnly) {
		t.Fatalf("JSON edit = %v", err)
	}
	if drafts, err := s.ListDrafts(site.ID); err != nil || len(drafts) != 0 ||
		read("main", name) != data {
		t.Fatalf("JSON edit changed state: %+v, %v", drafts, err)
	}
}

func TestTaxonomyRefusesCommentLoss(t *testing.T) {
	const name = "content/posts/hugo.md"
	const data = "+++\ntitle = 'Hugo'\ntags = [\n  'old',\n  'unrelated', # Keep this comment\n]\n+++\nBody.\n"
	s, site, _, read := mediaSite(t, repoMediaYAML, map[string]string{name: data})
	list, err := s.ListTerms(site.ID, "posts", "tags")
	if err != nil {
		t.Fatal(err)
	}
	edit := TermEdit{
		Collection: "posts",
		Field:      "tags",
		Base:       list.Rev,
		Sources:    []string{"old"},
		Target:     "new",
	}
	if _, err := s.RenameTerm(context.Background(), site.ID, edit); err == nil {
		t.Fatal("rename would remove a comment")
	}
	if drafts, err := s.ListDrafts(site.ID); err != nil || len(drafts) != 0 ||
		read("main", name) != data {
		t.Fatalf("unsafe edit changed state: %+v, %v", drafts, err)
	}
}
