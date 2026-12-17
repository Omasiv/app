// Package library holds the account library's content: its notes now, and saved items and the scratchpad later (ADR
// 0072). The library is a repository in the account slot (ADR 0071). Reads go to the local branch; writes commit to it
// locally, and sync (a later slice) sends them to the remote.
package library

import (
	"errors"
	"sync"
	"time"

	"github.com/Omasiv/app/core/account"
	"github.com/Omasiv/app/core/repo"
)

// Branch is the library's branch. Its content is what the library shows.
const Branch = "main"

// ref is the full name of the library branch.
const ref = "refs/heads/" + Branch

// Errors the caller can tell apart. Each maps to a reply code in the bridge.
var (
	ErrNoteNotFound = errors.New("library: note not found")
	ErrNoteStale    = errors.New("library: note changed since it was opened")
	ErrNoteReadOnly = errors.New("library: note format is unsupported and read-only")
	ErrNoteInvalid  = errors.New("library: note id is not valid")
)

// writeMu serialises every write to the library on this process. A write reads the revision it was made against and
// commits under the lock, so two writes cannot both pass the same check.
var writeMu sync.Mutex

// Slot is the library's account slot under dataDir.
func Slot(dataDir string) account.Slot {
	return account.Slot{Name: "library", DataDir: dataDir}
}

// Open opens the library under dataDir. It is account.ErrNotSet when there is none.
func Open(dataDir string, opts repo.Options) (*repo.Repo, error) {
	st, err := Slot(dataDir).Status()
	if err != nil {
		return nil, err
	}
	if !st.Set {
		return nil, account.ErrNotSet
	}
	return repo.OpenLocal(Slot(dataDir).Dir(), opts)
}

// commit makes one local commit on the library branch that applies changes. The caller holds writeMu, from before it
// reads the revision it checks against until the commit is made.
func commit(r *repo.Repo, changes []repo.Change, msg string, now time.Time) error {
	tips, err := r.Refs(ref)
	if err != nil {
		return err
	}
	tip, ok := tips[ref]
	if !ok {
		return account.ErrNoBranch
	}
	sig := repo.Signature{Name: "omasiv", When: now}
	h, err := r.Commit(tip, changes, msg, sig)
	if err != nil {
		return err
	}
	return r.SetRef(ref, h)
}
