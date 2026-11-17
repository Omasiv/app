package api

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/gitsync"
)

// monorepo has two sites in folders and a repository-wide LFS rule.
func monorepo(t *testing.T) (func(rev, p string) string, string, *Service) {
	t.Helper()
	files := map[string]string{
		"README.md":      "root\n",
		".gitattributes": "apps/docs/static/** filter=lfs diff=lfs merge=lfs -text\n",
	}
	for _, root := range []string{"apps/blog", "apps/docs"} {
		for p, c := range contentFiles {
			files[root+"/"+p] = c
		}
	}
	srv, url := seedFiles(t, files)
	s := newService(t, t.TempDir())
	return func(rev, p string) string { return onServer(t, srv, rev, p) }, url, s
}

func TestSiteInAFolder(t *testing.T) {
	server, url, s := monorepo(t)
	ctx := context.Background()
	blog, err := s.AddSite(ctx, url, "main", "", "/apps/blog/")
	if err != nil {
		t.Fatal(err)
	}
	if blog.Root != "apps/blog" || !strings.HasSuffix(blog.Name, "/apps/blog") {
		t.Fatalf("site = %+v", blog)
	}
	docs, err := s.AddSite(ctx, url, "main", "", "apps/docs")
	if err != nil {
		t.Fatalf("second site in the same repo: %v", err)
	}
	for _, root := range []string{"", "apps", "apps/blog", "apps/blog/content"} {
		if _, err := s.AddSite(ctx, url, "main", "", root); !errors.Is(err, ErrSiteExists) {
			t.Errorf("overlapping root %q: %v", root, err)
		}
	}
	if _, err := s.AddSite(ctx, url, "main", "", "apps/nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing folder: %v", err)
	}
	for _, bad := range []string{"../x", "apps/.git", "a b"} {
		if _, err := s.AddSite(ctx, url, "main", "", bad); err == nil {
			t.Errorf("root %q accepted", bad)
		}
	}

	// Paths stay site-relative in the API and land under the folder in git.
	list, err := s.ListEntries(blog.ID, "posts")
	if err != nil || len(list.Entries) == 0 {
		t.Fatalf("list: %v", err)
	}
	r, err := s.Publish(ctx, blog.ID, editHello(t, s, blog.ID, "From the blog"), PublishOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(server(r.MainRev, "apps/blog/"+helloPath), "title: From the blog") ||
		strings.Contains(server(r.MainRev, "apps/docs/"+helloPath), "From the blog") {
		t.Fatal("publish went to the wrong folder")
	}
	// Drafts don't leak between the two sites.
	editHello(t, s, blog.ID, "Blog draft")
	if _, err := s.Sync(ctx, docs.ID); err != nil {
		t.Fatal(err)
	}
	if d, _ := s.ListDrafts(docs.ID); len(d) != 0 {
		t.Fatalf("docs sees the blog's drafts: %+v", d)
	}
}

func TestSiteInAFolderHonoursRepoGitattributes(t *testing.T) {
	_, url, s := monorepo(t)
	ctx := context.Background()
	docs, err := s.AddSite(ctx, url, "main", "", "apps/docs")
	if err != nil {
		t.Fatal(err)
	}
	repo, rev := mustRepo(t, s, docs.ID), mustMainRev(t, s, docs.ID)
	view, err := repo.FS(rev)
	if err != nil {
		t.Fatal(err)
	}
	if !lfsTracked(repo, rev, view, "apps/docs", "static/images/x.jpg") {
		t.Fatal("repository-root LFS rule not applied to the site's folder")
	}
	if lfsTracked(repo, rev, view, "apps/docs", "content/x.jpg") {
		t.Fatal("LFS rule applied outside its pattern")
	}
}

func TestNearestGitattributesWins(t *testing.T) {
	srv, url := seedFiles(t, map[string]string{
		".gitattributes":                  "*.png filter=lfs diff=lfs merge=lfs -text\n",
		"apps/blog/.gitattributes":        "*.png -filter\n",
		"apps/blog/static/.gitattributes": "big/*.png filter=lfs\n",
		"apps/blog/pressroom.yml":         contentConfig,
		"apps/blog/static/x.txt":          "x",
	})
	_ = srv
	s := newService(t, t.TempDir())
	site, err := s.AddSite(context.Background(), url, "main", "", "apps/blog")
	if err != nil {
		t.Fatal(err)
	}
	repo, rev := mustRepo(t, s, site.ID), mustMainRev(t, s, site.ID)
	view, _ := repo.FS(rev)
	if lfsTracked(repo, rev, view, "apps/blog", "static/a.png") {
		t.Error("the site's own -filter did not override the repository rule")
	}
	if !lfsTracked(repo, rev, view, "apps/blog", "static/big/a.png") {
		t.Error("a .gitattributes inside the site was not read")
	}
}

func mustRepo(t *testing.T, s *Service, id string) *gitsync.Repo {
	t.Helper()
	sr, err := s.openRepo(id)
	if err != nil {
		t.Fatal(err)
	}
	return sr.repo
}

func mustMainRev(t *testing.T, s *Service, id string) string {
	t.Helper()
	rev, err := mustRepo(t, s, id).MainRev()
	if err != nil {
		t.Fatal(err)
	}
	return rev
}
