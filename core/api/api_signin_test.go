package api

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/hosts"
)

// pacer replaces the Service's sleep: it records each wait, advances the
// shared clock by it, and can run a function at the nth wait.
type pacer struct {
	mu    sync.Mutex
	w     *githubWorld
	waits []time.Duration
	at    map[int]func() // 1-based wait number -> what to do before it returns
	skip  map[int]bool   // waits that do not advance the clock (so the next poll is too fast)
}

func pace(w *githubWorld) *pacer {
	p := &pacer{w: w, at: map[int]func(){}, skip: map[int]bool{}}
	w.s.sleep = p.sleep
	return p
}

func (p *pacer) sleep(ctx context.Context, d time.Duration) error {
	p.mu.Lock()
	p.waits = append(p.waits, d)
	n := len(p.waits)
	fn := p.at[n]
	skip := p.skip[n]
	p.mu.Unlock()
	if !skip {
		p.w.clock.Advance(d)
	}
	if fn != nil {
		fn()
	}
	return ctx.Err()
}

func (p *pacer) recorded() []time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]time.Duration(nil), p.waits...)
}

func polls(w *githubWorld) int {
	_, n, _, _ := w.gh.Counts()
	return n
}

func start(t *testing.T, w *githubWorld, accountID string) SignIn {
	t.Helper()
	si, err := w.s.StartSignIn(
		context.Background(),
		StartSignInRequest{Host: w.host, AccountID: accountID},
	)
	if err != nil {
		t.Fatalf("StartSignIn: %v", err)
	}
	return si
}

func TestSignInAddsAnAccount(t *testing.T) {
	w := githubSeed(t)
	installedOn(w)
	p := pace(w)
	si := start(t, w, "")
	if si.ID == "" || si.UserCode != w.gh.LastUserCode() ||
		si.VerificationURI != "https://github.com/login/device" ||
		!si.ExpiresAt.Equal(w.clock.Now().Add(15*time.Minute)) {
		t.Fatalf("SignIn = %+v", si)
	}
	b, _ := json.Marshal(si)
	var fields map[string]any
	_ = json.Unmarshal(b, &fields)
	if strings.Contains(string(b), "test-device-") || len(fields) != 4 {
		t.Fatalf("the device code crossed the API, or SignIn grew a field: %s", b)
	}
	p.at[2] = func() { w.gh.Approve(si.UserCode, "octocat", 42) } // the user finishes during the second wait

	a, err := w.s.WaitSignIn(context.Background(), si.ID)
	if err != nil {
		t.Fatalf("WaitSignIn: %v", err)
	}
	if a.Host != w.host || a.Kind != hosts.GitHub || a.Auth != AuthGitHubApp ||
		a.Username != "octocat" ||
		a.RemoteID != "42" ||
		a.Label != "octocat@"+w.host ||
		a.AvatarURL != "https://avatars.example.com/u/42" {
		t.Fatalf("account = %+v", a)
	}
	if got := mustAccounts(t, w.s); len(got) != 1 || got[0].ID != a.ID {
		t.Fatalf("ListAccounts = %+v", got)
	}
	if st, err := w.s.readStoredToken(a.ID); err != nil || st.Access != "test-access-1" ||
		st.Refresh != "test-refresh-1" {
		t.Fatalf("stored = %+v, %v", st, err)
	}
	if n := polls(w); n != 2 {
		t.Fatalf("%d polls, want 2", n)
	}
	site, err := w.s.AddSite(context.Background(), w.url, "main", a.ID, "")
	if err != nil {
		t.Fatalf("AddSite with the signed-in account: %v", err)
	}
	mustSync(t, w.s, site.ID, "with the signed-in account")
	if err := w.s.CancelSignIn(si.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("CancelSignIn of a finished sign-in = %v, want ErrNotFound", err)
	}
	noGitHubTokenOnDisk(t, w.dir)
}

func TestSignInPace(t *testing.T) { // Review Focus 4
	w := githubSeed(t)
	p := pace(w)
	si := start(t, w, "")
	p.skip[2] = true // no time passes during the second wait: GitHub will say slow_down
	p.at[6] = func() { w.gh.Approve(si.UserCode, "octocat", 42) }
	if _, err := w.s.WaitSignIn(context.Background(), si.ID); err != nil {
		t.Fatalf("WaitSignIn: %v", err)
	}
	waits := p.recorded()
	if len(waits) != 6 || polls(w) != 6 {
		t.Fatalf(
			"%d waits and %d polls, want 6 each (a wait before every poll, the first included)",
			len(waits),
			polls(w),
		)
	}
	for i, d := range waits {
		want := 5 * time.Second
		if i >= 2 { // after the slow_down answer to the second poll
			want = 10 * time.Second
		}
		if d < want {
			t.Fatalf("wait %d was %v, want at least %v (all waits: %v)", i+1, d, want, waits)
		}
	}
	if n := w.gh.SlowDowns(); n != 1 {
		t.Fatalf("GitHub said slow_down %d times, want only the one we forced", n)
	}
}

func TestSignInEndings(t *testing.T) { // Review Focus 3
	cases := []struct {
		name  string
		setup func(w *githubWorld, p *pacer, si SignIn, cancel context.CancelFunc)
		want  error
	}{
		{"denied on GitHub", func(w *githubWorld, p *pacer, si SignIn, _ context.CancelFunc) {
			p.at[2] = func() { w.gh.Deny(si.UserCode) }
		}, ErrSignInDenied},
		{"GitHub says expired", func(w *githubWorld, p *pacer, si SignIn, _ context.CancelFunc) {
			p.at[2] = func() { w.gh.Expire(si.UserCode) }
		}, ErrSignInExpired},
		{
			"nobody answers",
			func(*githubWorld, *pacer, SignIn, context.CancelFunc) {},
			ErrSignInExpired,
		},
		{
			"cancelled from another call",
			func(w *githubWorld, p *pacer, si SignIn, _ context.CancelFunc) {
				p.at[3] = func() {
					if err := w.s.CancelSignIn(si.ID); err != nil {
						panic(err)
					}
				}
			},
			ErrSignInCancelled,
		},
		{"context cancelled", func(_ *githubWorld, p *pacer, _ SignIn, cancel context.CancelFunc) {
			p.at[3] = cancel
		}, context.Canceled},
		{"GitHub down for good", func(w *githubWorld, _ *pacer, _ SignIn, _ context.CancelFunc) {
			w.gh.FailNext(100000, 500)
		}, ErrSignInExpired},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := githubSeed(t)
			p := pace(w)
			si := start(t, w, "")
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			c.setup(w, p, si, cancel)

			_, err := w.s.WaitSignIn(ctx, si.ID)
			if !errors.Is(err, c.want) {
				t.Fatalf("WaitSignIn = %v, want %v", err, c.want)
			}
			noGitHubToken(t, "WaitSignIn", err)
			if c.name == "nobody answers" {
				// 15 minutes at 5 s: 180 waits, and no poll once the code has expired.
				if n, waits := polls(w), len(p.recorded()); waits != 180 || n != 179 {
					t.Fatalf("%d waits and %d polls, want 180 and 179", waits, n)
				}
			}
			if n := len(mustAccounts(t, w.s)); n != 0 || w.store.len() != 0 {
				t.Fatalf("after a failed sign-in: %d accounts, %d secrets", n, w.store.len())
			}
			if err := w.s.CancelSignIn(si.ID); !errors.Is(err, ErrNotFound) {
				t.Fatalf("the sign-in is still there: CancelSignIn = %v", err)
			}
			if _, err := w.s.WaitSignIn(context.Background(), si.ID); !errors.Is(err, ErrNotFound) {
				t.Fatalf("WaitSignIn on a finished sign-in = %v, want ErrNotFound", err)
			}

			// A later sign-in works.
			w.gh.FailNext(0, 0)
			p2 := pace(w)
			again := start(t, w, "")
			p2.at[1] = func() { w.gh.Approve(again.UserCode, "octocat", 42) }
			if _, err := w.s.WaitSignIn(context.Background(), again.ID); err != nil {
				t.Fatalf("a later sign-in: %v", err)
			}
			noGitHubTokenOnDisk(t, w.dir)
		})
	}
}

func TestSignInSurvivesAHiccup(t *testing.T) {
	w := githubSeed(t)
	p := pace(w)
	si := start(t, w, "")
	w.gh.FailNext(3, 502)
	p.at[5] = func() { w.gh.Approve(si.UserCode, "octocat", 42) }
	if _, err := w.s.WaitSignIn(context.Background(), si.ID); err != nil {
		t.Fatalf("WaitSignIn through three failed polls: %v", err)
	}

	// GitHub answers the token but then fails the "who am I" call a few times.
	p = pace(w)
	si = start(t, w, "")
	p.at[1] = func() {
		w.gh.Approve(si.UserCode, "hubot", 7)
		w.gh.FailNextUser(2)
	}
	a, err := w.s.WaitSignIn(context.Background(), si.ID)
	if err != nil || a.Username != "hubot" {
		t.Fatalf("WaitSignIn through two failed user calls = %+v, %v", a, err)
	}
}

func TestCancelBeforeWaiting(t *testing.T) {
	w := githubSeed(t)
	pace(w)
	si := start(t, w, "")
	if err := w.s.CancelSignIn(si.ID); err != nil {
		t.Fatalf("CancelSignIn: %v", err)
	}
	if _, err := w.s.WaitSignIn(context.Background(), si.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("WaitSignIn after a cancel = %v, want ErrNotFound", err)
	}
	if n := polls(w); n != 0 {
		t.Fatalf("%d polls for a cancelled sign-in", n)
	}
}

func TestSignInAgainUpdatesTheAccount(t *testing.T) {
	w, a, site := signedInSite(t)
	w.gh.KillRefreshToken("test-refresh-1")
	w.clock.Advance(9 * time.Hour)
	if _, err := w.s.Sync(context.Background(), site.ID); !errors.Is(err, ErrAuth) {
		t.Fatalf("Sync with a dead sign-in = %v, want ErrAuth", err)
	}

	t.Run("another user", func(t *testing.T) {
		before, _ := w.store.Get(secretKey(a.ID))
		p := pace(w)
		si := start(t, w, a.ID)
		p.at[1] = func() { w.gh.Approve(si.UserCode, "hubot", 7) }
		_, err := w.s.WaitSignIn(context.Background(), si.ID)
		if !errors.Is(err, ErrAccountMismatch) {
			t.Fatalf("signing in as another user = %v, want ErrAccountMismatch", err)
		}
		noGitHubToken(t, "WaitSignIn", err)
		if after, _ := w.store.Get(secretKey(a.ID)); after != before {
			t.Fatal("another user's tokens were stored on the account")
		}
	})

	t.Run("the same user", func(t *testing.T) {
		p := pace(w)
		si := start(t, w, a.ID)
		p.at[1] = func() { w.gh.Approve(si.UserCode, "octocat", 42) }
		got, err := w.s.WaitSignIn(context.Background(), si.ID)
		if err != nil || got.ID != a.ID {
			t.Fatalf("WaitSignIn = %+v, %v; want account %s", got, err, a.ID)
		}
		if n := len(mustAccounts(t, w.s)); n != 1 {
			t.Fatalf("%d accounts, want still 1", n)
		}
		mustSync(t, w.s, site.ID, "after signing in again") // the site was not re-added
	})

	t.Run("renamed on GitHub", func(t *testing.T) {
		p := pace(w)
		si := start(t, w, a.ID)
		p.at[1] = func() { w.gh.Approve(si.UserCode, "octocat-new", 42) }
		got, err := w.s.WaitSignIn(context.Background(), si.ID)
		if err != nil || got.ID != a.ID || got.Username != "octocat-new" ||
			got.Label != "octocat-new@"+w.host {
			t.Fatalf("WaitSignIn = %+v, %v", got, err)
		}
	})

	t.Run("not a GitHub sign-in account", func(t *testing.T) {
		tokenAcc, err := w.s.AddAccount(AddAccountRequest{Host: w.host, Token: "test-token-1"})
		if err != nil {
			t.Fatal(err)
		}
		d, _, _, _ := w.gh.Counts()
		if _, err := w.s.StartSignIn(context.Background(), StartSignInRequest{Host: w.host, AccountID: tokenAcc.ID}); !errors.Is(
			err,
			ErrAccountMismatch,
		) {
			t.Fatalf("StartSignIn for a token account = %v, want ErrAccountMismatch", err)
		}
		if _, err := w.s.StartSignIn(context.Background(), StartSignInRequest{Host: w.host, AccountID: "nope"}); !errors.Is(
			err,
			ErrNotFound,
		) {
			t.Fatalf("StartSignIn for an unknown account = %v, want ErrNotFound", err)
		}
		if after, _, _, _ := w.gh.Counts(); after != d {
			t.Fatal("GitHub was asked for a code although the request was refused")
		}
	})
}

func TestSignInRejects(t *testing.T) {
	w := githubSeed(t)
	pace(w)
	ctx := context.Background()
	for _, host := range []string{"bitbucket.org", "github.example.com"} {
		if _, err := w.s.StartSignIn(ctx, StartSignInRequest{Host: host}); !errors.Is(
			err,
			ErrNotImplemented,
		) {
			t.Errorf("StartSignIn for %s = %v, want ErrNotImplemented", host, err)
		}
	}
	if _, err := w.s.StartSignIn(ctx, StartSignInRequest{Host: " "}); err == nil ||
		errors.Is(err, ErrNotImplemented) {
		t.Errorf("StartSignIn with no host = %v, want an error about the host", err)
	}
	if _, err := w.s.WaitSignIn(ctx, "nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("WaitSignIn on an unknown ID = %v, want ErrNotFound", err)
	}

	off, err := New(t.TempDir(), newFakeStore(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = off.StartSignIn(ctx, StartSignInRequest{Host: "github.com"})
	if !errors.Is(err, hosts.ErrNotConfigured) || !strings.Contains(err.Error(), "not set up") {
		t.Errorf("StartSignIn with no client ID = %v, want a clear not-set-up error", err)
	}
}

// Sign-ins nobody waits for are dropped, oldest first, to make room; only
// maxSignIns that are being waited for refuse a new one.
func TestAbandonedSignInsMakeRoom(t *testing.T) {
	w := githubSeed(t)
	pace(w)
	ctx := context.Background()
	var ids []string
	for range maxSignIns {
		ids = append(ids, start(t, w, "").ID)
		w.clock.Advance(time.Second)
	}
	start(t, w, "") // a ninth: the oldest makes room
	if err := w.s.CancelSignIn(ids[0]); !errors.Is(err, ErrNotFound) {
		t.Fatalf("the oldest abandoned sign-in is still there (CancelSignIn = %v)", err)
	}
	if err := w.s.CancelSignIn(ids[1]); err != nil {
		t.Fatalf("the second oldest was dropped too: %v", err)
	}

	// maxSignIns being waited for: a new one is refused.
	w2 := githubSeed(t)
	release := make(chan struct{})
	defer close(release)
	entered := make(chan struct{}, maxSignIns)
	w2.s.sleep = func(ctx context.Context, d time.Duration) error {
		entered <- struct{}{}
		select {
		case <-release:
		case <-ctx.Done():
		}
		return ctx.Err()
	}
	waitCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	for range maxSignIns {
		si := start(t, w2, "")
		go func() { _, _ = w2.s.WaitSignIn(waitCtx, si.ID) }()
		<-entered
	}
	if _, err := w2.s.StartSignIn(ctx, StartSignInRequest{Host: w2.host}); err == nil ||
		!strings.Contains(err.Error(), "too many") {
		t.Fatalf("a sign-in beyond %d waiting ones = %v, want a too-many error", maxSignIns, err)
	}
}

// Signing in again as the same GitHub user, without naming the account,
// updates that account instead of adding a second one.
func TestSignInTwiceSameUser(t *testing.T) {
	w := githubSeed(t)
	ctx := context.Background()
	signIn := func(login string, id int64) Account {
		t.Helper()
		p := pace(w)
		si := start(t, w, "")
		p.at[1] = func() { w.gh.Approve(si.UserCode, login, id) }
		a, err := w.s.WaitSignIn(ctx, si.ID)
		if err != nil {
			t.Fatalf("WaitSignIn as %s: %v", login, err)
		}
		return a
	}
	first := signIn("octocat", 42)
	again := signIn("octocat-renamed", 42)
	if again.ID != first.ID || again.Username != "octocat-renamed" {
		t.Fatalf("second sign-in as the same user = %+v, want account %s updated", again, first.ID)
	}
	if st, err := w.s.readStoredToken(first.ID); err != nil || st.Access != "test-access-2" {
		t.Fatalf("stored tokens = %+v, %v; want the second sign-in's", st, err)
	}
	other := signIn("hubot", 7)
	if other.ID == first.ID {
		t.Fatal("another GitHub user reused the account")
	}
	if n := len(mustAccounts(t, w.s)); n != 2 {
		t.Fatalf("%d accounts, want 2", n)
	}
	// A token account for the same host is never merged with a sign-in.
	tokenAcc, err := w.s.AddAccount(AddAccountRequest{Host: w.host, Token: "test-token-1"})
	if err != nil {
		t.Fatal(err)
	}
	if a := signIn("octocat", 42); a.ID == tokenAcc.ID || a.ID != first.ID {
		t.Fatalf("sign-in landed on %s; want %s", a.ID, first.ID)
	}
	if w.store.len() != 3 {
		t.Fatalf("%d secrets, want 3 (no orphan left by the merged sign-ins)", w.store.len())
	}
}

func TestWaitSignInOnlyOnce(t *testing.T) {
	w := githubSeed(t)
	si := start(t, w, "")
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	w.s.sleep = func(ctx context.Context, d time.Duration) error {
		once.Do(func() { close(entered) })
		select {
		case <-release:
		case <-ctx.Done():
		}
		return ctx.Err()
	}
	done := make(chan error, 1)
	go func() { _, err := w.s.WaitSignIn(context.Background(), si.ID); done <- err }()
	<-entered
	if _, err := w.s.WaitSignIn(context.Background(), si.ID); err == nil ||
		errors.Is(err, ErrNotFound) {
		t.Fatalf("a second WaitSignIn at once = %v, want an already-waiting error", err)
	}
	if err := w.s.CancelSignIn(si.ID); err != nil {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, ErrSignInCancelled) {
		t.Fatalf("the first WaitSignIn = %v, want ErrSignInCancelled", err)
	}
	close(release)
}

func TestDefaultSleep(t *testing.T) {
	if err := defaultSleep(context.Background(), time.Millisecond); err != nil {
		t.Fatalf("defaultSleep = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	begin := time.Now()
	if err := defaultSleep(ctx, time.Minute); !errors.Is(err, context.Canceled) ||
		time.Since(begin) > 5*time.Second {
		t.Fatalf("defaultSleep with a cancelled context = %v after %v", err, time.Since(begin))
	}
}
