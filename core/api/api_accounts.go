package api

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/webxsid/pressroom/core/hosts"
	"github.com/webxsid/pressroom/core/secrets"
)

var (
	// ErrAccountInUse: a site still uses the account.
	ErrAccountInUse = errors.New("account is used by a site")
	// ErrInvalidToken: the token is empty or holds characters a token cannot have.
	ErrInvalidToken = errors.New("token is empty or malformed")
)

const (
	maxTokenLen = 4096
	maxNameLen  = 200
)

// secretKey is where an account's token lives in the secrets store.
func secretKey(accountID string) string { return "account:" + accountID }

// ListAccounts returns the saved accounts, ordered by ID. Tokens are never
// returned by any call.
func (s *Service) ListAccounts() ([]Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return sortedAccounts(s.accounts), nil
}

// AddAccount saves a sign-in for a host: the token goes to the secrets store,
// everything else to accounts.json. The token is not checked against the host
// here; RemoteInfo does that for a repository.
func (s *Service) AddAccount(req AddAccountRequest) (Account, error) {
	host, err := accountHost(req.Host)
	if err != nil {
		return Account{}, err
	}
	kind := req.Kind
	if kind == "" {
		kind = hosts.Detect(host)
	}
	if !kind.Valid() {
		return Account{}, fmt.Errorf("api: add account: unknown host kind %q", kind)
	}
	username, err := cleanName("user name", req.Username)
	if err != nil {
		return Account{}, err
	}
	if strings.ContainsAny(username, ": \t") {
		return Account{}, errors.New(
			"api: add account: user name must not contain a colon or a space",
		)
	}
	label, err := cleanName("label", req.Label)
	if err != nil {
		return Account{}, err
	}
	if label == "" {
		label = string(kind) + "@" + host
		if username != "" {
			label = username + "@" + host
		}
	}
	token, err := cleanToken(req.Token)
	if err != nil {
		return Account{}, err
	}

	// The store is called under the lock, so an account and its secret change
	// together. A slow keychain delays other calls for that long.
	s.mu.Lock()
	defer s.mu.Unlock()
	id, err := s.newAccountIDLocked()
	if err != nil {
		return Account{}, err
	}
	a := Account{
		ID:        id,
		Host:      host,
		Kind:      kind,
		Username:  username,
		Label:     label,
		CreatedAt: time.Now().UTC(),
		Auth:      AuthToken,
	}
	// Secret first: an account without a token is worse than a stray secret,
	// and the secret is taken back if the account cannot be saved.
	if err := s.store.Set(secretKey(id), token); err != nil {
		return Account{}, fmt.Errorf("api: add account: store token: %w", err)
	}
	s.accounts[id] = a
	if err := saveAccounts(s.dataDir, s.accounts); err != nil {
		delete(s.accounts, id)
		_ = s.store.Delete(secretKey(id))
		return Account{}, err
	}
	return a, nil
}

// SetAccountToken replaces an account's token, e.g. after it expired or was
// revoked. Open sites pick it up at their next network operation.
func (s *Service) SetAccountToken(accountID, token string) error {
	token, err := cleanToken(token)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.accounts[accountID]
	if !ok {
		return ErrNotFound
	}
	if a.Auth != AuthToken {
		return ErrManagedToken
	}
	if err := s.store.Set(secretKey(accountID), token); err != nil {
		return fmt.Errorf("api: set account token: %w", err)
	}
	return nil
}

// UpdateAccount changes a git identity's label or commit author.
func (s *Service) UpdateAccount(accountID string, u AccountUpdate) (Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.accounts[accountID]
	if !ok {
		return Account{}, ErrNotFound
	}
	old := a
	if u.Label != nil {
		l, err := authorPart("the label", *u.Label)
		if err != nil {
			return Account{}, err
		}
		if l == "" {
			return Account{}, errors.New("the label cannot be empty")
		}
		a.Label = l
	}
	if u.AuthorName != nil {
		n, err := authorPart("the author name", *u.AuthorName)
		if err != nil {
			return Account{}, err
		}
		a.AuthorName = n
	}
	if u.AuthorEmail != nil {
		e, err := authorPart("the author email", *u.AuthorEmail)
		if err != nil {
			return Account{}, err
		}
		if e != "" && (!strings.Contains(e, "@") || strings.Contains(e, " ")) {
			return Account{}, fmt.Errorf("%q is not an email address", e)
		}
		a.AuthorEmail = e
	}
	s.accounts[accountID] = a
	if err := saveAccounts(s.dataDir, s.accounts); err != nil {
		s.accounts[accountID] = old
		return Account{}, err
	}
	return a, nil
}

// authorPart checks text that ends up in a commit's author line: no control
// characters and no angle brackets, which git uses to delimit the email.
func authorPart(what, v string) (string, error) {
	v, err := cleanName(what, v)
	if err != nil {
		return "", err
	}
	if strings.ContainsAny(v, "<>") {
		return "", fmt.Errorf("%s cannot contain < or >", what)
	}
	return v, nil
}

// sitesUsingLocked names the sites matching use, sorted. s.mu must be held.
func (s *Service) sitesUsingLocked(use func(SiteSummary) bool) []string {
	var out []string
	for _, site := range s.sites {
		if use(site) {
			out = append(out, site.Name)
		}
	}
	sort.Strings(out)
	return out
}

// RemoveAccount deletes an account and its token. It is refused with
// ErrAccountInUse while a site uses the account.
func (s *Service) RemoveAccount(accountID string) error {
	// Wait for any token refresh of this account to finish, so it cannot
	// write new tokens after the old ones are deleted. Order: account lock,
	// then s.mu.
	lock, ok := s.accountLock(accountID)
	if !ok {
		return ErrNotFound
	}
	lock.Lock()
	defer lock.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.accounts[accountID]
	if !ok {
		return ErrNotFound
	}
	if users := s.sitesUsingLocked(func(site SiteSummary) bool { return site.AccountID == accountID }); len(
		users,
	) > 0 {
		return fmt.Errorf("api: remove account: %w: %s", ErrAccountInUse, strings.Join(users, ", "))
	}
	// The secret goes first: if the keychain refuses, the account stays listed
	// and can be removed again. A secret that is already gone is fine.
	if err := s.store.Delete(secretKey(accountID)); err != nil &&
		!errors.Is(err, secrets.ErrNotFound) {
		return fmt.Errorf("api: remove account: delete token: %w", err)
	}
	delete(s.accounts, accountID)
	delete(s.refreshMu, accountID)
	if err := saveAccounts(s.dataDir, s.accounts); err != nil {
		// The token is gone, so keep the account listed: it now fails with a
		// clear "no stored token" until a new token is set or it is removed again.
		s.accounts[accountID] = a
		return err
	}
	return nil
}

// newAccountIDLocked returns an ID no account has. Callers hold s.mu.
func (s *Service) newAccountIDLocked() (string, error) {
	return s.newIDLocked(func(id string) bool { _, ok := s.accounts[id]; return ok })
}

// newIDLocked returns a random ID that taken refuses.
func (s *Service) newIDLocked(taken func(string) bool) (string, error) {
	for {
		id, err := newSiteID()
		if err != nil {
			return "", err
		}
		if !taken(id) {
			return id, nil
		}
	}
}

// accountHost reduces what the user typed (a host name, host:port, or any
// repository URL on the host) to a lower-case host, with the port only when
// it is not the HTTPS default.
func accountHost(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	var host string
	scheme, _, isURL := strings.Cut(raw, "://")
	switch {
	case raw == "":
	case isURL || strings.Contains(raw, "@"):
		r := parseRepoURL(raw)
		if r.secret {
			// Not wrapped with the URL: the error may be logged or shown.
			return "", ErrCredentialsInURL
		}
		host = r.host
		// An account is used over https (or http to this machine), so the
		// port of another transport is not part of its host: an ssh:// URL
		// with port 2222 names the same server as its https address.
		switch strings.ToLower(scheme) {
		case "https":
		case "http":
			host = strings.TrimSuffix(host, ":80")
		default:
			if h, _, err := net.SplitHostPort(host); err == nil && isURL {
				host = h
				if strings.Contains(h, ":") {
					host = "[" + h + "]"
				}
			}
		}
	default:
		if u, err := url.Parse("https://" + raw); err == nil {
			host = strings.ToLower(u.Host)
		}
	}
	host = strings.TrimSuffix(host, ":443")
	bad := func(r rune) bool { return r <= 0x20 || r == 0x7f || strings.ContainsRune(`/\@?#`, r) }
	if host == "" || strings.HasPrefix(host, ":") || strings.IndexFunc(host, bad) >= 0 {
		return "", errors.New("api: add account: a host name is required, such as github.com")
	}
	return host, nil
}

// cleanToken trims a pasted token and checks it is printable ASCII with no
// spaces. Errors never include the token.
func cleanToken(token string) (string, error) {
	token = strings.TrimSpace(token)
	if token == "" || len(token) > maxTokenLen {
		return "", ErrInvalidToken
	}
	for i := range len(token) {
		if c := token[i]; c <= 0x20 || c >= 0x7f {
			return "", ErrInvalidToken
		}
	}
	return token, nil
}

// cleanName trims a user name or label and refuses control characters.
func cleanName(what, v string) (string, error) {
	v = strings.TrimSpace(v)
	if len(v) > maxNameLen {
		return "", fmt.Errorf("api: add account: %s is longer than %d bytes", what, maxNameLen)
	}
	if strings.IndexFunc(v, unicode.IsControl) >= 0 {
		return "", fmt.Errorf("api: add account: %s contains a control character", what)
	}
	return v, nil
}
