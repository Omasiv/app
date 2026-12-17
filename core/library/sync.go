package library

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"time"

	"github.com/Omasiv/app/core/account"
	"github.com/Omasiv/app/core/repo"
	"github.com/go-git/go-git/v6/plumbing"
)

// Choice sides for a conflicting file.
const (
	SideLocal  = "local"
	SideRemote = "remote"
)

// ErrSyncStale is a resolve whose revision is not the one the conflicts were shown at: the local or remote tip has moved.
var ErrSyncStale = errors.New("library: sync conflicts changed since they were shown")

// ErrSyncChoice is a resolve that gives a side for a file that is not in conflict, or no valid side.
var ErrSyncChoice = errors.New("library: invalid choice for a conflicting file")

// errHeld stops a push attempt when a conflict must be resolved first. Nothing is pushed.
var errHeld = errors.New("library: held for conflicts")

// Conflict is a file changed on this device and on the remote since the last sync, with both whole-file versions. A
// deleted side has Deleted set and no text.
type Conflict struct {
	Path          string
	Local, Remote string
	LocalDeleted  bool
	RemoteDeleted bool
}

// Result is the library after a sync attempt. Synced is true when this device's branch is the remote's. Otherwise nothing
// was pushed and Conflicts say which files to choose between, at Revision. Pending counts the files changed here since the
// last sync.
type Result struct {
	Synced    bool
	Pending   int
	Revision  string
	Conflicts []Conflict
}

// Choice gives the side to keep for one conflicting file.
type Choice struct {
	Path, Side string
}

// baseRef is the tip this device last synced with the remote. It is written by attach, set and sync, and is never
// pushed.
func baseRef() string { return account.SyncedRef(Branch) }

// tipOf returns a ref's tip, or the zero hash when it is absent.
func tipOf(r *repo.Repo, name string) (plumbing.Hash, error) {
	tips, err := r.Refs(name)
	if err != nil {
		return plumbing.ZeroHash, err
	}
	return tips[name], nil
}

// revisionOf is the pair of tips the conflicts were computed from. A resolve must name it.
func syncRevision(local, remote plumbing.Hash) string {
	h := sha256.Sum256([]byte(local.String() + "\x00" + remote.String()))
	return hex.EncodeToString(h[:])
}

// listPaths adds every file path at rev. A zero hash has none.
func listPaths(r *repo.Repo, rev plumbing.Hash, into map[string]bool) error {
	if rev.IsZero() {
		return nil
	}
	root, err := r.FS(rev.String())
	if err != nil {
		return err
	}
	return fs.WalkDir(root, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			into[p] = true
		}
		return nil
	})
}

// fileAt is a path's blob hash at rev, without loading the blob. found is false when the path is absent there.
func fileAt(r *repo.Repo, rev plumbing.Hash, p string) (plumbing.Hash, bool, error) {
	if rev.IsZero() {
		return plumbing.ZeroHash, false, nil
	}
	return r.PathHash(rev.String(), p)
}

// fileText is a path's content at rev, fetching it if the clone left it out.
func fileText(ctx context.Context, r *repo.Repo, rev plumbing.Hash, p string) (string, error) {
	b, err := r.FetchFile(ctx, rev.String(), p)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Status is the number of files changed on this device since the last sync. It makes no network call.
func Status(r *repo.Repo) (int, error) {
	local, err := tipOf(r, ref)
	if err != nil {
		return 0, err
	}
	base, err := tipOf(r, baseRef())
	if err != nil {
		return 0, err
	}
	paths := map[string]bool{}
	if err := listPaths(r, base, paths); err != nil {
		return 0, err
	}
	if err := listPaths(r, local, paths); err != nil {
		return 0, err
	}
	n := 0
	for p := range paths {
		bh, bf, err := fileAt(r, base, p)
		if err != nil {
			return 0, err
		}
		lh, lf, err := fileAt(r, local, p)
		if err != nil {
			return 0, err
		}
		if bf != lf || (bf && bh != lh) {
			n++
		}
	}
	return n, nil
}

// Sync fetches the remote, sends this device's changes, and brings in the remote's. It refuses nothing but a missing remote
// or a branch the remote has lost. A file changed on both sides is a conflict: nothing is pushed and the result lists it.
func Sync(ctx context.Context, r *repo.Repo, now time.Time) (Result, error) {
	return run(ctx, r, "", false, nil, now)
}

// Resolve syncs with the given side for each conflicting file. expectedRevision is the revision the conflicts were shown at;
// a different one is ErrSyncStale and nothing changes. Every conflict must be given a side, or it is returned again.
func Resolve(ctx context.Context, r *repo.Repo, expectedRevision string, choices []Choice, now time.Time) (Result, error) {
	picked := map[string]string{}
	for _, c := range choices {
		if c.Side != SideLocal && c.Side != SideRemote {
			return Result{}, fmt.Errorf("%w: %q", ErrSyncChoice, c.Path)
		}
		if _, dup := picked[c.Path]; dup {
			return Result{}, fmt.Errorf("%w: %q is given twice", ErrSyncChoice, c.Path)
		}
		picked[c.Path] = c.Side
	}
	return run(ctx, r, expectedRevision, true, picked, now)
}

// run is one sync. Writes are serialised by writeMu for the whole run, so no local change lands between the check and the push.
func run(ctx context.Context, r *repo.Repo, expected string, checkRevision bool, picked map[string]string, now time.Time) (Result, error) {
	writeMu.Lock()
	defer writeMu.Unlock()
	if !r.HasRemote() {
		return Result{}, account.ErrNoRemote
	}
	var out Result
	var final plumbing.Hash
	err := r.PushWithRetry(ctx, func(tips map[string]plumbing.Hash) ([]repo.Update, error) {
		remote := tips[ref]
		local, err := tipOf(r, ref)
		if err != nil {
			return nil, err
		}
		base, err := tipOf(r, baseRef())
		if err != nil {
			return nil, err
		}
		if !base.IsZero() && remote.IsZero() {
			return nil, account.ErrNoBranch // the remote lost the branch this device synced with
		}
		out = Result{Revision: syncRevision(local, remote)}
		if checkRevision && out.Revision != expected {
			return nil, ErrSyncStale
		}
		conflicts, changes, pending, err := plan(ctx, r, base, local, remote, picked)
		if err != nil {
			return nil, err
		}
		out.Pending = pending
		if len(conflicts) > 0 {
			out.Conflicts = conflicts
			return nil, errHeld
		}
		switch {
		case local == remote:
			final = local
			return nil, nil
		case remote == base || base.IsZero() && remote.IsZero():
			// The remote has not moved: this device's history is a fast-forward.
			final = local
			return []repo.Update{{Ref: ref, Old: remote, New: local}}, nil
		case len(changes) == 0:
			// The remote moved and none of this device's changes are left to send: take the remote's branch.
			final = remote
			return nil, nil
		default:
			c, err := r.Commit(remote, changes, "Sync library", repo.Signature{Name: "omasiv", When: now})
			if err != nil {
				return nil, err
			}
			final = c
			return []repo.Update{{Ref: ref, Old: remote, New: c}}, nil
		}
	})
	if errors.Is(err, errHeld) {
		return out, nil
	}
	if err != nil {
		return Result{}, err
	}
	if err := r.SetRef(ref, final); err != nil {
		return Result{}, err
	}
	if err := r.SetRef(baseRef(), final); err != nil {
		return Result{}, err
	}
	out.Synced = true
	out.Pending = 0
	out.Revision = syncRevision(final, final)
	return out, nil
}

// plan compares each file at the base, the local tip and the remote tip. It returns the conflicts still to choose between, the
// changes to write over the remote's tree, and how many files changed here.
func plan(ctx context.Context, r *repo.Repo, base, local, remote plumbing.Hash, picked map[string]string) ([]Conflict, []repo.Change, int, error) {
	paths := map[string]bool{}
	for _, rev := range []plumbing.Hash{base, local, remote} {
		if err := listPaths(r, rev, paths); err != nil {
			return nil, nil, 0, err
		}
	}
	names := make([]string, 0, len(paths))
	for p := range paths {
		names = append(names, p)
	}
	sort.Strings(names)

	var conflicts []Conflict
	var changes []repo.Change
	pending := 0
	seen := map[string]bool{}
	for _, p := range names {
		bh, bf, err := fileAt(r, base, p)
		if err != nil {
			return nil, nil, 0, err
		}
		lh, lf, err := fileAt(r, local, p)
		if err != nil {
			return nil, nil, 0, err
		}
		rh, rf, err := fileAt(r, remote, p)
		if err != nil {
			return nil, nil, 0, err
		}
		localChanged := bf != lf || (bf && bh != lh)
		remoteChanged := bf != rf || (bf && bh != rh)
		if localChanged {
			pending++
		}
		agree := lf == rf && (!lf || lh == rh)
		if localChanged && remoteChanged && !agree {
			seen[p] = true
			side, chose := picked[p]
			if !chose {
				c := Conflict{Path: p, LocalDeleted: !lf, RemoteDeleted: !rf}
				if lf {
					if c.Local, err = fileText(ctx, r, local, p); err != nil {
						return nil, nil, 0, err
					}
				}
				if rf {
					if c.Remote, err = fileText(ctx, r, remote, p); err != nil {
						return nil, nil, 0, err
					}
				}
				conflicts = append(conflicts, c)
				continue
			}
			if side == SideRemote {
				continue // keep the remote's version: nothing to write
			}
		}
		if !localChanged || agree {
			continue
		}
		if lf {
			text, err := fileText(ctx, r, local, p)
			if err != nil {
				return nil, nil, 0, err
			}
			changes = append(changes, repo.Change{Path: p, Content: []byte(text)})
		} else {
			changes = append(changes, repo.Change{Path: p, Delete: true})
		}
	}
	for p := range picked {
		if !seen[p] {
			return nil, nil, 0, fmt.Errorf("%w: %q is not in conflict", ErrSyncChoice, p)
		}
	}
	if len(conflicts) > 0 {
		return conflicts, nil, pending, nil
	}
	return nil, changes, pending, nil
}
