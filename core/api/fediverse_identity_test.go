package api

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/fediverse"
	"github.com/webxsid/pressroom/core/internal/fakemasto"
)

func fediverseService(t *testing.T, f *fakemasto.Server, dir string, store *fakeStore) *Service {
	t.Helper()
	s, err := New(dir, store, Options{HTTPClient: f.Client()})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func signInFediverse(t *testing.T, s *Service, f *fakemasto.Server) FediverseIdentity {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	si, err := s.StartFediverseSignIn(ctx, "masto.example.com")
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if !strings.HasPrefix(si.AuthURL, fakemasto.URL+"/oauth/authorize?") {
		t.Fatalf("auth URL = %q", si.AuthURL)
	}
	if si.NeedsCode {
		t.Fatal("loopback should work")
	}
	if _, err := f.Browser(si.AuthURL); err != nil {
		t.Fatal(err)
	}
	x, err := s.WaitFediverseSignIn(ctx, si.ID)
	if err != nil {
		t.Fatalf("wait: %v", err)
	}
	return x
}

func TestFediverseSignInStoresTokenOnlyInKeychain(t *testing.T) {
	f := fakemasto.New()
	dir, store := t.TempDir(), newFakeStore()
	s := fediverseService(t, f, dir, store)
	x := signInFediverse(t, s, f)
	if x.Instance != fakemasto.URL || x.Acct != "alice@masto.example.com" || x.AccountID != fakemasto.AccountID || x.DisplayName != "Alice" {
		t.Fatalf("identity = %+v", x)
	}
	b, err := os.ReadFile(filepath.Join(dir, "fediverse.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), fakemasto.Token) || strings.Contains(strings.ToLower(string(b)), "secret") {
		t.Fatalf("fediverse.json holds a secret:\n%s", b)
	}
	v, err := store.Get("fediverse:" + x.ID)
	if err != nil || !strings.Contains(v, fakemasto.Token) {
		t.Fatalf("keychain value = %q, %v", v, err)
	}
	// It survives a restart.
	s2 := fediverseService(t, f, dir, store)
	if list, err := s2.ListFediverse(); err != nil || len(list) != 1 || list[0].ID != x.ID {
		t.Fatalf("after restart: %+v, %v", list, err)
	}
}

func TestFediverseSignInAgainReplacesSession(t *testing.T) {
	f := fakemasto.New()
	s := fediverseService(t, f, t.TempDir(), newFakeStore())
	x := signInFediverse(t, s, f)
	again := signInFediverse(t, s, f)
	if list, _ := s.ListFediverse(); again.ID != x.ID || len(list) != 1 {
		t.Fatalf("second sign-in: %+v, %+v", again, list)
	}
}

func TestFediverseSignInWithPastedCode(t *testing.T) {
	f := fakemasto.New()
	f.RefuseLoopback = true
	s := fediverseService(t, f, t.TempDir(), newFakeStore())
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	si, err := s.StartFediverseSignIn(ctx, "masto.example.com")
	if err != nil || !si.NeedsCode {
		t.Fatalf("start: %+v, %v", si, err)
	}
	code, err := f.Browser(si.AuthURL)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SubmitFediverseCode(si.ID, code); err != nil {
		t.Fatal(err)
	}
	x, err := s.WaitFediverseSignIn(ctx, si.ID)
	if err != nil || x.Acct != "alice@masto.example.com" {
		t.Fatalf("wait: %+v, %v", x, err)
	}
}

func TestFediverseCancelSignIn(t *testing.T) {
	f := fakemasto.New()
	s := fediverseService(t, f, t.TempDir(), newFakeStore())
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	si, err := s.StartFediverseSignIn(ctx, "masto.example.com")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CancelFediverseSignIn(si.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.WaitFediverseSignIn(ctx, si.ID); !errors.Is(err, ErrSignInCancelled) {
		t.Fatalf("wait after cancel = %v, want ErrSignInCancelled", err)
	}
}

func TestFediverseRemoveRefusedWhileSiteUses(t *testing.T) {
	f := fakemasto.New()
	store := newFakeStore()
	s := fediverseService(t, f, t.TempDir(), store)
	x := signInFediverse(t, s, f)
	s.sites["s1"] = SiteSummary{ID: "s1", Name: "Blog", FediverseAcct: x.Acct}
	if err := s.RemoveFediverse(x.ID); !errors.Is(err, ErrFediverseInUse) || !strings.Contains(err.Error(), "Blog") {
		t.Fatalf("remove while used = %v", err)
	}
	delete(s.sites, "s1")
	if err := s.RemoveFediverse(x.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get("fediverse:" + x.ID); err == nil {
		t.Error("the session is still in the keychain")
	}
	if list, _ := s.ListFediverse(); len(list) != 0 {
		t.Errorf("identities after remove: %+v", list)
	}
}

func TestFediverseRevokedTokenGivesNoSession(t *testing.T) {
	f := fakemasto.New()
	s := fediverseService(t, f, t.TempDir(), newFakeStore())
	x := signInFediverse(t, s, f)
	_, p, err := s.fediverseProvider(x.Acct)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Verify(context.Background()); err != nil {
		t.Fatal(err)
	}
	f.Revoke()
	_, err = p.Verify(context.Background())
	if got := fediverseErr(err); !errors.Is(got, ErrFediverseNoSession) {
		t.Fatalf("revoked: %v, want ErrFediverseNoSession", got)
	}
	if list, _ := s.ListFediverse(); len(list) != 1 {
		t.Fatalf("the identity must stay, so the user can sign in again: %+v", list)
	}
	// A missing secret is the same state.
	if _, _, err := s.fediverseProvider("nobody@masto.example.com"); !errors.Is(err, ErrFediverseNoSession) {
		t.Fatalf("unknown account: %v", err)
	}
	_ = fediverse.ErrUnauthorized
}

func TestFediverseAbandonedSignInIsForgotten(t *testing.T) {
	old := fediverseSignInGrace
	fediverseSignInGrace = 20 * time.Millisecond
	defer func() { fediverseSignInGrace = old }()
	f := fakemasto.New()
	s := fediverseService(t, f, t.TempDir(), newFakeStore())
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	// Start and walk away, as when Settings closes mid sign-in: no Wait, no Cancel.
	if _, err := s.StartFediverseSignIn(ctx, "masto.example.com"); err != nil {
		t.Fatal(err)
	}
	// Cancelled without Wait (the pasted-code flow's Cancel button).
	si2, err := s.StartFediverseSignIn(ctx, "masto.example.com")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CancelFediverseSignIn(si2.ID); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		s.mu.Lock()
		n := len(s.fediverseSignIns)
		s.mu.Unlock()
		if n == 1 { // only the first, which has no timeout in this test, remains
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d sign-ins still held; a cancelled one must be dropped", n)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
