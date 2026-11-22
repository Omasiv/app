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
	"time"

	"github.com/webxsid/pressroom/core/micropub"
	"github.com/webxsid/pressroom/core/secrets"
)

// Micropub accounts (ADR 0058): a Micropub endpoint and an access token the
// user pasted, on this device. The token lives only in the secrets store under
// micropub:<id>; micropub.json holds which endpoint it is for.

const (
	micropubFile    = "micropub.json"
	micropubVersion = 1
)

var (
	// ErrMicropubInUse: a site posts as this account.
	ErrMicropubInUse = errors.New("Micropub account is used by a site")
	// ErrMicropubNoSession: the account has no usable token on this device (missing or refused).
	ErrMicropubNoSession = errors.New("this Micropub account needs a new access token")
)

// MicropubIdentity is a Micropub endpoint with a token on this device. It never holds the token.
type MicropubIdentity struct {
	ID        string    `json:"id"`
	Endpoint  string    `json:"endpoint"` // https address of the Micropub endpoint
	Label     string    `json:"label"`    // the endpoint's host, to tell accounts apart
	CreatedAt time.Time `json:"createdAt"`
	// SignedOut: this device has no working token (the keychain has none, or the server refused it).
	SignedOut bool `json:"signedOut,omitempty"`
}

type micropubDoc struct {
	Version    int                `json:"version"`
	Identities []MicropubIdentity `json:"identities"`
}

func micropubSecretKey(id string) string { return "micropub:" + id }

func loadMicropubIdentities(dir string) (map[string]MicropubIdentity, error) {
	out := map[string]MicropubIdentity{}
	b, err := os.ReadFile(filepath.Join(dir, micropubFile))
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, fmt.Errorf("api: read Micropub accounts: %w", err)
	}
	var doc micropubDoc
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("api: parse %s: %w", micropubFile, err)
	}
	if doc.Version > micropubVersion {
		return nil, fmt.Errorf(
			"api: Micropub accounts version %d is newer than this app supports (%d)",
			doc.Version,
			micropubVersion,
		)
	}
	for _, x := range doc.Identities {
		out[x.ID] = x
	}
	return out, nil
}

func saveMicropubIdentities(dir string, m map[string]MicropubIdentity) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("api: create data dir: %w", err)
	}
	list := make([]MicropubIdentity, 0, len(m))
	for _, x := range m {
		list = append(list, x)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	b, err := json.MarshalIndent(micropubDoc{Version: micropubVersion, Identities: list}, "", "  ")
	if err != nil {
		return fmt.Errorf("api: encode Micropub accounts: %w", err)
	}
	return writeFileAtomic(dir, micropubFile, append(b, '\n'), "Micropub accounts")
}

// ListMicropub returns this device's Micropub accounts, ordered by ID.
func (s *Service) ListMicropub() ([]MicropubIdentity, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]MicropubIdentity, 0, len(s.micropub))
	for _, x := range s.micropub {
		if v, err := s.store.Get(micropubSecretKey(x.ID)); err != nil || v == "" {
			x.SignedOut = true
		}
		out = append(out, x)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// AddMicropub signs in with an endpoint and an access token. The token is
// checked with the endpoint first. Adding an endpoint this device already has
// replaces its token.
func (s *Service) AddMicropub(
	ctx context.Context,
	endpoint, token string,
) (MicropubIdentity, error) {
	endpoint, token = strings.TrimSpace(endpoint), strings.TrimSpace(token)
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.Fragment != "" {
		return MicropubIdentity{}, errors.New(
			"the Micropub endpoint must be an https address, like https://micro.blog/micropub",
		)
	}
	if token == "" {
		return MicropubIdentity{}, errors.New("paste the access token the server gave you")
	}
	if _, err := micropub.New(endpoint, token, s.httpc).Config(ctx); err != nil {
		if errors.Is(err, micropub.ErrUnauthorized) {
			return MicropubIdentity{}, errors.New("the server refused this token")
		}
		return MicropubIdentity{}, fmt.Errorf("could not reach the Micropub endpoint: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	x := MicropubIdentity{Endpoint: endpoint, Label: u.Host, CreatedAt: s.now().UTC()}
	for _, old := range s.micropub {
		if old.Endpoint == endpoint {
			x = old
			x.SignedOut = false
		}
	}
	if x.ID == "" {
		id, err := newSiteID()
		if err != nil {
			return MicropubIdentity{}, err
		}
		x.ID = id
	}
	if err := s.store.Set(micropubSecretKey(x.ID), token); err != nil {
		return MicropubIdentity{}, fmt.Errorf("api: save Micropub token: %w", err)
	}
	s.micropub[x.ID] = x
	if err := saveMicropubIdentities(s.dataDir, s.micropub); err != nil {
		return MicropubIdentity{}, err
	}
	return x, nil
}

// RemoveMicropub deletes an account and its token. Refused while a site posts as it.
func (s *Service) RemoveMicropub(id string) error {
	s.mu.Lock()
	x, ok := s.micropub[id]
	s.mu.Unlock()
	if !ok {
		return ErrNotFound
	}
	s.mu.Lock()
	users := s.sitesUsingLocked(
		func(site SiteSummary) bool { return site.MicropubEndpoint == x.Endpoint },
	)
	s.mu.Unlock()
	if len(users) > 0 {
		return fmt.Errorf(
			"api: remove Micropub account: %w: %s",
			ErrMicropubInUse,
			strings.Join(users, ", "),
		)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.Delete(micropubSecretKey(id)); err != nil &&
		!errors.Is(err, secrets.ErrNotFound) {
		return fmt.Errorf("api: remove Micropub account: %w", err)
	}
	delete(s.micropub, id)
	return saveMicropubIdentities(s.dataDir, s.micropub)
}

func (s *Service) micropubIdentityForEndpoint(endpoint string) (MicropubIdentity, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, x := range s.micropub {
		if x.Endpoint == endpoint {
			return x, true
		}
	}
	return MicropubIdentity{}, false
}

// micropubClient is a client for the signed-in endpoint. A missing account or
// token is ErrMicropubNoSession; a refused token shows on the first call, and
// micropubUnauthorized turns it into the same error.
func (s *Service) micropubClient(endpoint string) (MicropubIdentity, *micropub.Client, error) {
	x, ok := s.micropubIdentityForEndpoint(endpoint)
	if !ok {
		return MicropubIdentity{}, nil, ErrMicropubNoSession
	}
	tok, err := s.store.Get(micropubSecretKey(x.ID))
	if err != nil || tok == "" || x.SignedOut {
		return MicropubIdentity{}, nil, ErrMicropubNoSession
	}
	return x, micropub.New(x.Endpoint, tok, s.httpc), nil
}

// micropubUnauthorized maps a refused token to ErrMicropubNoSession and
// remembers it for the account (best effort). Other errors pass through.
func (s *Service) micropubUnauthorized(endpoint string, err error) error {
	if !errors.Is(err, micropub.ErrUnauthorized) {
		return err
	}
	s.mu.Lock()
	for id, x := range s.micropub {
		if x.Endpoint == endpoint && !x.SignedOut {
			x.SignedOut = true
			s.micropub[id] = x
			_ = saveMicropubIdentities(s.dataDir, s.micropub)
		}
	}
	s.mu.Unlock()
	return ErrMicropubNoSession
}
