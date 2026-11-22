package api

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/internal/testgit"
)

func directTitle(t *testing.T, s *Service, siteID, path, title string) DirectResult {
	t.Helper()
	e := open(t, s, siteID, "posts", path)
	r, err := s.SaveDirect(context.Background(), siteID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": title}})
	if err != nil || !r.Changed {
		t.Fatalf("SaveDirect = %+v, %v", r, err)
	}
	return r
}

func siteHeld(t *testing.T, s *Service, siteID string) int {
	t.Helper()
	sites, err := s.ListSites()
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range sites {
		if x.ID == siteID {
			return x.Held
		}
	}
	t.Fatalf("no site %s", siteID)
	return 0
}

func serverTip(t *testing.T, srv *testgit.Server) string {
	t.Helper()
	out, err := exec.Command("git", "-C", srv.Dir("site"), "rev-parse", "main").Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

func TestSaveDirectIsHeld(t *testing.T) {
	srv, _, s, site := contentSite(t)
	tip := serverTip(t, srv)
	before := srv.Pushes()
	directTitle(t, s, site.ID, helloPath, "Direct")
	if srv.Pushes() != before || serverTip(t, srv) != tip {
		t.Fatal("a direct save reached the host")
	}
	held, err := s.ListHeld(site.ID)
	if err != nil || len(held) != 1 {
		t.Fatalf("ListHeld = %+v, %v", held, err)
	}
	if len(held[0].Labels) != 1 || held[0].Labels[0] != "Direct" {
		t.Fatalf("labels = %v", held[0].Labels)
	}
	if n := siteHeld(t, s, site.ID); n != 1 {
		t.Fatalf("SiteSummary.Held = %d", n)
	}
	// What the app shows is the held version.
	if e := open(t, s, site.ID, "posts", helloPath); e.Fields["title"] != "Direct" {
		t.Fatalf("title = %v", e.Fields["title"])
	}
}

// hugoSite is contentSite as a Hugo site, so it can take a deploy marker.
func hugoSite(t *testing.T) (*testgit.Server, *Service, SiteSummary) {
	t.Helper()
	files := map[string]string{"hugo.toml": "baseURL = 'https://example.com/'\n"}
	for p, c := range contentFiles {
		files[p] = c
	}
	srv, url := seedFiles(t, files)
	s := newService(t, t.TempDir())
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	return srv, s, site
}

func TestSettingsSaveOfflineIsHeld(t *testing.T) {
	srv, s, site := hugoSite(t)
	srv.Stop()
	if _, err := s.SaveBuildMarker(context.Background(), site.ID, true); err != nil {
		t.Fatalf("SaveBuildMarker offline: %v", err)
	}
	if held, _ := s.ListHeld(site.ID); len(held) != 1 {
		t.Fatalf("ListHeld = %+v", held)
	}
	if _, err := s.PushHeld(context.Background(), site.ID); !errors.Is(err, ErrOffline) {
		t.Fatalf("PushHeld offline = %v, want ErrOffline", err)
	}
	if held, _ := s.ListHeld(site.ID); len(held) != 1 {
		t.Fatalf("held work changed offline: %+v", held)
	}
}

func TestPushHeldOnePushWithMarker(t *testing.T) {
	srv, s, site := hugoSite(t)
	ctx := context.Background()
	m, err := s.SaveBuildMarker(ctx, site.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	rev, _ := mustRepo(t, s, site.ID).MainRev()
	firstToken := mustRead(t, s, site.ID, rev, m.File)
	directTitle(t, s, site.ID, helloPath, "One")
	directTitle(t, s, site.ID, "content/posts/nodate.md", "Two")
	before := srv.Pushes()
	res, err := s.PushHeld(ctx, site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if srv.Pushes() != before+1 || res.Pushed != 3 {
		t.Fatalf("pushes = %d, pushed = %d", srv.Pushes()-before, res.Pushed)
	}
	if got := onServer(t, srv, "main", m.File); got == firstToken || got == "" {
		t.Fatal("the push did not write a fresh deploy marker")
	}
	if n := siteHeld(t, s, site.ID); n != 0 {
		t.Fatalf("held after push = %d", n)
	}
}

func TestQuietHeldIsNotCounted(t *testing.T) {
	_, _, s, site := contentSite(t)
	repo := mustRepo(t, s, site.ID)
	base, _ := repo.MainRev()
	if _, err := repo.CommitToMain(context.Background(), gitsync.Change{
		Base: base, Quiet: true, Message: "Post to Bluesky", Author: gitsync.Author{Name: "t"},
		Files: map[string][]byte{helloPath: []byte("---\ntitle: Linked\n---\n")},
	}); err != nil {
		t.Fatal(err)
	}
	if n := siteHeld(t, s, site.ID); n != 0 {
		t.Fatalf("SiteSummary.Held = %d, want 0 for quiet work", n)
	}
	if n, _ := s.QueueCount(site.ID); n != 1 {
		t.Fatalf("QueueCount = %d, want 1 (removing the site would lose it)", n)
	}
	held, _ := s.ListHeld(site.ID)
	if len(held) != 1 || !held[0].Quiet {
		t.Fatalf("ListHeld = %+v", held)
	}
}

func TestPublishReportsPushedHeld(t *testing.T) {
	srv, _, s, site := contentSite(t)
	directTitle(t, s, site.ID, "content/posts/nodate.md", "Two")
	d := editHello(t, s, site.ID, "Published")
	before := srv.Pushes()
	r, err := s.Publish(context.Background(), site.ID, d, PublishOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if r.PushedHeld != 1 || srv.Pushes() != before+1 {
		t.Fatalf("PushedHeld = %d, pushes = %d", r.PushedHeld, srv.Pushes()-before)
	}
	if got := onServer(t, srv, "main", "content/posts/nodate.md"); !strings.Contains(got, "Two") {
		t.Fatalf("held change missing on host: %q", got)
	}
}

func TestOfflinePublishCarriesOnlyEarlierHeld(t *testing.T) {
	srv, _, s, site := contentSite(t)
	ctx := context.Background()
	d := editHello(t, s, site.ID, "Later")
	srv.Stop()
	directTitle(t, s, site.ID, "content/posts/nodate.md", "Before")
	if res, err := s.Publish(ctx, site.ID, d, PublishOptions{}); err != nil || !res.Queued {
		t.Fatalf("offline publish = %+v, %v", res, err)
	}
	e := open(t, s, site.ID, "posts", "content/posts/nodate.md")
	if _, err := s.SaveDirect(ctx, site.ID, EntryEdit{
		Ref: e.Ref, Base: e.Base,
		Fields: map[string]any{"title": "After"},
	}); err != nil {
		t.Fatal(err)
	}
	srv.Restart()
	if _, err := s.Sync(ctx, site.ID); err != nil {
		t.Fatal(err)
	}
	if got := onServer(t, srv, "main", "content/posts/nodate.md"); !strings.Contains(
		got,
		"Before",
	) {
		t.Fatalf("host nodate = %q, want the change made before publishing", got)
	}
	if got := onServer(t, srv, "main", helloPath); !strings.Contains(got, "Later") {
		t.Fatalf("host hello = %q", got)
	}
	held, _ := s.ListHeld(site.ID)
	if len(held) != 1 {
		t.Fatalf("ListHeld = %+v, want the later change still waiting", held)
	}
}

func TestDiscardAndResolveHeld(t *testing.T) {
	_, _, s, site := contentSite(t)
	directTitle(t, s, site.ID, helloPath, "One")
	if err := s.DiscardHeld(site.ID, "all"); err != nil {
		t.Fatal(err)
	}
	if held, _ := s.ListHeld(site.ID); len(held) != 0 {
		t.Fatalf("ListHeld = %+v", held)
	}
	if err := s.ResolveHeld(site.ID, "0000000000000000000000000000000000000000", "both"); err == nil {
		t.Fatal("an unknown choice should be refused")
	}
}

func mustRead(t *testing.T, s *Service, siteID, rev, path string) string {
	t.Helper()
	b, err := mustRepo(t, s, siteID).ReadFile(rev, path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// pushHeld sends the site's waiting changes, as Push changes does.
func pushHeld(t *testing.T, s *Service, siteID string) {
	t.Helper()
	if _, err := s.PushHeld(context.Background(), siteID); err != nil {
		t.Fatalf("PushHeld: %v", err)
	}
}

func TestPublishWithHeldClashSaysHeld(t *testing.T) {
	_, url, s, site := contentSite(t)
	ctx := context.Background()
	directTitle(t, s, site.ID, "content/posts/nodate.md", "Mine")
	other := otherDevice(t, url)
	if _, err := other.CommitToMain(ctx, gitChangeOn(t, other, "content/posts/nodate.md", "---\ntitle: Theirs\n---\n")); err != nil {
		t.Fatal(err)
	}
	d := editHello(t, s, site.ID, "Published")
	_, err := s.Publish(ctx, site.ID, d, PublishOptions{})
	wantConflict(t, err, ConflictHeld)
}
