package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/webxsid/pressroom/core/devto"
	"github.com/webxsid/pressroom/core/secrets"
)

// dev.to accounts (ADR 0059): one API key each, on this device. A site's
// .pressroom/devto.yml names the account it posts as, by username. Keys live
// only in the secrets store; devto.json lists the accounts.

const (
	devtoFile    = "devto.json"
	devtoVersion = 2
)

func devtoSecretKey(id string) string { return "devto:key:" + id }

var (
	// ErrDevtoInUse: a site posts to dev.to as the account.
	ErrDevtoInUse = errors.New("the dev.to account is used by a site")
	// ErrDevtoNoSession: this device has no working key for the account (missing or refused).
	ErrDevtoNoSession = errors.New("dev.to needs a new API key")
)

// DevtoIdentity is a dev.to account on this device. It never holds the key.
type DevtoIdentity struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Label     string    `json:"label"`
	CreatedAt time.Time `json:"createdAt"`
	// SignedOut: this device has no working key (the keychain has none, or dev.to refused it).
	SignedOut bool `json:"signedOut,omitempty"`
}

type devtoDoc struct {
	Version    int             `json:"version"`
	Identities []DevtoIdentity `json:"identities"`
}

func loadDevtoIdentities(dir string) (map[string]DevtoIdentity, error) {
	out := map[string]DevtoIdentity{}
	b, err := os.ReadFile(filepath.Join(dir, devtoFile))
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, fmt.Errorf("api: read dev.to accounts: %w", err)
	}
	var doc devtoDoc
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("api: parse %s: %w", devtoFile, err)
	}
	if doc.Version > devtoVersion {
		return nil, fmt.Errorf(
			"api: dev.to accounts version %d is newer than this app supports (%d)",
			doc.Version,
			devtoVersion,
		)
	}
	for _, x := range doc.Identities {
		if x.ID != "" && x.Username != "" {
			out[x.ID] = x
		}
	}
	return out, nil
}

func saveDevtoIdentities(dir string, m map[string]DevtoIdentity) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("api: create data dir: %w", err)
	}
	b, err := json.MarshalIndent(
		devtoDoc{Version: devtoVersion, Identities: sortedDevto(m)},
		"",
		"  ",
	)
	if err != nil {
		return fmt.Errorf("api: encode dev.to accounts: %w", err)
	}
	return writeFileAtomic(dir, devtoFile, append(b, '\n'), "dev.to accounts")
}

func sortedDevto(m map[string]DevtoIdentity) []DevtoIdentity {
	out := make([]DevtoIdentity, 0, len(m))
	for _, x := range m {
		out = append(out, x)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// ListDevto returns the dev.to accounts on this device, oldest first.
func (s *Service) ListDevto() ([]DevtoIdentity, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := sortedDevto(s.devto)
	for i, x := range out {
		if v, err := s.store.Get(devtoSecretKey(x.ID)); err != nil || v == "" {
			out[i].SignedOut = true
		}
	}
	return out, nil
}

// AddDevto signs in with an API key, checked with dev.to first. A key for an
// account already on the device replaces its key. name is an optional label shown
// for the account; empty keeps the one it had, or "@username" for a new one.
func (s *Service) AddDevto(ctx context.Context, key, name string) (DevtoIdentity, error) {
	key, name = strings.TrimSpace(key), strings.TrimSpace(name)
	if key == "" {
		return DevtoIdentity{}, errors.New("paste the API key from your dev.to settings")
	}
	user, err := devto.New(key, s.httpc).Me(ctx)
	if err != nil {
		if errors.Is(err, devto.ErrUnauthorized) {
			return DevtoIdentity{}, errors.New("dev.to refused this key")
		}
		return DevtoIdentity{}, fmt.Errorf("could not reach dev.to: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var x DevtoIdentity
	for _, old := range s.devto {
		if strings.EqualFold(old.Username, user) {
			x = old
		}
	}
	isNew := x.ID == ""
	if isNew {
		id, err := s.newIDLocked(func(id string) bool { _, ok := s.devto[id]; return ok })
		if err != nil {
			return DevtoIdentity{}, err
		}
		x = DevtoIdentity{ID: id, CreatedAt: s.now().UTC()}
	}
	x.Username, x.SignedOut = user, false
	if name != "" {
		x.Label = name
	} else if x.Label == "" {
		x.Label = "@" + user
	}
	if err := s.store.Set(devtoSecretKey(x.ID), key); err != nil {
		return DevtoIdentity{}, fmt.Errorf("api: save dev.to key: %w", err)
	}
	old, had := s.devto[x.ID]
	s.devto[x.ID] = x
	if err := saveDevtoIdentities(s.dataDir, s.devto); err != nil {
		if had {
			s.devto[x.ID] = old
		} else {
			delete(s.devto, x.ID)
			_ = s.store.Delete(devtoSecretKey(x.ID))
		}
		return DevtoIdentity{}, err
	}
	return x, nil
}

// RemoveDevto deletes an account and its key. Refused while a site posts as it.
func (s *Service) RemoveDevto(id string) error {
	s.mu.Lock()
	x, have := s.devto[id]
	var users []string
	if have {
		only := len(s.devto) == 1
		users = s.sitesUsingLocked(func(site SiteSummary) bool {
			return site.DevtoOn && (strings.EqualFold(site.DevtoAccount, x.Username) ||
				(site.DevtoAccount == "" && only))
		})
	}
	s.mu.Unlock()
	if !have {
		return ErrNotFound
	}
	if len(users) > 0 {
		return fmt.Errorf(
			"api: remove dev.to account: %w: %s",
			ErrDevtoInUse,
			strings.Join(users, ", "),
		)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.Delete(devtoSecretKey(id)); err != nil &&
		!errors.Is(err, secrets.ErrNotFound) {
		return fmt.Errorf("api: remove dev.to account: %w", err)
	}
	delete(s.devto, id)
	return saveDevtoIdentities(s.dataDir, s.devto)
}

// devtoIdentityFor finds the account a site posts as: the one its settings name,
// or the device's only account when they name none.
func (s *Service) devtoIdentityFor(username string) (DevtoIdentity, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if username == "" {
		if len(s.devto) == 1 {
			for _, x := range s.devto {
				return x, true
			}
		}
		return DevtoIdentity{}, false
	}
	for _, x := range s.devto {
		if strings.EqualFold(x.Username, username) {
			return x, true
		}
	}
	return DevtoIdentity{}, false
}

// devtoClient is a client for the account's key. A missing account or key is
// ErrDevtoNoSession; a refused key shows on the first call, and devtoUnauthorized
// turns it into the same.
func (s *Service) devtoClient(username string) (*devto.Client, string, error) {
	x, ok := s.devtoIdentityFor(username)
	if !ok || x.SignedOut {
		return nil, "", ErrDevtoNoSession
	}
	key, err := s.store.Get(devtoSecretKey(x.ID))
	if err != nil || key == "" {
		return nil, "", ErrDevtoNoSession
	}
	return devto.New(key, s.httpc), x.ID, nil
}

// devtoUnauthorized maps a refused key to ErrDevtoNoSession and remembers it
// (best effort). Other errors pass through.
func (s *Service) devtoUnauthorized(id string, err error) error {
	if !errors.Is(err, devto.ErrUnauthorized) {
		return err
	}
	s.mu.Lock()
	if x, ok := s.devto[id]; ok && !x.SignedOut {
		x.SignedOut = true
		s.devto[id] = x
		_ = saveDevtoIdentities(s.dataDir, s.devto)
	}
	s.mu.Unlock()
	return ErrDevtoNoSession
}
