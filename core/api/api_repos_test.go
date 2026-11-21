package api

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/hosts"
	"github.com/webxsid/pressroom/core/internal/fakegithub"
)

// installedOn installs the fake app with the world's site repository (and
// any extra repositories) and returns the installation ID.
func installedOn(w *githubWorld, extra ...fakegithub.Repo) int64 {
	inst := w.gh.AddInstallation("octocat", "User", false)
	w.gh.AddRepo(
		inst,
		fakegithub.Repo{ID: 1, Owner: "octocat", Name: "site", CloneURL: w.url, Push: true},
	)
	for _, r := range extra {
		w.gh.AddRepo(inst, r)
	}
	return inst
}

func TestListRepositories(t *testing.T) {
	w, a, _ := signedInSite(t) // the site for w.url is already added
	installedOn(w, fakegithub.Repo{ID: 3, Owner: "octocat", Name: "Zeta", Archived: true})
	org := w.gh.AddInstallation("acme", "Organization", true)
	w.gh.AddRepo(
		org,
		fakegithub.Repo{ID: 2, Owner: "acme", Name: "blog", Private: true, Push: true},
	)
	w.gh.AddRepo(
		org,
		fakegithub.Repo{ID: 3, Owner: "octocat", Name: "Zeta", Archived: true},
	) // also via the org: listed once

	got, err := w.s.ListRepositories(context.Background(), a.ID)
	if err != nil {
		t.Fatalf("ListRepositories: %v", err)
	}
	var names []string
	for _, r := range got.Repositories {
		names = append(names, r.FullName)
	}
	if strings.Join(names, ",") != "acme/blog,octocat/site,octocat/Zeta" {
		t.Fatalf(
			"repositories = %v, want acme/blog, octocat/site, octocat/Zeta (once each, sorted ignoring case)",
			names,
		)
	}
	blog, site, zeta := got.Repositories[0], got.Repositories[1], got.Repositories[2]
	if !blog.Private || !blog.CanPush || blog.Added ||
		blog.CloneURL != "https://github.com/acme/blog.git" ||
		blog.DefaultBranch != "main" {
		t.Errorf("blog = %+v", blog)
	}
	if !site.Added || site.CloneURL != w.url {
		t.Errorf("site = %+v, want Added for the site that uses %s", site, w.url)
	}
	if !zeta.Archived || zeta.CanPush {
		t.Errorf("Zeta = %+v", zeta)
	}
	if got.InstallURL != w.gh.LoginURL()+"/apps/test-app/installations/new" || got.Truncated {
		t.Errorf("InstallURL = %q, Truncated = %v", got.InstallURL, got.Truncated)
	}
}

func TestListRepositoriesEmpty(t *testing.T) {
	w := githubSeed(t)
	a := githubAccount(t, w, "octocat", 42)
	got, err := w.s.ListRepositories(context.Background(), a.ID)
	if err != nil || got.Repositories == nil || len(got.Repositories) != 0 || got.InstallURL == "" {
		t.Fatalf(
			"ListRepositories with no installation = %+v, %v; want an empty, non-nil list and the install link",
			got,
			err,
		)
	}
}

func TestListRepositoriesTruncated(t *testing.T) {
	w := githubSeed(t)
	a := githubAccount(t, w, "octocat", 42)
	for i := range 3 {
		inst := w.gh.AddInstallation(fmt.Sprint("org", i), "Organization", true)
		for j := range 400 {
			w.gh.AddRepo(
				inst,
				fakegithub.Repo{
					ID:    int64(i*1000 + j),
					Owner: fmt.Sprint("org", i),
					Name:  fmt.Sprint("r", j),
				},
			)
		}
	}
	got, err := w.s.ListRepositories(context.Background(), a.ID)
	if err != nil || len(got.Repositories) != maxRepositories || !got.Truncated {
		t.Fatalf(
			"1 200 repositories = %d listed, truncated %v, %v; want %d and true",
			len(got.Repositories),
			got.Truncated,
			err,
			maxRepositories,
		)
	}
}

func TestListRepositoriesRefreshes(t *testing.T) { // Review Focus 5
	w, a, _ := signedInSite(t)
	installedOn(w)
	w.clock.Advance(7*time.Hour + 58*time.Minute)
	got, err := w.s.ListRepositories(context.Background(), a.ID)
	if err != nil || len(got.Repositories) != 1 {
		t.Fatalf("ListRepositories near expiry = %+v, %v", got, err)
	}
	if n := refreshes(w); n != 1 {
		t.Fatalf("%d refreshes, want 1", n)
	}
}

func TestListRepositoriesDeadSignIn(t *testing.T) {
	w, a, _ := signedInSite(t)
	installedOn(w)
	w.gh.KillRefreshToken("test-refresh-1")
	w.clock.Advance(9 * time.Hour)
	if _, err := w.s.ListRepositories(context.Background(), a.ID); !errors.Is(err, ErrAuth) {
		t.Fatalf("ListRepositories with a dead sign-in = %v, want ErrAuth", err)
	}
}

func TestListRepositoriesTokenAccount(t *testing.T) {
	w := githubSeed(t)
	a, err := w.s.AddAccount(AddAccountRequest{Host: w.host, Token: "test-token-1"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.s.ListRepositories(context.Background(), a.ID); !errors.Is(
		err,
		ErrNotImplemented,
	) {
		t.Fatalf("ListRepositories for a token account = %v, want ErrNotImplemented", err)
	}
	if _, err := w.s.ListRepositories(context.Background(), "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ListRepositories for an unknown account = %v, want ErrNotFound", err)
	}
}

func TestAddSiteNotInstalled(t *testing.T) { // Review Focus 3, 4
	w := githubSeed(t)
	a := githubAccount(t, w, "octocat", 42)
	installedOn(w)
	missing := w.git.URL(
		"octocat/second",
	) // the owner's installation exists but does not include it
	ctx := context.Background()

	_, remoteErr := w.s.RemoteInfo(ctx, missing, a.ID)
	_, addErr := w.s.AddSite(ctx, missing, "main", a.ID, "")
	for name, err := range map[string]error{"RemoteInfo": remoteErr, "AddSite": addErr} {
		if !errors.Is(err, ErrAppNotInstalled) {
			t.Fatalf(
				"%s for a repository the app cannot see = %v, want ErrAppNotInstalled",
				name,
				err,
			)
		}
		msg := err.Error()
		if !strings.Contains(msg, "octocat/second") || !strings.Contains(msg, "not found, or") ||
			!strings.Contains(msg, w.gh.LoginURL()+"/apps/test-app/installations/new") {
			t.Errorf(
				"%s message = %q; want the repository, \"not found or\" and the install link",
				name,
				msg,
			)
		}
		noGitHubToken(t, name, err)
	}
	if sites, _ := w.s.ListSites(); len(sites) != 0 {
		t.Fatalf("a site was added: %+v", sites)
	}
	// A listed repository works as before.
	if _, err := w.s.RemoteInfo(ctx, w.url, a.ID); err != nil {
		t.Fatalf("RemoteInfo for an installed repository: %v", err)
	}
}

func TestNotInstalledOnlyWhenNotListed(t *testing.T) {
	w := githubSeed(t)
	a := githubAccount(t, w, "octocat", 42)
	installedOn(w)
	ctx := context.Background()
	refused := fmt.Errorf("api: remote info: %w: refused", ErrAuth)

	// Listed: the app is installed, so the refusal is something else; unchanged.
	if got := w.s.explainNotInstalled(ctx, &a, w.url, refused); got != refused {
		t.Errorf("a refusal for a listed repository became %v", got)
	}
	// Not listed: explained, and still ErrAuth.
	got := w.s.explainNotInstalled(ctx, &a, w.git.URL("octocat/other"), refused)
	if !errors.Is(got, ErrAppNotInstalled) || !errors.Is(got, ErrAuth) {
		t.Errorf(
			"a refusal for an unlisted repository = %v, want ErrAppNotInstalled and ErrAuth",
			got,
		)
	}
	// Other failures, token accounts and anonymous use are left alone.
	other := errors.New("network down")
	if got := w.s.explainNotInstalled(ctx, &a, w.git.URL("other"), other); got != other {
		t.Errorf("a network failure became %v", got)
	}
	tokenAcc := Account{ID: "t", Host: w.host, Kind: hosts.GitHub, Auth: AuthToken}
	if got := w.s.explainNotInstalled(ctx, &tokenAcc, w.git.URL("other"), refused); got != refused {
		t.Errorf("a token account's refusal became %v", got)
	}
	if got := w.s.explainNotInstalled(ctx, nil, w.git.URL("other"), refused); got != refused {
		t.Errorf("an anonymous refusal became %v", got)
	}
}

func TestAddSiteNotInstalledListingFails(t *testing.T) {
	w := githubSeed(t)
	a := githubAccount(t, w, "octocat", 42)
	installedOn(w)
	w.gh.FailNext(1000, 500)
	_, err := w.s.RemoteInfo(context.Background(), w.git.URL("octocat/second"), a.ID)
	if err == nil || errors.Is(err, ErrAppNotInstalled) {
		t.Fatalf("RemoteInfo when the listing fails = %v, want the original error", err)
	}
}

func TestAddSiteFlowEndToEnd(t *testing.T) {
	w := githubSeed(t)
	installedOn(w)
	p := pace(w)
	ctx := context.Background()

	si := start(t, w, "")
	p.at[1] = func() { w.gh.Approve(si.UserCode, "octocat", 42) }
	a, err := w.s.WaitSignIn(ctx, si.ID)
	if err != nil {
		t.Fatalf("WaitSignIn: %v", err)
	}
	list, err := w.s.ListRepositories(ctx, a.ID)
	if err != nil || len(list.Repositories) != 1 || list.Repositories[0].Added {
		t.Fatalf("ListRepositories = %+v, %v", list, err)
	}
	repo := list.Repositories[0]
	info, err := w.s.RemoteInfo(ctx, repo.CloneURL, a.ID)
	if err != nil || info.DefaultBranch != "main" {
		t.Fatalf("RemoteInfo = %+v, %v", info, err)
	}
	site, err := w.s.AddSite(ctx, repo.CloneURL, info.DefaultBranch, a.ID, "")
	if err != nil {
		t.Fatalf("AddSite: %v", err)
	}
	mustSync(t, w.s, site.ID, "after adding")
	if sites, _ := w.s.ListSites(); len(sites) != 1 || sites[0].AccountID != a.ID {
		t.Fatalf("ListSites = %+v", sites)
	}
	list, err = w.s.ListRepositories(ctx, a.ID)
	if err != nil || !list.Repositories[0].Added {
		t.Fatalf("after AddSite the repository is not marked added: %+v, %v", list, err)
	}
	noGitHubTokenOnDisk(t, w.dir)
}

// Exactly maxRepositories in the first installation and more in a second:
// the second is never fetched, and the list says it was cut short.
func TestListRepositoriesFullAfterOneInstallation(t *testing.T) {
	w := githubSeed(t)
	a := githubAccount(t, w, "octocat", 42)
	first := w.gh.AddInstallation("big", "Organization", true)
	for j := range maxRepositories {
		w.gh.AddRepo(
			first,
			fakegithub.Repo{ID: int64(j + 1), Owner: "big", Name: fmt.Sprint("r", j)},
		)
	}
	second := w.gh.AddInstallation("small", "Organization", true)
	w.gh.AddRepo(second, fakegithub.Repo{ID: 99999, Owner: "small", Name: "one"})
	got, err := w.s.ListRepositories(context.Background(), a.ID)
	if err != nil || len(got.Repositories) != maxRepositories || !got.Truncated {
		t.Fatalf(
			"= %d listed, truncated %v, %v; want %d and true",
			len(got.Repositories),
			got.Truncated,
			err,
			maxRepositories,
		)
	}
	if n := w.gh.ListRequests(fmt.Sprintf("/user/installations/%d/repositories", second)); n != 0 {
		t.Fatalf("the second installation was fetched %d times after the budget was spent", n)
	}
}

// The check asks only about the URL's owner: with no installation on that
// owner, no repository list is fetched at all.
func TestNotInstalledChecksOnlyTheOwner(t *testing.T) { // review: cost of the check
	w := githubSeed(t)
	a := githubAccount(t, w, "octocat", 42)
	inst := installedOn(w)
	for i := range 99 {
		w.gh.AddInstallation(fmt.Sprint("org", i), "Organization", true)
	}
	_, err := w.s.RemoteInfo(context.Background(), w.git.URL("someone/blog"), a.ID)
	if !errors.Is(err, ErrAppNotInstalled) || !strings.Contains(err.Error(), "someone/blog") {
		t.Fatalf("RemoteInfo for an owner with no installation = %v, want ErrAppNotInstalled", err)
	}
	if n := w.gh.ListRequests(fmt.Sprintf("/user/installations/%d/repositories", inst)); n != 0 {
		t.Fatalf("%d repository requests for another owner's installation", n)
	}
	if n := w.gh.ListRequests("/user/installations"); n != 1 {
		t.Fatalf("%d installation requests, want 1", n)
	}
	// The owner's installation covers all repositories: installed, so the
	// original failure stands.
	all := w.gh.AddInstallation("acme", "Organization", true)
	_, err = w.s.RemoteInfo(context.Background(), w.git.URL("ACME/missing"), a.ID)
	if err == nil || errors.Is(err, ErrAppNotInstalled) {
		t.Fatalf(
			"RemoteInfo under an all-repositories installation = %v, want the original error",
			err,
		)
	}
	if n := w.gh.ListRequests(fmt.Sprintf("/user/installations/%d/repositories", all)); n != 0 {
		t.Fatalf("an all-repositories installation's list was fetched %d times", n)
	}
}

// A cut-short list cannot prove the app is not installed.
func TestNotInstalledUnknownWhenTruncated(t *testing.T) {
	w := githubSeed(t)
	a := githubAccount(t, w, "octocat", 42)
	inst := w.gh.AddInstallation("octocat", "User", false)
	for j := range maxRepositories {
		w.gh.AddRepo(
			inst,
			fakegithub.Repo{ID: int64(j + 10), Owner: "octocat", Name: fmt.Sprint("r", j)},
		)
	}
	w.gh.AddRepo(inst, fakegithub.Repo{ID: 5, Owner: "octocat", Name: "zzz-last"})
	_, err := w.s.RemoteInfo(context.Background(), w.git.URL("octocat/zzz-last"), a.ID)
	if err == nil || errors.Is(err, ErrAppNotInstalled) {
		t.Fatalf(
			"RemoteInfo for a repository beyond the listing cap = %v, want the original error",
			err,
		)
	}
}

// Git refusing the token (not a 404) is explained too, and a failed sync of
// an added site gets the same answer.
func TestRefusedTokenAndSyncAreExplained(t *testing.T) { // Review Focus 3
	w, _, site := signedInSite(t)
	w.gh.RemoveInstallations() // uninstalled after the site was added
	w.git.RequireAuth("x-access-token", "only-another-token")
	_, err := w.s.Sync(context.Background(), site.ID)
	if !errors.Is(err, ErrAppNotInstalled) || !errors.Is(err, ErrAuth) ||
		!strings.Contains(err.Error(), "octocat/site") {
		t.Fatalf(
			"Sync refused for a repository the app is not on = %v, want ErrAppNotInstalled and ErrAuth",
			err,
		)
	}
	noGitHubToken(t, "Sync", err)
}

// GitHub lets a user token read a public repository the app is not installed
// on (seen in the real-host run, 2026-11-16). Reading works, publishing would
// not, so such a repository is refused up front rather than failing later.
func TestReadableRepoWithoutAppIsRefused(t *testing.T) {
	w := githubSeed(t)
	a := githubAccount(t, w, "octocat", 42)
	installedOn(w)
	public := w.repoAt(
		t,
		"someone/public",
		"test-access-1",
	) // the git server accepts the token: readable
	ctx := context.Background()
	before := len(mustAccounts(t, w.s))

	_, remoteErr := w.s.RemoteInfo(ctx, public, a.ID)
	_, addErr := w.s.AddSite(ctx, public, "main", a.ID, "")
	for name, err := range map[string]error{"RemoteInfo": remoteErr, "AddSite": addErr} {
		if !errors.Is(err, ErrAppNotInstalled) || errors.Is(err, ErrAuth) {
			t.Fatalf(
				"%s for a readable repository the app is not on = %v, want ErrAppNotInstalled and not ErrAuth",
				name,
				err,
			)
		}
		if msg := err.Error(); !strings.Contains(msg, "someone/public") ||
			!strings.Contains(msg, "installations/new") ||
			!strings.Contains(msg, "without an account") {
			t.Errorf("%s message = %q", name, msg)
		}
	}
	if sites, _ := w.s.ListSites(); len(sites) != 0 || len(mustAccounts(t, w.s)) != before {
		t.Fatalf("something was added: %+v", sites)
	}
	if left, _ := os.ReadDir(filepath.Join(w.dir, "sites")); len(left) != 0 {
		t.Fatalf("the refused clone was left on disk: %d entries", len(left))
	}
	// The installed repository still works, and only the owner's installation was asked.
	if _, err := w.s.RemoteInfo(ctx, w.url, a.ID); err != nil {
		t.Fatalf("RemoteInfo for an installed repository: %v", err)
	}
}
