package gitsync

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	git "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/config"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/filemode"
	"github.com/go-git/go-git/v6/plumbing/object"
	"github.com/go-git/go-git/v6/plumbing/protocol/packp"
)

var (
	// ErrNotFound: the path, draft or revision does not exist.
	ErrNotFound = errors.New("gitsync: not found")
	// ErrBlobNotLocal: the file exists but its blob was left out of the partial clone.
	ErrBlobNotLocal = errors.New("gitsync: blob not in local partial clone")
	// ErrConflict: the remote moved and touched the same paths, or a new draft's branch already exists.
	ErrConflict = errors.New("gitsync: conflict")
)

const (
	remoteName   = "origin"
	maxAttempts  = 3
	trailerBase  = "Draft-Base: "
	trailerTouch = "Draft-Touched: "
)

// Options configures a site clone.
type Options struct {
	URL         string
	Branch      string // publish branch, e.g. "main"
	DraftPrefix string // drafts live on <DraftPrefix>/drafts/<name>
	BlobLimit   uint64 // blobs larger than this many bytes stay on the server; 0 = all blobs omitted
}

// Author identifies who made a commit.
type Author struct {
	Name, Email string
	When        time.Time
}

// Change is a set of file writes made against Base.
type Change struct {
	// Base is the revision the caller read the files from. For a new draft leave it empty.
	Base string
	// Files maps repo paths to new contents; a nil value deletes the path.
	Files   map[string][]byte
	Message string
	Author  Author
}

// Repo is a bare, shallow, partial clone. It never has a worktree.
type Repo struct {
	r    *git.Repository
	opts Options
}

// Clone makes a bare depth-1 partial clone of opts.Branch plus all drafts.
func Clone(ctx context.Context, dir string, opts Options) (*Repo, error) {
	if opts.Branch == "" || opts.DraftPrefix == "" {
		return nil, errors.New("gitsync: Options.Branch and Options.DraftPrefix are required")
	}
	r, err := git.PlainCloneContext(ctx, dir, &git.CloneOptions{
		URL:           opts.URL,
		RemoteName:    remoteName,
		ReferenceName: plumbing.NewBranchReferenceName(opts.Branch),
		SingleBranch:  true,
		Depth:         1,
		Bare:          true,
		NoCheckout:    true,
		Tags:          plumbing.NoTags,
		Filter:        filter(opts.BlobLimit),
	})
	if err != nil {
		return nil, fmt.Errorf("gitsync: clone %s: %w", opts.URL, err)
	}
	repo := &Repo{r: r, opts: opts}
	if err := repo.Fetch(ctx); err != nil {
		return nil, err
	}
	return repo, nil
}

func filter(limit uint64) packp.Filter {
	if limit == 0 {
		return packp.FilterBlobNone()
	}
	return packp.FilterBlobLimit(limit, packp.BlobLimitPrefixNone)
}

// Fetch updates the publish branch and all drafts (pruning drafts deleted remotely).
func (r *Repo) Fetch(ctx context.Context) error {
	drafts := r.opts.DraftPrefix + "/drafts/*"
	err := r.r.FetchContext(ctx, &git.FetchOptions{
		RemoteName: remoteName,
		RefSpecs: []config.RefSpec{
			config.RefSpec("+refs/heads/" + r.opts.Branch + ":refs/remotes/" + remoteName + "/" + r.opts.Branch),
			config.RefSpec("+refs/heads/" + drafts + ":refs/remotes/" + remoteName + "/" + drafts),
		},
		Depth:  1,
		Tags:   plumbing.NoTags,
		Filter: filter(r.opts.BlobLimit),
		Prune:  true,
		Force:  true,
	})
	if err != nil && !errors.Is(err, git.NoErrAlreadyUpToDate) {
		return fmt.Errorf("gitsync: fetch: %w", err)
	}
	return nil
}

func (r *Repo) draftBranch(name string) string { return r.opts.DraftPrefix + "/drafts/" + name }

func (r *Repo) tracking(branch string) (plumbing.Hash, error) {
	ref, err := r.r.Reference(plumbing.NewRemoteReferenceName(remoteName, branch), true)
	if errors.Is(err, plumbing.ErrReferenceNotFound) {
		return plumbing.ZeroHash, ErrNotFound
	}
	if err != nil {
		return plumbing.ZeroHash, err
	}
	return ref.Hash(), nil
}

// MainRev is the last fetched revision of the publish branch.
func (r *Repo) MainRev() (string, error) {
	h, err := r.tracking(r.opts.Branch)
	return h.String(), err
}

// DraftRev is the last fetched revision of draft name, or ErrNotFound.
func (r *Repo) DraftRev(name string) (string, error) {
	h, err := r.tracking(r.draftBranch(name))
	if err != nil {
		return "", err
	}
	return h.String(), nil
}

// ReadFile reads path at rev from the object database.
func (r *Repo) ReadFile(rev, path string) ([]byte, error) {
	h, err := r.entry(plumbing.NewHash(rev), path)
	if err != nil {
		return nil, err
	}
	if h.IsZero() {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, path)
	}
	b, err := r.r.BlobObject(h)
	if errors.Is(err, plumbing.ErrObjectNotFound) {
		return nil, fmt.Errorf("%w: %s", ErrBlobNotLocal, path)
	}
	if err != nil {
		return nil, err
	}
	rd, err := b.Reader()
	if err != nil {
		return nil, err
	}
	defer rd.Close()
	return io.ReadAll(rd)
}

// entry returns the blob hash at path in commit c, or ZeroHash if absent.
func (r *Repo) entry(c plumbing.Hash, path string) (plumbing.Hash, error) {
	commit, err := r.r.CommitObject(c)
	if err != nil {
		return plumbing.ZeroHash, fmt.Errorf("gitsync: commit %s: %w", c, err)
	}
	tree, err := commit.Tree()
	if err != nil {
		return plumbing.ZeroHash, err
	}
	e, err := tree.FindEntry(path)
	if errors.Is(err, object.ErrEntryNotFound) || errors.Is(err, object.ErrDirectoryNotFound) {
		return plumbing.ZeroHash, nil
	}
	if err != nil {
		return plumbing.ZeroHash, err
	}
	return e.Hash, nil
}

// CommitToMain commits ch directly on the publish branch. If the branch moved
// since ch.Base, the change is replayed on the new tip unless one of its paths
// also changed there (ErrConflict).
func (r *Repo) CommitToMain(ctx context.Context, ch Change) (string, error) {
	if ch.Base == "" {
		return "", errors.New("gitsync: CommitToMain needs Change.Base")
	}
	blobs, err := r.writeBlobs(ch.Files)
	if err != nil {
		return "", err
	}
	return r.pushLoop(ctx, func() (plumbing.Hash, []pushRef, error) {
		tip, err := r.tracking(r.opts.Branch)
		if err != nil {
			return plumbing.ZeroHash, nil, err
		}
		if err := r.checkUnchanged(plumbing.NewHash(ch.Base), tip, keys(blobs)); err != nil {
			return plumbing.ZeroHash, nil, err
		}
		c, err := r.commitOn(tip, blobs, ch.Message, ch.Author)
		return c, []pushRef{{r.opts.Branch, tip, c}}, err
	})
}

// SaveDraft commits ch to draft name. With an empty ch.Base it starts a new
// draft from the publish branch and fails with ErrConflict if the draft exists.
func (r *Repo) SaveDraft(ctx context.Context, name string, ch Change) (string, error) {
	branch := r.draftBranch(name)
	blobs, err := r.writeBlobs(ch.Files)
	if err != nil {
		return "", err
	}
	return r.pushLoop(ctx, func() (plumbing.Hash, []pushRef, error) {
		tip, err := r.tracking(branch)
		exists := err == nil
		if err != nil && !errors.Is(err, ErrNotFound) {
			return plumbing.ZeroHash, nil, err
		}
		var parent, base plumbing.Hash
		touched := map[string]bool{}
		switch {
		case ch.Base == "" && exists:
			return plumbing.ZeroHash, nil, fmt.Errorf("%w: draft %s already exists", ErrConflict, name)
		case ch.Base == "":
			if parent, err = r.tracking(r.opts.Branch); err != nil {
				return plumbing.ZeroHash, nil, err
			}
			base = parent
		case !exists:
			return plumbing.ZeroHash, nil, fmt.Errorf("%w: draft %s was published or discarded", ErrConflict, name)
		default:
			if err := r.checkUnchanged(plumbing.NewHash(ch.Base), tip, keys(blobs)); err != nil {
				return plumbing.ZeroHash, nil, err
			}
			parent = tip
			if base, touched, err = r.draftMeta(tip); err != nil {
				return plumbing.ZeroHash, nil, err
			}
		}
		for p := range blobs {
			touched[p] = true
		}
		c, err := r.commitOn(parent, blobs, draftMessage(ch.Message, base, touched), ch.Author)
		old := plumbing.ZeroHash
		if exists {
			old = tip
		}
		return c, []pushRef{{branch, old, c}}, err
	})
}

// Publish squashes draft name onto the latest publish branch as one commit and
// deletes the draft branch in the same atomic push. It fails with ErrConflict
// if the publish branch changed any path the draft touched.
func (r *Repo) Publish(ctx context.Context, name, message string, author Author) (string, error) {
	branch := r.draftBranch(name)
	return r.pushLoop(ctx, func() (plumbing.Hash, []pushRef, error) {
		draft, err := r.tracking(branch)
		if err != nil {
			return plumbing.ZeroHash, nil, fmt.Errorf("draft %s: %w", name, err)
		}
		tip, err := r.tracking(r.opts.Branch)
		if err != nil {
			return plumbing.ZeroHash, nil, err
		}
		base, touched, err := r.draftMeta(draft)
		if err != nil {
			return plumbing.ZeroHash, nil, err
		}
		if err := r.ensureCommit(ctx, base); err != nil {
			return plumbing.ZeroHash, nil, err
		}
		paths := keys(touched)
		if err := r.checkUnchanged(base, tip, paths); err != nil {
			return plumbing.ZeroHash, nil, err
		}
		blobs := map[string]plumbing.Hash{}
		for _, p := range paths {
			if blobs[p], err = r.entry(draft, p); err != nil {
				return plumbing.ZeroHash, nil, err
			}
		}
		c, err := r.commitOn(tip, blobs, message, author)
		return c, []pushRef{{r.opts.Branch, tip, c}, {branch, draft, plumbing.ZeroHash}}, err
	})
}

// pushRef moves remote branch from old (ZeroHash = must not exist) to new (ZeroHash = delete).
type pushRef struct {
	branch   string
	old, new plumbing.Hash
}

// pushLoop is fetch → build → push, retried when the remote moved under us.
func (r *Repo) pushLoop(ctx context.Context, build func() (plumbing.Hash, []pushRef, error)) (string, error) {
	var lastErr error
	for range maxAttempts {
		if err := r.Fetch(ctx); err != nil {
			return "", err
		}
		c, refs, err := build()
		if err != nil {
			return "", err
		}
		if lastErr = r.push(ctx, refs); lastErr == nil {
			return c.String(), nil
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
	}
	return "", fmt.Errorf("gitsync: push failed after %d attempts: %w", maxAttempts, lastErr)
}

// push sends refs in one atomic push. Updates to existing refs are forced:
// go-git's client-side fast-forward walk treats parents of shallow commits as
// boundaries, so a depth-1 draft whose parent is the main tip makes every main
// push look non-fast-forward (v6.0.0-beta.1, remote.go isFastForward). That
// is safe because each command carries the advertised old hash, which
// RequireRemoteRefs pins to the value we built on, and receive-pack rejects
// the update if the ref has moved since: in effect --force-with-lease.
func (r *Repo) push(ctx context.Context, refs []pushRef) error {
	var specs, require []config.RefSpec
	for _, p := range refs {
		dst := "refs/heads/" + p.branch
		switch {
		case p.new.IsZero():
			specs = append(specs, config.RefSpec(":"+dst))
		case p.old.IsZero():
			// New ref: no lease to pin, so keep go-git's check that it is absent.
			specs = append(specs, config.RefSpec(p.new.String()+":"+dst))
		default:
			// "+" skips go-git's local fast-forward walk; see the doc comment on push.
			specs = append(specs, config.RefSpec("+"+p.new.String()+":"+dst))
		}
		if !p.old.IsZero() {
			require = append(require, config.RefSpec(p.old.String()+":"+dst))
		}
	}
	err := r.r.PushContext(ctx, &git.PushOptions{
		RemoteName:        remoteName,
		RefSpecs:          specs,
		RequireRemoteRefs: require,
		Atomic:            true,
	})
	if err != nil {
		return err
	}
	// Mirror the push into the remote-tracking refs so reads see it without a fetch.
	for _, p := range refs {
		name := plumbing.NewRemoteReferenceName(remoteName, p.branch)
		if p.new.IsZero() {
			err = r.r.Storer.RemoveReference(name)
		} else {
			err = r.r.Storer.SetReference(plumbing.NewHashReference(name, p.new))
		}
		if err != nil {
			return fmt.Errorf("gitsync: update %s: %w", name, err)
		}
	}
	return nil
}

// checkUnchanged returns ErrConflict if any path differs between base and tip.
func (r *Repo) checkUnchanged(base, tip plumbing.Hash, paths []string) error {
	if base == tip {
		return nil
	}
	for _, p := range paths {
		a, err := r.entry(base, p)
		if err != nil {
			return err
		}
		b, err := r.entry(tip, p)
		if err != nil {
			return err
		}
		if a != b {
			return fmt.Errorf("%w: %s changed remotely", ErrConflict, p)
		}
	}
	return nil
}

// ensureCommit fetches commit h (depth 1) if a shallow clone never saw it.
func (r *Repo) ensureCommit(ctx context.Context, h plumbing.Hash) error {
	if _, err := r.r.CommitObject(h); err == nil {
		return nil
	}
	err := r.r.FetchContext(ctx, &git.FetchOptions{
		RemoteName: remoteName,
		RefSpecs:   []config.RefSpec{config.RefSpec(h.String() + ":refs/gitsync/base")},
		Depth:      1,
		Tags:       plumbing.NoTags,
		Filter:     filter(r.opts.BlobLimit),
	})
	if err != nil && !errors.Is(err, git.NoErrAlreadyUpToDate) {
		return fmt.Errorf("gitsync: fetch draft base %s: %w", h, err)
	}
	_ = r.r.Storer.RemoveReference("refs/gitsync/base")
	return nil
}

func (r *Repo) writeBlobs(files map[string][]byte) (map[string]plumbing.Hash, error) {
	out := make(map[string]plumbing.Hash, len(files))
	for p, data := range files {
		if p == "" || strings.ContainsAny(p, "\n\x00") || strings.HasPrefix(p, "/") {
			return nil, fmt.Errorf("gitsync: invalid path %q", p)
		}
		if data == nil {
			out[p] = plumbing.ZeroHash
			continue
		}
		o := r.r.Storer.NewEncodedObject()
		o.SetType(plumbing.BlobObject)
		w, err := o.Writer()
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(data); err != nil {
			return nil, err
		}
		if err := w.Close(); err != nil {
			return nil, err
		}
		if out[p], err = r.r.Storer.SetEncodedObject(o); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// commitOn writes a commit whose tree is parent's tree with blobs applied (ZeroHash deletes).
func (r *Repo) commitOn(parent plumbing.Hash, blobs map[string]plumbing.Hash, msg string, a Author) (plumbing.Hash, error) {
	pc, err := r.r.CommitObject(parent)
	if err != nil {
		return plumbing.ZeroHash, err
	}
	edits := map[string]plumbing.Hash{}
	for p, h := range blobs {
		edits[p] = h
	}
	tree, err := r.editTree(pc.TreeHash, edits)
	if err != nil {
		return plumbing.ZeroHash, err
	}
	sig := object.Signature{Name: a.Name, Email: a.Email, When: a.When}
	c := &object.Commit{Author: sig, Committer: sig, Message: msg, TreeHash: tree, ParentHashes: []plumbing.Hash{parent}}
	o := r.r.Storer.NewEncodedObject()
	if err := c.Encode(o); err != nil {
		return plumbing.ZeroHash, err
	}
	return r.r.Storer.SetEncodedObject(o)
}

// editTree applies path → blob edits to tree t without reading any blob.
// Directories left empty by deletions are removed.
func (r *Repo) editTree(t plumbing.Hash, edits map[string]plumbing.Hash) (plumbing.Hash, error) {
	var entries []object.TreeEntry
	if !t.IsZero() {
		tree, err := r.r.TreeObject(t)
		if err != nil {
			return plumbing.ZeroHash, err
		}
		entries = append(entries, tree.Entries...)
	}
	sub := map[string]map[string]plumbing.Hash{}
	for p, h := range edits {
		head, rest, nested := strings.Cut(p, "/")
		if nested {
			if sub[head] == nil {
				sub[head] = map[string]plumbing.Hash{}
			}
			sub[head][rest] = h
			continue
		}
		entries = setEntry(entries, head, filemode.Regular, h)
	}
	for dir, e := range sub {
		var cur plumbing.Hash
		for _, x := range entries {
			if x.Name == dir && x.Mode == filemode.Dir {
				cur = x.Hash
			}
		}
		h, err := r.editTree(cur, e)
		if err != nil {
			return plumbing.ZeroHash, err
		}
		entries = setEntry(entries, dir, filemode.Dir, h)
	}
	if len(entries) == 0 {
		return plumbing.ZeroHash, nil
	}
	sort.Slice(entries, func(i, j int) bool { return sortKey(entries[i]) < sortKey(entries[j]) })
	o := r.r.Storer.NewEncodedObject()
	if err := (&object.Tree{Entries: entries}).Encode(o); err != nil {
		return plumbing.ZeroHash, err
	}
	return r.r.Storer.SetEncodedObject(o)
}

// setEntry replaces or inserts name (keeping an existing file's mode), or removes it when h is zero.
func setEntry(entries []object.TreeEntry, name string, mode filemode.FileMode, h plumbing.Hash) []object.TreeEntry {
	for i, e := range entries {
		if e.Name != name {
			continue
		}
		if h.IsZero() {
			return append(entries[:i], entries[i+1:]...)
		}
		if mode == filemode.Dir || e.Mode == filemode.Dir {
			entries[i].Mode = mode
		}
		entries[i].Hash = h
		return entries
	}
	if h.IsZero() {
		return entries
	}
	return append(entries, object.TreeEntry{Name: name, Mode: mode, Hash: h})
}

// sortKey is git's tree order: directories compare as if suffixed with "/".
func sortKey(e object.TreeEntry) string {
	if e.Mode == filemode.Dir {
		return e.Name + "/"
	}
	return e.Name
}

func draftMessage(msg string, base plumbing.Hash, touched map[string]bool) string {
	var b strings.Builder
	b.WriteString(strings.TrimRight(msg, "\n"))
	b.WriteString("\n\n" + trailerBase + base.String() + "\n")
	for _, p := range keys(touched) {
		b.WriteString(trailerTouch + p + "\n")
	}
	return b.String()
}

// draftMeta reads the base revision and touched paths from a draft tip's trailers.
func (r *Repo) draftMeta(tip plumbing.Hash) (plumbing.Hash, map[string]bool, error) {
	c, err := r.r.CommitObject(tip)
	if err != nil {
		return plumbing.ZeroHash, nil, err
	}
	var base plumbing.Hash
	touched := map[string]bool{}
	for line := range strings.SplitSeq(c.Message, "\n") {
		if v, ok := strings.CutPrefix(line, trailerBase); ok {
			base = plumbing.NewHash(v)
		} else if v, ok := strings.CutPrefix(line, trailerTouch); ok {
			touched[v] = true
		}
	}
	if base.IsZero() {
		return plumbing.ZeroHash, nil, fmt.Errorf("gitsync: draft commit %s has no %q trailer", tip, strings.TrimSpace(trailerBase))
	}
	return base, touched, nil
}

func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
