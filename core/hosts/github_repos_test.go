package hosts_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/webxsid/pressroom/core/hosts"
	"github.com/webxsid/pressroom/core/internal/fakegithub"
)

func addRepos(gh *fakegithub.Server, inst int64, owner string, n int) {
	for i := range n {
		gh.AddRepo(
			inst,
			fakegithub.Repo{
				ID:    int64(inst*10000) + int64(i),
				Owner: owner,
				Name:  fmt.Sprintf("repo-%03d", i),
				Push:  true,
			},
		)
	}
}

func TestInstallationsPaginate(t *testing.T) {
	gh, g, tok := signedIn(t)
	gh.AddInstallation("octocat", "User", true)
	gh.AddInstallation("acme", "Organization", false)
	gh.AddInstallation("other", "Organization", false)
	gh.SetPerPage(2)
	got, truncated, err := g.Installations(context.Background(), tok.Access)
	if err != nil || truncated || len(got) != 3 {
		t.Fatalf("Installations = %d, %v, %v; want 3, false, nil", len(got), truncated, err)
	}
	if got[0] != (hosts.Installation{ID: 1000, Account: "octocat", AccountType: "User", AllRepositories: true}) ||
		got[1].Account != "acme" ||
		got[1].AllRepositories {
		t.Fatalf("Installations = %+v", got)
	}
	if n := gh.ListRequests("/user/installations"); n != 2 {
		t.Fatalf("%d requests, want 2", n)
	}
}

func TestInstallationReposPaginate(t *testing.T) {
	gh, g, tok := signedIn(t)
	inst := gh.AddInstallation("octocat", "User", true)
	addRepos(gh, inst, "octocat", 250)
	got, truncated, err := g.InstallationRepos(context.Background(), tok.Access, inst, 1000)
	if err != nil || truncated || len(got) != 250 {
		t.Fatalf("InstallationRepos = %d, %v, %v; want 250, false, nil", len(got), truncated, err)
	}
	path := fmt.Sprintf("/user/installations/%d/repositories", inst)
	if n := gh.ListRequests(path); n != 3 {
		t.Fatalf("%d requests, want 3 (100 per page)", n)
	}
}

func TestInstallationReposLimit(t *testing.T) {
	gh, g, tok := signedIn(t)
	inst := gh.AddInstallation("octocat", "User", true)
	addRepos(gh, inst, "octocat", 250)
	got, truncated, err := g.InstallationRepos(context.Background(), tok.Access, inst, 120)
	if err != nil || !truncated || len(got) != 120 {
		t.Fatalf("InstallationRepos = %d, %v, %v; want 120, true, nil", len(got), truncated, err)
	}
	if n := gh.ListRequests(fmt.Sprintf("/user/installations/%d/repositories", inst)); n != 2 {
		t.Fatalf("%d requests, want 2 (no page beyond the one that reached the limit)", n)
	}
	// The limit falls on a page boundary and more pages exist: truncated.
	got, truncated, err = g.InstallationRepos(context.Background(), tok.Access, inst, 100)
	if err != nil || !truncated || len(got) != 100 {
		t.Fatalf("limit on a page boundary = %d, %v, %v; want 100, true", len(got), truncated, err)
	}
	// Exactly at the limit with nothing more: not truncated.
	got, truncated, err = g.InstallationRepos(context.Background(), tok.Access, inst, 250)
	if err != nil || truncated || len(got) != 250 {
		t.Fatalf("at the limit = %d, %v, %v", len(got), truncated, err)
	}
}

func TestNextLinkOffOrigin(t *testing.T) { // Review Focus 1
	var hits atomic.Int32
	evil := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total_count":0,"installations":[],"repositories":[]}`))
	}))
	defer evil.Close()
	gh, g, tok := signedIn(t)
	inst := gh.AddInstallation("octocat", "User", true)
	gh.AddInstallation("acme", "Organization", true)
	addRepos(gh, inst, "octocat", 5)
	gh.SetPerPage(1)
	gh.SetNextLinkHost(strings.TrimPrefix(evil.URL, "http://"))
	ctx := context.Background()
	if _, _, err := g.Installations(ctx, tok.Access); err == nil {
		t.Error("Installations followed a next link to another host")
	} else {
		noSecrets(t, "Installations", err, tok.Access)
	}
	if _, _, err := g.InstallationRepos(ctx, tok.Access, inst, 100); err == nil {
		t.Error("InstallationRepos followed a next link to another host")
	}
	if n := hits.Load(); n != 0 {
		t.Fatalf("the other host received %d requests", n)
	}
}

func TestRepoFields(t *testing.T) {
	gh, g, tok := signedIn(t)
	inst := gh.AddInstallation("acme", "Organization", false)
	gh.AddRepo(
		inst,
		fakegithub.Repo{
			ID:            9,
			Owner:         "acme",
			Name:          "site",
			DefaultBranch: "trunk",
			Private:       true,
			Archived:      true,
			Push:          false,
		},
	)
	got, _, err := g.InstallationRepos(context.Background(), tok.Access, inst, 10)
	if err != nil || len(got) != 1 {
		t.Fatalf("InstallationRepos = %+v, %v", got, err)
	}
	want := hosts.Repository{
		ID: 9, FullName: "acme/site", Owner: "acme", Name: "site",
		CloneURL: "https://github.com/acme/site.git", HTMLURL: "https://github.com/acme/site",
		DefaultBranch: "trunk", Private: true, Archived: true, CanPush: false,
	}
	if got[0] != want {
		t.Fatalf("repo = %+v\nwant   %+v", got[0], want)
	}
}

func TestListUnauthorized(t *testing.T) {
	gh, g, _ := signedIn(t)
	inst := gh.AddInstallation("octocat", "User", true)
	ctx := context.Background()
	if _, _, err := g.Installations(ctx, "test-access-dead"); !errors.Is(
		err,
		hosts.ErrUnauthorized,
	) {
		t.Errorf("Installations with a dead token = %v, want ErrUnauthorized", err)
	}
	if _, _, err := g.InstallationRepos(ctx, "test-access-dead", inst, 10); !errors.Is(
		err,
		hosts.ErrUnauthorized,
	) {
		t.Errorf("InstallationRepos with a dead token = %v, want ErrUnauthorized", err)
	}
}

func TestListErrorsQuoteNothing(t *testing.T) {
	for _, status := range []int{403, 404, 500} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"message":"no: ` + r.Header.Get("Authorization") + `"}`))
		}))
		g := hosts.NewGitHub(
			hosts.GitHubConfig{ClientID: clientID, LoginURL: srv.URL, APIURL: srv.URL},
			nil,
		)
		_, _, err := g.Installations(context.Background(), "test-access-SECRET")
		if err == nil || errors.Is(err, hosts.ErrUnauthorized) {
			t.Errorf("HTTP %d: Installations = %v, want a plain error", status, err)
		}
		noSecrets(t, fmt.Sprint("HTTP ", status), err, "SECRET")
		_, _, err = g.InstallationRepos(context.Background(), "test-access-SECRET", 1, 10)
		if err == nil {
			t.Errorf("HTTP %d: InstallationRepos = nil error", status)
		}
		noSecrets(t, fmt.Sprint("HTTP ", status), err, "SECRET")
		srv.Close()
	}
}

func TestInstallURL(t *testing.T) {
	if got := hosts.NewGitHub(hosts.GitHubConfig{AppSlug: "pressroom-dev"}, nil).InstallURL(); got != "https://github.com/apps/pressroom-dev/installations/new" {
		t.Errorf("InstallURL = %q", got)
	}
	if got := hosts.NewGitHub(hosts.GitHubConfig{}, nil).InstallURL(); got != "" {
		t.Errorf("InstallURL with no slug = %q, want empty", got)
	}
}

func TestInstallationsCapped(t *testing.T) {
	gh, g, tok := signedIn(t)
	for i := range 101 {
		gh.AddInstallation(fmt.Sprintf("org-%03d", i), "Organization", true)
	}
	got, truncated, err := g.Installations(context.Background(), tok.Access)
	if err != nil || !truncated || len(got) != 100 {
		t.Fatalf("Installations = %d, %v, %v; want 100, true, nil", len(got), truncated, err)
	}
}

// A page with nothing on it but a next link ends the listing with an error,
// instead of paging forever.
func TestEmptyPagesEndTheListing(t *testing.T) {
	gh, g, tok := signedIn(t)
	inst := gh.AddInstallation("octocat", "User", true)
	gh.SetEmptyPagesForever(true)
	ctx := context.Background()
	if _, _, err := g.Installations(ctx, tok.Access); err == nil {
		t.Error("Installations accepted an endless run of empty pages")
	}
	if _, _, err := g.InstallationRepos(ctx, tok.Access, inst, 1000); err == nil {
		t.Error("InstallationRepos accepted an endless run of empty pages")
	}
	if n := gh.ListRequests("/user/installations"); n > 2 {
		t.Errorf("%d installation pages fetched", n)
	}
}
