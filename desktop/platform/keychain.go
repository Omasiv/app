// Package platform holds the desktop shell's implementations of the OS
// pieces the core asks for through interfaces.
package platform

import (
	"errors"
	"fmt"

	"github.com/zalando/go-keyring"

	"github.com/webxsid/pressroom/core/secrets"
)

// KeychainService is the service name entries are stored under.
const KeychainService = "pressroom"

type keychain struct{}

// NewKeychain returns a secrets.Store backed by the OS keychain (Keychain on
// macOS, the Secret Service on Linux, Credential Manager on Windows).
func NewKeychain() secrets.Store { return keychain{} }

func (keychain) Get(key string) (string, error) {
	v, err := keyring.Get(KeychainService, key)
	if err != nil {
		return "", wrap(err)
	}
	return v, nil
}

func (keychain) Set(key, value string) error {
	return wrap(keyring.Set(KeychainService, key, value))
}

func (keychain) Delete(key string) error {
	return wrap(keyring.Delete(KeychainService, key))
}

// wrap turns a missing entry into secrets.ErrNotFound and marks every other
// failure as coming from the keychain.
func wrap(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, keyring.ErrNotFound):
		return secrets.ErrNotFound
	}
	return fmt.Errorf("keychain: %w", err)
}
