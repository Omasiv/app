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

// ErrNoReaderRepo: no Reader repository is set up on this device.
var ErrNoReaderRepo = errors.New("no reader repository set up")

// libraryFile holds the library setting inside dataDir.
const libraryFile = "library.json"

// LibraryStatus is a repository set up on this device: the account-wide library
// (saved items) or the Reader's (subscriptions). An empty RepoURL means
// device-only: it has no remote yet (ADR 0041).
type LibraryStatus struct {
	Set       bool      `json:"set"`
	RepoURL   string    `json:"repoURL"`
	Branch    string    `json:"branch"`
	AccountID string    `json:"accountID"`
	LastSync  time.Time `json:"lastSync"`
}

// ReaderRepoStatus is the Reader's repository; the same shape as the library's.
type ReaderRepoStatus = LibraryStatus

// library is an open repository. mu serialises work on the clone.
type library struct {
	mu      sync.Mutex
	cfg     LibraryStatus
	repo    *gitsync.Repo // opened lazily
	removed bool
}

// repoSlot is one of the app's account-level repositories: where its setting and clone live, and
// the Service field that holds it. The library and the Reader's repository are both slots, so
// creating, cloning, attaching, unlinking and removing are written once.
type repoSlot struct {
	name     string // for messages: "library", "reader repository"
	cfgDir   string // the setting file's folder
	cfgFile  string
	cloneDir string
	cur      **library // the Service field; guarded by Service.mu
	holdMain bool
	none     error
	// seed is what a new device-only repository starts with.
	seed func() (files map[string][]byte, msg string, err error)
}

func (s *Service) libSlot() repoSlot {
	return repoSlot{
		name: "library", cfgDir: s.dataDir, cfgFile: libraryFile, cloneDir: s.libraryDir(), cur: &s.lib, holdMain: true, none: ErrNoLibrary,
		seed: func() (map[string][]byte, string, error) {
			readme := []byte(
				"# Library\n\nLinks saved with pressroom: one folder per item under `saved/`, with its note, highlights and saved copy.\n\nPortable Markdown notes live under `notes/`; the ongoing scratchpad is `scratchpad.md`. Sync sends local Library changes to the host.\n",
			)
			return map[string][]byte{"README.md": readme}, "Start the library", nil
		},
	}
}

func (s *Service) libraryDir() string { return filepath.Join(s.dataDir, "library") }

func (s *Service) options(cfg LibraryStatus, holdMain bool) gitsync.Options {
	return gitsync.Options{
		URL: cfg.RepoURL, Branch: cfg.Branch, DraftPrefix: draftPrefix, BlobLimit: blobLimit,
		Credentials: s.credentials(cfg.AccountID), HoldMain: holdMain,
	}
}

func loadRepoState(dir, file string) (*library, error) {
	b, err := os.ReadFile(filepath.Join(dir, file))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("api: read %s: %w", file, err)
	}
	var cfg LibraryStatus
	if err := json.Unmarshal(b, &cfg); err != nil {
		return nil, fmt.Errorf("api: parse %s: %w", file, err)
	}
	cfg.Set = true
	return &library{cfg: cfg}, nil
}

func saveRepoState(dir, file string, cfg LibraryStatus) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("api: create data dir: %w", err)
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("api: encode %s: %w", file, err)
	}
	return writeFileAtomic(dir, file, append(b, '\n'), file)
}

func loadLibrary(dir string) (*library, error) { return loadRepoState(dir, libraryFile) }

// status returns the slot's setting; Set is false when there is none.
func (s *Service) slotStatus(sl repoSlot) LibraryStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	if *sl.cur == nil {
		return LibraryStatus{}
	}
	return (*sl.cur).cfg
}

// slotWith runs fn with the repository locked and opened.
func (s *Service) slotWith(sl repoSlot, fn func(lib *library) error) error {
	s.mu.Lock()
	lib := *sl.cur
	s.mu.Unlock()
	if lib == nil {
		return sl.none
	}
	lib.mu.Lock()
	defer lib.mu.Unlock()
	if lib.removed {
		return sl.none
	}
	if lib.repo == nil {
		repo, err := gitsync.Open(sl.cloneDir, s.options(lib.cfg, sl.holdMain))
		if err != nil {
			return fmt.Errorf("api: open %s: %w", sl.name, err)
		}
		lib.repo = repo
	}
	if err := lib.repo.RecoverTransitions(); err != nil {
		return err
	}
	if lib.repo.DetachPending() {
		cfg := lib.cfg
		cfg.RepoURL, cfg.AccountID, cfg.LastSync = "", "", time.Time{}
		if cfg != lib.cfg {
			if err := saveRepoState(sl.cfgDir, sl.cfgFile, cfg); err != nil {
				return err
			}
			lib.cfg = cfg
			if s.repoTransitionHook != nil {
				if err := s.repoTransitionHook("detach:config"); err != nil {
					return err
				}
			}
		}
		if err := lib.repo.CompleteDetach(); err != nil {
			return err
		}
	}
	return fn(lib)
}

// slotSet clones repoURL (its branch must have a commit) as the slot's repository, replacing any set up before.
func (s *Service) slotSet(
	ctx context.Context,
	sl repoSlot,
	repoURL, branch, accountID string,
) (LibraryStatus, error) {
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
	// Clone next to the current repository; it is swapped in only once it works.
	dir, err := s.tempCloneDir(sl)
	if err != nil {
		return LibraryStatus{}, err
	}
	repo, err := gitsync.Clone(ctx, dir, s.options(cfg, sl.holdMain))
	if err != nil {
		_ = os.RemoveAll(dir)
		return LibraryStatus{}, s.explainNotInstalled(
			ctx,
			acc,
			repoURL,
			fmt.Errorf("api: set %s: %w", sl.name, authErr(err)),
		)
	}
	if _, err := repo.MainRev(); err != nil {
		_ = os.RemoveAll(dir)
		return LibraryStatus{}, fmt.Errorf(
			"api: set %s: branch %s has no commits yet; add one (a README) first: %w",
			sl.name,
			branch,
			err,
		)
	}
	if err := s.requireInstalled(ctx, acc, repoURL); err != nil {
		_ = os.RemoveAll(dir)
		return LibraryStatus{}, err
	}
	cfg.LastSync = s.now()
	return s.swapIn(sl, dir, cfg)
}

func (s *Service) tempCloneDir(sl repoSlot) (string, error) {
	parent := filepath.Dir(sl.cloneDir)
	if err := os.MkdirAll(parent, 0o700); err != nil {
		return "", fmt.Errorf("api: %s: %w", sl.name, err)
	}
	dir, err := os.MkdirTemp(parent, filepath.Base(sl.cloneDir)+"-new-")
	if err != nil {
		return "", fmt.Errorf("api: %s: %w", sl.name, err)
	}
	if err := os.Remove(dir); err != nil { // Clone and Init want to create it
		return "", fmt.Errorf("api: %s: %w", sl.name, err)
	}
	return dir, nil
}

// swapIn replaces the slot's repository with the one in dir.
func (s *Service) swapIn(sl repoSlot, dir string, cfg LibraryStatus) (LibraryStatus, error) {
	if err := s.slotRemove(sl); err != nil {
		_ = os.RemoveAll(dir)
		return LibraryStatus{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if *sl.cur != nil { // another call finished first; this one wins
		(*sl.cur).removed = true
		*sl.cur = nil
	}
	if err := os.RemoveAll(sl.cloneDir); err != nil {
		_ = os.RemoveAll(dir)
		return LibraryStatus{}, fmt.Errorf("api: %s: %w", sl.name, err)
	}
	if err := os.Rename(dir, sl.cloneDir); err != nil {
		_ = os.RemoveAll(dir)
		return LibraryStatus{}, fmt.Errorf("api: %s: %w", sl.name, err)
	}
	if err := saveRepoState(sl.cfgDir, sl.cfgFile, cfg); err != nil {
		_ = os.RemoveAll(sl.cloneDir)
		return LibraryStatus{}, err
	}
	*sl.cur = &library{cfg: cfg} // opened lazily from cloneDir
	return cfg, nil
}

// slotCreate starts a device-only repository with the slot's seed files (ADR 0041).
func (s *Service) slotCreate(sl repoSlot) (LibraryStatus, error) {
	cfg := LibraryStatus{Set: true, Branch: "main"}
	dir, err := s.tempCloneDir(sl)
	if err != nil {
		return LibraryStatus{}, err
	}
	files, msg, err := sl.seed()
	if err != nil {
		return LibraryStatus{}, err
	}
	if _, err := gitsync.Init(dir, s.options(cfg, sl.holdMain), files, msg, commitAuthor(nil, s.now())); err != nil {
		_ = os.RemoveAll(dir)
		return LibraryStatus{}, fmt.Errorf("api: create %s: %w", sl.name, err)
	}
	return s.swapIn(sl, dir, cfg)
}

// slotAttach connects a device-only repository to repoURL and sends what it holds there.
func (s *Service) slotAttach(
	ctx context.Context,
	sl repoSlot,
	repoURL, branch, accountID string,
) (LibraryStatus, error) {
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
	err = s.slotWith(sl, func(lib *library) error {
		if lib.cfg.RepoURL != "" {
			return fmt.Errorf("api: the %s already has a repository; unlink it first", sl.name)
		}
		creds := s.credentials(accountID)
		if branch == "" {
			info, err := gitsync.ListRemote(ctx, repoURL, creds)
			if err != nil {
				return s.explainNotInstalled(
					ctx,
					acc,
					repoURL,
					fmt.Errorf("api: attach %s: %w", sl.name, authErr(err)),
				)
			}
			if branch = info.DefaultBranch; branch == "" {
				branch = "main"
			}
		}
		if err := s.requireInstalled(ctx, acc, repoURL); err != nil {
			return err
		}
		if err := lib.repo.AttachRemote(ctx, repoURL, branch, creds, "Add the "+sl.name+" from this device", s.slotAuthor(lib)); err != nil {
			return s.explainNotInstalled(
				ctx,
				acc,
				repoURL,
				fmt.Errorf("api: attach %s: %w", sl.name, authErr(err)),
			)
		}
		cfg := lib.cfg
		cfg.RepoURL, cfg.Branch, cfg.AccountID, cfg.LastSync = repoURL, branch, accountID, s.now()
		s.mu.Lock()
		defer s.mu.Unlock()
		if err := saveRepoState(sl.cfgDir, sl.cfgFile, cfg); err != nil {
			return err
		}
		lib.cfg = cfg
		st = cfg
		return nil
	})
	return st, err
}

// slotUnlink disconnects the repository from its host and keeps everything on this device: the
// files and history stay, saving carries on locally, and a repository can be attached again.
// Nothing on the host changes. It needs a connection if files were still left on the server.
func (s *Service) slotUnlink(ctx context.Context, sl repoSlot) (LibraryStatus, error) {
	var st LibraryStatus
	err := s.slotWith(sl, func(lib *library) error {
		if lib.cfg.RepoURL == "" {
			return fmt.Errorf("api: the %s has no repository to unlink", sl.name)
		}
		if err := lib.repo.DetachRemote(ctx); err != nil {
			return fmt.Errorf("api: unlink %s: %w", sl.name, authErr(err))
		}
		cfg := lib.cfg
		cfg.RepoURL, cfg.AccountID, cfg.LastSync = "", "", time.Time{}
		s.mu.Lock()
		defer s.mu.Unlock()
		if err := saveRepoState(sl.cfgDir, sl.cfgFile, cfg); err != nil {
			return err
		}
		lib.cfg = cfg
		if s.repoTransitionHook != nil {
			if err := s.repoTransitionHook("detach:config"); err != nil {
				return err
			}
		}
		if err := lib.repo.CompleteDetach(); err != nil {
			return err
		}
		st = cfg
		return nil
	})
	return st, err
}

// slotRemove forgets the repository on this device: its setting and clone. Nothing on the host changes.
func (s *Service) slotRemove(sl repoSlot) error {
	s.mu.Lock()
	lib := *sl.cur
	s.mu.Unlock()
	if lib == nil {
		return nil
	}
	lib.mu.Lock()
	defer lib.mu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.Remove(filepath.Join(sl.cfgDir, sl.cfgFile)); err != nil &&
		!errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("api: remove %s: %w", sl.name, err)
	}
	*sl.cur = nil
	lib.removed = true
	if err := os.RemoveAll(sl.cloneDir); err != nil {
		return fmt.Errorf("api: remove %s clone: %w", sl.name, err)
	}
	return nil
}

// slotFetch fetches the repository and records the sync time. Callers hold lib.mu.
func (s *Service) slotFetch(ctx context.Context, sl repoSlot, lib *library) error {
	if lib.cfg.RepoURL == "" {
		return nil // device-only: nothing to fetch
	}
	if err := lib.repo.Fetch(ctx); err != nil {
		return fmt.Errorf("api: sync %s: %w", sl.name, authErr(err))
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	lib.cfg.LastSync = s.now()
	if *sl.cur == lib {
		return saveRepoState(sl.cfgDir, sl.cfgFile, lib.cfg)
	}
	return nil
}

func (s *Service) slotAuthor(lib *library) gitsync.Author {
	s.mu.Lock()
	defer s.mu.Unlock()
	var acc *Account
	if a, ok := s.accounts[lib.cfg.AccountID]; ok {
		acc = &a
	}
	return commitAuthor(acc, s.now())
}

func (s *Service) slotSync(ctx context.Context, sl repoSlot) (LibraryStatus, error) {
	var st LibraryStatus
	err := s.slotWith(sl, func(lib *library) error {
		if err := s.slotFetch(ctx, sl, lib); err != nil {
			return err
		}
		st = lib.cfg
		return nil
	})
	return st, err
}

// --- The library (saved items)

// GetLibrary returns the library setting; Set is false when there is none.
func (s *Service) GetLibrary() (LibraryStatus, error) { return s.slotStatus(s.libSlot()), nil }

// SetLibrary clones repoURL (branch must have at least one commit) as the
// library, replacing any library set up before. accountID's token is used
// for it; "" = anonymous.
func (s *Service) SetLibrary(
	ctx context.Context,
	repoURL, branch, accountID string,
) (LibraryStatus, error) {
	return s.slotSet(ctx, s.libSlot(), repoURL, branch, accountID)
}

// CreateLibrary starts a library on this device with no repository behind it,
// replacing any library set up before. Saves are local commits; AttachLibrary
// connects a repository later.
func (s *Service) CreateLibrary() (LibraryStatus, error) { return s.slotCreate(s.libSlot()) }

// AttachLibrary connects a device-only library to the repository at repoURL and
// sends what it holds there. An empty repository takes the history as it is; one that
// has commits gets one commit adding the library's files, and a path that already holds
// other content refuses and changes nothing. branch "" uses the repository's default
// branch, or "main" for an empty one. accountID's token is used; "" = anonymous.
func (s *Service) AttachLibrary(
	ctx context.Context,
	repoURL, branch, accountID string,
) (LibraryStatus, error) {
	return s.slotAttach(ctx, s.libSlot(), repoURL, branch, accountID)
}

// UnlinkLibrary disconnects the library from its repository and keeps every item on
// this device; the library is device-only again and can be attached to a repository later.
func (s *Service) UnlinkLibrary(ctx context.Context) (LibraryStatus, error) {
	return s.slotUnlink(ctx, s.libSlot())
}

// RemoveLibrary forgets the library on this device: its setting and clone.
// Nothing on the host changes.
func (s *Service) RemoveLibrary() error { return s.slotRemove(s.libSlot()) }

// withLibrary runs fn with the library clone locked and opened.
func (s *Service) withLibrary(
	fn func(lib *library) error,
) error {
	return s.slotWith(s.libSlot(), fn)
}

// fetchLibrary fetches the library and records the sync time. Callers hold lib.mu.
func (s *Service) fetchLibrary(ctx context.Context, lib *library) error {
	return s.slotFetch(ctx, s.libSlot(), lib)
}

// SyncLibrary fetches and compares the host, then pushes pending Library changes.
func (s *Service) SyncLibrary(ctx context.Context) (LibraryStatus, error) {
	var st LibraryStatus
	err := s.slotWith(s.libSlot(), func(lib *library) error {
		if err := s.slotFetch(ctx, s.libSlot(), lib); err != nil {
			return err
		}
		if lib.cfg.RepoURL != "" {
			if _, err := lib.repo.PushMain(ctx, nil); err != nil {
				return fmt.Errorf("api: sync library: %w", authErr(err))
			}
		}
		st = lib.cfg
		return nil
	})
	return st, err
}
