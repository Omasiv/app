package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/hosts"
	"github.com/webxsid/pressroom/core/internal/testgit"
)

const (
	testToken1 = "test-token-1"
	testToken2 = "test-token-2"
)

// privateSeed is seed with a server that demands the generic user name "git"
// and testToken1.
func privateSeed(t *testing.T) (*testgit.Server, string) {
	t.Helper()
	s, u := seed(t)
	s.RequireAuth("git", testToken1)
	return s, u
}

// accountFor adds a generic account for the host of rawURL.
func accountFor(t *testing.T, s *Service, rawURL, token string) Account {
	t.Helper()
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.AddAccount(AddAccountRequest{Host: u.Host, Kind: hosts.Generic, Token: token})
	if err != nil {
		t.Fatalf("AddAccount: %v", err)
	}
	return a
}

// noToken fails if err's message carries a test token or its basic-auth form.
func noToken(t *testing.T, what string, err error) {
	t.Helper()
	if err == nil {
		return
	}
	for _, s := range leakNeedles() {
		if strings.Contains(err.Error(), s) {
			t.Errorf("%s: error carries the token: %v", what, err)
		}
	}
}

func leakNeedles() []string {
	return []string{
		"test-token-",
		base64.StdEncoding.EncodeToString([]byte("git:" + testToken1)),
		base64.StdEncoding.EncodeToString([]byte("git:" + testToken2)),
	}
}

// noTokenOnDisk fails if any file under dir carries a test token.
func noTokenOnDisk(t *testing.T, dir string) {
	t.Helper()
	files := 0
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		files++
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, n := range leakNeedles() {
			if strings.Contains(string(data), n) {
				t.Errorf("%s carries the token", p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if files == 0 {
		t.Fatal("walked no files")
	}
}

func TestAddPrivateSiteWithAccount(t *testing.T) {
	_, u := privateSeed(t)
	dir, store := t.TempDir(), newFakeStore()
	s := newServiceWith(t, dir, store)
	ctx := context.Background()

	_, err := s.AddSite(ctx, u, "main", "", "")
	if !errors.Is(err, ErrAuth) || !errors.Is(err, gitsync.ErrAuth) {
		t.Fatalf("AddSite without an account = %v, want ErrAuth", err)
	}
	if left, _ := os.ReadDir(filepath.Join(dir, "sites")); len(left) != 0 {
		t.Fatalf("clone folders left after a refused AddSite: %v", left)
	}
	if _, err := s.AddSite(ctx, u, "main", "nope", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("AddSite with an unknown account = %v, want ErrNotFound", err)
	}

	a := accountFor(t, s, u, testToken1)
	site, err := s.AddSite(ctx, u, "main", a.ID, "")
	if err != nil {
		t.Fatalf("AddSite with the account: %v", err)
	}
	if site.AccountID != a.ID {
		t.Fatalf("site.AccountID = %q, want %q", site.AccountID, a.ID)
	}
	if _, err := s.Sync(ctx, site.ID); err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if sc, err := s.GetSchema(site.ID); err != nil || len(sc.Collections) == 0 {
		t.Fatalf("GetSchema = %+v, %v", sc, err)
	}

	restarted := newServiceWith(t, dir, store)
	want := pushPostAs(t, u, "while-closed.md")
	res, err := restarted.Sync(ctx, site.ID)
	if err != nil {
		t.Fatalf("Sync after restart: %v", err)
	}
	if res.MainRev != want || res.Site.AccountID != a.ID {
		t.Fatalf("Sync after restart = %+v, want rev %s", res, want)
	}
	noTokenOnDisk(t, dir)
}

// pushPostAs is pushPost against the private seed.
func pushPostAs(t *testing.T, u, name string) string {
	t.Helper()
	return pushPost(t, strings.Replace(u, "http://", "http://git:"+testToken1+"@", 1), name)
}

func TestRemoteInfo(t *testing.T) {
	srv, u := seed(t)
	w := t.TempDir()
	cli(t, w, "clone", u, ".")
	cli(t, w, "push", "origin", "HEAD:refs/heads/next")
	srv.RequireAuth("git", testToken1)
	s := newServiceWith(t, t.TempDir(), newFakeStore())
	ctx := context.Background()
	a := accountFor(t, s, u, testToken1)

	got, err := s.RemoteInfo(ctx, u, a.ID)
	if err != nil {
		t.Fatalf("RemoteInfo: %v", err)
	}
	if want := (RemoteInfo{DefaultBranch: "main", Branches: []string{"main", "next"}}); !reflect.DeepEqual(
		got,
		want,
	) {
		t.Fatalf("RemoteInfo = %+v, want %+v", got, want)
	}
	if _, err := s.RemoteInfo(ctx, u, ""); !errors.Is(err, ErrAuth) {
		t.Fatalf("RemoteInfo without an account = %v, want ErrAuth", err)
	}
	if _, err := s.RemoteInfo(ctx, u, "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("RemoteInfo with an unknown account = %v, want ErrNotFound", err)
	}
	if _, err := s.RemoteInfo(ctx, strings.Replace(u, "http://", "http://git:"+testToken1+"@", 1), ""); !errors.Is(
		err,
		ErrCredentialsInURL,
	) {
		t.Fatalf("RemoteInfo with credentials in the URL = %v, want ErrCredentialsInURL", err)
	}
	if _, err := s.RemoteInfo(ctx, "  ", ""); err == nil {
		t.Fatal("RemoteInfo with no URL = nil error")
	}

	empty := srv.InitBare("empty")
	got, err = s.RemoteInfo(ctx, empty, a.ID)
	if err != nil {
		t.Fatalf("RemoteInfo of an empty repository: %v", err)
	}
	if b, _ := json.Marshal(got); string(b) != `{"defaultBranch":"","branches":[]}` {
		t.Fatalf("empty repository JSON = %s", b)
	}
}

func TestTokenReplacedWhileRunning(t *testing.T) { // Review Focus 3
	srv, u := privateSeed(t)
	dir := t.TempDir()
	s := newServiceWith(t, dir, newFakeStore())
	ctx := context.Background()
	a := accountFor(t, s, u, testToken1)
	site, err := s.AddSite(ctx, u, "main", a.ID, "")
	if err != nil {
		t.Fatal(err)
	}

	srv.RequireAuth("git", testToken2)
	_, err = s.Sync(ctx, site.ID)
	if !errors.Is(err, ErrAuth) || !errors.Is(err, gitsync.ErrAuth) {
		t.Fatalf("Sync with a replaced token = %v, want ErrAuth", err)
	}
	noToken(t, "Sync", err)
	if _, err := s.RemoteInfo(ctx, u, a.ID); !errors.Is(err, ErrAuth) {
		t.Fatalf("RemoteInfo with a replaced token = %v, want ErrAuth", err)
	}

	if err := s.SetAccountToken(a.ID, testToken2); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Sync(ctx, site.ID); err != nil {
		t.Fatalf("Sync after SetAccountToken, same Service: %v", err)
	}
	noTokenOnDisk(t, dir)
}

func TestCheckAccountURL(t *testing.T) { // Review Focus 4
	s := newServiceWith(t, t.TempDir(), newFakeStore())
	add := func(host string) string {
		a, err := s.AddAccount(AddAccountRequest{Host: host, Token: testToken1})
		if err != nil {
			t.Fatal(err)
		}
		return a.ID
	}
	example, local, localPort, v6 := add(
		"example.com",
	), add(
		"localhost",
	), add(
		"127.0.0.1:8080",
	), add(
		"[::1]:8080",
	)
	odd := add("example.com:8443")

	cases := []struct {
		name, url, account string
		ok                 bool
	}{
		{"https same host", "https://example.com/me/blog.git", example, true},
		{"https other letter case", "https://EXAMPLE.com/me/blog.git", example, true},
		{"https default port spelled out", "https://example.com:443/me/blog.git", example, true},
		{"https with a user name", "https://sid@example.com/me/blog.git", example, false},
		{"https other host", "https://example.org/me/blog.git", example, false},
		{"https sub-domain", "https://git.example.com/me/blog.git", example, false},
		{"https look-alike", "https://example.com.evil.test/me/blog.git", example, false},
		{"https other port", "https://example.com:8443/me/blog.git", example, false},
		{"https port account", "https://example.com:8443/me/blog.git", odd, true},
		{"https port account, default port", "https://example.com/me/blog.git", odd, false},
		{"plain http, not loopback", "http://example.com/me/blog.git", example, false},
		{"plain http on 443", "http://example.com:443/me/blog.git", example, false},
		{"ssh URL", "ssh://git@example.com/me/blog.git", example, false},
		{"scp form", "git@example.com:me/blog.git", example, false},
		{"git protocol", "git://example.com/me/blog.git", example, false},
		{"local path", "/srv/git/blog.git", example, false},
		{"file URL", "file:///srv/git/blog.git", example, false},
		{"http to localhost", "http://localhost/site.git", local, true},
		{"https to localhost", "https://localhost/site.git", local, true},
		{"http to 127.0.0.1 with port", "http://127.0.0.1:8080/site.git", localPort, true},
		{"http to 127.0.0.1 other port", "http://127.0.0.1:8081/site.git", localPort, false},
		{"http to ::1", "http://[::1]:8080/site.git", v6, true},
		{"http to localhost look-alike", "http://localhost.example.com/site.git", local, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a, err := s.checkAccountURL(c.url, c.account)
			if c.ok && (err != nil || a == nil || a.ID != c.account) {
				t.Fatalf("checkAccountURL = %+v, %v, want the account", a, err)
			}
			if !c.ok && !errors.Is(err, ErrAccountMismatch) {
				t.Fatalf("checkAccountURL = %v, want ErrAccountMismatch", err)
			}
			noToken(t, "checkAccountURL", err)
		})
	}
	if a, err := s.checkAccountURL("https://example.com/x.git", ""); a != nil || err != nil {
		t.Fatalf("no account = %+v, %v, want nil, nil", a, err)
	}
	if _, err := s.checkAccountURL("https://example.com/x.git", "nope"); !errors.Is(
		err,
		ErrNotFound,
	) {
		t.Fatalf("unknown account = %v, want ErrNotFound", err)
	}
}

func TestAccountAndURLMustMatch(t *testing.T) { // Review Focus 4
	srv, u := privateSeed(t)
	var otherHits atomic.Int64
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		otherHits.Add(1)
		http.NotFound(w, r)
	}))
	defer other.Close()

	dir := t.TempDir()
	s := newServiceWith(t, dir, newFakeStore())
	ctx := context.Background()
	mine := accountFor(t, s, u, testToken1)
	example, err := s.AddAccount(AddAccountRequest{Host: "example.com", Token: testToken1})
	if err != nil {
		t.Fatal(err)
	}
	host := strings.TrimPrefix(strings.TrimSuffix(u, "/site.git"), "http://")
	hostOnly := strings.Split(host, ":")[0]

	cases := []struct{ name, url, account string }{
		{"another port on the same address", other.URL + "/site.git", mine.ID},
		{"scp form", "git@" + hostOnly + ":me/blog.git", mine.ID},
		{"ssh URL", "ssh://git@" + host + "/me/blog.git", mine.ID},
		{"plain http, not loopback", "http://example.com/me/blog.git", example.ID},
		{"another host", "https://example.org/me/blog.git", example.ID},
	}
	before := srv.Requests()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, addErr := s.AddSite(ctx, c.url, "main", c.account, "")
			_, infoErr := s.RemoteInfo(ctx, c.url, c.account)
			for what, err := range map[string]error{"AddSite": addErr, "RemoteInfo": infoErr} {
				if !errors.Is(err, ErrAccountMismatch) {
					t.Errorf("%s = %v, want ErrAccountMismatch", what, err)
				}
				noToken(t, what, err)
			}
		})
	}
	if otherHits.Load() != 0 || srv.Requests() != before || srv.AuthAttempts() != 0 {
		t.Fatalf(
			"a refused account was still used on the network: other server %d requests, git server %d new requests, %d with credentials",
			otherHits.Load(),
			srv.Requests()-before,
			srv.AuthAttempts(),
		)
	}
	if sites, _ := s.ListSites(); len(sites) != 0 {
		t.Fatalf("a site was added: %+v", sites)
	}
	if left, _ := os.ReadDir(filepath.Join(dir, "sites")); len(left) != 0 {
		t.Fatalf("clone folders left: %v", left)
	}
}

func TestTokenMissingOrStoreFailing(t *testing.T) { // Review Focus 5
	srv, u := privateSeed(t)
	store := newFakeStore()
	s := newServiceWith(t, t.TempDir(), store)
	ctx := context.Background()
	a := accountFor(t, s, u, testToken1)
	site, err := s.AddSite(ctx, u, "main", a.ID, "")
	if err != nil {
		t.Fatal(err)
	}

	t.Run("store fails", func(t *testing.T) {
		locked := errors.New("keychain locked")
		store.fail(locked, nil, nil)
		defer store.fail(nil, nil, nil)
		before := srv.Requests()
		_, syncErr := s.Sync(ctx, site.ID)
		_, infoErr := s.RemoteInfo(ctx, u, a.ID)
		for what, err := range map[string]error{"Sync": syncErr, "RemoteInfo": infoErr} {
			if !errors.Is(err, locked) || errors.Is(err, ErrAuth) {
				t.Errorf("%s = %v, want the store's error and not ErrAuth", what, err)
			}
		}
		if srv.Requests() != before {
			t.Fatal("a request was made although the token could not be read")
		}
	})

	t.Run("token missing", func(t *testing.T) {
		if err := store.Delete(secretKey(a.ID)); err != nil {
			t.Fatal(err)
		}
		before := srv.Requests()
		_, err := s.Sync(ctx, site.ID)
		if !errors.Is(err, ErrAuth) || !strings.Contains(err.Error(), "no stored token") {
			t.Fatalf("Sync with no stored token = %v, want ErrAuth saying so", err)
		}
		if srv.Requests() != before {
			t.Fatal("a request was made although there was no token (no anonymous retry)")
		}
		// Setting a token again repairs it.
		if err := s.SetAccountToken(a.ID, testToken1); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Sync(ctx, site.ID); err != nil {
			t.Fatalf("Sync after the token was set again: %v", err)
		}
	})
}

func TestSiteWhoseAccountIsGone(t *testing.T) {
	srv, u := privateSeed(t)
	dir, store := t.TempDir(), newFakeStore()
	s := newServiceWith(t, dir, store)
	ctx := context.Background()
	a := accountFor(t, s, u, testToken1)
	site, err := s.AddSite(ctx, u, "main", a.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	// accounts.json is lost (restored backup, hand edit); the site still names the account.
	if err := os.Remove(filepath.Join(dir, accountsFile)); err != nil {
		t.Fatal(err)
	}
	before := srv.Requests()
	_, err = newServiceWith(t, dir, store).Sync(ctx, site.ID)
	if !errors.Is(err, ErrAuth) {
		t.Fatalf("Sync = %v, want ErrAuth", err)
	}
	if srv.Requests() != before {
		t.Fatal("a site whose account is gone was synced anonymously")
	}
}

func TestRemoveAccountInUse(t *testing.T) {
	_, u := privateSeed(t)
	store := newFakeStore()
	s := newServiceWith(t, t.TempDir(), store)
	a := accountFor(t, s, u, testToken1)
	spare := accountFor(t, s, u, testToken1)
	if _, err := s.AddSite(context.Background(), u, "main", a.ID, ""); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveAccount(a.ID); !errors.Is(err, ErrAccountInUse) ||
		!strings.Contains(err.Error(), "site") {
		t.Fatalf(
			"RemoveAccount of an account in use = %v, want ErrAccountInUse naming the site",
			err,
		)
	}
	if got, err := store.Get(secretKey(a.ID)); err != nil || got != testToken1 {
		t.Fatalf("the secret of an account in use was touched: %q, %v", got, err)
	}
	if len(mustAccounts(t, s)) != 2 {
		t.Fatal("the account in use is no longer listed")
	}
	if err := s.RemoveAccount(spare.ID); err != nil {
		t.Fatalf("RemoveAccount of an unused account: %v", err)
	}
}

func TestOldSitesFileLoads(t *testing.T) {
	_, u := seed(t)
	dir := t.TempDir()
	site, err := newService(t, dir).AddSite(context.Background(), u, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	// A site with no account is saved exactly as before M3: no accountId key.
	raw, err := os.ReadFile(filepath.Join(dir, sitesFile))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "accountId") ||
		!strings.Contains(string(raw), `"version": 1`) {
		t.Fatalf("sites.json changed shape for a site with no account:\n%s", raw)
	}
	s := newService(t, dir)
	sites, _ := s.ListSites()
	if len(sites) != 1 || sites[0].AccountID != "" {
		t.Fatalf("ListSites = %+v", sites)
	}
	if _, err := s.Sync(context.Background(), site.ID); err != nil {
		t.Fatalf("Sync: %v", err)
	}
}
