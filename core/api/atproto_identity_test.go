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

	"github.com/webxsid/pressroom/core/internal/fakepds"
)

func atprotoService(t *testing.T, pds *fakepds.Server, dir string, store *fakeStore) *Service {
	t.Helper()
	s, err := New(dir, store, Options{HTTPClient: pds.Client(), LookupTXT: pds.LookupTXT})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func signInAtproto(t *testing.T, s *Service, pds *fakepds.Server) AtprotoIdentity {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	si, err := s.StartAtprotoSignIn(ctx, "@alice.example.com")
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if !strings.HasPrefix(si.AuthURL, fakepds.PDS+"/oauth/authorize?") {
		t.Fatalf("auth URL = %q", si.AuthURL)
	}
	if err := pds.Browser(si.AuthURL); err != nil {
		t.Fatal(err)
	}
	x, err := s.WaitAtprotoSignIn(ctx, si.ID)
	if err != nil {
		t.Fatalf("wait: %v", err)
	}
	return x
}

func TestAtprotoSignIn(t *testing.T) {
	pds := fakepds.New()
	dir, store := t.TempDir(), newFakeStore()
	s := atprotoService(t, pds, dir, store)
	x := signInAtproto(t, s, pds)
	if x.DID != fakepds.DID || x.Handle != fakepds.Handle || x.PDS != fakepds.PDS {
		t.Fatalf("identity = %+v", x)
	}
	// Signing in again as the same DID keeps one identity.
	again := signInAtproto(t, s, pds)
	if list, _ := s.ListAtproto(); again.ID != x.ID || len(list) != 1 {
		t.Fatalf("second sign-in: %+v, %+v", again, list)
	}
	// It survives a restart, and calls work with the stored session.
	s2 := atprotoService(t, pds, dir, store)
	sess, x2, err := s2.atprotoSession(context.Background(), fakepds.DID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := x2.PutRecord(context.Background(), sess, "site.standard.document", "k1", map[string]any{"title": "t"}); err != nil {
		t.Fatal(err)
	}
	// No token or key outside the keychain.
	v, _ := store.Get(atprotoSecretKey(x.ID))
	for _, needle := range []string{sess.AccessToken, sess.RefreshToken} {
		if needle == "" || !strings.Contains(v, needle) {
			t.Fatal("session not in the keychain")
		}
		_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				if b, _ := os.ReadFile(p); strings.Contains(string(b), needle) {
					t.Errorf("%s holds a token", p)
				}
			}
			return nil
		})
	}
}

func TestAtprotoRefreshBeforeUse(t *testing.T) {
	pds := fakepds.New()
	pds.TokenTTL = 120
	s := atprotoService(t, pds, t.TempDir(), newFakeStore())
	clock := time.Now()
	s.now = func() time.Time { return clock }
	signInAtproto(t, s, pds)
	first, _, err := s.atprotoSession(context.Background(), fakepds.DID)
	if err != nil {
		t.Fatal(err)
	}
	clock = clock.Add(90 * time.Second) // within a minute of expiry
	next, _, err := s.atprotoSession(context.Background(), fakepds.DID)
	if err != nil || next.AccessToken == first.AccessToken {
		t.Fatalf("not refreshed: %v", err)
	}
}

func TestRemoveAtproto(t *testing.T) {
	pds := fakepds.New()
	store := newFakeStore()
	s := atprotoService(t, pds, t.TempDir(), store)
	x := signInAtproto(t, s, pds)
	s.sites["s1"] = SiteSummary{ID: "s1", Name: "Blog", AtprotoDID: fakepds.DID}
	if err := s.RemoveAtproto(x.ID); !errors.Is(err, ErrAtprotoInUse) ||
		!strings.Contains(err.Error(), "Blog") {
		t.Fatalf("remove in use: %v", err)
	}
	delete(s.sites, "s1")
	if err := s.RemoveAtproto(x.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(atprotoSecretKey(x.ID)); err == nil {
		t.Error("session outlived the identity")
	}
	if _, _, err := s.atprotoSession(context.Background(), fakepds.DID); !errors.Is(
		err,
		ErrAtprotoNoSession,
	) {
		t.Errorf("session after removal: %v", err)
	}
}

func TestAtprotoSignInCancel(t *testing.T) {
	pds := fakepds.New()
	s := atprotoService(t, pds, t.TempDir(), newFakeStore())
	ctx := context.Background()
	si, err := s.StartAtprotoSignIn(ctx, "alice.example.com")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CancelAtprotoSignIn(si.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.WaitAtprotoSignIn(ctx, si.ID); err == nil {
		t.Fatal("cancelled sign-in succeeded")
	}
	if _, err := s.StartAtprotoSignIn(ctx, "nobody.example.com"); err == nil {
		t.Fatal("unknown handle accepted")
	}
}

func TestAtprotoIdentityCanReact(t *testing.T) {
	pds := fakepds.New()
	store := newFakeStore()
	s := atprotoService(t, pds, t.TempDir(), store)
	x := signInAtproto(t, s, pds)
	if list, _ := s.ListAtproto(); len(list) != 1 || !list[0].CanReact {
		t.Fatalf("a fresh sign-in must be able to react: %+v", list)
	}
	// A session from before likes existed: only the post scope.
	v, _ := store.Get(atprotoSecretKey(x.ID))
	var sec atprotoSecret
	if err := json.Unmarshal([]byte(v), &sec); err != nil {
		t.Fatal(err)
	}
	sec.Credentials.Scope = "atproto repo:app.bsky.feed.post?action=create"
	b, _ := json.Marshal(sec)
	_ = store.Set(atprotoSecretKey(x.ID), string(b))
	if list, _ := s.ListAtproto(); list[0].CanReact {
		t.Fatalf("an old session must not be able to react: %+v", list)
	}
}
