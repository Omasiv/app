package api

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	git "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"

	"github.com/webxsid/pressroom/core/internal/testgit"
	"github.com/webxsid/pressroom/core/secrets"
)

// fakeLocalGit stands in for the shell's system git: Probe answers from folder, Advance moves
// refs/heads/<branch> with a compare-and-swap and records each request.
type fakeLocalGit struct {
	folder  LocalFolder
	probeFn func(folder string) (LocalFolder, error)
	reqs    []AdvanceRequest
	fail    error // returned by the next Advance, then cleared
	dropped []string
}

func (f *fakeLocalGit) Probe(_ context.Context, folder string) (LocalFolder, error) {
	if f.probeFn != nil {
		return f.probeFn(folder)
	}
	return f.folder, nil
}

func (f *fakeLocalGit) Advance(_ context.Context, req AdvanceRequest) (string, error) {
	f.reqs = append(f.reqs, req)
	if err := f.fail; err != nil {
		f.fail = nil
		return "", err
	}
	g, err := git.PlainOpen(req.RepoDir)
	if err != nil {
		return "", err
	}
	name := plumbing.NewBranchReferenceName(req.Branch)
	cur, err := g.Reference(name, true)
	if err != nil || cur.Hash().String() != req.From {
		return "", ErrLocalBranchMoved
	}
	return req.To, g.Storer.SetReference(plumbing.NewHashReference(name, plumbing.NewHash(req.To)))
}

func (f *fakeLocalGit) DropRefs(_ context.Context, repoDir, prefix string) error {
	f.dropped = append(f.dropped, prefix)
	g, err := git.PlainOpen(repoDir)
	if err != nil {
		return err
	}
	it, err := g.References()
	if err != nil {
		return err
	}
	return it.ForEach(func(r *plumbing.Reference) error {
		if strings.HasPrefix(r.Name().String(), prefix) {
			return g.Storer.RemoveReference(r.Name())
		}
		return nil
	})
}

func localService(t *testing.T, lg LocalGit) *Service {
	t.Helper()
	s, err := New(t.TempDir(), secrets.NewMemory(), Options{LocalGit: lg})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return s
}

// localSite is the content fixture as a user's checkout, added as a local site.
func localSite(t *testing.T) (*Service, SiteSummary, *fakeLocalGit, string) {
	t.Helper()
	dir, commit := testgit.NewCheckout(t)
	commit(contentFiles, "site")
	lg := &fakeLocalGit{folder: LocalFolder{
		RepoDir: dir, Branch: "main", Branches: []string{"main"}, Name: "Sid", Email: "sid@example.com",
	}}
	s := localService(t, lg)
	site, err := s.AddLocalSite(context.Background(), dir, "main", false)
	if err != nil {
		t.Fatalf("AddLocalSite: %v", err)
	}
	return s, site, lg, dir
}

func TestAddLocalSiteRefusals(t *testing.T) {
	ok := LocalFolder{RepoDir: "/r", Branch: "main", Branches: []string{"main"}}
	for _, tc := range []struct {
		name string
		f    func(*LocalFolder)
		want string
	}{
		{"bare", func(f *LocalFolder) { f.Bare = true }, "bare"},
		{"detached", func(f *LocalFolder) { f.Detached = true }, "branch"},
		{"shallow", func(f *LocalFolder) { f.Shallow = true }, "shallow"},
		{"in progress", func(f *LocalFolder) { f.InProgress = true }, "rebase or merge"},
		{"unsupported", func(f *LocalFolder) { f.Unsupported = []string{"extensions.objectformat=sha256"} }, "sha256"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := ok
			tc.f(&f)
			s := localService(t, &fakeLocalGit{folder: f})
			_, err := s.AddLocalSite(context.Background(), "/r", "main", false)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want one naming %q", err, tc.want)
			}
			if sites, _ := s.ListSites(); len(sites) != 0 {
				t.Fatalf("a refused folder was saved: %+v", sites)
			}
		})
	}
	s := localService(t, nil)
	if _, err := s.AddLocalSite(context.Background(), "/r", "main", false); !errors.Is(
		err,
		ErrLocalGitMissing,
	) {
		t.Fatalf("no LocalGit: err = %v, want ErrLocalGitMissing", err)
	}
}

func TestAddLocalSiteSubfolder(t *testing.T) {
	dir, commit := testgit.NewCheckout(t)
	files := map[string]string{"README.md": "repo\n"}
	for p, b := range contentFiles {
		files["apps/blog/"+p] = b
	}
	commit(files, "monorepo")
	lg := &fakeLocalGit{
		folder: LocalFolder{
			RepoDir:  dir,
			Root:     "apps/blog",
			Branch:   "main",
			Branches: []string{"main"},
		},
	}
	s := localService(t, lg)
	site, err := s.AddLocalSite(
		context.Background(),
		filepath.Join(dir, "apps", "blog"),
		"main",
		false,
	)
	if err != nil {
		t.Fatalf("AddLocalSite: %v", err)
	}
	if site.Root != "apps/blog" || site.Kind != SiteKindLocal {
		t.Fatalf("site = %+v", site)
	}
	if got, err := s.ListEntries(site.ID, "posts"); err != nil || len(got.Entries) == 0 {
		t.Fatalf("ListEntries = %+v, %v", got, err)
	}
}

func TestAddLocalSiteSignDefault(t *testing.T) {
	dir, commit := testgit.NewCheckout(t)
	commit(contentFiles, "site")
	lg := &fakeLocalGit{
		folder: LocalFolder{
			RepoDir:  dir,
			Branch:   "main",
			Branches: []string{"main"},
			Signing:  true,
		},
	}
	s := localService(t, lg)
	if f, err := s.ProbeLocalFolder(context.Background(), dir); err != nil || !f.Signing {
		t.Fatalf("ProbeLocalFolder = %+v, %v", f, err)
	}
	site, err := s.AddLocalSite(context.Background(), dir, "main", true)
	if err != nil || !site.SignCommits {
		t.Fatalf("AddLocalSite = %+v, %v", site, err)
	}
}

func TestLocalSitePublishAdvances(t *testing.T) {
	s, site, lg, dir := localSite(t)
	if err := s.SetSiteSignCommits(site.ID, true); err != nil {
		t.Fatal(err)
	}
	d := editHello(t, s, site.ID, "From the app")
	if _, err := s.Publish(context.Background(), site.ID, d, PublishOptions{}); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if len(lg.reqs) != 1 {
		t.Fatalf("Advance calls = %d", len(lg.reqs))
	}
	r := lg.reqs[0]
	if r.RepoDir != dir || r.Branch != "main" || !r.Sign {
		t.Fatalf("AdvanceRequest = %+v", r)
	}
	e := open(t, s, site.ID, "posts", helloPath)
	if e.Fields["title"] != "From the app" {
		t.Fatalf("published title = %v", e.Fields["title"])
	}
}

func TestLocalSiteCommitsAsTheRepositoryUser(t *testing.T) {
	s, site, _, _ := localSite(t)
	a, ok := s.siteAuthor(site.ID)
	if !ok || a.Name != "Sid" || a.Email != "sid@example.com" {
		t.Fatalf("siteAuthor = %+v", a)
	}
}

func TestLocalSiteDirtyIsReported(t *testing.T) {
	s, site, lg, _ := localSite(t)
	d := editHello(t, s, site.ID, "Blocked")
	lg.fail = &LocalDirtyError{Paths: []string{helloPath}}
	_, err := s.Publish(context.Background(), site.ID, d, PublishOptions{})
	var de *LocalDirtyError
	if !errors.As(err, &de) || len(de.Paths) != 1 || de.Paths[0] != helloPath {
		t.Fatalf("Publish err = %v, want LocalDirtyError", err)
	}
	if drafts, _ := s.ListDrafts(site.ID); len(drafts) != 1 {
		t.Fatalf("drafts after a refused publish = %+v", drafts)
	}
}

func TestLocalSiteSyncAndPushHeldAreNoops(t *testing.T) {
	s, site, lg, _ := localSite(t)
	if _, err := s.Sync(context.Background(), site.ID); err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if _, err := s.PushHeld(context.Background(), site.ID); err != nil {
		t.Fatalf("PushHeld: %v", err)
	}
	if len(lg.reqs) != 0 {
		t.Fatal("a no-op moved the branch")
	}
}

func TestRemoveLocalSiteDropsOnlyItsRefs(t *testing.T) {
	dir, commit := testgit.NewCheckout(t)
	files := map[string]string{}
	for p, b := range contentFiles {
		files["a/"+p], files["b/"+p] = b, b
	}
	commit(files, "two sites")
	lg := &fakeLocalGit{}
	lg.probeFn = func(folder string) (LocalFolder, error) {
		return LocalFolder{
			RepoDir:  dir,
			Root:     filepath.Base(folder),
			Branch:   "main",
			Branches: []string{"main"},
		}, nil
	}
	s := localService(t, lg)
	a, err := s.AddLocalSite(context.Background(), filepath.Join(dir, "a"), "main", false)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.AddLocalSite(context.Background(), filepath.Join(dir, "b"), "main", false)
	if err != nil {
		t.Fatal(err)
	}
	editHello(t, s, a.ID, "A")
	editHello(t, s, b.ID, "B")
	if err := s.RemoveSite(a.ID); err != nil {
		t.Fatalf("RemoveSite: %v", err)
	}
	if len(lg.dropped) != 1 || lg.dropped[0] != "refs/pressroom/"+a.ID+"/" {
		t.Fatalf("DropRefs calls = %v", lg.dropped)
	}
	g, _ := git.PlainOpen(dir)
	it, _ := g.References()
	var hasA, hasB, hasMain bool
	_ = it.ForEach(func(r *plumbing.Reference) error {
		n := r.Name().String()
		hasA = hasA || strings.HasPrefix(n, "refs/pressroom/"+a.ID+"/")
		hasB = hasB || strings.HasPrefix(n, "refs/pressroom/"+b.ID+"/")
		hasMain = hasMain || n == "refs/heads/main"
		return nil
	})
	if hasA || !hasB || !hasMain {
		t.Fatalf("after removing a: a refs %v, b refs %v, main %v", hasA, hasB, hasMain)
	}
	if _, err := os.Stat(filepath.Join(dir, "a")); err != nil {
		t.Fatal("removing the site touched the folder")
	}
}

func TestLocalSiteBranchGone(t *testing.T) {
	s, site, _, dir := localSite(t)
	g, _ := git.PlainOpen(dir)
	head, _ := g.Reference("refs/heads/main", true)
	if err := g.Storer.SetReference(plumbing.NewHashReference("refs/heads/work", head.Hash())); err != nil {
		t.Fatal(err)
	}
	if err := g.Storer.RemoveReference("refs/heads/main"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListEntries(site.ID, "posts"); !errors.Is(err, ErrLocalBranchGone) {
		t.Fatalf("ListEntries err = %v, want ErrLocalBranchGone", err)
	}
	if err := s.SetLocalSiteBranch(site.ID, "nope"); err == nil {
		t.Fatal("SetLocalSiteBranch to a missing branch succeeded")
	}
	if err := s.SetLocalSiteBranch(site.ID, "work"); err != nil {
		t.Fatalf("SetLocalSiteBranch: %v", err)
	}
	if _, err := s.ListEntries(site.ID, "posts"); err != nil {
		t.Fatalf("ListEntries after picking a branch: %v", err)
	}
}

func TestLocalSiteFolderGone(t *testing.T) {
	dir, commit := testgit.NewCheckout(t)
	commit(contentFiles, "site")
	lg := &fakeLocalGit{
		folder: LocalFolder{RepoDir: dir, Branch: "main", Branches: []string{"main"}},
	}
	data := t.TempDir()
	s, err := New(data, secrets.NewMemory(), Options{LocalGit: lg})
	if err != nil {
		t.Fatal(err)
	}
	site, err := s.AddLocalSite(context.Background(), dir, "main", false)
	if err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(t.TempDir(), "moved")
	if err := os.Rename(dir, moved); err != nil {
		t.Fatal(err)
	}
	s2, err := New(data, secrets.NewMemory(), Options{LocalGit: lg})
	if err != nil {
		t.Fatalf("New after the folder moved: %v", err)
	}
	sites, err := s2.ListSites()
	if err != nil || len(sites) != 1 || sites[0].Unavailable == "" {
		t.Fatalf("ListSites = %+v, %v; want the site marked unavailable", sites, err)
	}
	lg.folder.RepoDir = moved
	got, err := s2.RelocateLocalSite(context.Background(), site.ID, moved)
	if err != nil || got.Unavailable != "" || got.Folder != moved {
		t.Fatalf("RelocateLocalSite = %+v, %v", got, err)
	}
	if _, err := s2.ListEntries(site.ID, "posts"); err != nil {
		t.Fatalf("ListEntries after relocating: %v", err)
	}
}

func TestRemoveLocalSiteFolderGoneWhileOpen(t *testing.T) {
	s, site, _, dir := localSite(t)
	if _, err := s.ListEntries(site.ID, "posts"); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveSite(site.ID); err != nil {
		t.Fatalf("RemoveSite: %v", err)
	}
}

func TestLocalSiteChangeWaitsForRunningWork(t *testing.T) {
	s, site, _, _ := localSite(t)
	sr, err := s.openRepo(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	sr.mu.Lock() // a publish is running
	done := make(chan error, 1)
	go func() { done <- s.SetSiteSignCommits(site.ID, true) }()
	select {
	case <-done:
		sr.mu.Unlock()
		t.Fatal("the setting changed while work on the old repo was running")
	case <-time.After(100 * time.Millisecond):
	}
	sr.mu.Unlock()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if sr.mu.Lock(); !sr.removed {
		t.Fatal("the old repo was not retired")
	}
	sr.mu.Unlock()
}

func TestLocalSiteFolderGoneWhileOpen(t *testing.T) {
	s, site, _, dir := localSite(t)
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListEntries(site.ID, "posts"); err == nil ||
		!strings.Contains(err.Error(), "isn't there any more") {
		t.Fatalf("ListEntries err = %v, want the folder-gone message", err)
	}
	if sites, _ := s.ListSites(); sites[0].Unavailable == "" {
		t.Fatal("the site is not marked unavailable")
	}
}

func TestRelocateLocalSiteChecksLikeAdd(t *testing.T) {
	s, site, lg, _ := localSite(t)
	other, commit := testgit.NewCheckout(t)
	commit(contentFiles, "site")
	lg.folder = LocalFolder{RepoDir: other, Branch: "trunk", Branches: []string{"trunk"}}
	if _, err := s.RelocateLocalSite(context.Background(), site.ID, other); err == nil {
		t.Fatal("relocated to a folder without the site's branch")
	}
	lg.folder = LocalFolder{
		RepoDir:  other,
		Root:     "apps/blog",
		Branch:   "main",
		Branches: []string{"main"},
	}
	if _, err := s.RelocateLocalSite(context.Background(), site.ID, other); err == nil {
		t.Fatal("relocated to a different subfolder")
	}
}
