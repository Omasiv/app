package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/webxsid/pressroom/core/hosts"
	"github.com/webxsid/pressroom/core/secrets"
)

// refreshBefore: an access token this close to expiry is refreshed before use.
const refreshBefore = 5 * time.Minute

// AuthKind is how an account signs in.
type AuthKind string

const (
	AuthToken     AuthKind = "token"        // a token the user entered; never refreshed
	AuthGitHubApp AuthKind = "github-app"   // GitHub App user token from the device flow; refreshed
	AuthGitLab    AuthKind = "gitlab-oauth" // GitLab OAuth token from the device flow; refreshed (ADR 0051)
)

// managed reports whether the account's token comes from a sign-in flow, stored as a token pair and refreshed.
func (k AuthKind) managed() bool { return k == AuthGitHubApp || k == AuthGitLab }

// deviceHost is a host the app signs in to with the OAuth device flow.
type deviceHost interface {
	Host() string
	Configured() bool
	StartDevice(ctx context.Context) (hosts.DeviceCode, error)
	PollDevice(ctx context.Context, deviceCode string) (hosts.Token, error)
	Refresh(ctx context.Context, refreshToken string) (hosts.Token, error)
	User(ctx context.Context, accessToken string) (hosts.User, error)
}

// deviceHostFor returns the sign-in client for a host name, and the account kind and host kind it makes.
func (s *Service) deviceHostFor(
	host string,
) (dh deviceHost, auth AuthKind, kind hosts.Kind, ok bool) {
	switch {
	case host == s.gh.Host():
		return s.gh, AuthGitHubApp, hosts.GitHub, true
	case s.gl != nil && host == s.gl.Host():
		return s.gl, AuthGitLab, hosts.GitLab, true
	}
	return nil, "", "", false
}

// ErrManagedToken: the account's token is managed by a sign-in flow and
// cannot be set by hand.
var ErrManagedToken = errors.New("this account signs in through the host; sign in again instead")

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

// accountLock returns the lock that serialises token refreshes and sign-in
// updates for one account.
//
// It returns false for an account that does not exist (any more), so a
// removed account's lock is not re-created.
func (s *Service) accountLock(accountID string) (*sync.Mutex, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.accounts[accountID]; !ok {
		return nil, false
	}
	m, ok := s.refreshMu[accountID]
	if !ok {
		m = &sync.Mutex{}
		s.refreshMu[accountID] = m
	}
	return m, true
}

// accountExists reports whether the account is still listed.
func (s *Service) accountExists(accountID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.accounts[accountID]
	return ok
}

// freshToken returns a usable access token for an AuthGitHubApp account,
// refreshing and saving the pair first when it is about to expire. Only one
// refresh runs per account at a time: GitHub kills a pair the moment it is
// refreshed, so two refreshes at once would leave the loser with dead tokens.
//
// It never returns a token it could not save, and it leaves the stored pair
// untouched when the refresh itself fails.
func (s *Service) freshToken(ctx context.Context, a Account) (string, error) {
	lock, ok := s.accountLock(a.ID)
	if !ok {
		return "", fmt.Errorf("api: account %s: %w", a.ID, ErrNotFound)
	}
	lock.Lock()
	defer lock.Unlock()
	// RemoveAccount may have run while this waited for the lock.
	if !s.accountExists(a.ID) {
		return "", fmt.Errorf("api: account %s: %w", a.ID, ErrNotFound)
	}

	// Read under the lock: a caller that waited finds the pair the first one saved.
	st, err := s.readStoredToken(a.ID)
	switch {
	case errors.Is(err, secrets.ErrNotFound):
		return "", fmt.Errorf(
			"%w: account %q has no stored sign-in; sign in again",
			ErrAuth,
			a.Label,
		)
	case errors.Is(err, ErrAuth):
		return "", err
	case err != nil:
		return "", fmt.Errorf("read the sign-in of account %q: %w", a.Label, err)
	}
	now := s.now()
	if st.AccessExpires.IsZero() || now.Before(st.AccessExpires.Add(-refreshBefore)) {
		return st.Access, nil
	}
	again := fmt.Errorf(
		"%w: the sign-in of account %q has expired; sign in again",
		ErrAuth,
		a.Label,
	)
	if st.Refresh == "" || !st.RefreshExpires.IsZero() && !now.Before(st.RefreshExpires) {
		return "", again
	}
	// GitHub kills the old pair as soon as it answers. If the caller goes away
	// meanwhile, the answer must still be read and saved, so the refresh does
	// not follow ctx's cancellation; the HTTP client's timeout bounds it.
	var dh deviceHost = s.gh
	if a.Auth == AuthGitLab {
		dh = s.gl
	}
	tok, err := dh.Refresh(context.WithoutCancel(ctx), st.Refresh)
	switch {
	case errors.Is(err, hosts.ErrBadRefresh):
		return "", again
	case err != nil:
		return "", fmt.Errorf("refresh the sign-in of account %q: %w", a.Label, err)
	}
	// The old pair is dead from here on: save the new one before using it.
	if err := s.writeStoredToken(a.ID, newStoredToken(tok, s.now())); err != nil {
		return "", fmt.Errorf("save the refreshed sign-in of account %q: %w", a.Label, err)
	}
	return tok.Access, nil
}

// saveGitHubAccount adds (accountID "") or updates a github-app account for
// the GitHub user u and writes its tokens: secret first, accounts.json second,
// as AddAccount does. An update is refused with ErrAccountMismatch if the
// account belongs to another GitHub user.
func (s *Service) saveSignInAccount(
	dh deviceHost,
	auth AuthKind,
	kind hosts.Kind,
	accountID string,
	u hosts.User,
	t hosts.Token,
) (Account, error) {
	host := dh.Host()
	remoteID := strconv.FormatInt(u.ID, 10)
	st := newStoredToken(t, s.now())

	if accountID == "" {
		// The same GitHub user signing in again updates their account.
		accountID = s.signInAccountFor(host, auth, remoteID)
	}
	if accountID != "" {
		// No refresh of the old pair may run while it is being replaced.
		lock, ok := s.accountLock(accountID)
		if !ok {
			return Account{}, fmt.Errorf("api: account %s: %w", accountID, ErrNotFound)
		}
		lock.Lock()
		defer lock.Unlock()
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	var a, old Account
	if accountID == "" {
		id, err := s.newAccountIDLocked()
		if err != nil {
			return Account{}, err
		}
		a = Account{ID: id, Host: host, Kind: kind, Auth: auth, CreatedAt: s.now().UTC()}
	} else {
		var ok bool
		if old, ok = s.accounts[accountID]; !ok {
			return Account{}, fmt.Errorf("api: account %s: %w", accountID, ErrNotFound)
		}
		if old.Auth != auth || old.Host != host || old.RemoteID != remoteID {
			return Account{}, fmt.Errorf("%w: account %q belongs to another user or host than the one that signed in", ErrAccountMismatch, old.Label)
		}
		a = old
	}
	// A label the user set survives signing in again; the default follows a renamed login.
	if accountID == "" || old.Label == old.Username+"@"+host {
		a.Label = u.Login + "@" + host
	}
	a.Username, a.RemoteID, a.AvatarURL = u.Login, remoteID, u.AvatarURL

	if err := s.writeStoredToken(a.ID, st); err != nil {
		return Account{}, fmt.Errorf("api: save sign-in: %w", err)
	}
	s.accounts[a.ID] = a
	if err := saveAccounts(s.dataDir, s.accounts); err != nil {
		if accountID == "" {
			delete(s.accounts, a.ID)
			_ = s.store.Delete(secretKey(a.ID))
		} else {
			// The new tokens are valid for this account either way; only the
			// renamed login was not saved.
			s.accounts[a.ID] = old
		}
		return Account{}, err
	}
	return a, nil
}

// signInAccountFor returns the ID of the sign-in account for this host and
// remote user ID, or "".
func (s *Service) signInAccountFor(host string, auth AuthKind, remoteID string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, a := range sortedAccounts(s.accounts) {
		if a.Auth == auth && a.Host == host && a.RemoteID == remoteID {
			return a.ID
		}
	}
	return ""
}
