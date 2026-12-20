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
	"time"

	"github.com/Omasiv/app/core/repo"
	"github.com/go-git/go-git/v5/plumbing"
)

// Setting is a slot's state. Set is false when the slot is empty. RepoURL is "" for a device-only repository.
type Setting struct {
	Set       bool   `json:"set"`
	RepoURL   string `json:"repoURL"`
	Branch    string `json:"branch"`
	AccountID string `json:"accountID"`
	// LastSync is when this device last matched the remote, in RFC 3339. "" when it never has.
	LastSync string `json:"lastSync,omitempty"`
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
	cur.RepoURL, cur.AccountID, cur.LastSync = url, accountID, stamp(time.Now())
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
	tmp, err := s.download(ctx, url, branch, opts)
	if err != nil {
		return Setting{}, err
	}
	if err := os.Rename(tmp, s.dir()); err != nil {
		_ = os.RemoveAll(tmp)
		return Setting{}, fmt.Errorf("account: place %s: %w", s.Name, err)
	}
	st := Setting{Set: true, RepoURL: url, Branch: branch, AccountID: accountID, LastSync: stamp(time.Now())}
	if err := s.save(st); err != nil {
		_ = os.RemoveAll(s.dir())
		return Setting{}, err
	}
	return st, nil
}

// download clones the repository at url beside the slot and records branch as synced. branch must exist there. It returns
// the clone's folder, and leaves nothing behind when it fails.
func (s Slot) download(ctx context.Context, url, branch string, opts repo.Options) (string, error) {
	tmp := s.dir() + ".tmp"
	_ = os.RemoveAll(tmp)
	fail := func(err error) (string, error) {
		_ = os.RemoveAll(tmp)
		return "", err
	}
	r, err := repo.Clone(ctx, url, tmp, opts)
	if err != nil {
		return fail(err)
	}
	tips, err := r.Refs(branchRef(branch))
	if err != nil {
		return fail(err)
	}
	tip, ok := tips[branchRef(branch)]
	if !ok {
		return fail(ErrNoBranch)
	}
	if err := r.SetRef(SyncedRef(branch), tip); err != nil {
		return fail(err)
	}
	return tmp, nil
}

// Replace clones another repository into a linked slot, in place of the copy that is there. The old copy is deleted only
// once the new one is in place, so a failure changes nothing. Changes that were not synced go with the old copy: the caller
// asks first. A device-only repository is refused, because it may be the only copy.
func (s Slot) Replace(ctx context.Context, url, branch, accountID string, opts repo.Options) (Setting, error) {
	cur, err := s.load()
	if err != nil {
		return Setting{}, err
	}
	if !cur.Set {
		return cur, ErrNotSet
	}
	if cur.RepoURL == "" {
		return cur, ErrDeviceOnly
	}
	tmp, err := s.download(ctx, url, branch, opts)
	if err != nil {
		return cur, err
	}
	old := s.dir() + ".old"
	_ = os.RemoveAll(old)
	if err := os.Rename(s.dir(), old); err != nil {
		_ = os.RemoveAll(tmp)
		return cur, fmt.Errorf("account: set %s aside: %w", s.Name, err)
	}
	back := func(err error) (Setting, error) {
		_ = os.RemoveAll(tmp)
		_ = os.RemoveAll(s.dir())
		if undo := os.Rename(old, s.dir()); undo != nil {
			return cur, errors.Join(err, undo)
		}
		return cur, err
	}
	if err := os.Rename(tmp, s.dir()); err != nil {
		return back(fmt.Errorf("account: place %s: %w", s.Name, err))
	}
	st := Setting{Set: true, RepoURL: url, Branch: branch, AccountID: accountID, LastSync: stamp(time.Now())}
	if err := s.save(st); err != nil {
		return back(err)
	}
	_ = os.RemoveAll(old)
	return st, nil
}

// MarkSynced records that this device matched the remote at now.
func (s Slot) MarkSynced(now time.Time) error {
	cur, err := s.load()
	if err != nil {
		return err
	}
	if cur.RepoURL == "" {
		return ErrNoRemote
	}
	cur.LastSync = stamp(now)
	return s.save(cur)
}

func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }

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
	cur.RepoURL, cur.AccountID, cur.LastSync = "", "", ""
	if err := s.save(cur); err != nil {
		return cur, err
	}
	return cur, nil
}

// Remove deletes the slot's copy and setting. A device-only repository may be the only copy, so it is refused unless
// onlyCopy says that the user was told so and agreed.
func (s Slot) Remove(onlyCopy bool) error {
	cur, err := s.load()
	if err != nil {
		return err
	}
	if !cur.Set {
		return ErrNotSet
	}
	if cur.RepoURL == "" && !onlyCopy {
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
