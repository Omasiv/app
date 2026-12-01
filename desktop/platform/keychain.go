// Package platform holds the desktop shell's implementations of the OS
// pieces the core asks for through interfaces.
package platform

import (
	"errors"
	"fmt"

	"github.com/zalando/go-keyring"

	"github.com/omasiv/app/core/secrets"
)

// KeychainService is the default service name entries are stored under, for the release app.
const KeychainService = "omasiv"

type keychain struct{ service string }

// NewKeychain returns a secrets.Store backed by the OS keychain (Keychain on
// macOS, the Secret Service on Linux, Credential Manager on Windows).
func NewKeychain(service string) secrets.Store { return keychain{service: service} }

func (k keychain) Get(key string) (string, error) {
	v, err := keyring.Get(k.service, key)
	if err != nil {
		return "", wrap(err)
	}
	return v, nil
}

func (k keychain) Set(key, value string) error {
	return wrap(keyring.Set(k.service, key, value))
}

func (k keychain) Delete(key string) error {
	return wrap(keyring.Delete(k.service, key))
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
