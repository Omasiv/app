package api

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"testing"

	"github.com/webxsid/pressroom/core/gitsync"
)

func TestSearchAllFindsDraftAndTags(t *testing.T) {
	_, s, site, _, _ := mediaSiteServer(t, repoMediaYAML, nil)
	entry := open(t, s, site.ID, "posts", helloPath)
	body := "A unique lighthouse phrase"
	save(t, s, site.ID, EntryEdit{Ref: entry.Ref, Base: entry.Base, Body: &body})
	page, err := s.SearchAll(context.Background(), SearchQuery{Text: "lighthouse"})
	if err != nil || len(page.Hits) != 1 || page.Hits[0].Entry == nil ||
		page.Hits[0].Entry.Path != helloPath {
		t.Fatalf("search=%+v err=%v", page, err)
	}
	page, err = s.SearchAll(context.Background(), SearchQuery{Text: "a", Kinds: []string{"tag"}})
	if err != nil || len(page.Hits) == 0 || page.Hits[0].Field != "tags" {
		t.Fatalf("tags=%+v err=%v", page, err)
	}
}

func TestSearchAllLocalChangesAndRemoval(t *testing.T) {
	_, s, site, _, _ := mediaSiteServer(t, repoMediaYAML, nil)
	ctx := context.Background()
	entry := open(t, s, site.ID, "posts", helloPath)
	body := "First peculiar phrase"
	saved := save(t, s, site.ID, EntryEdit{Ref: entry.Ref, Base: entry.Base, Body: &body})
	first, err := s.SearchAll(ctx, SearchQuery{Text: "peculiar", SiteID: site.ID})
	if err != nil || len(first.Hits) != 1 {
		t.Fatalf("first search = %+v, %v", first, err)
	}
	if err := s.DiscardDraft(ctx, site.ID, saved.Draft); err != nil {
		t.Fatal(err)
	}
	second, err := s.SearchAll(ctx, SearchQuery{Text: "peculiar", SiteID: site.ID})
	if err != nil || len(second.Hits) != 0 {
		t.Fatalf("discarded search = %+v, %v", second, err)
	}
	if err := s.RemoveSite(site.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SearchAll(ctx, SearchQuery{Text: "peculiar", SiteID: site.ID}); !errors.Is(
		err,
		ErrNotFound,
	) {
		t.Fatalf("removed site error = %v", err)
	}
}

func TestSearchAllKindsAndSnapshotInvalidation(t *testing.T) {
	_, s, site, _, _ := mediaSiteServer(t, repoMediaYAML, nil)
	ctx := context.Background()
	first, err := s.SearchAll(ctx, SearchQuery{Text: "hello", Kinds: []string{"entry"}})
	if err != nil || len(first.Hits) != 1 {
		t.Fatalf("first search=%+v %v", first, err)
	}
	entry := open(t, s, site.ID, "posts", helloPath)
	body := "new searchable galleon"
	draft := save(t, s, site.ID, EntryEdit{Ref: entry.Ref, Base: entry.Base, Body: &body})
	next, err := s.SearchAll(
		ctx,
		SearchQuery{Text: "galleon", SiteID: site.ID, Kinds: []string{"entry"}},
	)
	if err != nil || len(next.Hits) != 1 || next.Hits[0].Entry.Path != helloPath {
		t.Fatalf("draft search=%+v %v", next, err)
	}
	if err := s.DiscardDraft(ctx, site.ID, draft.Draft); err != nil {
		t.Fatal(err)
	}
	next, err = s.SearchAll(ctx, SearchQuery{Text: "galleon"})
	if err != nil || len(next.Hits) != 0 {
		t.Fatalf("discarded search=%+v %v", next, err)
	}
}

func TestSitesWithStatsCountsDraft(t *testing.T) {
	_, s, site, _, _ := mediaSiteServer(t, repoMediaYAML, nil)
	entry := open(t, s, site.ID, "posts", helloPath)
	body := "new"
	save(t, s, site.ID, EntryEdit{Ref: entry.Ref, Base: entry.Base, Body: &body})
	page, err := s.ListSitesWithStats()
	if err != nil || len(page.Sites) != 1 || page.Sites[0].Overview == nil ||
		page.Sites[0].Overview.DraftCount != 1 {
		t.Fatalf("stats=%+v %v", page, err)
	}
}

func TestSearchSiteNameWhenCloneUnavailable(t *testing.T) {
	_, s, site, _, _ := mediaSiteServer(t, repoMediaYAML, nil)
	s.mu.Lock()
	delete(s.repos, site.ID)
	s.mu.Unlock()
	if err := os.RemoveAll(s.siteDir(site.ID)); err != nil {
		t.Fatal(err)
	}
	page, err := s.SearchAll(
		context.Background(),
		SearchQuery{Text: site.Name, Kinds: []string{"site"}},
	)
	if err != nil || len(page.Hits) != 1 || page.Hits[0].SiteID != site.ID ||
		len(page.Coverage) != 1 ||
		page.Coverage[0].Complete {
		t.Fatalf("search=%+v err=%v", page, err)
	}
}

func TestSearchReportsAmbiguousDraftOnlyPath(t *testing.T) {
	_, s, site, _, _ := mediaSiteServer(t, repoMediaYAML, nil)
	author, _ := s.siteAuthor(site.ID)
	ctx := context.Background()
	const path = "content/posts/ambiguous.md"
	err := s.withSiteRepo(
		site.ID,
		"create conflicting fixture",
		func(repo *gitsync.Repo, _ string, _ fs.FS) error {
			if _, err := repo.SaveDraft(ctx, "posts/ambiguous-create", gitsync.Change{Files: map[string][]byte{path: []byte("---\ntitle: Ambiguous\n---\nbody\n")}, Message: "create", Author: author}); err != nil {
				return err
			}
			_, err := repo.SaveDraft(
				ctx,
				"posts/ambiguous-touch",
				gitsync.Change{Touch: []string{path}, Message: "touch", Author: author},
			)
			return err
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	page, err := s.SearchAll(ctx, SearchQuery{Text: "Ambiguous"})
	if err != nil || len(page.Coverage) != 1 || page.Coverage[0].Complete ||
		page.Coverage[0].Skipped != 1 ||
		len(page.Hits) != 0 {
		t.Fatalf("search=%+v err=%v", page, err)
	}
}
