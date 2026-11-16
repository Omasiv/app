package api

import (
	"context"
	"os"
	"testing"
	"time"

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
//	go test ./core/api/ -run RealGitHub -v -timeout 20m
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
	s, err := New(t.TempDir(), secrets.NewMemory(), Options{GitHub: hosts.GitHubConfig{ClientID: clientID}})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 16*time.Minute)
	defer cancel()

	si, err := s.StartSignIn(ctx, StartSignInRequest{Host: "github.com"})
	if err != nil {
		t.Fatalf("StartSignIn: %v", err)
	}
	t.Logf("\n\n  Open %s and enter the code %s\n  (waiting until %s)\n", si.VerificationURI, si.UserCode, si.ExpiresAt.Local().Format(time.Kitchen))

	a, err := s.WaitSignIn(ctx, si.ID)
	if err != nil {
		t.Fatalf("WaitSignIn: %v", err)
	}
	t.Logf("signed in as %s (GitHub user ID %s)", a.Username, a.RemoteID)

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
	site, err := s.AddSite(ctx, repo, info.DefaultBranch, a.ID)
	if err != nil {
		t.Fatalf("AddSite: %v", err)
	}
	res, err := s.Sync(ctx, site.ID)
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	t.Logf("cloned and synced at %s", res.MainRev)
}
