package api

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/hosts"
	"github.com/webxsid/pressroom/core/secrets"
)

// TestRealGitHubSignIn runs a real device-flow sign-in against github.com and
// then lists, clones and syncs a repository with the token. It is opt-in
// (hard rule 7) because it needs the network and a person at a browser:
//
//	PRESSROOM_REAL_GITHUB=1 \
//	PRESSROOM_GITHUB_CLIENT_ID=<client ID> \
//	PRESSROOM_GITHUB_REPO=https://github.com/<you>/<repo>.git \
//	[PRESSROOM_GITHUB_APP_SLUG=<app slug>] \
//	[PRESSROOM_GITHUB_UNINSTALLED_REPO=https://github.com/<you>/<repo the app is not on>.git] \
//	[PRESSROOM_GITHUB_WRITE=1] \
//	go test ./core/api/ -run RealGitHub -v -timeout 20m
//
// With PRESSROOM_GITHUB_WRITE=1 it also writes: it publishes a scratch file
// under .pressroom-check/ to the default branch, publishes its removal, and
// discards a second draft, leaving two commits on the default branch. Use a
// test repository.
//
// The GitHub App must be installed on the repository. Tokens stay in memory:
// the test uses an in-memory store and a temp folder, never the keychain.
// Only the user code is printed, which is not a secret.
func TestRealGitHubSignIn(t *testing.T) {
	if os.Getenv("PRESSROOM_REAL_GITHUB") != "1" {
		t.Skip("set PRESSROOM_REAL_GITHUB=1 to sign in to the real GitHub")
	}
	clientID, repo := os.Getenv("PRESSROOM_GITHUB_CLIENT_ID"), os.Getenv("PRESSROOM_GITHUB_REPO")
	if clientID == "" || repo == "" {
		t.Fatal("PRESSROOM_GITHUB_CLIENT_ID and PRESSROOM_GITHUB_REPO are required")
	}
	s, err := New(
		t.TempDir(),
		secrets.NewMemory(),
		Options{
			GitHub: hosts.GitHubConfig{
				ClientID: clientID,
				AppSlug:  os.Getenv("PRESSROOM_GITHUB_APP_SLUG"),
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 16*time.Minute)
	defer cancel()

	si, err := s.StartSignIn(ctx, StartSignInRequest{Host: "github.com"})
	if err != nil {
		t.Fatalf("StartSignIn: %v", err)
	}
	t.Logf(
		"\n\n  Open %s and enter the code %s\n  (waiting until %s)\n",
		si.VerificationURI,
		si.UserCode,
		si.ExpiresAt.Local().Format(time.Kitchen),
	)

	a, err := s.WaitSignIn(ctx, si.ID)
	if err != nil {
		t.Fatalf("WaitSignIn: %v", err)
	}
	t.Logf("signed in as %s (GitHub user ID %s)", a.Username, a.RemoteID)

	list, err := s.ListRepositories(ctx, a.ID)
	if err != nil {
		t.Fatalf("ListRepositories: %v", err)
	}
	t.Logf(
		"%d repositories reachable (truncated %v); install link %q",
		len(list.Repositories),
		list.Truncated,
		list.InstallURL,
	)
	listed := false
	for _, r := range list.Repositories {
		listed = listed || githubRepoKey(r.CloneURL) == githubRepoKey(repo)
	}
	if !listed {
		t.Fatalf(
			"%s is not among the listed repositories; is the GitHub App installed on it?",
			repo,
		)
	}
	if other := os.Getenv("PRESSROOM_GITHUB_UNINSTALLED_REPO"); other != "" {
		// Records what git really answers for a repository the app is not on.
		_, err := s.RemoteInfo(ctx, other, a.ID)
		if !errors.Is(err, ErrAppNotInstalled) {
			t.Fatalf(
				"RemoteInfo on a repository the app is not installed on = %v, want ErrAppNotInstalled",
				err,
			)
		}
		t.Logf(
			"not installed: ErrAuth %v, ErrRepoNotFound %v: %v",
			errors.Is(err, ErrAuth),
			errors.Is(err, gitsync.ErrRepoNotFound),
			err,
		)
	}

	// This is the check that "x-access-token" is the right git user name for
	// a GitHub App user token: GitHub's docs do not state it.
	info, err := s.RemoteInfo(ctx, repo, a.ID)
	if err != nil {
		t.Fatalf("RemoteInfo: %v (is the GitHub App installed on this repository?)", err)
	}
	t.Logf("default branch %q, %d branches", info.DefaultBranch, len(info.Branches))
	if info.DefaultBranch == "" {
		t.Fatal("the repository is empty; use one with a commit")
	}
	site, err := s.AddSite(ctx, repo, info.DefaultBranch, a.ID, "")
	if err != nil {
		t.Fatalf("AddSite: %v", err)
	}
	res, err := s.Sync(ctx, site.ID)
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	t.Logf("cloned and synced at %s", res.MainRev)

	if os.Getenv("PRESSROOM_GITHUB_WRITE") == "1" {
		realPublishCheck(ctx, t, s, site.ID, a)
	}
}

// realPublishCheck publishes and discards drafts on the real repository.
func realPublishCheck(ctx context.Context, t *testing.T, s *Service, siteID string, a Account) {
	sr, err := s.openRepo(siteID)
	if err != nil {
		t.Fatal(err)
	}
	sr.mu.Lock()
	defer sr.mu.Unlock()
	repo := sr.repo
	author := commitAuthor(&a, time.Now())
	stamp := time.Now().UTC().Format("20060102-150405")
	file := ".pressroom-check/" + stamp + ".md"
	draft := func(name string, content []byte) string {
		t.Helper()
		rev, err := savePushed(
			repo,
			ctx,
			name,
			gitsync.Change{
				Message: "check " + name,
				Author:  author,
				Files:   map[string][]byte{file: content},
			},
		)
		if err != nil {
			t.Fatalf("SaveDraft %s: %v", name, err)
		}
		return rev
	}

	rev := draft("check/"+stamp, []byte("published by the real-host check\n"))
	if _, err := repo.Publish(ctx, "check/"+stamp, rev, "Check: publish "+file, author); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	t.Logf("published %s", file)

	rev = draft("check/"+stamp+"-discard", []byte("never published\n"))
	if _, err := repo.Publish(ctx, "check/"+stamp+"-discard", "0000000000000000000000000000000000000000", "stale", author); !errors.Is(
		err,
		gitsync.ErrConflict,
	) {
		t.Fatalf("Publish with a stale rev = %v, want ErrConflict", err)
	}
	if err := repo.DiscardDraft(ctx, "check/"+stamp+"-discard", rev); err != nil {
		t.Fatalf("DiscardDraft: %v", err)
	}
	t.Log("discarded a draft; a stale publish was refused")

	// An image-only draft that claims the scratch file, discarded again.
	img := ".pressroom-check/" + stamp + ".png"
	rev, err = savePushed(repo, ctx, "check/"+stamp+"-image", gitsync.Change{
		Message: "check image", Author: author, From: mustMain(t, repo),
		Files: map[string][]byte{img: []byte("\x89PNG\r\n\x1a\nnot really")}, Touch: []string{file},
	})
	if err != nil {
		t.Fatalf("SaveDraft image: %v", err)
	}
	if err := repo.DiscardDraft(ctx, "check/"+stamp+"-image", rev); err != nil {
		t.Fatalf("DiscardDraft image: %v", err)
	}
	t.Log("added an image to a draft and discarded it")

	rev = draft("check/"+stamp+"-remove", nil)
	if _, err := repo.Publish(ctx, "check/"+stamp+"-remove", rev, "Check: remove "+file, author); err != nil {
		t.Fatalf("Publish removal: %v", err)
	}
	if err := repo.Fetch(ctx); err != nil {
		t.Fatal(err)
	}
	if ds, err := repo.ListDrafts(); err != nil {
		t.Fatal(err)
	} else {
		for _, d := range ds {
			if strings.HasPrefix(d.Name, "check/"+stamp) {
				t.Fatalf("draft %s left behind", d.Name)
			}
		}
	}
	t.Logf("removed %s; no check drafts left", file)
}

func mustMain(t *testing.T, r *gitsync.Repo) string {
	t.Helper()
	rev, err := r.MainRev()
	if err != nil {
		t.Fatal(err)
	}
	return rev
}
