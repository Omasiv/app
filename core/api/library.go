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
	"sync"
	"time"

	"github.com/webxsid/pressroom/core/gitsync"
)

// ErrNoLibrary: no library repository is set up on this device.
var ErrNoLibrary = errors.New("no library set up")

// libraryFile holds the library setting inside dataDir.
const libraryFile = "library.json"

// LibraryStatus is the library repository set up on this device: the
// account-wide repository that holds saved items.
type LibraryStatus struct {
	Set       bool      `json:"set"`
	RepoURL   string    `json:"repoURL"`
	Branch    string    `json:"branch"`
	AccountID string    `json:"accountID"`
	LastSync  time.Time `json:"lastSync"`
}

// library is the open library clone. mu serialises work on the clone.
type library struct {
	mu      sync.Mutex
	cfg     LibraryStatus
	repo    *gitsync.Repo // opened lazily
	removed bool
}

func (s *Service) libraryDir() string { return filepath.Join(s.dataDir, "library") }

func (s *Service) libraryOptions(cfg LibraryStatus) gitsync.Options {
	return gitsync.Options{
		URL: cfg.RepoURL, Branch: cfg.Branch, DraftPrefix: draftPrefix, BlobLimit: blobLimit,
		Credentials: s.credentials(cfg.AccountID),
	}
}

func loadLibrary(dir string) (*library, error) {
	b, err := os.ReadFile(filepath.Join(dir, libraryFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("api: read library setting: %w", err)
	}
	var cfg LibraryStatus
	if err := json.Unmarshal(b, &cfg); err != nil {
		return nil, fmt.Errorf("api: parse %s: %w", libraryFile, err)
	}
	cfg.Set = true
	return &library{cfg: cfg}, nil
}

func saveLibrary(dir string, cfg LibraryStatus) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("api: create data dir: %w", err)
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("api: encode library setting: %w", err)
	}
	return writeFileAtomic(dir, libraryFile, append(b, '\n'), "library setting")
}

// GetLibrary returns the library setting; Set is false when there is none.
func (s *Service) GetLibrary() (LibraryStatus, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lib == nil {
		return LibraryStatus{}, nil
	}
	return s.lib.cfg, nil
}

// A library with an empty RepoURL is device-only (CreateLibrary): it has no
// remote until AttachLibrary.

// SetLibrary clones repoURL (branch must have at least one commit) as the
// library, replacing any library set up before. accountID's token is used
// for it; "" = anonymous.
func (s *Service) SetLibrary(ctx context.Context, repoURL, branch, accountID string) (LibraryStatus, error) {
	repoURL = strings.TrimSpace(repoURL)
	if repoURL == "" || branch == "" {
		return LibraryStatus{}, errors.New("api: repo URL and branch are required")
	}
	if parseRepoURL(repoURL).secret {
		return LibraryStatus{}, ErrCredentialsInURL
	}
	acc, err := s.checkAccountURL(repoURL, accountID)
	if err != nil {
		return LibraryStatus{}, err
	}
	cfg := LibraryStatus{Set: true, RepoURL: repoURL, Branch: branch, AccountID: accountID}
	// Clone next to the current library; it is swapped in only once it works.
	if err := os.MkdirAll(s.dataDir, 0o700); err != nil {
		return LibraryStatus{}, fmt.Errorf("api: set library: %w", err)
	}
	dir, err := os.MkdirTemp(s.dataDir, "library-new-")
	if err != nil {
		return LibraryStatus{}, fmt.Errorf("api: set library: %w", err)
	}
	if err := os.Remove(dir); err != nil { // Clone wants to create it
		return LibraryStatus{}, fmt.Errorf("api: set library: %w", err)
	}
	repo, err := gitsync.Clone(ctx, dir, s.libraryOptions(cfg))
	if err != nil {
		_ = os.RemoveAll(dir)
		return LibraryStatus{}, s.explainNotInstalled(ctx, acc, repoURL, fmt.Errorf("api: set library: %w", authErr(err)))
	}
	if _, err := repo.MainRev(); err != nil {
		_ = os.RemoveAll(dir)
		return LibraryStatus{}, fmt.Errorf("api: set library: branch %s has no commits yet; add one (a README) first: %w", branch, err)
	}
	if err := s.requireInstalled(ctx, acc, repoURL); err != nil {
		_ = os.RemoveAll(dir)
		return LibraryStatus{}, err
	}
	_ = repo // reopened from its final folder
	cfg.LastSync = s.now()
	if err := s.RemoveLibrary(); err != nil {
		_ = os.RemoveAll(dir)
		return LibraryStatus{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lib != nil { // another SetLibrary finished first; this one wins
		s.lib.removed = true
		s.lib = nil
		_ = os.RemoveAll(s.libraryDir())
	}
	if err := os.Rename(dir, s.libraryDir()); err != nil {
		_ = os.RemoveAll(dir)
		return LibraryStatus{}, fmt.Errorf("api: set library: %w", err)
	}
	if err := saveLibrary(s.dataDir, cfg); err != nil {
		_ = os.RemoveAll(s.libraryDir())
		return LibraryStatus{}, err
	}
	s.lib = &library{cfg: cfg} // opened lazily from libraryDir
	return cfg, nil
}

// CreateLibrary starts a library on this device with no repository behind it,
// replacing any library set up before. Saves are local commits; AttachLibrary
// connects a repository later. The device's own git identity signs the first commit.
func (s *Service) CreateLibrary() (LibraryStatus, error) {
	cfg := LibraryStatus{Set: true, Branch: "main"}
	if err := os.MkdirAll(s.dataDir, 0o700); err != nil {
		return LibraryStatus{}, fmt.Errorf("api: create library: %w", err)
	}
	dir, err := os.MkdirTemp(s.dataDir, "library-new-")
	if err != nil {
		return LibraryStatus{}, fmt.Errorf("api: create library: %w", err)
	}
	if err := os.Remove(dir); err != nil {
		return LibraryStatus{}, fmt.Errorf("api: create library: %w", err)
	}
	author := commitAuthor(nil, s.now())
	readme := []byte("# Library\n\nLinks saved with pressroom: one folder per item under `saved/`, with its note, highlights and saved copy.\n")
	if _, err := gitsync.Init(dir, s.libraryOptions(cfg), map[string][]byte{"README.md": readme}, "Start the library", author); err != nil {
		_ = os.RemoveAll(dir)
		return LibraryStatus{}, fmt.Errorf("api: create library: %w", err)
	}
	if err := s.RemoveLibrary(); err != nil {
		_ = os.RemoveAll(dir)
		return LibraryStatus{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.RemoveAll(s.libraryDir()); err != nil {
		_ = os.RemoveAll(dir)
		return LibraryStatus{}, fmt.Errorf("api: create library: %w", err)
	}
	if err := os.Rename(dir, s.libraryDir()); err != nil {
		_ = os.RemoveAll(dir)
		return LibraryStatus{}, fmt.Errorf("api: create library: %w", err)
	}
	if err := saveLibrary(s.dataDir, cfg); err != nil {
		_ = os.RemoveAll(s.libraryDir())
		return LibraryStatus{}, err
	}
	s.lib = &library{cfg: cfg}
	return cfg, nil
}

// AttachLibrary connects a device-only library to the repository at repoURL and
// sends what it holds there. An empty repository takes the history as it is; one that
// has commits gets one commit adding the library's files (ErrRemoteNotEmpty-style
// failures leave the library device-only). branch "" uses the repository's default
// branch, or "main" for an empty one. accountID's token is used; "" = anonymous.
func (s *Service) AttachLibrary(ctx context.Context, repoURL, branch, accountID string) (LibraryStatus, error) {
	repoURL = strings.TrimSpace(repoURL)
	if repoURL == "" {
		return LibraryStatus{}, errors.New("api: repo URL is required")
	}
	if parseRepoURL(repoURL).secret {
		return LibraryStatus{}, ErrCredentialsInURL
	}
	acc, err := s.checkAccountURL(repoURL, accountID)
	if err != nil {
		return LibraryStatus{}, err
	}
	var st LibraryStatus
	err = s.withLibrary(func(lib *library) error {
		if lib.cfg.RepoURL != "" {
			return errors.New("api: the library already has a repository")
		}
		creds := s.credentials(accountID)
		if branch == "" {
			info, err := gitsync.ListRemote(ctx, repoURL, creds)
			if err != nil {
				return s.explainNotInstalled(ctx, acc, repoURL, fmt.Errorf("api: attach library: %w", authErr(err)))
			}
			if branch = info.DefaultBranch; branch == "" {
				branch = "main"
			}
		}
		if err := s.requireInstalled(ctx, acc, repoURL); err != nil {
			return err
		}
		if err := lib.repo.AttachRemote(ctx, repoURL, branch, creds, "Add the library from this device", s.libraryAuthor(lib)); err != nil {
			return s.explainNotInstalled(ctx, acc, repoURL, fmt.Errorf("api: attach library: %w", authErr(err)))
		}
		cfg := lib.cfg
		cfg.RepoURL, cfg.Branch, cfg.AccountID, cfg.LastSync = repoURL, branch, accountID, s.now()
		s.mu.Lock()
		defer s.mu.Unlock()
		if err := saveLibrary(s.dataDir, cfg); err != nil {
			return err
		}
		lib.cfg = cfg
		st = cfg
		return nil
	})
	return st, err
}

// RemoveLibrary forgets the library on this device: its setting and clone.
// Nothing on the host changes.
func (s *Service) RemoveLibrary() error {
	s.mu.Lock()
	lib := s.lib
	s.mu.Unlock()
	if lib == nil {
		return nil
	}
	lib.mu.Lock()
	defer lib.mu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.Remove(filepath.Join(s.dataDir, libraryFile)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("api: remove library: %w", err)
	}
	s.lib = nil
	lib.removed = true
	if err := os.RemoveAll(s.libraryDir()); err != nil {
		return fmt.Errorf("api: remove library clone: %w", err)
	}
	return nil
}

// withLibrary runs fn with the library clone locked and opened.
func (s *Service) withLibrary(fn func(lib *library) error) error {
	s.mu.Lock()
	lib := s.lib
	s.mu.Unlock()
	if lib == nil {
		return ErrNoLibrary
	}
	lib.mu.Lock()
	defer lib.mu.Unlock()
	if lib.removed {
		return ErrNoLibrary
	}
	if lib.repo == nil {
		repo, err := gitsync.Open(s.libraryDir(), s.libraryOptions(lib.cfg))
		if err != nil {
			return fmt.Errorf("api: open library: %w", err)
		}
		lib.repo = repo
	}
	return fn(lib)
}

// fetchLibrary fetches the library and records the sync time. Callers hold lib.mu.
func (s *Service) fetchLibrary(ctx context.Context, lib *library) error {
	if lib.cfg.RepoURL == "" {
		return nil // device-only: nothing to fetch
	}
	if err := lib.repo.Fetch(ctx); err != nil {
		return fmt.Errorf("api: sync library: %w", authErr(err))
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	lib.cfg.LastSync = s.now()
	if s.lib == lib {
		return saveLibrary(s.dataDir, lib.cfg)
	}
	return nil
}

// SyncLibrary fetches the library from its host.
func (s *Service) SyncLibrary(ctx context.Context) (LibraryStatus, error) {
	var st LibraryStatus
	err := s.withLibrary(func(lib *library) error {
		if err := s.fetchLibrary(ctx, lib); err != nil {
			return err
		}
		st = lib.cfg
		return nil
	})
	return st, err
}
