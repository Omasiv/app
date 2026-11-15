package secrets

import "errors"

// ErrNotFound: the store has no value for the key. Get and Delete return it
// (wrapped or not) for a missing key.
var ErrNotFound = errors.New("secrets: not found")

// Store holds credentials. Implemented by each shell (desktop: keychain/keyring).
// Implementations must be safe for concurrent use.
type Store interface {
	Get(key string) (string, error)
	Set(key, value string) error
	Delete(key string) error
}
