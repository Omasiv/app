package api

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// A post in progress (ADR 0054): the idempotency key chosen for an entry's
// post, and the post once the server has it but its link is not on the entry
// yet. Kept on this device in fediverse-pending.json so a retry, even after
// a restart, reuses the key (no duplicate) or the post (no second post). An
// entry that gets its link drops its record; removing the link later starts a
// new record with a new key.

const fediversePendingFile = "fediverse-pending.json"

type fediversePending struct {
	Key  string         `json:"key"`
	Post *FediversePost `json:"post,omitempty"` // set once the server has the post
}

func fediversePendingKey(siteID, path string) string { return siteID + "\x00" + path }

func loadFediversePending(dir string) (map[string]fediversePending, error) {
	out := map[string]fediversePending{}
	b, err := os.ReadFile(filepath.Join(dir, fediversePendingFile))
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, fmt.Errorf("api: read fediverse posts in progress: %w", err)
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, fmt.Errorf("api: parse %s: %w", fediversePendingFile, err)
	}
	return out, nil
}

func saveFediversePending(dir string, m map[string]fediversePending) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("api: create data dir: %w", err)
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("api: encode fediverse posts in progress: %w", err)
	}
	return writeFileAtomic(
		dir,
		fediversePendingFile,
		append(b, '\n'),
		"fediverse posts in progress",
	)
}

// pendingFor returns the entry's record, starting one (saved before any network call) if there is none.
func (s *Service) pendingFor(siteID, path string, create bool) (fediversePending, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := fediversePendingKey(siteID, path)
	if p, ok := s.fediversePending[k]; ok || !create {
		return p, nil
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fediversePending{}, err
	}
	p := fediversePending{Key: hex.EncodeToString(b)}
	s.fediversePending[k] = p
	if err := saveFediversePending(s.dataDir, s.fediversePending); err != nil {
		delete(s.fediversePending, k)
		return fediversePending{}, err
	}
	return p, nil
}

// setPending stores (or, with nil, drops) an entry's record.
func (s *Service) setPending(siteID, path string, p *fediversePending) error {
	return s.setPendingID(fediversePendingKey(siteID, path), p)
}

func (s *Service) setPendingID(k string, p *fediversePending) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	old, had := s.fediversePending[k]
	if p == nil {
		delete(s.fediversePending, k)
	} else {
		s.fediversePending[k] = *p
	}
	if err := saveFediversePending(s.dataDir, s.fediversePending); err != nil {
		if had {
			s.fediversePending[k] = old
		} else {
			delete(s.fediversePending, k)
		}
		return err
	}
	return nil
}
