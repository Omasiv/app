package api

import (
	"context"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/schema"
)

func edits(cs []schema.Collection) []CollectionEdit {
	out := make([]CollectionEdit, len(cs))
	for i, c := range cs {
		out[i] = CollectionEdit{Was: c.Name, Collection: c}
	}
	return out
}

func TestSaveCollections(t *testing.T) {
	srv, _, s, site := contentSite(t)
	ctx := context.Background()
	sc, err := s.GetSchema(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	// Saving what is there commits nothing.
	if _, err := s.SaveCollections(ctx, site.ID, CollectionsEdit{Seen: sc.Collections, Collections: edits(sc.Collections)}); err != nil {
		t.Fatal(err)
	}
	if onServer(t, srv, "main", "pressroom.yml") != contentConfig {
		t.Fatal("an unchanged save rewrote pressroom.yml")
	}
	e := edits(sc.Collections)
	e[0].Collection.Name = "articles"
	e[0].Collection.Fields = append(
		e[0].Collection.Fields,
		schema.Field{Name: "summary", Type: schema.Text},
	)
	e = e[:1] // drop pages
	e = append(
		e,
		CollectionEdit{
			Collection: schema.Collection{
				Name:   "notes",
				Path:   "content/notes",
				Fields: []schema.Field{{Name: "title", Type: schema.String}},
			},
		},
	)
	got, err := s.SaveCollections(
		ctx,
		site.ID,
		CollectionsEdit{Seen: sc.Collections, Collections: e},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Collections) != 2 || got.Collections[0].Name != "articles" ||
		got.Collections[1].Name != "notes" {
		t.Fatalf("schema = %+v", got.Collections)
	}
	pushHeld(t, s, site.ID)
	file := onServer(t, srv, "main", "pressroom.yml")
	if !strings.HasPrefix(file, "version: 1\ncollections:\n  - name: articles\n") ||
		!strings.Contains(file, "{name: summary, type: text}") ||
		strings.Contains(file, "name: pages") {
		t.Fatalf("pressroom.yml:\n%s", file)
	}
	// Entries were not touched.
	if onServer(t, srv, "main", helloPath) != contentFiles[helloPath] {
		t.Fatal("an entry changed")
	}
	// The old view is now stale.
	if _, err := s.SaveCollections(ctx, site.ID, CollectionsEdit{Seen: sc.Collections, Collections: edits(sc.Collections)}); err == nil {
		t.Fatal("stale save accepted")
	} else {
		wantConflict(t, err, ConflictStale)
	}
	// Invalid input never reaches git.
	bad := edits(got.Collections)
	bad[0].Collection.Fields = append(
		bad[0].Collection.Fields,
		schema.Field{Name: "kind", Type: schema.Select},
	)
	if _, err := s.SaveCollections(ctx, site.ID, CollectionsEdit{Seen: got.Collections, Collections: bad}); err == nil ||
		!strings.Contains(err.Error(), "needs options") {
		t.Fatalf("select without options: %v", err)
	}
}

func TestSaveCollectionsWritesPressroomForInferredSites(t *testing.T) {
	files := map[string]string{"content/posts/a.md": "---\ntitle: A\n---\nBody\n"}
	srv, url := seedFiles(t, files)
	s := newService(t, t.TempDir())
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	sc, err := s.GetSchema(site.ID)
	if err != nil || sc.Source != schema.SourceInferred {
		t.Fatalf("schema = %+v, %v", sc, err)
	}
	got, err := s.SaveCollections(
		context.Background(),
		site.ID,
		CollectionsEdit{Seen: sc.Collections, Collections: edits(sc.Collections)},
	)
	if err != nil {
		t.Fatal(err)
	}
	pushHeld(t, s, site.ID)
	if got.Source != schema.SourcePressroom || onServer(t, srv, "main", "pressroom.yml") == "" {
		t.Fatalf("source = %s", got.Source)
	}
}

func TestSaveCollectionsFollowsAtproto(t *testing.T) {
	main, _, s, site, _, _, _ := enabled(t, schema.PublishAll)
	ctx := context.Background()
	sc, err := s.GetSchema(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	e := edits(sc.Collections)
	e[0].Collection.Name = "articles"
	if _, err := s.SaveCollections(ctx, site.ID, CollectionsEdit{Seen: sc.Collections, Collections: e}); err != nil {
		t.Fatal(err)
	}
	pushHeld(t, s, site.ID)
	if f := main(schema.AtprotoFile); !strings.Contains(f, "articles:") ||
		strings.Contains(f, "posts:") {
		t.Fatalf("atproto settings:\n%s", f)
	}
	st, err := s.AtprotoStatus(ctx, site.ID)
	if err != nil || st.Settings == nil || st.Error != "" {
		t.Fatalf("atproto after rename: %+v, %v", st, err)
	}
}

// A filename pattern needs a token so entries differ, but not necessarily {slug}: a field name works.
func TestCheckCollectionFilenameTokens(t *testing.T) {
	base := schema.Collection{Name: "now", Path: "content/now", Format: "yaml-frontmatter"}
	for pattern, ok := range map[string]bool{"": true, "{slug}.md": true, "{updatedAt}.md": true, "{year}-{slug}.md": true, "now.md": false} {
		c := base
		c.Filename = pattern
		if err := checkCollection(c); (err == nil) != ok {
			t.Errorf("filename %q: err = %v, want ok = %v", pattern, err, ok)
		}
	}
}
