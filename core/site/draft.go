package site

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/Omasiv/app/core/repo"
	"github.com/go-git/go-git/v5/plumbing"
)

// DraftInfo describes one draft as this device sees it.
type DraftInfo struct {
	Name   string // <collection>/<slug>
	Local  bool   // has saves not yet synced to origin
	Remote bool   // exists on origin (as of the last fetch)
	tip    plumbing.Hash
}

// Save records changes to a draft as one local commit. It moves no remote ref: Sync sends it.
// A draft that was never saved here starts from its origin copy, or from the publish branch if
// origin has none. Each save keeps the draft's base, and adds the changed paths to its touched
// set. Save needs no network.
func (s *Site) Save(name string, changes []repo.Change, author repo.Signature) (plumbing.Hash, error) {
	if err := checkName(name); err != nil {
		return plumbing.ZeroHash, err
	}
	if len(changes) == 0 {
		return plumbing.ZeroHash, errors.New("site: save with no changes")
	}

	parent, meta, err := s.draftBase(name)
	if err != nil {
		return plumbing.ZeroHash, err
	}
	seen := map[string]bool{}
	for _, p := range meta.Touched {
		seen[p] = true
	}
	for _, c := range changes {
		if !seen[c.Path] {
			seen[c.Path] = true
			meta.Touched = append(meta.Touched, c.Path)
		}
	}
	sort.Strings(meta.Touched)

	msg := formatDraftMessage("Save draft "+name, meta)
	c, err := s.r.Commit(parent, changes, msg, author)
	if err != nil {
		return plumbing.ZeroHash, err
	}
	if err := s.r.SetRef(s.draftRef(name), c); err != nil {
		return plumbing.ZeroHash, err
	}
	return c, nil
}

// draftBase returns the commit a new save builds on, with the draft's current metadata. The
// local draft wins over origin's, and origin's over a new draft started from the publish tip.
func (s *Site) draftBase(name string) (plumbing.Hash, draftMeta, error) {
	local, ok, err := s.localTip(name)
	if err != nil {
		return plumbing.ZeroHash, draftMeta{}, err
	}
	if !ok {
		remote, has, err := s.trackingTip(s.remoteDraftRef(name))
		if err != nil {
			return plumbing.ZeroHash, draftMeta{}, err
		}
		if has {
			local, ok = remote, true
		}
	}
	if ok {
		msg, err := s.r.Message(local.String())
		if err != nil {
			return plumbing.ZeroHash, draftMeta{}, err
		}
		meta, err := parseDraftMessage(msg)
		if err != nil {
			return plumbing.ZeroHash, draftMeta{}, err
		}
		return local, meta, nil
	}

	host, has, err := s.trackingTip(s.publishTrackingRef())
	if err != nil {
		return plumbing.ZeroHash, draftMeta{}, err
	}
	if !has {
		return plumbing.ZeroHash, draftMeta{}, ErrNoPublishBranch
	}
	return host, draftMeta{Base: host}, nil
}

// trackingTip returns the origin copy of a ref as of the last fetch.
func (s *Site) trackingTip(ref string) (plumbing.Hash, bool, error) {
	return s.r.Ref(ref)
}

// ReadDraft returns path as the draft has it: the local draft if there is one, else origin's.
// A file the partial clone left out is downloaded. A path the draft deletes is not found.
func (s *Site) ReadDraft(ctx context.Context, name, path string) ([]byte, error) {
	if err := checkName(name); err != nil {
		return nil, err
	}
	tip, err := s.draftTip(name)
	if err != nil {
		return nil, err
	}
	return s.r.FetchFile(ctx, tip.String(), path)
}

// draftTip is the draft's tip: local if there is one, else origin's as of the last fetch.
func (s *Site) draftTip(name string) (plumbing.Hash, error) {
	local, ok, err := s.localTip(name)
	if err != nil {
		return plumbing.ZeroHash, err
	}
	if ok {
		return local, nil
	}
	remote, has, err := s.trackingTip(s.remoteDraftRef(name))
	if err != nil {
		return plumbing.ZeroHash, err
	}
	if !has {
		return plumbing.ZeroHash, ErrNoDraft
	}
	return remote, nil
}

// ListDrafts lists every draft this device knows, local or on origin, sorted by name.
func (s *Site) ListDrafts() ([]DraftInfo, error) {
	byName := map[string]*DraftInfo{}
	get := func(name string) *DraftInfo {
		if d, ok := byName[name]; ok {
			return d
		}
		d := &DraftInfo{Name: name}
		byName[name] = d
		return d
	}
	locals, err := s.r.Refs(s.localDraftPrefix())
	if err != nil {
		return nil, err
	}
	for ref, tip := range locals {
		d := get(strings.TrimPrefix(ref, s.localDraftPrefix()))
		d.Local, d.tip = true, tip
	}
	remotes, err := s.r.Refs(s.remoteDraftPrefix())
	if err != nil {
		return nil, err
	}
	for ref, tip := range remotes {
		d := get(strings.TrimPrefix(ref, s.remoteDraftPrefix()))
		d.Remote = true
		if !d.Local {
			d.tip = tip // the local draft wins, as in draftTip
		}
	}
	out := make([]DraftInfo, 0, len(byName))
	for _, d := range byName {
		out = append(out, *d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Discard deletes a draft here and on origin. Origin is changed first, leased on the copy this
// device last saw: if it fails (origin moved, or the network is down), nothing local is lost.
func (s *Site) Discard(ctx context.Context, name string) error {
	if err := checkName(name); err != nil {
		return err
	}
	if err := s.r.Fetch(ctx); err != nil {
		return err
	}
	remote, hasRemote, err := s.trackingTip(s.remoteDraftRef(name))
	if err != nil {
		return err
	}
	_, hasLocal, err := s.localTip(name)
	if err != nil {
		return err
	}
	if !hasLocal && !hasRemote {
		return ErrNoDraft
	}
	if hasRemote {
		if err := s.r.Push(ctx, []repo.Update{{Ref: s.draftRef(name), Old: remote}}); err != nil {
			return fmt.Errorf("site: discard draft: %w", err)
		}
	}
	if hasLocal {
		return s.r.DeleteRef(s.draftRef(name))
	}
	return nil
}
