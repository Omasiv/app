package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/webxsid/pressroom/core/fediverse"
	"github.com/webxsid/pressroom/core/secrets"
)

// Fediverse identities (ADR 0054): an account on a Mastodon-API server signed
// in on this device. The token and the app's client secret live only in the
// secrets store under fediverse:<id>; fediverse.json holds who it is.

const (
	fediverseFile    = "fediverse.json"
	fediverseVersion = 1
)

var (
	// ErrFediverseInUse: a site posts as this account.
	ErrFediverseInUse = errors.New("fediverse account is used by a site")
	// ErrFediverseNoSession: the account has no usable sign-in on this device (missing or refused); sign in again.
	ErrFediverseNoSession = errors.New("this fediverse account needs signing in again")
)

// FediverseIdentity is a fediverse account on this device. It never holds secrets.
type FediverseIdentity struct {
	ID          string    `json:"id"`
	Instance    string    `json:"instance"`  // https origin
	Acct        string    `json:"acct"`      // alice@example.social
	AccountID   string    `json:"accountId"` // the server's ID for the account
	DisplayName string    `json:"displayName"`
	Avatar      string    `json:"avatar"`
	CreatedAt   time.Time `json:"createdAt"`
	// SignedOut: this device has no working session for the account (the keychain has none, or the server
	// refused the token), so signing in again is needed. Never a secret.
	SignedOut bool `json:"signedOut,omitempty"`
}

// FediverseSignIn is a sign-in waiting for the user in the browser.
type FediverseSignIn struct {
	ID      string `json:"id"`
	AuthURL string `json:"authUrl"` // open in the browser
	// NeedsCode: the server refused the usual redirect; the user pastes the code it shows (SubmitFediverseCode).
	NeedsCode bool `json:"needsCode"`
}

type fediverseDoc struct {
	Version    int                 `json:"version"`
	Identities []FediverseIdentity `json:"identities"`
}

// fediverseSecret is the keychain value.
type fediverseSecret struct {
	Instance     string `json:"instance"`
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
	AccessToken  string `json:"accessToken"`
}

type fediverseSignIn struct {
	login     *fediverse.Login
	mu        sync.Mutex
	cancelled bool
}

// fediverseSignInGrace is how long an ended sign-in stays known, so a late
// Wait still hears "cancelled". A variable for tests.
var fediverseSignInGrace = 30 * time.Second

func fediverseSecretKey(id string) string { return "fediverse:" + id }

func loadFediverse(dir string) (map[string]FediverseIdentity, error) {
	out := map[string]FediverseIdentity{}
	b, err := os.ReadFile(filepath.Join(dir, fediverseFile))
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, fmt.Errorf("api: read fediverse identities: %w", err)
	}
	var doc fediverseDoc
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("api: parse %s: %w", fediverseFile, err)
	}
	if doc.Version > fediverseVersion {
		return nil, fmt.Errorf(
			"api: fediverse identities version %d is newer than this app supports (%d)",
			doc.Version,
			fediverseVersion,
		)
	}
	for _, x := range doc.Identities {
		out[x.ID] = x
	}
	return out, nil
}

func saveFediverse(dir string, m map[string]FediverseIdentity) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("api: create data dir: %w", err)
	}
	list := make([]FediverseIdentity, 0, len(m))
	for _, x := range m {
		list = append(list, x)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	b, err := json.MarshalIndent(
		fediverseDoc{Version: fediverseVersion, Identities: list},
		"",
		"  ",
	)
	if err != nil {
		return fmt.Errorf("api: encode fediverse identities: %w", err)
	}
	return writeFileAtomic(dir, fediverseFile, append(b, '\n'), "fediverse identities")
}

// ListFediverse returns this device's fediverse identities, ordered by ID.
func (s *Service) ListFediverse() ([]FediverseIdentity, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]FediverseIdentity, 0, len(s.fediverse))
	for _, x := range s.fediverse {
		// A session missing from the keychain is known without asking the server.
		if v, err := s.store.Get(fediverseSecretKey(x.ID)); err != nil || v == "" {
			x.SignedOut = true
		}
		out = append(out, x)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// fediverseUnauthorized maps a refused token to ErrFediverseNoSession and
// remembers it for the account (best effort), so the account list can say
// "sign in again". Other errors pass through.
func (s *Service) fediverseUnauthorized(acct string, err error) error {
	if !errors.Is(err, fediverse.ErrUnauthorized) {
		return err
	}
	s.mu.Lock()
	for id, x := range s.fediverse {
		if x.Acct == acct && !x.SignedOut {
			x.SignedOut = true
			s.fediverse[id] = x
			_ = saveFediverse(s.dataDir, s.fediverse)
		}
	}
	s.mu.Unlock()
	return fediverseErr(err)
}

// StartFediverseSignIn registers the app on the user's server and returns the
// address to open in the browser; follow it with WaitFediverseSignIn.
func (s *Service) StartFediverseSignIn(
	ctx context.Context,
	instance string,
) (FediverseSignIn, error) {
	s.mu.Lock()
	if len(s.fediverseSignIns) >= maxSignIns {
		s.mu.Unlock()
		return FediverseSignIn{}, errors.New("api: too many sign-ins in progress")
	}
	id, err := s.newIDLocked(func(id string) bool { _, ok := s.fediverseSignIns[id]; return ok })
	s.mu.Unlock()
	if err != nil {
		return FediverseSignIn{}, err
	}
	// The sign-in outlives this call, so it is not tied to ctx; it is bounded by its own timeout.
	login, err := fediverse.Begin(context.Background(), s.httpc, instance)
	if err != nil {
		return FediverseSignIn{}, fmt.Errorf("api: fediverse sign-in: %w", err)
	}
	si := &fediverseSignIn{login: login}
	s.mu.Lock()
	s.fediverseSignIns[id] = si
	s.mu.Unlock()
	// However the sign-in ends (finished, cancelled, timed out, or abandoned
	// with no Wait), it is forgotten shortly after, so it never fills the table.
	go func() {
		<-login.Done()
		time.AfterFunc(fediverseSignInGrace, func() {
			s.mu.Lock()
			if s.fediverseSignIns[id] == si {
				delete(s.fediverseSignIns, id)
			}
			s.mu.Unlock()
		})
	}()
	return FediverseSignIn{ID: id, AuthURL: login.AuthURL(), NeedsCode: login.NeedsCode()}, nil
}

func (s *Service) fediverseSignIn(id string) (*fediverseSignIn, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	si, ok := s.fediverseSignIns[id]
	return si, ok
}

// SubmitFediverseCode finishes a sign-in that needs the code the server showed.
func (s *Service) SubmitFediverseCode(signInID, code string) error {
	si, ok := s.fediverseSignIn(signInID)
	if !ok {
		return ErrNotFound
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return si.login.Submit(ctx, code)
}

// WaitFediverseSignIn waits for the browser to finish and saves the identity.
// Signing in again as a known account replaces its session.
func (s *Service) WaitFediverseSignIn(
	ctx context.Context,
	signInID string,
) (FediverseIdentity, error) {
	si, ok := s.fediverseSignIn(signInID)
	if !ok {
		return FediverseIdentity{}, ErrNotFound
	}
	defer func() {
		si.login.Cancel()
		s.mu.Lock()
		delete(s.fediverseSignIns, signInID)
		s.mu.Unlock()
	}()
	sess, err := si.login.Wait(ctx)
	if err != nil {
		si.mu.Lock()
		cancelled := si.cancelled
		si.mu.Unlock()
		if cancelled {
			return FediverseIdentity{}, ErrSignInCancelled
		}
		return FediverseIdentity{}, fmt.Errorf("api: fediverse sign-in: %w", err)
	}
	acc, err := fediverse.NewMastodon(sess.Instance, sess.AccessToken, s.httpc).Verify(ctx)
	if err != nil {
		return FediverseIdentity{}, fmt.Errorf("api: fediverse sign-in: %w", err)
	}
	return s.saveFediverseLogin(sess, acc)
}

// CancelFediverseSignIn stops a sign-in in progress.
func (s *Service) CancelFediverseSignIn(signInID string) error {
	si, ok := s.fediverseSignIn(signInID)
	if !ok {
		return ErrNotFound
	}
	si.mu.Lock()
	si.cancelled = true
	si.mu.Unlock()
	si.login.Cancel()
	return nil
}

func (s *Service) saveFediverseLogin(
	sess fediverse.Session,
	acc fediverse.Account,
) (FediverseIdentity, error) {
	host := sess.Instance
	if u, err := url.Parse(sess.Instance); err == nil && u.Host != "" {
		host = u.Host
	}
	// A local account's acct has no domain; a full one is alice@host.
	full := acc.Acct
	if !strings.Contains(full, "@") {
		full += "@" + host
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var x FediverseIdentity
	for _, old := range s.fediverse {
		if old.Instance == sess.Instance && old.AccountID == acc.ID {
			x = old
		}
	}
	isNew := x.ID == ""
	if isNew {
		id, err := s.newIDLocked(func(id string) bool { _, ok := s.fediverse[id]; return ok })
		if err != nil {
			return FediverseIdentity{}, err
		}
		x = FediverseIdentity{
			ID:        id,
			Instance:  sess.Instance,
			AccountID: acc.ID,
			CreatedAt: s.now().UTC(),
		}
	}
	old := x
	x.Acct, x.DisplayName, x.Avatar = full, acc.DisplayName, acc.Avatar
	x.SignedOut = false
	b, err := json.Marshal(
		fediverseSecret{
			Instance:     sess.Instance,
			ClientID:     sess.App.ClientID,
			ClientSecret: sess.App.ClientSecret,
			AccessToken:  sess.AccessToken,
		},
	)
	if err != nil {
		return FediverseIdentity{}, fmt.Errorf("api: save fediverse session: %w", err)
	}
	if err := s.store.Set(fediverseSecretKey(x.ID), string(b)); err != nil {
		return FediverseIdentity{}, fmt.Errorf("api: save fediverse session: %w", err)
	}
	s.fediverse[x.ID] = x
	if err := saveFediverse(s.dataDir, s.fediverse); err != nil {
		if isNew {
			delete(s.fediverse, x.ID)
			_ = s.store.Delete(fediverseSecretKey(x.ID))
		} else {
			s.fediverse[x.ID] = old
		}
		return FediverseIdentity{}, err
	}
	return x, nil
}

// RemoveFediverse deletes an identity and its session. Refused while a site
// posts as the account.
func (s *Service) RemoveFediverse(id string) error {
	s.mu.Lock()
	x, ok := s.fediverse[id]
	s.mu.Unlock()
	if !ok {
		return ErrNotFound
	}
	if users := s.sitesPostingAs(x.Acct); len(users) > 0 {
		return fmt.Errorf(
			"api: remove fediverse account: %w: %s",
			ErrFediverseInUse,
			strings.Join(users, ", "),
		)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.Delete(fediverseSecretKey(id)); err != nil &&
		!errors.Is(err, secrets.ErrNotFound) {
		return fmt.Errorf("api: remove fediverse account: %w", err)
	}
	delete(s.fediverse, id)
	return saveFediverse(s.dataDir, s.fediverse)
}

// sitesPostingAs names the sites whose fediverse settings name acct.
func (s *Service) sitesPostingAs(acct string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sitesUsingLocked(func(site SiteSummary) bool { return site.FediverseAcct == acct })
}

func (s *Service) fediverseIdentityForAcct(acct string) (FediverseIdentity, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, x := range s.fediverse {
		if x.Acct == acct {
			return x, true
		}
	}
	return FediverseIdentity{}, false
}

// fediverseProvider is a client for the signed-in account acct. A missing
// account or secret is ErrFediverseNoSession; a refused token shows on the
// first call, and fediverseErr turns it into the same error.
func (s *Service) fediverseProvider(acct string) (FediverseIdentity, fediverse.Provider, error) {
	x, ok := s.fediverseIdentityForAcct(acct)
	if !ok {
		return FediverseIdentity{}, nil, ErrFediverseNoSession
	}
	v, err := s.store.Get(fediverseSecretKey(x.ID))
	if err != nil {
		return FediverseIdentity{}, nil, ErrFediverseNoSession
	}
	var sec fediverseSecret
	if err := json.Unmarshal([]byte(v), &sec); err != nil || sec.AccessToken == "" {
		return FediverseIdentity{}, nil, ErrFediverseNoSession
	}
	return x, fediverse.NewMastodon(sec.Instance, sec.AccessToken, s.httpc), nil
}

// fediverseErr maps a refused token to ErrFediverseNoSession; other errors pass through.
func fediverseErr(err error) error {
	if errors.Is(err, fediverse.ErrUnauthorized) {
		return ErrFediverseNoSession
	}
	return err
}
