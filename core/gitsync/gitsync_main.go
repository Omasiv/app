package gitsync

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/object"
)

// Held commits on the publish branch (ADR 0062). With Options.HoldMain a
// CommitToMain commits locally, like a draft save (ADR 0032): the local tip
// lives at r.ownRef(mainLocalSuffix), and r.ownRef(mainSyncedSuffix) is the host tip it was built on.
// Nothing reaches the host until PushMain or a Publish, so a site with CI
// builds once per push the user asks for. The refs live outside
// refs/omasiv/local/, so PushDrafts never sees them.
const (
	mainRefs         = "main/"
	mainLocalSuffix  = mainRefs + "local"
	mainSyncedSuffix = mainRefs + "synced"
	mainQuietRefs    = mainRefs + "quiet/"   // + hash: the held commit is quiet
	mainMineRefs     = mainRefs + "mine/"    // + hash: keep this commit over the host's changes
	mainBlockedRefs  = mainRefs + "blocked/" // + hash: the last push found it clashing
	mainMapRefs      = mainRefs + "map/"     // + old hash → the commit that replaced it
)

// marks are the per-commit ref namespaces that follow a held commit when it
// is rebuilt.
var marks = []string{mainQuietRefs, mainMineRefs}

// HeldCommit is one commit on the publish branch that is not on the host yet.
type HeldCommit struct {
	Rev     string
	Message string
	Paths   []string // Root-relative, sorted
	Author  Author
	At      time.Time
	// Quiet commits (links written back after a cross-post) go out with the
	// next push but are not something the user has to act on.
	Quiet bool
	// Blocked lists the paths that also changed on the host since this
	// commit was made; set after a push or publish found them.
	Blocked []string
}

// holding reports whether publish-branch commits are held on this repo.
func (r *Repo) holding() bool { return r.opts.HoldMain && r.opts.URL != "" }

// mainTips returns the held local tip (ok false when nothing is held) and the
// host tip it was built on.
func (r *Repo) mainTips() (local, synced plumbing.Hash, ok bool, err error) {
	if err := r.recoverMainTransition(); err != nil {
		return plumbing.ZeroHash, plumbing.ZeroHash, false, err
	}
	ref, err := r.r.Reference(r.ownRef(mainLocalSuffix), true)
	if errors.Is(err, plumbing.ErrReferenceNotFound) {
		return plumbing.ZeroHash, plumbing.ZeroHash, false, nil
	}
	if err != nil {
		return plumbing.ZeroHash, plumbing.ZeroHash, false, err
	}
	s, err := r.r.Reference(r.ownRef(mainSyncedSuffix), true)
	if errors.Is(err, plumbing.ErrReferenceNotFound) {
		return plumbing.ZeroHash, plumbing.ZeroHash, false, nil
	}
	if err != nil {
		return plumbing.ZeroHash, plumbing.ZeroHash, false, err
	}
	return ref.Hash(), s.Hash(), true, nil
}

// effectiveMain is the tip readers and new commits build on: the held tip
// when there is one, else the fetched host tip.
func (r *Repo) effectiveMain() (plumbing.Hash, error) {
	local, _, ok, err := r.mainTips()
	if err != nil {
		return plumbing.ZeroHash, err
	}
	if ok {
		return local, nil
	}
	return r.tracking(r.opts.Branch)
}

// RemoteMainRev is the last fetched revision of the publish branch on the
// host, ignoring held commits.
func (r *Repo) RemoteMainRev() (string, error) {
	h, err := r.tracking(r.opts.Branch)
	return h.String(), err
}

// holdOnMain commits ch on the effective tip without touching the network.
func (r *Repo) holdOnMain(ch Change, blobs map[string]plumbing.Hash) (string, error) {
	local, _, held, err := r.mainTips()
	if err != nil {
		return "", err
	}
	tip := local
	if !held {
		if tip, err = r.tracking(r.opts.Branch); err != nil {
			return "", err
		}
	}
	if err := r.checkUnchanged(plumbing.NewHash(ch.Base), tip, keys(blobs)); err != nil {
		return "", r.unscope(err)
	}
	c, err := r.commitOn(tip, blobs, ch.Message, ch.Author)
	if err != nil {
		return "", err
	}
	if !held {
		if err := r.setRef(r.ownRef(mainSyncedSuffix), tip); err != nil {
			return "", err
		}
	}
	if ch.Quiet {
		if err := r.setRef(r.ownRef(mainQuietRefs+c.String()), c); err != nil {
			return "", err
		}
	}
	return c.String(), r.setRef(r.ownRef(mainLocalSuffix), c)
}

// heldChain lists the held commits from oldest to newest.
func (r *Repo) heldChain() ([]*object.Commit, error) {
	local, synced, ok, err := r.mainTips()
	if err != nil || !ok {
		return nil, err
	}
	var chain []*object.Commit
	for h := local; h != synced; {
		c, err := r.r.CommitObject(h)
		if err != nil {
			return nil, err
		}
		chain = append(chain, c)
		if len(c.ParentHashes) != 1 {
			return nil, errors.New("gitsync: held commit without a single parent")
		}
		h = c.ParentHashes[0]
	}
	for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1 {
		chain[i], chain[j] = chain[j], chain[i]
	}
	return chain, nil
}

// changedPaths lists the repository paths commit c changes against its parent.
func (r *Repo) changedPaths(c *object.Commit) ([]string, error) {
	parent, err := r.r.CommitObject(c.ParentHashes[0])
	if err != nil {
		return nil, err
	}
	a, err := parent.Tree()
	if err != nil {
		return nil, err
	}
	b, err := c.Tree()
	if err != nil {
		return nil, err
	}
	changes, err := object.DiffTree(a, b)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, ch := range changes {
		for _, p := range []string{ch.From.Name, ch.To.Name} {
			if p != "" {
				seen[p] = true
			}
		}
	}
	out := make([]string, 0, len(seen))
	for p := range seen {
		out = append(out, p)
	}
	sort.Strings(out)
	return out, nil
}

func (r *Repo) isQuiet(h plumbing.Hash) bool {
	_, err := r.r.Reference(r.ownRef(mainQuietRefs+h.String()), true)
	return err == nil
}

// HeldMain lists the held commits on the publish branch, oldest first.
func (r *Repo) HeldMain() ([]HeldCommit, error) {
	chain, err := r.heldChain()
	if err != nil {
		return nil, err
	}
	out := make([]HeldCommit, 0, len(chain))
	for _, c := range chain {
		paths, err := r.changedPaths(c)
		if err != nil {
			return nil, err
		}
		local := make([]string, 0, len(paths))
		for _, p := range paths {
			if lp, ok := r.local(p); ok {
				local = append(local, lp)
			}
		}
		out = append(out, HeldCommit{
			Rev:     c.Hash.String(),
			Message: c.Message,
			Paths:   local,
			Author:  Author{Name: c.Author.Name, Email: c.Author.Email, When: c.Author.When},
			At:      c.Author.When,
			Quiet:   r.isQuiet(c.Hash),
			Blocked: r.blockedPaths(c.Hash),
		})
	}
	return out, nil
}

func (r *Repo) hasMark(ns string, h plumbing.Hash) bool {
	_, err := r.r.Reference(r.ownRef(ns+h.String()), true)
	return err == nil
}

// blockedPaths are the paths of held commit h that the host also changed, as
// the last push or publish found them (Root-relative).
func (r *Repo) blockedPaths(h plumbing.Hash) []string {
	if !r.hasMark(mainBlockedRefs, h) {
		return nil
	}
	_, synced, ok, err := r.mainTips()
	if err != nil || !ok {
		return nil
	}
	tip, err := r.tracking(r.opts.Branch)
	if err != nil {
		return nil
	}
	c, err := r.r.CommitObject(h)
	if err != nil {
		return nil
	}
	paths, err := r.changedPaths(c)
	if err != nil {
		return nil
	}
	clash, _ := r.overlap(synced, tip, paths)
	out := make([]string, 0, len(clash))
	for _, p := range clash {
		if lp, ok := r.local(p); ok {
			out = append(out, lp)
		}
	}
	return out
}

// overlap lists the paths whose entry differs between commits a and b.
func (r *Repo) overlap(a, b plumbing.Hash, paths []string) ([]string, error) {
	if a == b {
		return nil, nil
	}
	var out []string
	for _, p := range paths {
		x, err := r.entry(a, p)
		if err != nil {
			return nil, err
		}
		y, err := r.entry(b, p)
		if err != nil {
			return nil, err
		}
		if x != y {
			out = append(out, p)
		}
	}
	return out, nil
}

// differentFrom keeps the paths whose entry differs between commits a and b:
// a host that already has a held commit's exact content does not clash with
// it (another device made the same change, or an earlier push of this one
// left the held refs behind).
func (r *Repo) differentFrom(a, b plumbing.Hash, paths []string) ([]string, error) {
	var out []string
	for _, p := range paths {
		x, err := r.entry(a, p)
		if err != nil {
			return nil, err
		}
		y, err := r.entry(b, p)
		if err != nil {
			return nil, err
		}
		if x != y {
			out = append(out, p)
		}
	}
	return out, nil
}

// rebuilt is a held chain rebuilt onto another base.
type rebuilt struct {
	tip      plumbing.Hash
	mapping  map[plumbing.Hash]plumbing.Hash // old → new (dropped → what replaces it)
	conflict map[plumbing.Hash]bool          // held commits whose paths the host changed
	first    string                          // the first clashing path, for the error
}

// rebuild replays chain (oldest first) onto onto, skipping skip and adding
// extra (repository paths) to the last commit. A commit clashes when one of
// its paths differs between synced (what the chain was built on) and onto,
// unless it is marked mine. Commits are written only to the object database.
func (r *Repo) rebuild(
	chain []*object.Commit,
	synced, onto, skip plumbing.Hash,
	extra map[string]plumbing.Hash,
) (rebuilt, error) {
	out := rebuilt{
		tip:      onto,
		mapping:  map[plumbing.Hash]plumbing.Hash{},
		conflict: map[plumbing.Hash]bool{},
	}
	last := -1
	for i, c := range chain {
		if c.Hash != skip {
			last = i
		}
	}
	for i, c := range chain {
		if c.Hash == skip {
			out.mapping[c.Hash] = out.tip
			continue
		}
		paths, err := r.changedPaths(c)
		if err != nil {
			return out, err
		}
		if !r.hasMark(mainMineRefs, c.Hash) {
			clash, err := r.overlap(synced, onto, paths)
			if err != nil {
				return out, err
			}
			if clash, err = r.differentFrom(c.Hash, onto, clash); err != nil {
				return out, err
			}
			if len(clash) > 0 {
				out.conflict[c.Hash] = true
				if out.first == "" {
					out.first = clash[0]
				}
				continue
			}
		}
		blobs := map[string]plumbing.Hash{}
		for _, p := range paths {
			if blobs[p], err = r.entry(c.Hash, p); err != nil {
				return out, err
			}
		}
		if i == last {
			for p, h := range extra {
				blobs[p] = h
			}
		}
		if out.tip == c.ParentHashes[0] && (i != last || len(extra) == 0) {
			out.mapping[c.Hash], out.tip = c.Hash, c.Hash // unchanged: keep it
			continue
		}
		a := Author{Name: c.Author.Name, Email: c.Author.Email, When: c.Author.When}
		n, err := r.commitOn(out.tip, blobs, c.Message, a)
		if err != nil {
			return out, err
		}
		out.mapping[c.Hash], out.tip = n, n
	}
	return out, nil
}

// clashError is the conflict a rebuild with clashes reports.
func (r *Repo) clashError(b rebuilt) error {
	return r.unscope(&ConflictError{
		Kind: ConflictHeld,
		Path: b.first,
		Msg: fmt.Sprintf(
			"%s changed remotely; %d waiting change(s) clash",
			b.first,
			len(b.conflict),
		),
	})
}

// markBlocked records which held commits the last attempt found clashing.
func (r *Repo) markBlocked(conflict map[plumbing.Hash]bool) error {
	if err := r.clearNS(mainBlockedRefs); err != nil {
		return err
	}
	for h := range conflict {
		if err := r.setRef(r.ownRef(mainBlockedRefs+h.String()), h); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repo) clearNS(ns string) error {
	refs, err := r.r.References()
	if err != nil {
		return err
	}
	var names []plumbing.ReferenceName
	err = refs.ForEach(func(ref *plumbing.Reference) error {
		if strings.HasPrefix(ref.Name().String(), r.own(ns)) {
			names = append(names, ref.Name())
		}
		return nil
	})
	refs.Close()
	if err != nil {
		return err
	}
	for _, n := range names {
		if err := r.removeRef(n); err != nil {
			return err
		}
	}
	return nil
}

// remember records old → new for every commit that changed, so drafts built
// on a held commit find what replaced it, and moves the commit marks along.
func (r *Repo) remember(mapping map[plumbing.Hash]plumbing.Hash) error {
	for old, n := range mapping {
		if old == n {
			continue
		}
		if err := r.setRef(r.ownRef(mainMapRefs+old.String()), n); err != nil {
			return err
		}
		for _, ns := range marks {
			if r.hasMark(ns, old) {
				if err := r.removeRef(r.ownRef(ns + old.String())); err != nil {
					return err
				}
				if err := r.setRef(r.ownRef(ns+n.String()), n); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// resolveHeld follows the old → new map from h to the commit that stands for
// it now (h itself when it was never rebuilt).
func (r *Repo) resolveHeld(h plumbing.Hash) plumbing.Hash {
	for range 64 {
		ref, err := r.r.Reference(r.ownRef(mainMapRefs+h.String()), true)
		if err != nil {
			return h
		}
		h = ref.Hash()
	}
	return h
}

// forgetHeld clears the held state after the chain reached the host (or was
// thrown away). The old → new map stays: drafts may still point at it.
func (r *Repo) forgetHeld() error {
	// The chain first: if a later step fails, nothing reads as held any more.
	if err := r.removeRef(r.ownRef(mainLocalSuffix)); err != nil {
		return err
	}
	if err := r.removeRef(r.ownRef(mainSyncedSuffix)); err != nil {
		return err
	}
	for _, ns := range []string{mainQuietRefs, mainMineRefs, mainBlockedRefs} {
		if err := r.clearNS(ns); err != nil {
			return err
		}
	}
	return nil
}

// rebaseHeld moves the held chain on top of the host's tip after a fetch, so
// readers see other devices' changes under the held ones. If a held commit
// clashes with them, nothing moves and the clashing commits are marked
// Blocked for the user to resolve.
func (r *Repo) rebaseHeld() error {
	if !r.holding() {
		return nil
	}
	chain, err := r.heldChain()
	if err != nil || len(chain) == 0 {
		return err
	}
	_, synced, _, err := r.mainTips()
	if err != nil {
		return err
	}
	tip, err := r.tracking(r.opts.Branch)
	if err != nil || tip == synced {
		return err
	}
	b, err := r.rebuild(chain, synced, tip, plumbing.ZeroHash, nil)
	if err != nil {
		return err
	}
	if len(b.conflict) > 0 {
		return r.markBlocked(b.conflict)
	}
	if err := r.remember(b.mapping); err != nil {
		return err
	}
	if err := r.clearNS(mainBlockedRefs); err != nil {
		return err
	}
	if err := r.clearNS(mainMineRefs); err != nil {
		return err
	}
	if err := r.setRef(r.ownRef(mainSyncedSuffix), tip); err != nil {
		return err
	}
	return r.setRef(r.ownRef(mainLocalSuffix), b.tip)
}

// PushMain sends every held commit on the publish branch to the host in one
// push, after a fetch. If the host moved, the held commits are replayed on
// top of it; one whose paths also changed there blocks the push (ErrConflict,
// HeldCommit.Blocked set) unless ResolveHeld chose "mine" for it. extra
// (Root-relative paths) is added to the last held commit before it is sent,
// for the deploy marker. With nothing held it returns "" without a network
// call. It returns the host's new tip.
func (r *Repo) PushMain(ctx context.Context, extra map[string][]byte) (string, error) {
	rev, err := r.pushMain(ctx, extra)
	if err == nil {
		r.heldMoved()
	}
	return rev, err
}

// pushMain is PushMain's work; the public method tells the app after it.
func (r *Repo) pushMain(ctx context.Context, extra map[string][]byte) (string, error) {
	if chain, err := r.heldChain(); err != nil || len(chain) == 0 {
		return "", err
	}
	extraBlobs, err := r.writeBlobs(r.scope(Change{Files: extra}).Files)
	if err != nil {
		return "", err
	}
	var b rebuilt
	rev, err := r.pushLoop(ctx, func() (plumbing.Hash, []pushRef, error) {
		chain, err := r.heldChain() // after the fetch, which rebased it
		if err != nil {
			return plumbing.ZeroHash, nil, err
		}
		_, synced, _, err := r.mainTips()
		if err != nil {
			return plumbing.ZeroHash, nil, err
		}
		tip, err := r.tracking(r.opts.Branch)
		if err != nil {
			return plumbing.ZeroHash, nil, err
		}
		if b, err = r.rebuild(chain, synced, tip, plumbing.ZeroHash, extraBlobs); err != nil {
			return plumbing.ZeroHash, nil, err
		}
		if len(b.conflict) > 0 {
			if err := r.markBlocked(b.conflict); err != nil {
				return plumbing.ZeroHash, nil, err
			}
			return plumbing.ZeroHash, nil, r.clashError(b)
		}
		return b.tip, []pushRef{{r.opts.Branch, tip, b.tip}}, nil
	})
	if err != nil {
		return "", err
	}
	if err := r.remember(b.mapping); err != nil {
		return rev, err
	}
	return rev, r.forgetHeld()
}

// DiscardHeld throws held work away without the network: one commit by rev,
// or all of it when rev is "". Dropping one is refused when a later held
// commit changes one of the same paths, since that one builds on it.
func (r *Repo) DiscardHeld(rev string) error {
	err := r.discardHeld(rev)
	if err == nil {
		r.heldMoved()
	}
	return err
}

// discardHeld is DiscardHeld's work; the public method tells the app after it.
func (r *Repo) discardHeld(rev string) error {
	chain, err := r.heldChain()
	if err != nil {
		return err
	}
	_, synced, _, err := r.mainTips()
	if err != nil {
		return err
	}
	if rev == "" {
		mapping := map[plumbing.Hash]plumbing.Hash{}
		for _, c := range chain {
			mapping[c.Hash] = synced
		}
		if err := r.remember(mapping); err != nil {
			return err
		}
		return r.forgetHeld()
	}
	drop := plumbing.NewHash(rev)
	idx := -1
	for i, c := range chain {
		if c.Hash == drop {
			idx = i
		}
	}
	if idx < 0 {
		return fmt.Errorf("gitsync: no waiting change %s: %w", rev, ErrNotFound)
	}
	paths, err := r.changedPaths(chain[idx])
	if err != nil {
		return err
	}
	for _, later := range chain[idx+1:] {
		lp, err := r.changedPaths(later)
		if err != nil {
			return err
		}
		for _, p := range lp {
			for _, q := range paths {
				if p == q {
					return fmt.Errorf(
						"gitsync: a later waiting change (%q) also changes %s; discard that first",
						strings.TrimSpace(later.Message), p)
				}
			}
		}
	}
	b, err := r.rebuild(chain, synced, synced, drop, nil)
	if err != nil {
		return err
	}
	if err := r.remember(b.mapping); err != nil {
		return err
	}
	if err := r.removeRef(r.ownRef(mainQuietRefs + drop.String())); err != nil {
		return err
	}
	if err := r.removeRef(r.ownRef(mainMineRefs + drop.String())); err != nil {
		return err
	}
	if err := r.removeRef(r.ownRef(mainBlockedRefs + drop.String())); err != nil {
		return err
	}
	if b.tip == synced {
		return r.forgetHeld()
	}
	return r.setRef(r.ownRef(mainLocalSuffix), b.tip)
}

// ResolveHeld settles a held commit that clashes with the host: "mine" keeps
// it, so the next push writes its files over the host's version; "theirs"
// discards it.
func (r *Repo) ResolveHeld(rev, choice string) error {
	err := r.resolveChange(rev, choice)
	if err == nil {
		r.heldMoved()
	}
	return err
}

// resolveChange is ResolveHeld's work; the public method tells the app after it.
func (r *Repo) resolveChange(rev, choice string) error {
	h := plumbing.NewHash(rev)
	switch choice {
	case "mine":
		if err := r.removeRef(r.ownRef(mainBlockedRefs + rev)); err != nil {
			return err
		}
		return r.setRef(r.ownRef(mainMineRefs+rev), h)
	case "theirs":
		return r.DiscardHeld(rev)
	}
	return fmt.Errorf("gitsync: ResolveHeld: choice %q is not mine or theirs", choice)
}
