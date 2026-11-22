package api

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/hosts"
	"github.com/webxsid/pressroom/core/internal/fakegithub"
	"github.com/webxsid/pressroom/core/internal/testgit"
	"github.com/webxsid/pressroom/core/secrets"
)

const testClientID = "test-client"

// clock is a settable time source shared by the Service and the fake GitHub.
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func newClock() *clock { return &clock{t: time.Unix(1_800_000_000, 0).UTC()} }

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

// githubWorld is a private git server whose only accepted password is the
// access token the fake GitHub issued last, plus a Service wired to both.
type githubWorld struct {
	git   *testgit.Server
	url   string
	host  string
	gh    *fakegithub.Server
	clock *clock
	store *fakeStore
	dir   string
	s     *Service
}

func (w *githubWorld) options() Options {
	return Options{
		GitHub: hosts.GitHubConfig{
			ClientID: testClientID,
			AppSlug:  "test-app",
			Host:     w.host,
			LoginURL: w.gh.LoginURL(),
			APIURL:   w.gh.APIURL(),
		},
		Now: w.clock.Now,
	}
}

func (w *githubWorld) restart(t *testing.T) *Service {
	t.Helper()
	s, err := New(w.dir, w.store, w.options())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	w.s = s
	return s
}

func githubSeed(t *testing.T) *githubWorld {
	t.Helper()
	srv, u := seedAt(t, "octocat/site") // owner/name, as on GitHub
	w := &githubWorld{
		git: srv, url: u, host: strings.TrimPrefix(strings.TrimSuffix(u, "/octocat/site.git"), "http://"),
		gh: fakegithub.New(
			t,
			testClientID,
		), clock: newClock(), store: newFakeStore(), dir: t.TempDir(),
	}
	w.gh.SetNow(w.clock.Now)
	// Until someone signs in, nothing is accepted.
	srv.RequireAuth("x-access-token", "no-token-issued-yet")
	w.gh.OnToken(func(access string) { srv.RequireAuth("x-access-token", access) })
	w.restart(t)
	return w
}

// secondRepo adds another repository to the same git server and returns its URL.
func (w *githubWorld) secondRepo(t *testing.T, access string) string {
	t.Helper()
	return w.repoAt(t, "second", access)
}

// repoAt adds a repository with one commit at name, pushing with access.
func (w *githubWorld) repoAt(t *testing.T, name, access string) string {
	t.Helper()
	u := w.git.InitBare(name)
	dir := t.TempDir()
	withAuth := strings.Replace(u, "http://", "http://x-access-token:"+access+"@", 1)
	cli(t, dir, "clone", withAuth, ".")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# second\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cli(t, dir, "add", ".")
	cli(t, dir, "commit", "-m", "seed")
	cli(t, dir, "push", "origin", "HEAD:main")
	return u
}

// githubAccount signs login in on the fake GitHub and saves the account, as a
// finished sign-in does.
func githubAccount(t *testing.T, w *githubWorld, login string, id int64) Account {
	t.Helper()
	ctx := context.Background()
	g := hosts.NewGitHub(w.options().GitHub, nil)
	dc, err := g.StartDevice(ctx)
	if err != nil {
		t.Fatal(err)
	}
	w.gh.Approve(dc.UserCode, login, id)
	tok, err := g.PollDevice(ctx, dc.DeviceCode)
	if err != nil {
		t.Fatal(err)
	}
	u, err := g.User(ctx, tok.Access)
	if err != nil {
		t.Fatal(err)
	}
	a, err := w.s.saveSignInAccount(w.s.gh, AuthGitHubApp, hosts.GitHub, "", u, tok)
	if err != nil {
		t.Fatalf("saveGitHubAccount: %v", err)
	}
	return a
}

func refreshes(w *githubWorld) int {
	_, _, r, _ := w.gh.Counts()
	return r
}

func mustSync(t *testing.T, s *Service, siteID, when string) {
	t.Helper()
	if _, err := s.Sync(context.Background(), siteID); err != nil {
		t.Fatalf("Sync %s: %v", when, err)
	}
}

func signedInSite(t *testing.T) (*githubWorld, Account, SiteSummary) {
	t.Helper()
	w := githubSeed(t)
	a := githubAccount(t, w, "octocat", 42)
	installedOn(w) // a GitHub sign-in adds only repositories the app is on
	site, err := w.s.AddSite(context.Background(), w.url, "main", a.ID, "")
	if err != nil {
		t.Fatalf("AddSite: %v", err)
	}
	return w, a, site
}

func TestSaveGitHubAccount(t *testing.T) {
	w := githubSeed(t)
	a := githubAccount(t, w, "octocat", 42)
	if a.Host != w.host || a.Kind != hosts.GitHub || a.Auth != AuthGitHubApp ||
		a.Username != "octocat" ||
		a.RemoteID != "42" ||
		a.Label != "octocat@"+w.host ||
		len(a.ID) != 16 {
		t.Fatalf("account = %+v", a)
	}
	st, err := w.s.readStoredToken(a.ID)
	if err != nil || st.Access != "test-access-1" || st.Refresh != "test-refresh-1" ||
		!st.AccessExpires.Equal(w.clock.Now().Add(8*time.Hour)) {
		t.Fatalf("stored = %+v, %v", st, err)
	}
	if got := mustAccounts(t, w.restart(t)); len(got) != 1 || got[0].ID != a.ID {
		t.Fatalf("after restart: %+v", got)
	}
	noGitHubTokenOnDisk(t, w.dir)
}

func TestTokenIsRefreshedBeforeItExpires(t *testing.T) {
	w, a, site := signedInSite(t)
	mustSync(t, w.s, site.ID, "right after sign-in")
	if n := refreshes(w); n != 0 {
		t.Fatalf("%d refreshes right after sign-in, want 0", n)
	}
	w.clock.Advance(7*time.Hour + 50*time.Minute)
	mustSync(t, w.s, site.ID, "at 7h50m")
	if n := refreshes(w); n != 0 {
		t.Fatalf("%d refreshes at 7h50m, want 0 (10 minutes left)", n)
	}
	w.clock.Advance(6 * time.Minute) // 7h56m: inside the 5-minute window
	mustSync(t, w.s, site.ID, "at 7h56m")
	if n := refreshes(w); n != 1 {
		t.Fatalf("%d refreshes at 7h56m, want 1", n)
	}
	st, err := w.s.readStoredToken(a.ID)
	if err != nil || st.Access != "test-access-2" || st.Refresh != "test-refresh-2" ||
		!st.AccessExpires.Equal(w.clock.Now().Add(8*time.Hour)) {
		t.Fatalf("stored after refresh = %+v, %v", st, err)
	}
	mustSync(t, w.s, site.ID, "again")
	if n := refreshes(w); n != 1 {
		t.Fatalf("%d refreshes, want still 1", n)
	}
	w.clock.Advance(9 * time.Hour) // the access token is long dead
	mustSync(t, w.s, site.ID, "after the token expired")
	if n := refreshes(w); n != 2 {
		t.Fatalf("%d refreshes, want 2", n)
	}
	// A restart reads the saved pair and carries on.
	mustSync(t, w.restart(t), site.ID, "after a restart")
	noGitHubTokenOnDisk(t, w.dir)
}

func TestOneRefreshForConcurrentSyncs(t *testing.T) { // Review Focus 1
	w, a, site := signedInSite(t)
	second, err := w.s.AddSite(
		context.Background(),
		w.secondRepo(t, "test-access-1"),
		"main",
		a.ID,
		"",
	)
	if err != nil {
		t.Fatalf("AddSite second: %v", err)
	}
	w.clock.Advance(7*time.Hour + 58*time.Minute)

	var wg sync.WaitGroup
	errs := make(chan error, 16)
	for i := range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id := site.ID
			if i%2 == 1 {
				id = second.ID
			}
			_, err := w.s.Sync(context.Background(), id)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Errorf("Sync: %v", err)
		}
	}
	if n := refreshes(w); n != 1 {
		t.Fatalf("%d refresh requests reached GitHub, want exactly 1", n)
	}
}

func TestRefreshTokenNoLongerValid(t *testing.T) {
	w, _, site := signedInSite(t)
	w.gh.KillRefreshToken("test-refresh-1")
	w.clock.Advance(7*time.Hour + 58*time.Minute)
	before := w.git.Requests()
	_, err := w.s.Sync(context.Background(), site.ID)
	if !errors.Is(err, ErrAuth) || !strings.Contains(err.Error(), "sign in") {
		t.Fatalf("Sync with a dead refresh token = %v, want ErrAuth asking to sign in again", err)
	}
	noGitHubToken(t, "Sync", err)
	if w.git.Requests() != before {
		t.Fatal("git was contacted although no valid token could be had")
	}

	// Past the refresh token's own expiry nothing is asked of GitHub at all.
	w2, _, site2 := signedInSite(t)
	w2.clock.Advance(15897600*time.Second + time.Hour)
	_, err = w2.s.Sync(context.Background(), site2.ID)
	if !errors.Is(err, ErrAuth) {
		t.Fatalf("Sync after the refresh token expired = %v, want ErrAuth", err)
	}
	if n := refreshes(w2); n != 0 {
		t.Fatalf("%d refresh requests with an expired refresh token, want 0", n)
	}
}

func TestRefreshNetworkFailureKeepsThePair(t *testing.T) { // Review Focus 5
	w, a, site := signedInSite(t)
	w.clock.Advance(7*time.Hour + 58*time.Minute)
	before, _ := w.store.Get(secretKey(a.ID))
	w.gh.FailNext(1, 502)
	_, err := w.s.Sync(context.Background(), site.ID)
	if err == nil || errors.Is(err, ErrAuth) {
		t.Fatalf("Sync while GitHub fails = %v, want an error that is not ErrAuth", err)
	}
	noGitHubToken(t, "Sync", err)
	if after, _ := w.store.Get(secretKey(a.ID)); after != before {
		t.Fatal("the stored pair changed although the refresh failed")
	}
	mustSync(t, w.s, site.ID, "once GitHub is back")
	if n := refreshes(w); n != 1 {
		t.Fatalf("%d successful refreshes, want 1", n)
	}
}

func TestRefreshedPairThatCannotBeSaved(t *testing.T) {
	w, _, site := signedInSite(t)
	w.clock.Advance(7*time.Hour + 58*time.Minute)
	locked := errors.New("keychain locked")
	w.store.fail(nil, locked, nil)
	before := w.git.Requests()
	_, err := w.s.Sync(context.Background(), site.ID)
	if !errors.Is(err, locked) || errors.Is(err, ErrAuth) {
		t.Fatalf("Sync when the new pair cannot be saved = %v, want the store's error", err)
	}
	noGitHubToken(t, "Sync", err)
	if w.git.Requests() != before {
		t.Fatal("git was contacted with a token that was never saved")
	}
}

func TestTokensThatNeverExpire(t *testing.T) {
	w := githubSeed(t)
	w.gh.SetExpiry(0, 0)
	a := githubAccount(t, w, "octocat", 42)
	installedOn(w)
	site, err := w.s.AddSite(context.Background(), w.url, "main", a.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	w.clock.Advance(365 * 24 * time.Hour)
	mustSync(t, w.s, site.ID, "a year later")
	if n := refreshes(w); n != 0 {
		t.Fatalf("%d refreshes for a token that does not expire, want 0", n)
	}
}

func TestGitHubSignInOffWithoutClientID(t *testing.T) {
	w, _, site := signedInSite(t)
	w.clock.Advance(7*time.Hour + 58*time.Minute)
	// The same data folder opened by a build with no client ID.
	off, err := New(w.dir, w.store, Options{Now: w.clock.Now})
	if err != nil {
		t.Fatalf("New without a client ID: %v", err)
	}
	_, err = off.Sync(context.Background(), site.ID)
	if !errors.Is(err, hosts.ErrNotConfigured) || errors.Is(err, ErrAuth) {
		t.Fatalf(
			"Sync needing a refresh with no client ID = %v, want ErrNotConfigured and not ErrAuth",
			err,
		)
	}
	if n := refreshes(w); n != 0 {
		t.Fatal("a refresh was attempted with no client ID")
	}
	// Token accounts and anonymous sites are unaffected (the rest of the suite runs with Options{}).
}

// noGitHubToken fails if err's text carries a GitHub test token.
func noGitHubToken(t *testing.T, what string, err error) {
	t.Helper()
	if err == nil {
		return
	}
	for _, s := range []string{"test-access-", "test-refresh-", "test-device-"} {
		if strings.Contains(err.Error(), s) {
			t.Errorf("%s: error carries a token: %v", what, err)
		}
	}
}

// onRefresh is an http.RoundTripper that lets a refresh request reach GitHub
// and runs a function after GitHub has answered, before the answer is
// delivered. It then reports the request's context error, if any, as a real
// transport does when the caller has gone away.
type onRefresh struct {
	after func()
	once  sync.Once
}

func (o *onRefresh) RoundTrip(req *http.Request) (*http.Response, error) {
	var body []byte
	if req.Body != nil {
		body, _ = io.ReadAll(req.Body)
		req.Body = io.NopCloser(bytes.NewReader(body))
	}
	resp, err := http.DefaultTransport.RoundTrip(req)
	if err != nil || !strings.Contains(string(body), "grant_type=refresh_token") {
		return resp, err
	}
	o.once.Do(o.after)
	if ctxErr := req.Context().Err(); ctxErr != nil {
		resp.Body.Close()
		return nil, ctxErr
	}
	return resp, nil
}

// worldWithTransport is a signed-in site whose Service talks to GitHub
// through rt.
func worldWithTransport(t *testing.T, rt http.RoundTripper) (*githubWorld, Account, SiteSummary) {
	t.Helper()
	w, a, site := signedInSite(t)
	opts := w.options()
	opts.HTTPClient = &http.Client{Transport: rt}
	s, err := New(w.dir, w.store, opts)
	if err != nil {
		t.Fatal(err)
	}
	w.s = s
	return w, a, site
}

// GitHub kills the old pair as soon as it answers a refresh. If the caller
// goes away at that moment, the answer must still be saved.
func TestCancelDuringRefreshKeepsTheSignIn(t *testing.T) { // Review Focus 5
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w, a, site := worldWithTransport(t, &onRefresh{after: cancel})
	w.clock.Advance(7*time.Hour + 58*time.Minute)

	if _, err := w.s.Sync(ctx, site.ID); err == nil {
		t.Fatal("a cancelled Sync returned no error")
	}
	st, err := w.s.readStoredToken(a.ID)
	if err != nil || st.Access != "test-access-2" || st.Refresh != "test-refresh-2" {
		t.Fatalf("the refreshed pair was not saved: %+v, %v", st, err)
	}
	if _, err := w.s.Sync(context.Background(), site.ID); err != nil {
		t.Fatalf("the next Sync = %v; the user must not have to sign in again for cancelling", err)
	}
	if n := refreshes(w); n != 1 {
		t.Fatalf("%d refreshes, want 1", n)
	}
}

// Removing an account while its token is being refreshed must not leave the
// new tokens behind in the keychain.
func TestRemoveAccountDuringRefresh(t *testing.T) {
	removed := make(chan error, 1)
	var w *githubWorld
	var extra Account
	rt := &onRefresh{after: func() {
		go func() { removed <- w.s.RemoveAccount(extra.ID) }()
		select { // give an unguarded RemoveAccount time to finish first
		case err := <-removed:
			removed <- err
		case <-time.After(300 * time.Millisecond):
		}
	}}
	w, _, _ = worldWithTransport(t, rt)
	extra = githubAccount(t, w, "hubot", 7) // not used by any site, so it can be removed
	w.clock.Advance(7*time.Hour + 58*time.Minute)

	_, _ = w.s.RemoteInfo(context.Background(), w.url, extra.ID) // triggers the refresh
	select {
	case err := <-removed:
		if err != nil {
			t.Fatalf("RemoveAccount: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("RemoveAccount never returned")
	}
	if _, err := w.store.Get(secretKey(extra.ID)); !errors.Is(err, secrets.ErrNotFound) {
		t.Fatalf("the removed account's tokens are still in the store (err = %v)", err)
	}
	for _, a := range mustAccounts(t, w.s) {
		if a.ID == extra.ID {
			t.Fatal("the account is still listed")
		}
	}
	if _, err := w.s.RemoteInfo(context.Background(), w.url, extra.ID); !errors.Is(
		err,
		ErrNotFound,
	) {
		t.Fatalf("RemoteInfo with the removed account = %v, want ErrNotFound", err)
	}
	w.s.mu.Lock()
	_, leaked := w.s.refreshMu[extra.ID]
	w.s.mu.Unlock()
	if leaked {
		t.Fatal("the removed account's lock was kept")
	}
}
