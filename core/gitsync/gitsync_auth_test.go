package gitsync_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/webxsid/pressroom/core/gitsync"
)

const (
	authUser = "x-access-token"
	token1   = "test-token-1"
	token2   = "test-token-2"
)

func fixed(user, password string) gitsync.CredentialsFunc {
	return func(context.Context) (gitsync.Credential, error) {
		return gitsync.Credential{Username: user, Password: password}, nil
	}
}

func authOpts(url string, creds gitsync.CredentialsFunc) gitsync.Options {
	return gitsync.Options{
		URL:         url,
		Branch:      "main",
		DraftPrefix: prefix,
		BlobLimit:   1 << 10,
		Credentials: creds,
	}
}

// authDevice clones url with creds and returns the clone and its folder.
func authDevice(t *testing.T, url string, creds gitsync.CredentialsFunc) (*gitsync.Repo, string) {
	t.Helper()
	dir := t.TempDir()
	r, err := gitsync.Clone(context.Background(), dir, authOpts(url, creds))
	if err != nil {
		t.Fatalf("Clone: %v", err)
	}
	return r, dir
}

func edit(t *testing.T, r *gitsync.Repo, body string) (string, error) {
	t.Helper()
	return r.CommitToMain(context.Background(), gitsync.Change{
		Base: mustRev(t)(r.MainRev()), Message: "Edit: Post 1", Author: who("desktop"),
		Files: map[string][]byte{"content/posts/post-1.md": []byte(body)},
	})
}

// noSecret fails if err's message carries a token or its basic-auth form.
func noSecret(t *testing.T, what string, err error) {
	t.Helper()
	if err == nil {
		return
	}
	for _, tok := range []string{token1, token2, "wrong-token"} {
		for _, s := range []string{tok, base64.StdEncoding.EncodeToString([]byte(authUser + ":" + tok))} {
			if strings.Contains(err.Error(), s) {
				t.Errorf("%s: error carries the credential: %v", what, err)
			}
		}
	}
}

func TestCloneNeedsCredentials(t *testing.T) {
	s, url := seed(t)
	s.RequireAuth(authUser, token1)
	ctx := context.Background()

	cases := []struct {
		name  string
		creds gitsync.CredentialsFunc
	}{
		{"no credentials func", nil},
		{"zero credential", fixed("", "")},
		{"wrong password", fixed(authUser, "wrong-token")},
		{"wrong user", fixed("someone", token1)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := gitsync.Clone(ctx, t.TempDir(), authOpts(url, c.creds))
			if !errors.Is(err, gitsync.ErrAuth) {
				t.Fatalf("Clone = %v, want ErrAuth", err)
			}
			noSecret(t, "Clone", err)
		})
	}

	r, _ := authDevice(t, url, fixed(authUser, token1))
	got, err := r.ReadFile(mustRev(t)(r.MainRev()), "content/posts/post-1.md")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "---\ntitle: Post 1\n---\n\nBody 1\n" {
		t.Fatalf("post-1 = %q", got)
	}
}

func TestEveryNetworkOperationAsksAgain(t *testing.T) { // Review Focus 3
	s, url := seed(t)
	s.RequireAuth(authUser, token1)
	ctx := context.Background()

	var calls atomic.Int64
	var current atomic.Value
	current.Store(token1)
	creds := func(context.Context) (gitsync.Credential, error) {
		calls.Add(1)
		return gitsync.Credential{Username: authUser, Password: current.Load().(string)}, nil
	}
	r, _ := authDevice(t, url, creds)
	if calls.Load() < 1 {
		t.Fatal("Clone did not ask for a credential")
	}

	step := func(name string, fn func() error) {
		t.Helper()
		before := calls.Load()
		if err := fn(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if calls.Load() == before {
			t.Fatalf("%s did not ask for a credential", name)
		}
	}
	step("Fetch", func() error { return r.Fetch(ctx) })
	step("FetchFile", func() error {
		got, err := r.FetchFile(ctx, mustRev(t)(r.MainRev()), "static/images/big.jpg")
		if err == nil && string(got) != bigImage {
			t.Fatal("FetchFile returned the wrong bytes")
		}
		return err
	})
	step("CommitToMain", func() error { _, err := edit(t, r, "one\n"); return err })
	step("PushDrafts", func() error {
		if _, err := r.SaveDraft(ctx, "posts/hello", gitsync.Change{
			Message: "draft: hello", Author: who("desktop"),
			Files: map[string][]byte{"content/posts/hello.md": []byte("hello\n")},
		}); err != nil {
			return err
		}
		_, err := r.PushDrafts(ctx)
		return err
	})
	step("Publish", func() error {
		_, err := r.Publish(
			ctx,
			"posts/hello",
			draftRev(t, r, "posts/hello"),
			"Publish: hello",
			who("desktop"),
		)
		return err
	})

	// The token is replaced on the host while this clone is open.
	s.RequireAuth(authUser, token2)
	if err := r.Fetch(ctx); !errors.Is(err, gitsync.ErrAuth) {
		t.Fatalf("Fetch with the old token = %v, want ErrAuth", err)
	}
	if _, err := edit(t, r, "two\n"); !errors.Is(err, gitsync.ErrAuth) {
		t.Fatalf("CommitToMain with the old token = %v, want ErrAuth", err)
	}
	current.Store(token2)
	if err := r.Fetch(ctx); err != nil {
		t.Fatalf("Fetch with the new token: %v", err)
	}
	if _, err := edit(t, r, "three\n"); err != nil {
		t.Fatalf("CommitToMain with the new token: %v", err)
	}
	if got := serverFile(t, s, "main", "content/posts/post-1.md"); got != "three" {
		t.Fatalf("server post-1 = %q", got)
	}
}

func TestCredentialIsNotStoredInTheClone(t *testing.T) { // Review Focus 1
	s, url := seed(t)
	s.RequireAuth(authUser, token1)
	r, dir := authDevice(t, url, fixed(authUser, token1))
	if err := r.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := edit(t, r, "edited\n"); err != nil {
		t.Fatal(err)
	}

	needles := [][]byte{
		[]byte(token1),
		[]byte(base64.StdEncoding.EncodeToString([]byte(authUser + ":" + token1))),
	}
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
		for _, n := range needles {
			if bytes.Contains(data, n) {
				t.Errorf("%s contains the credential", p)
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
	if got := cli(t, dir, "config", "--get", "remote.origin.url"); got != url {
		t.Fatalf("remote URL in config = %q, want %q", got, url)
	}
}

func TestAuthErrorsDoNotCarryTheCredential(t *testing.T) { // Review Focus 1
	s, url := seed(t)
	s.RequireAuth(authUser, token1)
	ctx := context.Background()

	var password atomic.Value
	password.Store(token1)
	r, _ := authDevice(t, url, func(context.Context) (gitsync.Credential, error) {
		return gitsync.Credential{Username: authUser, Password: password.Load().(string)}, nil
	})
	password.Store("wrong-token")

	_, cloneErr := gitsync.Clone(ctx, t.TempDir(), authOpts(url, fixed(authUser, "wrong-token")))
	_, commitErr := edit(t, r, "x\n")
	_, fileErr := r.FetchFile(ctx, mustRev(t)(r.MainRev()), "static/images/big.jpg")
	for name, err := range map[string]error{
		"Clone": cloneErr, "Fetch": r.Fetch(ctx), "CommitToMain": commitErr, "FetchFile": fileErr,
	} {
		if !errors.Is(err, gitsync.ErrAuth) {
			t.Errorf("%s = %v, want ErrAuth", name, err)
		}
		noSecret(t, name, err)
	}
}

func TestCredentialsFuncErrorStopsTheOperation(t *testing.T) { // Review Focus 5
	s, url := seed(t)
	s.RequireAuth(authUser, token1)
	ctx := context.Background()
	locked := errors.New("keychain locked")

	var fail atomic.Bool
	r, _ := authDevice(t, url, func(context.Context) (gitsync.Credential, error) {
		if fail.Load() {
			return gitsync.Credential{}, locked
		}
		return gitsync.Credential{Username: authUser, Password: token1}, nil
	})
	fail.Store(true)
	before := s.Requests()

	_, cloneErr := gitsync.Clone(
		ctx,
		t.TempDir(),
		authOpts(url, func(context.Context) (gitsync.Credential, error) {
			return gitsync.Credential{}, locked
		}),
	)
	_, commitErr := edit(t, r, "x\n")
	for name, err := range map[string]error{"Clone": cloneErr, "Fetch": r.Fetch(ctx), "CommitToMain": commitErr} {
		if !errors.Is(err, locked) {
			t.Errorf("%s = %v, want the credentials func's error", name, err)
		}
		if errors.Is(err, gitsync.ErrAuth) {
			t.Errorf("%s = %v, must not be ErrAuth", name, err)
		}
	}
	if after := s.Requests(); after != before {
		t.Fatalf(
			"server saw %d requests after the credentials func failed, want none",
			after-before,
		)
	}
}

func TestCredentialIsNotSentAcrossARedirect(t *testing.T) { // Review Focus 2
	s, url := seed(t)
	s.RequireAuth(authUser, token1)
	target := strings.TrimSuffix(url, "/site.git")
	hops := 0
	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hops++
		http.Redirect(w, r, target+r.URL.RequestURI(), http.StatusTemporaryRedirect)
	}))
	defer redirector.Close()

	_, err := gitsync.Clone(
		context.Background(),
		t.TempDir(),
		authOpts(redirector.URL+"/site.git", fixed(authUser, token1)),
	)
	// The repository moved to another host. That is not a sign-in failure:
	// asking the user for the token again would not help.
	if !errors.Is(err, gitsync.ErrRedirected) || errors.Is(err, gitsync.ErrAuth) {
		t.Fatalf(
			"Clone through a redirect to another origin = %v, want ErrRedirected and not ErrAuth",
			err,
		)
	}
	noSecret(t, "Clone", err)
	if hops == 0 {
		t.Fatal("the redirecting server was never asked")
	}
	if s.Requests() == 0 {
		t.Fatal("the redirect was not followed, so the test proves nothing")
	}
	if n := s.AuthAttempts(); n != 0 {
		t.Fatalf("the redirect target received %d requests with an Authorization header, want 0", n)
	}
}

func TestAnonymousStillWorks(t *testing.T) {
	_, url := seed(t)
	r, _ := authDevice(t, url, nil)
	if err := r.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := edit(t, r, "anonymous\n"); err != nil {
		t.Fatal(err)
	}
	// A zero credential is anonymous too.
	if _, _ = authDevice(t, url, fixed("", "")); t.Failed() {
		t.Fatal("clone with a zero credential failed")
	}
}

// Publishing from a device that never saw the draft's base fetches that
// commit: a fifth network path, which needs the credential too.
func TestPublishFetchesTheDraftBaseWithCredentials(t *testing.T) {
	s, url := seed(t)
	s.RequireAuth(authUser, token1)
	ctx := context.Background()
	creds := fixed(authUser, token1)
	a, _ := authDevice(t, url, creds)
	b, _ := authDevice(t, url, creds)

	if _, err := a.SaveDraft(ctx, "posts/hello", gitsync.Change{
		Message: "draft", Author: who("desktop"),
		Files: map[string][]byte{"content/posts/hello.md": []byte("hi\n")},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.PushDrafts(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := b.CommitToMain(ctx, gitsync.Change{
		Base: mustRev(t)(b.MainRev()), Message: "Edit", Author: who("phone"),
		Files: map[string][]byte{"content/posts/post-2.md": []byte("phone\n")},
	}); err != nil {
		t.Fatal(err)
	}
	c, _ := authDevice(t, url, creds)
	if _, err := c.Publish(ctx, "posts/hello", draftRev(t, c, "posts/hello"), "Publish", who("laptop")); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if serverFile(t, s, "main", "content/posts/hello.md") != "hi" {
		t.Fatal("published tree wrong")
	}
}

// A server (or a proxy in front of it) that echoes the request back in its
// error page must not get the credential into our error text.
func TestEchoedCredentialIsScrubbedFromErrors(t *testing.T) { // Review Focus 1
	for _, status := range []int{http.StatusForbidden, http.StatusNotFound, http.StatusInternalServerError} {
		echo := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, pass, _ := r.BasicAuth()
			http.Error(
				w,
				"denied: "+r.Header.Get("Authorization")+" user="+user+" password="+pass,
				status,
			)
		}))
		ctx := context.Background()
		_, cloneErr := gitsync.Clone(
			ctx,
			t.TempDir(),
			authOpts(echo.URL+"/site.git", fixed(authUser, token1)),
		)
		_, listErr := gitsync.ListRemote(ctx, echo.URL+"/site.git", fixed(authUser, token1))
		echo.Close()
		for name, err := range map[string]error{"Clone": cloneErr, "ListRemote": listErr} {
			if err == nil {
				t.Fatalf("%s against a %d server = nil error", name, status)
			}
			noSecret(t, name, err)
			if status == http.StatusForbidden && !errors.Is(err, gitsync.ErrAuth) {
				t.Errorf("%s: scrubbing lost ErrAuth: %v", name, err)
			}
		}
	}
}

func TestEchoedCredentialIsScrubbedOnAnOpenClone(t *testing.T) { // Review Focus 1
	s, url := seed(t)
	s.RequireAuth(authUser, token1)
	target := strings.TrimSuffix(url, "/site.git")
	var echo atomic.Value // "": pass through; "all": fail every request; "push": fail only pushes
	echo.Store("")
	// Same origin for the whole test: a proxy that passes requests through
	// until it starts answering with an error page that echoes them.
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if m := echo.Load().(string); m == "all" ||
			m == "push" && strings.Contains(r.URL.RequestURI(), "git-receive-pack") {
			http.Error(
				w,
				"upstream said no to "+r.Header.Get("Authorization"),
				http.StatusBadGateway,
			)
			return
		}
		body, _ := io.ReadAll(r.Body) // the CGI backend takes no chunked bodies
		req, _ := http.NewRequestWithContext(
			r.Context(),
			r.Method,
			target+r.URL.RequestURI(),
			bytes.NewReader(body),
		)
		req.Header = r.Header.Clone()
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			http.Error(w, "proxy error", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		for k, v := range resp.Header {
			w.Header()[k] = v
		}
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, resp.Body)
	}))
	defer proxy.Close()

	r, _ := authDevice(t, proxy.URL+"/site.git", fixed(authUser, token1))
	ctx := context.Background()
	// Only the push fails: the fetch before it works, so the error is the push's own.
	echo.Store("push")
	_, pushErr := edit(t, r, "x\n")
	if pushErr == nil {
		t.Fatal("CommitToMain with a failing push = nil error")
	}
	noSecret(t, "push", pushErr)
	echo.Store("all")
	_, commitErr := edit(t, r, "x\n")
	_, fileErr := r.FetchFile(ctx, mustRev(t)(r.MainRev()), "static/images/big.jpg")
	for name, err := range map[string]error{"Fetch": r.Fetch(ctx), "CommitToMain": commitErr, "FetchFile": fileErr} {
		if err == nil {
			t.Fatalf("%s through a failing proxy = nil error", name)
		}
		noSecret(t, name, err)
	}
}
