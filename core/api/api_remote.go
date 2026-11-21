package api

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/hosts"
	"github.com/webxsid/pressroom/core/secrets"
)

var (
	// ErrAuth: the host refused the account's token, or the repository needs a
	// sign-in and none was given.
	ErrAuth = errors.New("sign-in failed or required")
	// ErrAccountMismatch: the account cannot be used with this URL (another
	// host, not HTTPS, or an SSH URL).
	ErrAccountMismatch = errors.New("account cannot be used with this repository URL")
)

// RemoteInfo is what a repository advertises before it is added as a site.
type RemoteInfo struct {
	DefaultBranch string   `json:"defaultBranch"` // "" for an empty repository
	Branches      []string `json:"branches"`      // sorted; never null
}

// RemoteInfo lists the branches of the repository at repoURL without cloning
// it. It is how a URL and an account's token are checked before AddSite, and
// what a branch picker shows. accountID "" asks anonymously.
func (s *Service) RemoteInfo(ctx context.Context, repoURL, accountID string) (RemoteInfo, error) {
	repoURL = strings.TrimSpace(repoURL)
	if repoURL == "" {
		return RemoteInfo{}, errors.New("api: repo URL is required")
	}
	if parseRepoURL(repoURL).secret {
		// Not wrapped with the URL: the error may be logged or shown.
		return RemoteInfo{}, ErrCredentialsInURL
	}
	acc, err := s.checkAccountURL(repoURL, accountID)
	if err != nil {
		return RemoteInfo{}, err
	}
	info, err := gitsync.ListRemote(ctx, repoURL, s.credentials(accountID))
	if err != nil {
		return RemoteInfo{}, s.explainNotInstalled(
			ctx,
			acc,
			repoURL,
			fmt.Errorf("api: remote info: %w", authErr(err)),
		)
	}
	if err := s.requireInstalled(ctx, acc, repoURL); err != nil {
		return RemoteInfo{}, err
	}
	branches := info.Branches
	if branches == nil {
		branches = []string{}
	}
	return RemoteInfo{DefaultBranch: info.DefaultBranch, Branches: branches}, nil
}

// checkAccountURL returns the account for accountID after checking that it
// may be used with repoURL. accountID "" returns (nil, nil).
//
// A token is only ever sent over HTTPS to the account's own host and port, so
// it cannot reach another server or travel in clear text. Plain HTTP is
// allowed to a loopback address only (a server on this machine).
func (s *Service) checkAccountURL(repoURL, accountID string) (*Account, error) {
	if accountID == "" {
		return nil, nil
	}
	s.mu.Lock()
	a, ok := s.accounts[accountID]
	s.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("api: account %s: %w", accountID, ErrNotFound)
	}
	mismatch := func(why string) error {
		return fmt.Errorf("%w: %s (account %q is for %s)", ErrAccountMismatch, why, a.Label, a.Host)
	}
	u, err := url.Parse(strings.TrimSpace(repoURL))
	if err != nil || !strings.Contains(repoURL, "://") || u.Host == "" {
		return nil, mismatch("an account needs an https:// URL")
	}
	if u.User != nil {
		return nil, mismatch("the URL must not carry a user name")
	}
	host := strings.ToLower(u.Host)
	switch strings.ToLower(u.Scheme) {
	case "https":
		host = strings.TrimSuffix(host, ":443")
	case "http":
		if !isLoopback(u.Hostname()) {
			return nil, mismatch("an account is not sent over plain http")
		}
		host = strings.TrimSuffix(host, ":80")
	default:
		return nil, mismatch("an account needs an https:// URL")
	}
	if host != a.Host {
		return nil, mismatch("the URL is on another host")
	}
	return &a, nil
}

// isLoopback reports whether host (no port) is this machine.
func isLoopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// credentials returns the gitsync callback for an account: it reads the
// token from the secrets store each time it is called, so a replaced token is
// used at the next network operation and nothing is cached. accountID ""
// gives nil (anonymous).
//
// It never falls back to anonymous: an account that is gone or has no token
// is ErrAuth, and a store that fails is that failure.
func (s *Service) credentials(accountID string) gitsync.CredentialsFunc {
	if accountID == "" {
		return nil
	}
	return func(ctx context.Context) (gitsync.Credential, error) {
		s.mu.Lock()
		a, ok := s.accounts[accountID]
		s.mu.Unlock()
		if !ok {
			return gitsync.Credential{}, fmt.Errorf(
				"%w: the site's account no longer exists",
				ErrAuth,
			)
		}
		if a.Auth.managed() {
			access, err := s.freshToken(ctx, a)
			if err != nil {
				return gitsync.Credential{}, err
			}
			// The host wants its own fixed user name with an OAuth token
			// (x-access-token, oauth2); the account's Username is the login, for display only.
			return gitsync.Credential{
				Username: hosts.GitUsername(a.Kind, ""),
				Password: access,
			}, nil
		}
		token, err := s.store.Get(secretKey(accountID))
		if errors.Is(err, secrets.ErrNotFound) || err == nil && token == "" {
			return gitsync.Credential{}, fmt.Errorf(
				"%w: account %q has no stored token",
				ErrAuth,
				a.Label,
			)
		}
		if err != nil {
			return gitsync.Credential{}, fmt.Errorf(
				"read the token of account %q: %w",
				a.Label,
				err,
			)
		}
		return gitsync.Credential{
			Username: hosts.GitUsername(a.Kind, a.Username),
			Password: token,
		}, nil
	}
}

// authErr marks a failed call to the host: an authentication failure as
// ErrAuth, a network failure as ErrOffline, keeping the cause.
func authErr(err error) error {
	if err != nil && errors.Is(err, gitsync.ErrAuth) && !errors.Is(err, ErrAuth) {
		return fmt.Errorf("%w: %w", ErrAuth, err)
	}
	return offlineErr(err)
}
