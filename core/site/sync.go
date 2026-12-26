package site

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/Omasiv/app/core/repo"
	"github.com/go-git/go-git/v5/plumbing"
)

// SyncOptions are the caller's choices for one sync.
type SyncOptions struct {
	// Author signs the replay commits a sync writes when a draft diverged. It is not used when
	// a draft only fast-forwards.
	Author repo.Signature
	// Resolve gives a choice for each clashing path, keyed by draft name and then by path (ADR 0013).
	Resolve map[string]map[string]Choice
}

// SyncConflict is returned by Sync when a draft has a path changed on both devices and the caller
// gave no side for it. Nothing is pushed, for any draft.
type SyncConflict struct {
	Drafts []Conflict
}

func (e *SyncConflict) Error() string {
	names := make([]string, len(e.Drafts))
	for i, c := range e.Drafts {
		names[i] = c.Draft
	}
	return "site: sync conflict in drafts " + strings.Join(names, ", ")
}

// Sync fetches origin, then sends every local draft in one atomic push (ADR 0013).
//
// A draft origin has not moved past is a fast-forward. A draft origin has moved past is replayed:
// the local changes to paths origin did not change are written on top of origin's copy. A path
// both sides changed is a clash, and Sync returns a *SyncConflict unless opts.Resolve gives it a
// side. A draft that origin has deleted is created again. Sent drafts lose their local ref, since
// origin now holds them; one saved again during the push keeps it, for the next sync (ADR 0220).
func (s *Site) Sync(ctx context.Context, opts SyncOptions) error {
	if err := s.r.Fetch(ctx); err != nil {
		return err
	}
	locals, err := s.r.Refs(s.localDraftPrefix())
	if err != nil {
		return err
	}
	names := make([]string, 0, len(locals))
	for ref := range locals {
		names = append(names, strings.TrimPrefix(ref, s.localDraftPrefix()))
	}
	sort.Strings(names)

	var updates []repo.Update
	var conflicts []Conflict
	for _, name := range names {
		ref := s.draftRef(name)
		local := locals[ref]

		origin, has, err := s.trackingTip(s.remoteDraftRef(name))
		if err != nil {
			return err
		}
		switch {
		case !has:
			updates = append(updates, repo.Update{Ref: ref, New: local})
			continue
		case origin == local:
			continue
		}

		base, ok, err := s.r.MergeBase(local.String(), origin.String())
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("site: draft %s shares no history with origin", name)
		}
		switch base {
		case origin: // origin is behind us: a fast-forward
			updates = append(updates, repo.Update{Ref: ref, Old: origin, New: local})
		case local: // everything we had is already on origin
		default:
			c, conflict, err := s.replay(ctx, name, local, origin, base, opts)
			if err != nil {
				return err
			}
			if conflict != nil {
				conflicts = append(conflicts, *conflict)
				continue
			}
			updates = append(updates, repo.Update{Ref: ref, Old: origin, New: c})
		}
	}

	if len(conflicts) > 0 {
		return &SyncConflict{Drafts: conflicts}
	}
	if len(updates) > 0 {
		if err := s.r.Push(ctx, updates); err != nil {
			return fmt.Errorf("site: sync drafts: %w", err)
		}
	}
	for ref, sent := range locals {
		if err := s.r.DeleteRefAt(ref, sent); err != nil {
			return err
		}
	}
	return nil
}

// replay writes a new draft commit on origin's copy of a draft, carrying the local changes to
// paths origin did not change since base. A clashing path takes the side the caller chose; with no
// choice it is returned as a *Conflict and no commit is written.
func (s *Site) replay(ctx context.Context, name string, local, origin, base plumbing.Hash,
	opts SyncOptions) (plumbing.Hash, *Conflict, error) {
	localPaths, err := s.r.ChangedPaths(base.String(), local.String())
	if err != nil {
		return plumbing.ZeroHash, nil, err
	}
	originPaths, err := s.r.ChangedPaths(base.String(), origin.String())
	if err != nil {
		return plumbing.ZeroHash, nil, err
	}
	originChanged := map[string]bool{}
	for _, p := range originPaths {
		originChanged[p] = true
	}

	msg, err := s.r.Message(origin.String())
	if err != nil {
		return plumbing.ZeroHash, nil, err
	}
	meta, err := parseDraftMessage(msg)
	if err != nil {
		return plumbing.ZeroHash, nil, err
	}
	touched := map[string]bool{}
	for _, p := range meta.Touched {
		touched[p] = true
	}

	resolve := opts.Resolve[name]
	var clashes []PathConflict
	var changes []repo.Change
	for _, p := range localPaths {
		if originChanged[p] {
			side, ok, err := s.chosen(resolve, local, origin, p)
			if err != nil {
				return plumbing.ZeroHash, nil, err
			}
			if !ok {
				pc, err := s.conflictFor(ctx, local, origin, p)
				if err != nil {
					return plumbing.ZeroHash, nil, err
				}
				clashes = append(clashes, pc)
				continue
			}
			if side == Theirs {
				continue // keep origin's version of the path
			}
		}
		ch, ok, err := s.draftChange(ctx, local, origin, p)
		if err != nil {
			return plumbing.ZeroHash, nil, err
		}
		if ok {
			changes = append(changes, ch)
		}
		touched[p] = true
	}
	if len(clashes) > 0 {
		return plumbing.ZeroHash, &Conflict{Draft: name, Paths: clashes}, nil
	}

	all := make([]string, 0, len(touched))
	for p := range touched {
		all = append(all, p)
	}
	sort.Strings(all)
	c, err := s.r.Commit(origin, changes,
		formatDraftMessage("Save draft "+name, draftMeta{Base: meta.Base, Touched: all}), opts.Author)
	if err != nil {
		return plumbing.ZeroHash, nil, err
	}
	return c, nil, nil
}
