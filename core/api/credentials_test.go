package api

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/hosts"
	"github.com/webxsid/pressroom/core/secrets"
)

// handBuiltGitHubAccount writes a github-app account and its stored tokens
// straight to disk and the store, as a finished sign-in would leave them.
func handBuiltGitHubAccount(t *testing.T, dir string, store *fakeStore, host string, tok storedToken) Account {
	t.Helper()
	a := Account{
		ID: "00000000000000aa", Host: host, Kind: hosts.GitHub, Auth: AuthGitHubApp,
		Username: "octocat", RemoteID: "42", Label: "octocat@" + host, CreatedAt: time.Unix(1_800_000_000, 0).UTC(),
	}
	doc, _ := json.Marshal(accountsDoc{Version: accountsVersion, Accounts: []Account{a}})
	if err := os.WriteFile(filepath.Join(dir, accountsFile), doc, 0o600); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(tok)
	if err := store.Set(secretKey(a.ID), string(b)); err != nil {
		t.Fatal(err)
	}
	return a
}

func TestAccountAuthDefaultsToToken(t *testing.T) {
	srv, u := privateSeed(t)
	_ = srv
	dir, store := t.TempDir(), newFakeStore()
	s := newServiceWith(t, dir, store)
	a := accountFor(t, s, u, testToken1)
	if a.Auth != AuthToken {
		t.Fatalf("AddAccount Auth = %q, want %q", a.Auth, AuthToken)
	}

	// The shape ADR 0009 wrote: no "auth" key.
	raw, err := os.ReadFile(filepath.Join(dir, accountsFile))
	if err != nil {
		t.Fatal(err)
	}
	old := strings.Replace(string(raw), ",\n      \"auth\": \"token\"", "", 1)
	if old == string(raw) || strings.Contains(old, `"auth"`) {
		t.Fatalf("could not build the old file shape from:\n%s", raw)
	}
	if err := os.WriteFile(filepath.Join(dir, accountsFile), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	s = newServiceWith(t, dir, store)
	got := mustAccounts(t, s)
	if len(got) != 1 || got[0].auth() != AuthToken {
		t.Fatalf("old accounts.json loaded as %+v", got)
	}
	site, err := s.AddSite(context.Background(), u, "main", a.ID)
	if err != nil {
		t.Fatalf("AddSite with an account from the old file: %v", err)
	}
	if _, err := s.Sync(context.Background(), site.ID); err != nil {
		t.Fatalf("Sync: %v", err)
	}
}

func TestStoredTokenRoundTrip(t *testing.T) {
	now := time.Unix(1_800_000_000, 0).UTC()
	got := newStoredToken(hosts.Token{Access: "test-access-1", Refresh: "test-refresh-1", ExpiresIn: 8 * time.Hour, RefreshExpiresIn: 4416 * time.Hour}, now)
	if !got.AccessExpires.Equal(now.Add(8*time.Hour)) || !got.RefreshExpires.Equal(now.Add(4416*time.Hour)) {
		t.Fatalf("expiry times = %v, %v", got.AccessExpires, got.RefreshExpires)
	}
	forever := newStoredToken(hosts.Token{Access: "test-access-1"}, now)
	if !forever.AccessExpires.IsZero() || !forever.RefreshExpires.IsZero() {
		t.Fatalf("a token that does not expire got expiry times: %+v", forever)
	}
	if b, _ := json.Marshal(forever); string(b) != `{"access":"test-access-1"}` {
		t.Fatalf("JSON of a token that does not expire = %s", b)
	}

	dir, store := t.TempDir(), newFakeStore()
	s := newServiceWith(t, dir, store)
	if err := s.writeStoredToken("acc", got); err != nil {
		t.Fatal(err)
	}
	back, err := s.readStoredToken("acc")
	if err != nil || back != got {
		t.Fatalf("read back %+v, %v; want %+v", back, err, got)
	}
	if store.len() != 1 {
		t.Fatalf("store holds %d values, want 1", store.len())
	}
	if _, err := s.readStoredToken("missing"); !errors.Is(err, secrets.ErrNotFound) {
		t.Fatalf("read of a missing entry = %v, want secrets.ErrNotFound", err)
	}

	_ = store.Set(secretKey("bad"), "test-access-9 not json")
	_, err = s.readStoredToken("bad")
	if !errors.Is(err, ErrAuth) || strings.Contains(err.Error(), "test-access-9") {
		t.Fatalf("read of a broken entry = %v, want ErrAuth without the value", err)
	}
	_ = store.Set(secretKey("empty"), `{"refresh":"test-refresh-9"}`)
	if _, err := s.readStoredToken("empty"); !errors.Is(err, ErrAuth) {
		t.Fatalf("read of an entry with no access token = %v, want ErrAuth", err)
	}
}

func TestSetAccountTokenRefusedForManagedAccounts(t *testing.T) {
	dir, store := t.TempDir(), newFakeStore()
	a := handBuiltGitHubAccount(t, dir, store, "github.com", storedToken{Access: "test-access-1", Refresh: "test-refresh-1"})
	s := newServiceWith(t, dir, store)
	before, _ := store.Get(secretKey(a.ID))
	if err := s.SetAccountToken(a.ID, "test-token-1"); !errors.Is(err, ErrManagedToken) {
		t.Fatalf("SetAccountToken on a github-app account = %v, want ErrManagedToken", err)
	}
	if after, _ := store.Get(secretKey(a.ID)); after != before {
		t.Fatal("the stored tokens were replaced")
	}
}

func TestGitHubAppAccountSignsGit(t *testing.T) {
	srv, u := seed(t)
	// GitHub wants "x-access-token", never the login, as the git user name.
	srv.RequireAuth("x-access-token", "test-access-1")
	dir, store := t.TempDir(), newFakeStore()
	host := strings.TrimPrefix(strings.TrimSuffix(u, "/site.git"), "http://")
	a := handBuiltGitHubAccount(t, dir, store, host, storedToken{
		Access: "test-access-1", Refresh: "test-refresh-1",
		AccessExpires: time.Now().Add(time.Hour), RefreshExpires: time.Now().Add(1000 * time.Hour),
	})
	s := newServiceWith(t, dir, store)
	site, err := s.AddSite(context.Background(), u, "main", a.ID)
	if err != nil {
		t.Fatalf("AddSite: %v", err)
	}
	if _, err := s.Sync(context.Background(), site.ID); err != nil {
		t.Fatalf("Sync: %v", err)
	}
	noGitHubTokenOnDisk(t, dir)
}

// noGitHubTokenOnDisk fails if any file under dir carries a GitHub test token.
func noGitHubTokenOnDisk(t *testing.T, dir string) {
	t.Helper()
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, _ := os.ReadFile(p)
		for _, n := range []string{"test-access-", "test-refresh-"} {
			if strings.Contains(string(data), n) {
				t.Errorf("%s carries a token", p)
			}
		}
		return nil
	})
}
