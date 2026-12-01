package platform_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"

	"github.com/omasiv/app/core/secrets"
	"github.com/omasiv/app/desktop/platform"
)

// The tests use go-keyring's in-memory mock, so they never touch the real
// keychain.

func TestKeychainStore(t *testing.T) {
	keyring.MockInit()
	s := platform.NewKeychain(platform.KeychainService)

	if _, err := s.Get("account:1"); !errors.Is(err, secrets.ErrNotFound) {
		t.Fatalf("Get of a missing key = %v, want ErrNotFound", err)
	}
	if err := s.Delete("account:1"); !errors.Is(err, secrets.ErrNotFound) {
		t.Fatalf("Delete of a missing key = %v, want ErrNotFound", err)
	}
	if err := s.Set("account:1", "test-token-1"); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Get("account:1"); err != nil || got != "test-token-1" {
		t.Fatalf("Get = %q, %v", got, err)
	}
	// The value is stored under the app's service name.
	if got, err := keyring.Get(platform.KeychainService, "account:1"); err != nil ||
		got != "test-token-1" {
		t.Fatalf("keyring entry under %q = %q, %v", platform.KeychainService, got, err)
	}
	if err := s.Delete("account:1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get("account:1"); !errors.Is(err, secrets.ErrNotFound) {
		t.Fatalf("Get after Delete = %v, want ErrNotFound", err)
	}
}

func TestKeychainStoreErrors(t *testing.T) {
	locked := errors.New("locked")
	keyring.MockInitWithError(locked)
	t.Cleanup(keyring.MockInit)
	s := platform.NewKeychain(platform.KeychainService)

	_, getErr := s.Get("k")
	for name, err := range map[string]error{"Get": getErr, "Set": s.Set("k", "test-token-1"), "Delete": s.Delete("k")} {
		if !errors.Is(err, locked) || errors.Is(err, secrets.ErrNotFound) {
			t.Errorf("%s = %v, want the keychain's error and not ErrNotFound", name, err)
		}
		if err != nil && !strings.HasPrefix(err.Error(), "keychain:") {
			t.Errorf("%s error %q does not start with keychain:", name, err)
		}
		if err != nil && strings.Contains(err.Error(), "test-token-1") {
			t.Errorf("%s error carries the secret", name)
		}
	}
}
