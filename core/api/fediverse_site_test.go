package api

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/internal/fakemasto"
	"github.com/webxsid/pressroom/core/internal/testgit"
	"github.com/webxsid/pressroom/core/schema"
)

// fediverseSite is the content site on a Service signed in to the fake server.
func fediverseSite(
	t *testing.T,
) (*testgit.Server, *fakemasto.Server, *Service, SiteSummary, FediverseIdentity) {
	t.Helper()
	srv, url := seedFiles(t, contentFiles)
	f := fakemasto.New()
	s := fediverseService(t, f, t.TempDir(), newFakeStore())
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	return srv, f, s, site, signInFediverse(t, s, f)
}

func fediverseInput(x FediverseIdentity) FediverseSettingsInput {
	return FediverseSettingsInput{
		IdentityID: x.ID, URL: "https://blog.example.com/",
		Collections: map[string]schema.FediverseCollection{
			"posts": {
				Post:       schema.FediversePostExplicit,
				URL:        "/posts/{slug}/",
				Visibility: "unlisted",
			},
		},
	}
}

func commitCount(t *testing.T, srv *testgit.Server) int {
	t.Helper()
	cmd := exec.Command("git", "rev-list", "--count", "main")
	cmd.Dir = srv.Dir("site")
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(out)))
	return n
}

const wantFediverseFile = `# fediverse settings for this site (written by the app; see ADR 0054)
acct: alice@masto.example.com
instance: https://masto.example.com
url: https://blog.example.com
key: fediverse
collections:
    posts: {post: explicit, url: '/posts/{slug}/', template: "{title}\n\n{url}", visibility: unlisted}
`

func TestFediverseSaveWritesFileOnce(t *testing.T) {
	srv, _, s, site, x := fediverseSite(t)
	ctx := context.Background()
	st, err := s.GetFediverseSettings(site.ID)
	if err != nil || st.On || st.Suggestion.Collections["posts"].URL != "/posts/{slug}/" {
		t.Fatalf("status off: %+v, %v", st, err)
	}
	before := commitCount(t, srv)
	st, err = s.SaveFediverseSettings(ctx, site.ID, fediverseInput(x))
	if err != nil {
		t.Fatal(err)
	}
	pushHeld(t, s, site.ID)
	if got := commitCount(t, srv); got != before+1 {
		t.Fatalf("commits %d -> %d, want one", before, got)
	}
	if got := onServer(t, srv, "main", schema.FediverseFile); got != wantFediverseFile {
		t.Fatalf("file =\n%s\nwant\n%s", got, wantFediverseFile)
	}
	if !st.On || st.Settings.Acct != x.Acct || st.Identity == nil || st.Identity.ID != x.ID {
		t.Fatalf("status = %+v", st)
	}
	// The site now names the account, so removing it is refused.
	if err := s.RemoveFediverse(x.ID); err == nil {
		t.Fatal("removed an account a site posts as")
	}
	// Saving the same settings again changes nothing.
	if _, err := s.SaveFediverseSettings(ctx, site.ID, fediverseInput(x)); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableFediverse(ctx, site.ID); err != nil {
		t.Fatal(err)
	}
	pushHeld(t, s, site.ID)
	if onServer(t, srv, "main", schema.FediverseFile) != "" {
		t.Fatal("file not removed")
	}
	if err := s.RemoveFediverse(x.ID); err != nil {
		t.Fatalf("remove after turning off: %v", err)
	}
}

func TestFediverseSaveRefusedWithoutSiteAddress(t *testing.T) {
	srv, _, s, site, x := fediverseSite(t)
	in := fediverseInput(x)
	in.URL = ""
	before := commitCount(t, srv)
	if _, err := s.SaveFediverseSettings(context.Background(), site.ID, in); err == nil ||
		!strings.Contains(err.Error(), "address") {
		t.Fatalf("err = %v, want a message about the site address", err)
	}
	if commitCount(t, srv) != before {
		t.Fatal("a refused save committed")
	}
}

func TestFediverseKeyFixedOnce(t *testing.T) {
	_, _, s, site, x := fediverseSite(t)
	ctx := context.Background()
	in := fediverseInput(x)
	in.Key = "social"
	if _, err := s.SaveFediverseSettings(ctx, site.ID, in); err != nil {
		t.Fatal(err)
	}
	in.Key = "other"
	if _, err := s.SaveFediverseSettings(ctx, site.ID, in); err == nil ||
		!strings.Contains(err.Error(), "key") {
		t.Fatalf("changing the key = %v", err)
	}
	in.Key = ""
	if st, err := s.SaveFediverseSettings(ctx, site.ID, in); err != nil ||
		st.Settings.Key != "social" {
		t.Fatalf("an empty key keeps it: %+v, %v", st, err)
	}
}

func TestFediverseInvalidFileReportsProblemAndOffersDisable(t *testing.T) {
	srv, url := seedFiles(t, map[string]string{
		"pressroom.yml":      contentConfig,
		"content/posts/a.md": "---\ntitle: A\n---\n",
		schema.FediverseFile: "acct: alice@masto.example.com\ninstance: http://nope\n",
	})
	f := fakemasto.New()
	s := fediverseService(t, f, t.TempDir(), newFakeStore())
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	st, err := s.GetFediverseSettings(site.ID)
	if err != nil || st.On || !strings.Contains(st.Problem, "invalid config") {
		t.Fatalf("status = %+v, %v", st, err)
	}
	if err := s.DisableFediverse(context.Background(), site.ID); err != nil {
		t.Fatal(err)
	}
	pushHeld(t, s, site.ID)
	if onServer(t, srv, "main", schema.FediverseFile) != "" {
		t.Fatal("invalid file not removed")
	}
}
