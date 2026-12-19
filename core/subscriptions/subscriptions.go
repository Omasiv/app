// Package subscriptions keeps the Reader's subscriptions in the Reader repository (ADR 0077). The file is read from the
// repository's branch tip, and each change is one local commit to it. Device state, such as items and read marks, stays in
// the device's data (ADR 0066).
package subscriptions

import (
	"context"
	"sync"
	"time"

	"github.com/Omasiv/app/core/account"
	"github.com/Omasiv/app/core/reader"
	"github.com/Omasiv/app/core/repo"
)

// Branch is the Reader repository's branch.
const Branch = "main"

const ref = "refs/heads/" + Branch

// writeMu serialises changes to the subscriptions on this process: a change reads the file and commits the result under it.
var writeMu sync.Mutex

// Slot is the Reader repository's account slot under dataDir.
func Slot(dataDir string) account.Slot {
	return account.Slot{Name: "reader", DataDir: dataDir}
}

// Open opens the Reader repository under dataDir. It is account.ErrNotSet when there is none.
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

// Load reads the subscriptions at the branch tip. A repository with no subscriptions file has none.
func Load(ctx context.Context, r *repo.Repo) ([]reader.Source, error) {
	raw, err := stored(ctx, r)
	if err != nil {
		return nil, err
	}
	if raw == nil {
		return []reader.Source{}, nil
	}
	return reader.ParseSubscriptions(raw)
}

// stored is the subscriptions file's bytes at the tip; nil when there is no file.
func stored(ctx context.Context, r *repo.Repo) ([]byte, error) {
	b, err := r.FetchFile(ctx, ref, reader.SubscriptionsFile)
	if repo.CodeOf(err) == repo.CodeNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return b, nil
}

// Change applies fn to the subscriptions and commits the result as one local commit, unless the file would not change.
// fn gets the subscriptions as they are at the tip, under the lock, so no other change lands between the read and the commit.
func Change(ctx context.Context, r *repo.Repo, msg string, now time.Time, fn func([]reader.Source) ([]reader.Source, error)) error {
	writeMu.Lock()
	defer writeMu.Unlock()
	cur, err := Load(ctx, r)
	if err != nil {
		return err
	}
	next, err := fn(cur)
	if err != nil {
		return err
	}
	data, err := reader.EncodeSubscriptions(next)
	if err != nil {
		return err
	}
	old, err := stored(ctx, r)
	if err != nil {
		return err
	}
	if string(old) == string(data) {
		return nil
	}
	tips, err := r.Refs(ref)
	if err != nil {
		return err
	}
	tip, ok := tips[ref]
	if !ok {
		return account.ErrNoBranch
	}
	h, err := r.Commit(tip, []repo.Change{{Path: reader.SubscriptionsFile, Content: data}}, msg,
		repo.Signature{Name: "omasiv", When: now})
	if err != nil {
		return err
	}
	return r.SetRef(ref, h)
}
