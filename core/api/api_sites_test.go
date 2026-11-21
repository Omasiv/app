package api

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/internal/testgit"
	"github.com/webxsid/pressroom/core/secrets"
)

// seed creates a remote "site" with one post on main and returns its server and URL.
func seed(t *testing.T) (*testgit.Server, string) {
	t.Helper()
	return seedAt(t, "site")
}

// seedAt is seed with the repository at name (e.g. "owner/site").
func seedAt(t *testing.T, name string) (*testgit.Server, string) {
	t.Helper()
	s := testgit.New(t)
	url := s.InitBare(name)
	w := t.TempDir()
	cli(t, w, "clone", url, ".")
	os.MkdirAll(filepath.Join(w, "content/posts"), 0o755)
	os.WriteFile(
		filepath.Join(w, "content/posts/hello.md"),
		[]byte("---\ntitle: Hello\n---\n\nBody\n"),
		0o644,
	)
	cli(t, w, "add", ".")
	cli(t, w, "commit", "-m", "seed")
	cli(t, w, "push", "origin", "HEAD:main")
	return s, url
}

// pushPost commits a new post to the remote's main from a separate CLI clone and returns the new rev.
func pushPost(t *testing.T, url, name string) string {
	t.Helper()
	w := t.TempDir()
	cli(t, w, "clone", url, ".")
	os.WriteFile(
		filepath.Join(w, "content/posts", name),
		[]byte("---\ntitle: "+name+"\n---\n"),
		0o644,
	)
	cli(t, w, "add", ".")
	cli(t, w, "commit", "-m", "add "+name)
	cli(t, w, "push", "origin", "HEAD:main")
	return cli(t, w, "rev-parse", "HEAD")
}

func newService(t *testing.T, dataDir string) *Service {
	t.Helper()
	s, err := New(dataDir, secrets.NewMemory(), Options{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return s
}

func cli(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=seed", "GIT_AUTHOR_EMAIL=seed@example.com",
		"GIT_COMMITTER_NAME=seed", "GIT_COMMITTER_EMAIL=seed@example.com")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestAddSiteClonesAndSyncs(t *testing.T) {
	s, url := seed(t)
	svc := newService(t, t.TempDir())

	site, err := svc.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatalf("AddSite: %v", err)
	}
	if site.ID == "" || site.RepoURL != url || site.Branch != "main" {
		t.Fatalf("AddSite = %+v", site)
	}
	sites, err := svc.ListSites()
	if err != nil || len(sites) != 1 || sites[0].ID != site.ID {
		t.Fatalf("ListSites = %+v, %v; want just %s", sites, err, site.ID)
	}

	res, err := svc.Sync(context.Background(), site.ID)
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if want := cli(t, s.Dir("site"), "rev-parse", "main"); res.MainRev != want {
		t.Fatalf("Sync MainRev = %s, want %s", res.MainRev, want)
	}
}

func TestSyncSeesOtherDevicePush(t *testing.T) {
	_, url := seed(t)
	svc := newService(t, t.TempDir())
	site, err := svc.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatalf("AddSite: %v", err)
	}
	want := pushPost(t, url, "second.md")

	res, err := svc.Sync(context.Background(), site.ID)
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if res.MainRev != want {
		t.Fatalf("Sync MainRev = %s, want %s (the other device's push)", res.MainRev, want)
	}
	if !res.Site.LastSync.After(site.LastSync) {
		t.Fatalf("LastSync not advanced: before %v, after %v", site.LastSync, res.Site.LastSync)
	}
}

func TestSitesSurviveRestart(t *testing.T) {
	_, url := seed(t)
	dir := t.TempDir()
	site, err := newService(t, dir).AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatalf("AddSite: %v", err)
	}
	want := pushPost(t, url, "while-closed.md")

	// A fresh Service on the same dataDir is the app restarting.
	svc := newService(t, dir)
	sites, err := svc.ListSites()
	if err != nil || len(sites) != 1 || sites[0].ID != site.ID || sites[0].RepoURL != url {
		t.Fatalf("ListSites after restart = %+v, %v; want %s", sites, err, site.ID)
	}
	res, err := svc.Sync(context.Background(), site.ID)
	if err != nil {
		t.Fatalf("Sync after restart: %v", err)
	}
	if res.MainRev != want {
		t.Fatalf("Sync after restart MainRev = %s, want %s", res.MainRev, want)
	}
}

func TestAddSiteFailureLeavesNothing(t *testing.T) {
	s := testgit.New(t)
	dir := t.TempDir()
	svc := newService(t, dir)

	if _, err := svc.AddSite(context.Background(), s.URL("missing"), "main", "", ""); err == nil {
		t.Fatal("AddSite of a missing repo: want error, got nil")
	}
	if sites, _ := svc.ListSites(); len(sites) != 0 {
		t.Fatalf("ListSites after failed AddSite = %+v, want none", sites)
	}
	if sites, _ := newService(t, dir).ListSites(); len(sites) != 0 {
		t.Fatalf("ListSites after restart = %+v, want none", sites)
	}
	if left, _ := os.ReadDir(filepath.Join(dir, "sites")); len(left) != 0 {
		t.Fatalf("clone folders left after failed AddSite: %v", left)
	}
}

func TestSyncUnknownSite(t *testing.T) {
	if _, err := newService(t, t.TempDir()).Sync(context.Background(), "missing"); !errors.Is(
		err,
		ErrNotFound,
	) {
		t.Fatalf("Sync unknown site err = %v, want ErrNotFound", err)
	}
}

func TestAddSiteRejectsSameRepo(t *testing.T) {
	_, url := seed(t)
	dir := t.TempDir()
	svc := newService(t, dir)
	if _, err := svc.AddSite(context.Background(), url, "main", "", ""); err != nil {
		t.Fatalf("AddSite: %v", err)
	}

	for _, tt := range []struct{ name, url, branch string }{
		{"same URL and branch", url, "main"},
		{"same URL, other branch", url, "gh-pages"},
		{"same repo without .git", strings.TrimSuffix(url, ".git"), "main"},
		{"same repo with trailing slash", url + "/", "main"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := svc.AddSite(context.Background(), tt.url, tt.branch, "", ""); !errors.Is(
				err,
				ErrSiteExists,
			) {
				t.Fatalf("AddSite again err = %v, want ErrSiteExists", err)
			}
		})
	}
	// A restart must remember the site too.
	if _, err := newService(t, dir).AddSite(context.Background(), url, "main", "", ""); !errors.Is(
		err,
		ErrSiteExists,
	) {
		t.Fatalf("AddSite after restart err = %v, want ErrSiteExists", err)
	}
	if sites, _ := svc.ListSites(); len(sites) != 1 {
		t.Fatalf("ListSites = %+v, want 1 site", sites)
	}
	if left, _ := os.ReadDir(filepath.Join(dir, "sites")); len(left) != 1 {
		t.Fatalf("clone folders = %v, want 1", left)
	}
}

func TestAddSiteConcurrentSameRepo(t *testing.T) {
	_, url := seed(t)
	svc := newService(t, t.TempDir())
	errs := make(chan error, 2)
	for range 2 {
		go func() { _, err := svc.AddSite(context.Background(), url, "main", "", ""); errs <- err }()
	}
	var ok, exists int
	for range 2 {
		switch err := <-errs; {
		case err == nil:
			ok++
		case errors.Is(err, ErrSiteExists):
			exists++
		default:
			t.Fatalf("AddSite: %v", err)
		}
	}
	if ok != 1 || exists != 1 {
		t.Fatalf("concurrent AddSite: %d ok, %d ErrSiteExists; want 1 and 1", ok, exists)
	}
}

func TestSyncConcurrent(t *testing.T) {
	_, url := seed(t)
	svc := newService(t, t.TempDir())
	site, err := svc.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatalf("AddSite: %v", err)
	}
	want := pushPost(t, url, "concurrent.md")

	errs := make(chan error, 4)
	for range 4 {
		go func() {
			res, err := svc.Sync(context.Background(), site.ID)
			if err == nil && res.MainRev != want {
				err = fmt.Errorf("MainRev = %s, want %s", res.MainRev, want)
			}
			errs <- err
		}()
	}
	for range 4 {
		if err := <-errs; err != nil {
			t.Fatalf("concurrent Sync: %v", err)
		}
	}
}

func TestSyncMissingClone(t *testing.T) {
	_, url := seed(t)
	dir := t.TempDir()
	site, err := newService(t, dir).AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatalf("AddSite: %v", err)
	}
	// The clone was deleted behind the app's back, e.g. by the user.
	os.RemoveAll(filepath.Join(dir, "sites", site.ID))

	if _, err := newService(t, dir).Sync(context.Background(), site.ID); err == nil ||
		errors.Is(err, ErrNotFound) {
		t.Fatalf("Sync with clone gone err = %v, want a non-ErrNotFound error", err)
	}
}

func TestAddSiteSaveFailureRemovesClone(t *testing.T) {
	_, url := seed(t)
	dir := t.TempDir()
	svc := newService(t, dir)
	// A directory where sites.json should be makes the final rename fail,
	// after the clone has already succeeded.
	if err := os.Mkdir(filepath.Join(dir, sitesFile), 0o755); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.AddSite(context.Background(), url, "main", "", ""); err == nil {
		t.Fatal("AddSite with unwritable site list: want error, got nil")
	}
	if sites, _ := svc.ListSites(); len(sites) != 0 {
		t.Fatalf("ListSites after failed save = %+v, want none", sites)
	}
	if left, _ := os.ReadDir(filepath.Join(dir, "sites")); len(left) != 0 {
		t.Fatalf("clone folders left after failed save: %v", left)
	}
}
