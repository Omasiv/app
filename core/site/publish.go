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

// Side is the version a conflicting path resolves to (ADR 0006). There is one rule: a whole
// version per path, never a merge.
type Side int

const (
	// Mine is the draft's version of the path.
	Mine Side = iota + 1
	// Theirs is the publish branch's version of the path, as origin has it now.
	Theirs
)

// Choice is the side the caller chose for one conflicting path.
type Choice struct {
	Side Side
	// Token is the PathConflict's: the choice counts only while both versions are the ones it was made about (ADR 0220).
	// Empty is a choice about whatever versions there are.
	Token string
}

// PublishOptions are the caller's choices for one publish.
type PublishOptions struct {
	// Message is the squash commit's message. Empty means "Publish <name>".
	Message string
	Author  repo.Signature
	// Resolve gives a choice for each conflicting path, keyed by path. Paths that do not conflict
	// need no entry.
	Resolve map[string]Choice
	// Override replaces the draft's content for a path the draft touches, in the publish commit
	// (the draft itself is unchanged). A path that is not touched by the draft is an error.
	Override map[string][]byte
	// Extra adds files to the publish commit whatever the draft touches (the build marker, ADR 0088). A path the draft also
	// touches takes the extra's content.
	Extra []repo.Change
	// ExpectTip, when set, is the draft tip the caller planned against. A draft that has moved since
	// is ErrDraftMoved, and nothing is published.
	ExpectTip plumbing.Hash
}

// ErrDraftMoved: the draft changed after the caller read it; read it again and plan again.
var ErrDraftMoved = errors.New("site: the draft changed since it was read")

// PathConflict is one path that changed on the publish branch since the draft started, and that
// the draft also changes. Both versions are here so the caller can show them before a choice.
// An Exists flag is false when the version is absent (a deleted file).
type PathConflict struct {
	Path         string
	Mine         []byte
	MineExists   bool
	Theirs       []byte
	TheirsExists bool
	// Token names the two versions, for the Choice about them.
	Token string
}

// Conflict is returned by Publish when a path needs a choice that the caller did not give.
// Nothing is published.
type Conflict struct {
	Draft string
	Paths []PathConflict
}

func (c *Conflict) Error() string {
	names := make([]string, len(c.Paths))
	for i, p := range c.Paths {
		names[i] = p.Path
	}
	return "site: publish conflict on " + strings.Join(names, ", ")
}

// Publish squashes a draft onto the publish branch and deletes the draft, in one atomic push
// (ADR 0008). It first fetches, then checks each path the draft touched: a path that changed on
// the publish branch since the draft's base is a conflict (ADR 0006), and Publish returns a
// *Conflict unless opts.Resolve gives a side for it. Paths that did not change upstream are
// applied as the draft has them. A publish that loses a race with another publish is retried
// against the new tip. A draft saved again during the push keeps its local branch (ADR 0221).
func (s *Site) Publish(ctx context.Context, name string, opts PublishOptions) (plumbing.Hash, error) {
	if err := checkName(name); err != nil {
		return plumbing.ZeroHash, err
	}
	var published, sent plumbing.Hash
	build := func(tips map[string]plumbing.Hash) ([]repo.Update, error) {
		host, ok := tips[s.publishRef()]
		if !ok {
			return nil, ErrNoPublishBranch
		}
		c, tip, del, err := s.squash(ctx, name, tips, host, opts)
		if err != nil {
			return nil, err
		}
		published, sent = c, tip
		updates := []repo.Update{{Ref: s.publishRef(), Old: host, New: c}}
		if del != nil {
			updates = append(updates, *del)
		}
		return updates, nil
	}

	if err := s.r.PushWithRetry(ctx, build); err != nil {
		return plumbing.ZeroHash, err
	}
	if err := s.r.DeleteRefAt(s.draftRef(name), sent); err != nil {
		return published, err
	}
	return published, nil
}

// squash commits draft name's changes on parent, as Publish would, and returns the commit, the draft's tip that it holds, and the update that deletes
// the draft's branch on origin (nil when it has none there). A path that changed between the draft's base and parent
// is a conflict unless opts.Resolve gives a side.
func (s *Site) squash(ctx context.Context, name string, tips map[string]plumbing.Hash, parent plumbing.Hash, opts PublishOptions) (commit, tip plumbing.Hash, del *repo.Update, err error) {
	host := parent
	tip, remote, err := s.draftTipsFor(name, tips)
	if err != nil {
		return plumbing.ZeroHash, plumbing.ZeroHash, nil, err
	}
	if !opts.ExpectTip.IsZero() && tip != opts.ExpectTip {
		return plumbing.ZeroHash, plumbing.ZeroHash, nil, ErrDraftMoved
	}
	msg, err := s.r.Message(tip.String())
	if err != nil {
		return plumbing.ZeroHash, plumbing.ZeroHash, nil, err
	}
	meta, err := parseDraftMessage(msg)
	if err != nil {
		return plumbing.ZeroHash, plumbing.ZeroHash, nil, err
	}

	touched := map[string]bool{}
	for _, p := range meta.Touched {
		touched[p] = true
	}
	for p := range opts.Override {
		if !touched[p] {
			return plumbing.ZeroHash, plumbing.ZeroHash, nil, fmt.Errorf("site: override for %s, which the draft does not change", p)
		}
	}
	var changes []repo.Change
	var conflicts []PathConflict
	for _, p := range meta.Touched {
		changed, err := s.changedUpstream(meta.Base, host, p)
		if err != nil {
			return plumbing.ZeroHash, plumbing.ZeroHash, nil, err
		}
		if changed {
			side, ok, err := s.chosen(opts.Resolve, tip, host, p)
			if err != nil {
				return plumbing.ZeroHash, plumbing.ZeroHash, nil, err
			}
			if !ok {
				pc, err := s.conflictFor(ctx, tip, host, p)
				if err != nil {
					return plumbing.ZeroHash, plumbing.ZeroHash, nil, err
				}
				conflicts = append(conflicts, pc)
				continue
			}
			if side == Theirs {
				if _, linked := opts.Override[p]; linked {
					// The override is what makes the record's link true on the publish branch.
					return plumbing.ZeroHash, plumbing.ZeroHash, nil, fmt.Errorf("site: %s has a planned link that must go in; choose the draft's version", p)
				}
				continue // keep the publish branch's version of the path
			}
		}
		if content, ok := opts.Override[p]; ok {
			changes = append(changes, repo.Change{Path: p, Content: content})
			continue
		}
		ch, ok, err := s.draftChange(ctx, tip, host, p)
		if err != nil {
			return plumbing.ZeroHash, plumbing.ZeroHash, nil, err
		}
		if ok {
			changes = append(changes, ch)
		}
	}
	if len(conflicts) > 0 {
		sort.Slice(conflicts, func(i, j int) bool { return conflicts[i].Path < conflicts[j].Path })
		return plumbing.ZeroHash, plumbing.ZeroHash, nil, &Conflict{Draft: name, Paths: conflicts}
	}
	for _, ex := range opts.Extra {
		changes = withChange(changes, ex)
	}

	message := opts.Message
	if message == "" {
		message = "Publish " + name
	}
	c, err := s.r.Commit(host, changes, message, opts.Author)
	if err != nil {
		return plumbing.ZeroHash, plumbing.ZeroHash, nil, err
	}
	if remote == plumbing.ZeroHash {
		return c, tip, nil, nil
	}
	return c, tip, &repo.Update{Ref: s.draftRef(name), Old: remote}, nil
}

// PublishBatch publishes several drafts in one push (ADR 0212): one squash commit per draft, in the order given, each
// on the one before, then every draft's branch deleted. It is all or nothing: a draft that moved since its ExpectTip,
// or one that changes a path the publish branch or an earlier draft of the batch changed since it started (a *Conflict
// naming it), refuses the whole batch and nothing is pushed. opts gives each draft's options, in the same order.
func (s *Site) PublishBatch(ctx context.Context, names []string, opts []PublishOptions) ([]plumbing.Hash, error) {
	if len(names) == 0 || len(opts) != len(names) {
		return nil, fmt.Errorf("site: a batch needs one set of options per draft: %w", repo.ErrInvalid)
	}
	seen := map[string]bool{}
	for _, n := range names {
		if err := checkName(n); err != nil {
			return nil, err
		}
		if seen[n] {
			return nil, fmt.Errorf("site: draft %s is in the batch twice: %w", n, repo.ErrInvalid)
		}
		seen[n] = true
	}
	var published, sent []plumbing.Hash
	build := func(tips map[string]plumbing.Hash) ([]repo.Update, error) {
		host, ok := tips[s.publishRef()]
		if !ok {
			return nil, ErrNoPublishBranch
		}
		published, sent = published[:0], sent[:0]
		head := host
		var deletes []repo.Update
		for i, n := range names {
			c, tip, del, err := s.squash(ctx, n, tips, head, opts[i])
			if err != nil {
				return nil, err
			}
			published, sent = append(published, c), append(sent, tip)
			head = c
			if del != nil {
				deletes = append(deletes, *del)
			}
		}
		return append([]repo.Update{{Ref: s.publishRef(), Old: host, New: head}}, deletes...), nil
	}
	if err := s.r.PushWithRetry(ctx, build); err != nil {
		return nil, err
	}
	for i, n := range names {
		if err := s.r.DeleteRefAt(s.draftRef(n), sent[i]); err != nil {
			return published, err
		}
	}
	return published, nil
}

// withChange returns changes with ex in place of any change to the same path, or with ex appended.
func withChange(changes []repo.Change, ex repo.Change) []repo.Change {
	for i := range changes {
		if changes[i].Path == ex.Path {
			changes[i] = ex
			return changes
		}
	}
	return append(changes, ex)
}

// draftTipsFor returns the draft's tip (local if there is one, else origin's) and origin's tip
// for the draft, zero if origin has none. tips is the origin view that the push will be leased on.
func (s *Site) draftTipsFor(name string, tips map[string]plumbing.Hash) (tip, remote plumbing.Hash, err error) {
	remote = tips[s.draftRef(name)]
	local, ok, err := s.localTip(name)
	if err != nil {
		return plumbing.ZeroHash, plumbing.ZeroHash, err
	}
	switch {
	case ok:
		return local, remote, nil
	case !remote.IsZero():
		return remote, remote, nil
	default:
		return plumbing.ZeroHash, plumbing.ZeroHash, ErrNoDraft
	}
}

// changedUpstream reports whether path differs between the draft's base and the publish tip.
func (s *Site) changedUpstream(base, host plumbing.Hash, path string) (bool, error) {
	bh, bok, err := s.r.PathHash(base.String(), path)
	if err != nil {
		return false, err
	}
	hh, hok, err := s.r.PathHash(host.String(), path)
	if err != nil {
		return false, err
	}
	return bok != hok || bh != hh, nil
}

// draftChange is the change that applies the draft's version of path to the publish branch. ok is
// false when neither side has the path, so there is nothing to apply.
func (s *Site) draftChange(ctx context.Context, draft, host plumbing.Hash, path string) (ch repo.Change, ok bool, err error) {
	_, dok, err := s.r.PathHash(draft.String(), path)
	if err != nil {
		return repo.Change{}, false, err
	}
	if dok {
		content, err := s.r.FetchFile(ctx, draft.String(), path)
		if err != nil {
			return repo.Change{}, false, err
		}
		return repo.Change{Path: path, Content: content}, true, nil
	}
	_, hok, err := s.r.PathHash(host.String(), path)
	if err != nil {
		return repo.Change{}, false, err
	}
	if hok {
		return repo.Change{Path: path, Delete: true}, true, nil
	}
	return repo.Change{}, false, nil
}

// conflictToken names the versions of path at draft and host.
func (s *Site) conflictToken(draft, host plumbing.Hash, path string) (string, error) {
	var names [2]string
	for i, rev := range []plumbing.Hash{draft, host} {
		h, ok, err := s.r.PathHash(rev.String(), path)
		if err != nil {
			return "", err
		}
		names[i] = "none"
		if ok {
			names[i] = h.String()
		}
	}
	return names[0] + ":" + names[1], nil
}

// chosen is the side resolve gives path. ok is false when it gives none, or one about versions that have changed.
func (s *Site) chosen(resolve map[string]Choice, draft, host plumbing.Hash, path string) (side Side, ok bool, err error) {
	c, ok := resolve[path]
	if !ok || c.Token == "" {
		return c.Side, ok, nil
	}
	token, err := s.conflictToken(draft, host, path)
	if err != nil {
		return 0, false, err
	}
	return c.Side, token == c.Token, nil
}

// conflictFor builds the two versions of a conflicting path, for the caller to show.
func (s *Site) conflictFor(ctx context.Context, draft, host plumbing.Hash, path string) (PathConflict, error) {
	pc := PathConflict{Path: path}
	var err error
	if pc.Mine, pc.MineExists, err = s.version(ctx, draft, path); err != nil {
		return pc, fmt.Errorf("site: read draft version of %s: %w", path, err)
	}
	if pc.Theirs, pc.TheirsExists, err = s.version(ctx, host, path); err != nil {
		return pc, fmt.Errorf("site: read publish version of %s: %w", path, err)
	}
	if pc.Token, err = s.conflictToken(draft, host, path); err != nil {
		return pc, err
	}
	return pc, nil
}

func (s *Site) version(ctx context.Context, rev plumbing.Hash, path string) ([]byte, bool, error) {
	_, ok, err := s.r.PathHash(rev.String(), path)
	if err != nil || !ok {
		return nil, false, err
	}
	content, err := s.r.FetchFile(ctx, rev.String(), path)
	if err != nil {
		return nil, false, err
	}
	return content, true, nil
}
