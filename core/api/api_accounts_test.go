package api

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/webxsid/pressroom/core/hosts"
	"github.com/webxsid/pressroom/core/secrets"
)

// fakeStore is a secrets.Store whose calls can be made to fail.
type fakeStore struct {
	mu                        sync.Mutex
	m                         map[string]string
	getErr, setErr, deleteErr error
}

func newFakeStore() *fakeStore { return &fakeStore{m: map[string]string{}} }

func (f *fakeStore) Get(key string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.getErr != nil {
		return "", f.getErr
	}
	v, ok := f.m[key]
	if !ok {
		return "", secrets.ErrNotFound
	}
	return v, nil
}

func (f *fakeStore) Set(key, value string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.setErr != nil {
		return f.setErr
	}
	f.m[key] = value
	return nil
}

func (f *fakeStore) Delete(key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.deleteErr != nil {
		return f.deleteErr
	}
	if _, ok := f.m[key]; !ok {
		return secrets.ErrNotFound
	}
	delete(f.m, key)
	return nil
}

func (f *fakeStore) fail(get, set, del error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.getErr, f.setErr, f.deleteErr = get, set, del
}

func (f *fakeStore) len() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.m)
}

func newServiceWith(t *testing.T, dataDir string, store secrets.Store) *Service {
	t.Helper()
	s, err := New(dataDir, store, Options{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return s
}

func mustAccounts(t *testing.T, s *Service) []Account {
	t.Helper()
	got, err := s.ListAccounts()
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestAddAccount(t *testing.T) {
	store := newFakeStore()
	s := newServiceWith(t, t.TempDir(), store)

	a, err := s.AddAccount(
		AddAccountRequest{Host: "https://GitHub.com/me/blog.git", Token: " test-token-1\n"},
	)
	if err != nil {
		t.Fatalf("AddAccount: %v", err)
	}
	if a.Host != "github.com" || a.Kind != hosts.GitHub || a.Username != "" ||
		a.Label != "github@github.com" {
		t.Fatalf("account = %+v", a)
	}
	if !regexp.MustCompile(`^[0-9a-f]{16}$`).MatchString(a.ID) || a.CreatedAt.IsZero() {
		t.Fatalf("account ID or time wrong: %+v", a)
	}
	if got, err := store.Get("account:" + a.ID); err != nil || got != "test-token-1" {
		t.Fatalf("stored token = %q, %v", got, err)
	}

	b, err := s.AddAccount(
		AddAccountRequest{
			Host:     "git.example.org:8443",
			Kind:     hosts.Gitea,
			Username: "sid",
			Token:    "test-token-2",
		},
	)
	if err != nil {
		t.Fatalf("AddAccount: %v", err)
	}
	if b.Host != "git.example.org:8443" || b.Kind != hosts.Gitea || b.Username != "sid" ||
		b.Label != "sid@git.example.org:8443" {
		t.Fatalf("account = %+v", b)
	}

	cases := []struct {
		host, wantHost string
		wantKind       hosts.Kind
	}{
		{"github.com:443", "github.com", hosts.GitHub},
		{"ssh://git@github.com/x", "github.com", hosts.GitHub},
		{"git@gitlab.com:me/blog.git", "gitlab.com", hosts.GitLab},
		{"  Bitbucket.org/me/blog  ", "bitbucket.org", hosts.Bitbucket},
		{"http://127.0.0.1:8080/site.git", "127.0.0.1:8080", hosts.Generic},
		{"[::1]:8080", "[::1]:8080", hosts.Generic},
		// The port of the URL's own scheme is not part of the account's host:
		// the account is always used over https (or http to this machine).
		{"http://localhost:80/site.git", "localhost", hosts.Generic},
		{"http://localhost:8080/site.git", "localhost:8080", hosts.Generic},
		{"https://git.example.org:8443/x.git", "git.example.org:8443", hosts.Generic},
		{"ssh://git@gitlab.example.com:2222/me/blog.git", "gitlab.example.com", hosts.Generic},
		{"ssh://git@github.com:22/me/blog.git", "github.com", hosts.GitHub},
		{"git://git.example.org:9418/x.git", "git.example.org", hosts.Generic},
	}
	for _, c := range cases {
		got, err := s.AddAccount(
			AddAccountRequest{Host: c.host, Token: "test-token-3", Label: " mine "},
		)
		if err != nil {
			t.Errorf("AddAccount(%q): %v", c.host, err)
			continue
		}
		if got.Host != c.wantHost || got.Kind != c.wantKind || got.Label != "mine" {
			t.Errorf(
				"AddAccount(%q) = %+v, want host %q kind %q label mine",
				c.host,
				got,
				c.wantHost,
				c.wantKind,
			)
		}
	}

	list := mustAccounts(t, s)
	if len(list) != 2+len(cases) {
		t.Fatalf("ListAccounts has %d accounts", len(list))
	}
	for i := 1; i < len(list); i++ {
		if list[i-1].ID >= list[i].ID {
			t.Fatal("ListAccounts is not ordered by ID")
		}
	}
}

func TestAddAccountRejects(t *testing.T) {
	cases := []struct {
		name string
		req  AddAccountRequest
		want error // nil = any error
	}{
		{"empty host", AddAccountRequest{Host: "  ", Token: "test-token-1"}, nil},
		{"host with a space", AddAccountRequest{Host: "git hub.com", Token: "test-token-1"}, nil},
		{"local path", AddAccountRequest{Host: "/srv/git/blog.git", Token: "test-token-1"}, nil},
		{
			"unknown kind",
			AddAccountRequest{Host: "github.com", Kind: "svn", Token: "test-token-1"},
			nil,
		},
		{"empty token", AddAccountRequest{Host: "github.com", Token: ""}, ErrInvalidToken},
		{"blank token", AddAccountRequest{Host: "github.com", Token: "   "}, ErrInvalidToken},
		{
			"token with a space",
			AddAccountRequest{Host: "github.com", Token: "a b"},
			ErrInvalidToken,
		},
		{
			"token with a newline",
			AddAccountRequest{Host: "github.com", Token: "a\nb"},
			ErrInvalidToken,
		},
		{
			"token with a NUL",
			AddAccountRequest{Host: "github.com", Token: "a\x00b"},
			ErrInvalidToken,
		},
		{
			"token with non-ASCII",
			AddAccountRequest{Host: "github.com", Token: "tökën"},
			ErrInvalidToken,
		},
		{
			"huge token",
			AddAccountRequest{Host: "github.com", Token: strings.Repeat("a", 5000)},
			ErrInvalidToken,
		},
		{
			"credentials in the host URL",
			AddAccountRequest{Host: "https://user:pw@github.com", Token: "test-token-1"},
			ErrCredentialsInURL,
		},
		{
			"user name with a colon",
			AddAccountRequest{Host: "github.com", Username: "a:b", Token: "test-token-1"},
			nil,
		},
		{
			"user name with a newline",
			AddAccountRequest{Host: "github.com", Username: "a\nb", Token: "test-token-1"},
			nil,
		},
		{
			"label with a control character",
			AddAccountRequest{Host: "github.com", Label: "a\x07b", Token: "test-token-1"},
			nil,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			store := newFakeStore()
			s := newServiceWith(t, t.TempDir(), store)
			_, err := s.AddAccount(c.req)
			if err == nil {
				t.Fatal("AddAccount = nil error")
			}
			if c.want != nil && !errors.Is(err, c.want) {
				t.Fatalf("AddAccount = %v, want %v", err, c.want)
			}
			if c.req.Token != "" && strings.TrimSpace(c.req.Token) != "" &&
				strings.Contains(err.Error(), c.req.Token) {
				t.Fatalf("error carries the token: %v", err)
			}
			if strings.Contains(err.Error(), "pw@") {
				t.Fatalf("error carries the URL's password: %v", err)
			}
			if n := len(mustAccounts(t, s)); n != 0 || store.len() != 0 {
				t.Fatalf("after a rejection: %d accounts, %d secrets", n, store.len())
			}
		})
	}
}

func TestAccountNeverCarriesTheToken(t *testing.T) { // Review Focus 1
	dir := t.TempDir()
	s := newServiceWith(t, dir, newFakeStore())
	a, err := s.AddAccount(AddAccountRequest{Host: "github.com", Token: "test-token-1"})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(a)
	if strings.Contains(string(b), "test-token") {
		t.Fatalf("Account JSON carries the token: %s", b)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("nothing was saved")
	}
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), "test-token") {
			t.Fatalf("%s carries the token", e.Name())
		}
	}
	typ := reflect.TypeOf(Account{})
	for i := range typ.NumField() {
		f := typ.Field(i)
		if strings.Contains(strings.ToLower(f.Name+f.Tag.Get("json")), "token") {
			t.Fatalf("Account has a token field: %s", f.Name)
		}
	}
}

func TestAccountsSurviveRestart(t *testing.T) {
	dir, store := t.TempDir(), newFakeStore()
	s := newServiceWith(t, dir, store)
	a, err := s.AddAccount(
		AddAccountRequest{Host: "gitlab.com", Username: "sid", Token: "test-token-1"},
	)
	if err != nil {
		t.Fatal(err)
	}
	got := mustAccounts(t, newServiceWith(t, dir, store))
	if len(got) != 1 || !got[0].CreatedAt.Equal(a.CreatedAt) {
		t.Fatalf("after restart: %+v, want %+v", got, a)
	}
	got[0].CreatedAt = a.CreatedAt
	if !reflect.DeepEqual(got[0], a) {
		t.Fatalf("after restart: %+v, want %+v", got[0], a)
	}

	for name, body := range map[string]string{
		"newer version": `{"version": 2, "accounts": []}`,
		"broken JSON":   `{"version": 1, "accounts": [`,
	} {
		t.Run(name, func(t *testing.T) {
			d := t.TempDir()
			if err := os.WriteFile(filepath.Join(d, "accounts.json"), []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := New(d, newFakeStore(), Options{})
			if err == nil {
				t.Fatal("New = nil error")
			}
			if name == "newer version" && !strings.Contains(err.Error(), "version 2") {
				t.Fatalf("error does not name the version: %v", err)
			}
		})
	}
}

func TestSetAccountToken(t *testing.T) {
	store := newFakeStore()
	s := newServiceWith(t, t.TempDir(), store)
	a, err := s.AddAccount(AddAccountRequest{Host: "github.com", Token: "test-token-1"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetAccountToken(a.ID, " test-token-2 "); err != nil {
		t.Fatal(err)
	}
	if got, _ := store.Get("account:" + a.ID); got != "test-token-2" {
		t.Fatalf("stored token = %q", got)
	}
	if err := s.SetAccountToken("nope", "test-token-3"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("SetAccountToken on an unknown account = %v, want ErrNotFound", err)
	}
	if err := s.SetAccountToken(a.ID, "a b"); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("SetAccountToken with a bad token = %v, want ErrInvalidToken", err)
	}
	if got, _ := store.Get("account:" + a.ID); got != "test-token-2" {
		t.Fatalf("a rejected token replaced the stored one: %q", got)
	}
	if store.len() != 1 {
		t.Fatalf("store holds %d secrets, want 1", store.len())
	}
}

func TestRemoveAccount(t *testing.T) {
	dir, store := t.TempDir(), newFakeStore()
	s := newServiceWith(t, dir, store)
	a, err := s.AddAccount(AddAccountRequest{Host: "github.com", Token: "test-token-1"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveAccount("nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("RemoveAccount of an unknown account = %v, want ErrNotFound", err)
	}
	if err := s.RemoveAccount(a.ID); err != nil {
		t.Fatal(err)
	}
	if n := len(mustAccounts(t, s)); n != 0 || store.len() != 0 {
		t.Fatalf("after RemoveAccount: %d accounts, %d secrets", n, store.len())
	}
	if err := s.RemoveAccount(a.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("removing twice = %v, want ErrNotFound", err)
	}
	if n := len(mustAccounts(t, newServiceWith(t, dir, store))); n != 0 {
		t.Fatalf("the removed account came back after a restart")
	}

	// An account whose secret is already gone can still be removed.
	b, err := s.AddAccount(AddAccountRequest{Host: "github.com", Token: "test-token-1"})
	if err != nil {
		t.Fatal(err)
	}
	_ = store.Delete("account:" + b.ID)
	if err := s.RemoveAccount(b.ID); err != nil {
		t.Fatalf("RemoveAccount with no stored secret: %v", err)
	}
}

func TestAccountStoreFailures(t *testing.T) { // Review Focus 5
	locked := errors.New("keychain locked")

	t.Run("Set fails", func(t *testing.T) {
		dir, store := t.TempDir(), newFakeStore()
		s := newServiceWith(t, dir, store)
		store.fail(nil, locked, nil)
		if _, err := s.AddAccount(AddAccountRequest{Host: "github.com", Token: "test-token-1"}); !errors.Is(
			err,
			locked,
		) {
			t.Fatalf("AddAccount = %v, want the store's error", err)
		}
		if n := len(mustAccounts(t, s)); n != 0 {
			t.Fatalf("%d accounts after a failed AddAccount", n)
		}
		if n := len(mustAccounts(t, newServiceWith(t, dir, store))); n != 0 {
			t.Fatalf("%d accounts saved after a failed AddAccount", n)
		}
	})

	t.Run("accounts.json cannot be written", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root ignores folder permissions")
		}
		dir, store := t.TempDir(), newFakeStore()
		s := newServiceWith(t, dir, store)
		if err := os.Chmod(dir, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
		if _, err := s.AddAccount(AddAccountRequest{Host: "github.com", Token: "test-token-1"}); err == nil {
			t.Fatal("AddAccount = nil error")
		}
		if n := len(mustAccounts(t, s)); n != 0 || store.len() != 0 {
			t.Fatalf(
				"after a failed save: %d accounts, %d secrets (the secret must be rolled back)",
				n,
				store.len(),
			)
		}
	})

	t.Run("Delete fails", func(t *testing.T) {
		store := newFakeStore()
		s := newServiceWith(t, t.TempDir(), store)
		a, err := s.AddAccount(AddAccountRequest{Host: "github.com", Token: "test-token-1"})
		if err != nil {
			t.Fatal(err)
		}
		store.fail(nil, nil, locked)
		if err := s.RemoveAccount(a.ID); !errors.Is(err, locked) {
			t.Fatalf("RemoveAccount = %v, want the store's error", err)
		}
		if got := mustAccounts(t, s); len(got) != 1 || got[0].ID != a.ID {
			t.Fatalf("the account is gone although its secret could not be deleted: %+v", got)
		}
	})

	t.Run("Set fails on a token change", func(t *testing.T) {
		store := newFakeStore()
		s := newServiceWith(t, t.TempDir(), store)
		a, err := s.AddAccount(AddAccountRequest{Host: "github.com", Token: "test-token-1"})
		if err != nil {
			t.Fatal(err)
		}
		store.fail(nil, locked, nil)
		if err := s.SetAccountToken(a.ID, "test-token-2"); !errors.Is(err, locked) {
			t.Fatalf("SetAccountToken = %v, want the store's error", err)
		}
	})
}

func TestNewNeedsAStore(t *testing.T) {
	if _, err := New(t.TempDir(), nil, Options{}); err == nil {
		t.Fatal("New with a nil store = nil error")
	}
}

func TestAccountsConcurrent(t *testing.T) {
	dir, store := t.TempDir(), newFakeStore()
	s := newServiceWith(t, dir, store)
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.AddAccount(AddAccountRequest{Host: "github.com", Token: "test-token-1"}); err != nil {
				t.Errorf("AddAccount: %v", err)
			}
			_, _ = s.ListAccounts()
		}()
	}
	wg.Wait()
	ids := map[string]bool{}
	for _, a := range mustAccounts(t, s) {
		ids[a.ID] = true
	}
	if len(ids) != 16 || store.len() != 16 {
		t.Fatalf("%d distinct accounts, %d secrets, want 16 each", len(ids), store.len())
	}
	if n := len(mustAccounts(t, newServiceWith(t, dir, store))); n != 16 {
		t.Fatalf("accounts.json holds %d accounts, want 16", n)
	}
}
