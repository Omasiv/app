package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/webxsid/pressroom/core/devto"
	"github.com/webxsid/pressroom/core/secrets"
)

// The dev.to account (ADR 0059): one API key per device. The key lives only in
// the secrets store; devto.json records that there is one.

const (
	devtoFile    = "devto.json"
	devtoVersion = 1
	devtoID      = "devto"
	devtoSecret  = "devto:key"
)

var (
	// ErrDevtoInUse: a site posts to dev.to.
	ErrDevtoInUse = errors.New("the dev.to account is used by a site")
	// ErrDevtoNoSession: this device has no working dev.to key (missing or refused).
	ErrDevtoNoSession = errors.New("dev.to needs a new API key")
)

// DevtoIdentity is the dev.to account on this device. It never holds the key.
type DevtoIdentity struct {
	ID        string    `json:"id"`
	Label     string    `json:"label"`
	CreatedAt time.Time `json:"createdAt"`
	// SignedOut: this device has no working key (the keychain has none, or dev.to refused it).
	SignedOut bool `json:"signedOut,omitempty"`
}

type devtoDoc struct {
	Version  int            `json:"version"`
	Identity *DevtoIdentity `json:"identity,omitempty"`
}

func loadDevtoIdentity(dir string) (*DevtoIdentity, error) {
	b, err := os.ReadFile(filepath.Join(dir, devtoFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("api: read dev.to account: %w", err)
	}
	var doc devtoDoc
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("api: parse %s: %w", devtoFile, err)
	}
	if doc.Version > devtoVersion {
		return nil, fmt.Errorf(
			"api: dev.to account version %d is newer than this app supports (%d)",
			doc.Version,
			devtoVersion,
		)
	}
	return doc.Identity, nil
}

func saveDevtoIdentity(dir string, x *DevtoIdentity) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("api: create data dir: %w", err)
	}
	b, err := json.MarshalIndent(devtoDoc{Version: devtoVersion, Identity: x}, "", "  ")
	if err != nil {
		return fmt.Errorf("api: encode dev.to account: %w", err)
	}
	return writeFileAtomic(dir, devtoFile, append(b, '\n'), "dev.to account")
}

// ListDevto returns the dev.to account on this device: none or one.
func (s *Service) ListDevto() ([]DevtoIdentity, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.devto == nil {
		return []DevtoIdentity{}, nil
	}
	x := *s.devto
	if v, err := s.store.Get(devtoSecret); err != nil || v == "" {
		x.SignedOut = true
	}
	return []DevtoIdentity{x}, nil
}

// AddDevto signs in with an API key, checked with dev.to first. Adding again replaces the key.
func (s *Service) AddDevto(ctx context.Context, key string) (DevtoIdentity, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return DevtoIdentity{}, errors.New("paste the API key from your dev.to settings")
	}
	if err := devto.New(key, s.httpc).Check(ctx); err != nil {
		if errors.Is(err, devto.ErrUnauthorized) {
			return DevtoIdentity{}, errors.New("dev.to refused this key")
		}
		return DevtoIdentity{}, fmt.Errorf("could not reach dev.to: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	x := DevtoIdentity{ID: devtoID, Label: "dev.to", CreatedAt: s.now().UTC()}
	if s.devto != nil {
		x = *s.devto
		x.SignedOut = false
	}
	if err := s.store.Set(devtoSecret, key); err != nil {
		return DevtoIdentity{}, fmt.Errorf("api: save dev.to key: %w", err)
	}
	s.devto = &x
	if err := saveDevtoIdentity(s.dataDir, s.devto); err != nil {
		return DevtoIdentity{}, err
	}
	return x, nil
}

// RemoveDevto deletes the account and its key. Refused while a site posts to dev.to.
func (s *Service) RemoveDevto(id string) error {
	s.mu.Lock()
	have := s.devto != nil && s.devto.ID == id
	var users []string
	if have {
		users = s.sitesUsingLocked(func(site SiteSummary) bool { return site.DevtoOn })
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
	if err := s.store.Delete(devtoSecret); err != nil && !errors.Is(err, secrets.ErrNotFound) {
		return fmt.Errorf("api: remove dev.to account: %w", err)
	}
	s.devto = nil
	return saveDevtoIdentity(s.dataDir, nil)
}

// devtoClient is a client for the signed-in key. A missing key is ErrDevtoNoSession;
// a refused key shows on the first call, and devtoUnauthorized turns it into the same.
func (s *Service) devtoClient() (*devto.Client, error) {
	s.mu.Lock()
	x := s.devto
	s.mu.Unlock()
	if x == nil || x.SignedOut {
		return nil, ErrDevtoNoSession
	}
	key, err := s.store.Get(devtoSecret)
	if err != nil || key == "" {
		return nil, ErrDevtoNoSession
	}
	return devto.New(key, s.httpc), nil
}

// devtoUnauthorized maps a refused key to ErrDevtoNoSession and remembers it
// (best effort). Other errors pass through.
func (s *Service) devtoUnauthorized(err error) error {
	if !errors.Is(err, devto.ErrUnauthorized) {
		return err
	}
	s.mu.Lock()
	if s.devto != nil && !s.devto.SignedOut {
		s.devto.SignedOut = true
		_ = saveDevtoIdentity(s.dataDir, s.devto)
	}
	s.mu.Unlock()
	return ErrDevtoNoSession
}
