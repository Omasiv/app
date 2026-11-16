package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/webxsid/pressroom/core/hosts"
)

// AuthKind is how an account signs in.
type AuthKind string

const (
	AuthToken     AuthKind = "token"      // a token the user entered; never refreshed
	AuthGitHubApp AuthKind = "github-app" // GitHub App user token from the device flow; refreshed
)

// ErrManagedToken: the account's token is managed by a sign-in flow and
// cannot be set by hand.
var ErrManagedToken = errors.New("this account signs in through the host; sign in again instead")

// auth is the account's sign-in kind. Accounts saved before the field existed
// have none and are token accounts.
func (a Account) auth() AuthKind {
	if a.Auth == "" {
		return AuthToken
	}
	return a.Auth
}

// storedToken is the keychain value of an AuthGitHubApp account: the access
// token, the refresh token and when each stops working, as one JSON value so
// the pair always changes in one write. Zero times mean "does not expire".
type storedToken struct {
	Access         string    `json:"access"`
	Refresh        string    `json:"refresh,omitempty"`
	AccessExpires  time.Time `json:"accessExpires,omitzero"`
	RefreshExpires time.Time `json:"refreshExpires,omitzero"`
}

// newStoredToken turns what the host issued at time now into what is stored.
func newStoredToken(t hosts.Token, now time.Time) storedToken {
	st := storedToken{Access: t.Access, Refresh: t.Refresh}
	if t.ExpiresIn > 0 {
		st.AccessExpires = now.Add(t.ExpiresIn).UTC()
	}
	if t.RefreshExpiresIn > 0 {
		st.RefreshExpires = now.Add(t.RefreshExpiresIn).UTC()
	}
	return st
}

// readStoredToken reads an account's stored tokens. A missing entry is the
// store's secrets.ErrNotFound; an entry that cannot be used is ErrAuth. The
// stored value never appears in an error.
func (s *Service) readStoredToken(accountID string) (storedToken, error) {
	raw, err := s.store.Get(secretKey(accountID))
	if err != nil {
		return storedToken{}, err
	}
	var st storedToken
	if json.Unmarshal([]byte(raw), &st) != nil || st.Access == "" {
		return storedToken{}, fmt.Errorf("%w: the stored sign-in is damaged", ErrAuth)
	}
	return st, nil
}

// writeStoredToken saves an account's tokens in one write.
func (s *Service) writeStoredToken(accountID string, t storedToken) error {
	b, err := json.Marshal(t)
	if err != nil {
		return fmt.Errorf("api: encode sign-in: %w", err)
	}
	return s.store.Set(secretKey(accountID), string(b))
}
