package content

import (
	"context"
	"errors"
	"testing"

	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
)

// publishFixture is a site whose one published entry is clean, and a draft whose new entry breaks the title rule.
func publishFixture(t *testing.T) (*site.Site, Snapshot, schema.Schema) {
	t.Helper()
	s := validateSite(t, map[string]string{
		"omasiv.yml":             validateConfig,
		"content/posts/hello.md": "---\ntitle: Hello\nslug: hello\n---\nText.\n",
	})
	if _, err := s.Save("posts/new", []repo.Change{{Path: "content/posts/new.md", Content: []byte("---\nslug: new-post\n---\nText.\n")}}, validateAuthor); err != nil {
		t.Fatal(err)
	}
	snap, err := Current(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.Load(snap.Main)
	if err != nil {
		t.Fatal(err)
	}
	return s, snap, sch
}

func TestPublishRefusesADraftThatBreaksARuleAndPushesNothing(t *testing.T) {
	ctx := context.Background()
	s, snap, sch := publishFixture(t)
	before, _, err := s.Published()
	if err != nil {
		t.Fatal(err)
	}

	_, err = Publish(ctx, s, snap, sch, "posts/new", site.PublishOptions{Author: validateAuthor})
	var re *RulesError
	if !errors.As(err, &re) {
		t.Fatalf("publish: err = %v, want a *RulesError", err)
	}
	if re.Draft != "posts/new" || len(re.Entries) != 1 || re.Entries[0].Ref.Path != "content/posts/new.md" ||
		len(re.Entries[0].Issues) != 1 || re.Entries[0].Issues[0].Rule != "required" {
		t.Fatalf("RulesError = %+v", re)
	}
	after, _, err := s.Published()
	if err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatal("a refused publish moved the publish branch")
	}
}

func TestPublishLandsOnceTheDraftFollowsTheRules(t *testing.T) {
	ctx := context.Background()
	s, _, _ := publishFixture(t)
	if _, err := s.Save("posts/new", []repo.Change{{Path: "content/posts/new.md", Content: []byte("---\ntitle: New post\nslug: new-post\n---\nText.\n")}}, validateAuthor); err != nil {
		t.Fatal(err)
	}
	snap, err := Current(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.Load(snap.Main)
	if err != nil {
		t.Fatal(err)
	}
	hash, err := Publish(ctx, s, snap, sch, "posts/new", site.PublishOptions{Author: validateAuthor})
	if err != nil {
		t.Fatalf("publish of a valid draft: %v", err)
	}
	if hash.IsZero() {
		t.Fatal("publish returned no commit")
	}
}

func TestPathsResolvedToThePublishBranchAreNotChecked(t *testing.T) {
	_, snap, sch := publishFixture(t)
	v, ok := func() (site.View, bool) {
		for _, d := range snap.Drafts {
			if d.Name == "posts/new" {
				return d, true
			}
		}
		return site.View{}, false
	}()
	if !ok {
		t.Fatal("the draft is missing from the snapshot")
	}
	broken, err := checkDraft(snap, sch, v, nil)
	if err != nil || len(broken) != 1 {
		t.Fatalf("unresolved: %+v, %v; want the one broken entry", broken, err)
	}
	kept, err := checkDraft(snap, sch, v, map[string]site.Choice{"content/posts/new.md": {Side: site.Theirs}})
	if err != nil || len(kept) != 0 {
		t.Fatalf("resolved to the publish branch: %+v, %v; want nothing checked", kept, err)
	}
}

// A Markdown field named body is the text of the file, not one of its fields, so the check has to look there.
func TestARequiredBodyIsTheEntrysText(t *testing.T) {
	s := validateSite(t, map[string]string{
		"omasiv.yml": `version: 1
collections:
  - name: notes
    path: content/notes
    fields:
      - {name: body, type: markdown, required: true}
`,
		"content/notes/first.md": "---\n---\nFirst.\n",
	})
	for name, text := range map[string]string{"notes/full": "---\n---\nHello.\n", "notes/empty": "---\n---\n\n"} {
		if _, err := s.Save(name, []repo.Change{{Path: "content/" + name + ".md", Content: []byte(text)}}, validateAuthor); err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()
	snap, err := Current(ctx, s)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.Load(snap.Main)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]int{"notes/full": 0, "notes/empty": 1} {
		r, err := ReviewDraft(ctx, s, snap, sch, name)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Rules) != want {
			t.Errorf("%s breaks the rules of %d entries, want %d: %+v", name, len(r.Rules), want, r.Rules)
		}
	}
	if _, err := Publish(ctx, s, snap, sch, "notes/full", site.PublishOptions{Author: validateAuthor}); err != nil {
		t.Errorf("publish a note with text: %v", err)
	}
}
