// Package account keeps one account-level repository on this device (ADR 0071): the library now, and the Reader's
// repository later. A slot is the repository's clone and its setting file. The setting holds where the repository's
// remote is and which account it belongs to; it never holds a token, which the shell passes on each call.
package account

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	"github.com/Omasiv/app/core/repo"
	"github.com/go-git/go-git/v5/plumbing"
)

// Setting is a slot's state. Set is false when the slot is empty. RepoURL is "" for a device-only repository.
type Setting struct {
	Set       bool   `json:"set"`
	RepoURL   string `json:"repoURL"`
	Branch    string `json:"branch"`
	AccountID string `json:"accountID"`
}

// Errors the caller can tell apart.
var (
	ErrNotSet     = errors.New("account: no repository is set up")
	ErrAlreadySet = errors.New("account: a repository is already set up")
	ErrNoRemote   = errors.New("account: the repository has no remote")
	ErrDeviceOnly = errors.New("account: a device-only repository is not removed, because it may hold the only copy")
	ErrNoBranch   = errors.New("account: the branch is not in the repository")
	ErrOnDisk     = errors.New("account: a folder for the repository is already on this device")
)

// Slot is one account-level repository. Name is its folder and setting name under DataDir, such as "library".
type Slot struct {
	Name    string
	DataDir string
}

func (s Slot) settingPath() string { return filepath.Join(s.DataDir, s.Name+".json") }
func (s Slot) dir() string         { return filepath.Join(s.DataDir, s.Name) }

// SyncedRef is the local ref that holds the tip this device last synced with the remote's branch. It is never pushed.
func SyncedRef(branch string) string { return "refs/omasiv/synced/" + branch }

// Dir is the slot's clone on disk. It exists only when the slot is set.
func (s Slot) Dir() string      { return s.dir() }
func branchRef(b string) string { return "refs/heads/" + b }

// load reads the setting; a missing file is an empty slot.
func (s Slot) load() (Setting, error) {
	b, err := os.ReadFile(s.settingPath())
	if errors.Is(err, fs.ErrNotExist) {
		return Setting{}, nil
	}
	if err != nil {
		return Setting{}, fmt.Errorf("account: read %s: %w", s.Name, err)
	}
	var st Setting
	if err := json.Unmarshal(b, &st); err != nil {
		return Setting{}, fmt.Errorf("account: parse %s: %w", s.Name, err)
	}
	st.Set = true
	return st, nil
}

// save writes the setting atomically: a temporary file, then a rename.
func (s Slot) save(st Setting) error {
	if err := os.MkdirAll(s.DataDir, 0o700); err != nil {
		return fmt.Errorf("account: create data dir: %w", err)
	}
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return fmt.Errorf("account: encode %s: %w", s.Name, err)
	}
	tmp := s.settingPath() + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return fmt.Errorf("account: write %s: %w", s.Name, err)
	}
	return os.Rename(tmp, s.settingPath())
}

// Status returns the slot's setting. Set is false when the slot is empty.
func (s Slot) Status() (Setting, error) { return s.load() }

// Create makes a device-only repository whose first commit holds seed on branch main. The commit is signed with sig.
// A failed create leaves nothing behind.
func (s Slot) Create(seed map[string][]byte, msg string, sig repo.Signature) (Setting, error) {
	cur, err := s.load()
	if err != nil {
		return Setting{}, err
	}
	if cur.Set {
		return cur, ErrAlreadySet
	}
	if _, err := os.Stat(s.dir()); err == nil {
		return Setting{}, ErrOnDisk
	}
	r, err := repo.Init(s.dir(), repo.Options{})
	if err != nil {
		return Setting{}, err
	}
	fail := func(err error) (Setting, error) {
		_ = os.RemoveAll(s.dir())
		return Setting{}, err
	}
	h, err := r.Commit(plumbing.ZeroHash, sortedChanges(seed), msg, sig)
	if err != nil {
		return fail(err)
	}
	if err := r.SetRef(branchRef("main"), h); err != nil {
		return fail(err)
	}
	st := Setting{Set: true, Branch: "main"}
	if err := s.save(st); err != nil {
		return fail(err)
	}
	return st, nil
}

// Attach gives a device-only repository a remote and pushes its branch to it. The remote must be empty of that
// branch: a push onto an existing branch is refused and nothing is recorded. A failed attach leaves the repository
// device-only.
func (s Slot) Attach(ctx context.Context, url, accountID string, opts repo.Options) (Setting, error) {
	cur, err := s.load()
	if err != nil {
		return Setting{}, err
	}
	if !cur.Set {
		return cur, ErrNotSet
	}
	if cur.RepoURL != "" {
		return cur, ErrAlreadySet
	}
	r, err := repo.OpenLocal(s.dir(), opts)
	if err != nil {
		return cur, err
	}
	ref := branchRef(cur.Branch)
	tips, err := r.Refs(ref)
	if err != nil {
		return cur, err
	}
	tip, ok := tips[ref]
	if !ok {
		return cur, ErrNoBranch
	}
	if err := r.AddRemote(url); err != nil {
		return cur, err
	}
	if err := r.Push(ctx, []repo.Update{{Ref: ref, New: tip}}); err != nil {
		_ = r.RemoveRemote()
		return cur, err
	}
	if err := r.SetRef(SyncedRef(cur.Branch), tip); err != nil {
		return cur, err
	}
	cur.RepoURL, cur.AccountID = url, accountID
	if err := s.save(cur); err != nil {
		return cur, err
	}
	return cur, nil
}

// Set clones the repository at url into the slot, on branch, which must exist there. Refused when the slot is set.
func (s Slot) Set(ctx context.Context, url, branch, accountID string, opts repo.Options) (Setting, error) {
	cur, err := s.load()
	if err != nil {
		return Setting{}, err
	}
	if cur.Set {
		return cur, ErrAlreadySet
	}
	if _, err := os.Stat(s.dir()); err == nil {
		return Setting{}, ErrOnDisk
	}
	tmp := s.dir() + ".tmp"
	_ = os.RemoveAll(tmp)
	r, err := repo.Clone(ctx, url, tmp, opts)
	if err != nil {
		_ = os.RemoveAll(tmp)
		return Setting{}, err
	}
	tips, err := r.Refs(branchRef(branch))
	if err != nil {
		_ = os.RemoveAll(tmp)
		return Setting{}, err
	}
	tip, ok := tips[branchRef(branch)]
	if !ok {
		_ = os.RemoveAll(tmp)
		return Setting{}, ErrNoBranch
	}
	if err := r.SetRef(SyncedRef(branch), tip); err != nil {
		_ = os.RemoveAll(tmp)
		return Setting{}, err
	}
	if err := os.Rename(tmp, s.dir()); err != nil {
		_ = os.RemoveAll(tmp)
		return Setting{}, fmt.Errorf("account: place %s: %w", s.Name, err)
	}
	st := Setting{Set: true, RepoURL: url, Branch: branch, AccountID: accountID}
	if err := s.save(st); err != nil {
		_ = os.RemoveAll(s.dir())
		return Setting{}, err
	}
	return st, nil
}

// Unlink takes the remote away and keeps the local copy, so the slot is device-only again.
func (s Slot) Unlink() (Setting, error) {
	cur, err := s.load()
	if err != nil {
		return Setting{}, err
	}
	if !cur.Set {
		return cur, ErrNotSet
	}
	if cur.RepoURL == "" {
		return cur, ErrNoRemote
	}
	r, err := repo.OpenLocal(s.dir(), repo.Options{})
	if err != nil {
		return cur, err
	}
	if err := r.RemoveRemote(); err != nil {
		return cur, err
	}
	cur.RepoURL, cur.AccountID = "", ""
	if err := s.save(cur); err != nil {
		return cur, err
	}
	return cur, nil
}

// Remove deletes the slot's copy and setting. A device-only repository is refused: it may hold the only copy of its
// history. Unlink it first only if its remote is still the copy you want to keep.
func (s Slot) Remove() error {
	cur, err := s.load()
	if err != nil {
		return err
	}
	if !cur.Set {
		return ErrNotSet
	}
	if cur.RepoURL == "" {
		return ErrDeviceOnly
	}
	if err := os.RemoveAll(s.dir()); err != nil {
		return fmt.Errorf("account: remove %s: %w", s.Name, err)
	}
	if err := os.Remove(s.settingPath()); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("account: remove %s setting: %w", s.Name, err)
	}
	return nil
}

// sortedChanges turns seed into commit changes in path order, so the same seed always makes the same commit tree.
func sortedChanges(seed map[string][]byte) []repo.Change {
	paths := make([]string, 0, len(seed))
	for p := range seed {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	out := make([]repo.Change, 0, len(paths))
	for _, p := range paths {
		out = append(out, repo.Change{Path: p, Content: seed[p]})
	}
	return out
}
