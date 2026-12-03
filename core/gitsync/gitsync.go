package gitsync

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	git "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/config"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/protocol/packp"
)

var (
	// ErrNotFound: the path, draft or revision does not exist.
	ErrNotFound = errors.New("gitsync: not found")
	// ErrBlobNotLocal: the file exists but its blob was left out of the partial clone.
	ErrBlobNotLocal = errors.New("gitsync: blob not in local partial clone")
	// ErrConflict: the remote moved and touched the same paths, or a new draft's branch already exists.
	ErrConflict = errors.New("gitsync: conflict")
	// ErrRemoteMismatch: the clone's origin URL differs from Options.URL.
	ErrRemoteMismatch = errors.New("gitsync: remote mismatch")
)

// ConflictKind says why a write was refused with ErrConflict.
type ConflictKind string

const (
	// ConflictStale: the draft moved (or vanished) since the caller read it.
	ConflictStale ConflictKind = "stale"
	// ConflictPath: the publish branch changed a path the write touches.
	ConflictPath ConflictKind = "path"
	// ConflictExists: a new draft's branch already exists.
	ConflictExists ConflictKind = "exists"
	// ConflictHeld: a held publish-branch commit (ADR 0062) changes a path the
	// host changed too; settle it with ResolveHeld.
	ConflictHeld ConflictKind = "held"
)

// ConflictError is the ErrConflict every refused write returns.
type ConflictError struct {
	Kind ConflictKind
	Path string // ConflictPath only
	Msg  string
}

func (e *ConflictError) Error() string { return ErrConflict.Error() + ": " + e.Msg }
func (e *ConflictError) Unwrap() error { return ErrConflict }

const (
	remoteName  = "origin"
	maxAttempts = 3
)

// Options configures a site clone.
type Options struct {
	URL         string
	Branch      string // publish branch, e.g. "main"
	DraftPrefix string // drafts live on <DraftPrefix>/drafts/<name>
	BlobLimit   uint64 // blobs larger than this many bytes stay on the server; 0 = all blobs omitted
	// Root scopes the repo to one folder (a site in a monorepo): every path
	// the Repo takes or returns is relative to it, and FS shows only it.
	// "" = the whole repository.
	Root string
	// Credentials is asked at every network operation; nil = anonymous.
	Credentials CredentialsFunc
	// SquashSaves makes the saves of a draft that are not on the host yet
	// replace each other: each new save takes the place of the unsynced chain,
	// so a sync sends one commit however many saves there were. The default
	// keeps every save as a commit, so a file's history is kept (ADR 0032).
	// Saves already synced are never rewritten either way.
	SquashSaves bool
	// HoldMain makes CommitToMain local: commits on the publish branch wait
	// on this device until PushMain or a Publish sends them in one push
	// (ADR 0062). Off, every CommitToMain pushes at once.
	HoldMain bool
	// Checkout makes the Repo work in a user's own checkout (a local site); nil = a clone.
	Checkout *Checkout
	// OnHeldChange is told after a successful write, fetch or held-change action that can move
	// what is held on this device (CommitToMain, Fetch, PushMain, DiscardHeld, ResolveHeld). It
	// runs on the goroutine that made the change and must not call back into this Repo. nil = not told.
	OnHeldChange func()
}

// heldMoved tells the app that the held state may have changed.
func (r *Repo) heldMoved() {
	if r.opts.OnHeldChange != nil {
		r.opts.OnHeldChange()
	}
}

// SetSquashSaves changes Options.SquashSaves for later saves. Call it under
// whatever lock serialises the repo's writes.
func (r *Repo) SetSquashSaves(on bool) { r.opts.SquashSaves = on }

func (o Options) validate() error {
	if o.Branch == "" || o.DraftPrefix == "" {
		return errors.New(
			"gitsync: Options.Branch and Options.DraftPrefix are required",
		)
	}
	if o.Root != "" && (o.Root == "." || !fs.ValidPath(o.Root)) {
		return fmt.Errorf(
			"gitsync: Options.Root %q must be a relative folder path like apps/blog",
			o.Root,
		)
	}

	return nil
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
	// From, for a new draft, is the publish-branch revision the caller read
	// the files from. If the files differ between From and the publish
	// branch fetched at save time, the save is ErrConflict. "" skips the check.
	From string
	// Files maps repo paths to new contents; a nil value deletes the path.
	Files map[string][]byte
	// Touch (drafts only) lists paths the draft claims without changing
	// them: they join Draft-Touched, so the draft belongs to them and Publish
	// checks them for conflicts. They are checked like Files when saving.
	Touch []string
	// Quiet marks a held publish-branch commit as one the user need not act
	// on (links written back after a cross-post); it still goes out with the
	// next push. Ignored without Options.HoldMain.
	Quiet   bool
	Message string
	Author  Author
}

// Repo is a bare, shallow, partial clone. It never has a worktree.
type Repo struct {
	r    *git.Repository
	opts Options
	// advanced maps a commit pushed to a checkout's branch to the one the shell put there
	// (signed); used under the caller's lock, like the rest of Repo.
	advanced       map[plumbing.Hash]plumbing.Hash
	transitionHook func(string) error
}

func newRepo(r *git.Repository, opts Options) *Repo {
	return &Repo{
		advanced: map[plumbing.Hash]plumbing.Hash{},
		r:        r,
		opts:     opts,
	}
}

// Clone makes a bare depth-1 partial clone of opts.Branch plus all drafts.
func Clone(ctx context.Context, dir string, opts Options) (*Repo, error) {
	if err := opts.validate(); err != nil {
		return nil, err
	}

	auth, err := opts.clientOptions(ctx)
	if err != nil {
		return nil, err
	}
	r, err := git.PlainCloneContext(ctx, dir, &git.CloneOptions{
		ClientOptions: auth.opts,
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
		return nil, fmt.Errorf("gitsync: clone %s: %w", opts.URL, auth.err(err))
	}
	repo := newRepo(r, opts)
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
	err := r.fetch(ctx)
	if err == nil {
		r.heldMoved()
	}
	return err
}

// fetch is Fetch's work; the public method tells the app after it.
func (r *Repo) fetch(ctx context.Context) error {
	if r.opts.URL == "" {
		return nil // device-only: nothing to fetch from
	}
	drafts := r.opts.DraftPrefix + "/drafts/*"
	auth, err := r.opts.clientOptions(ctx)
	if err != nil {
		return err
	}
	err = r.r.FetchContext(ctx, &git.FetchOptions{
		ClientOptions: auth.opts,
		RemoteName:    remoteName,
		RefSpecs: []config.RefSpec{
			config.RefSpec(
				"+refs/heads/" + r.opts.Branch + ":refs/remotes/" + remoteName + "/" + r.opts.Branch,
			),
			config.RefSpec("+refs/heads/" + drafts + ":refs/remotes/" + remoteName + "/" + drafts),
		},
		Depth:  1,
		Tags:   plumbing.NoTags,
		Filter: filter(r.opts.BlobLimit),
		Prune:  true,
		Force:  true,
	})
	if err != nil && !errors.Is(err, git.NoErrAlreadyUpToDate) {
		return fmt.Errorf("gitsync: fetch: %w", auth.err(err))
	}
	return r.rebaseHeld()
}

func (r *Repo) tracking(branch string) (plumbing.Hash, error) {
	ref, err := r.r.Reference(r.trackingRef(branch), true)
	if errors.Is(err, plumbing.ErrReferenceNotFound) {
		return plumbing.ZeroHash, ErrNotFound
	}
	if err != nil {
		return plumbing.ZeroHash, err
	}
	return ref.Hash(), nil
}

// MainRev is the revision of the publish branch readers see: the held local
// tip when commits are held (Options.HoldMain), else the last fetched one.
func (r *Repo) MainRev() (string, error) {
	h, err := r.effectiveMain()
	return h.String(), err
}

// CommitToMain commits ch directly on the publish branch. If the branch moved
// since ch.Base, the change is replayed on the new tip unless one of its paths
// also changed there (ErrConflict).
func (r *Repo) CommitToMain(ctx context.Context, ch Change) (string, error) {
	rev, err := r.commitToMain(ctx, ch)
	if err == nil {
		r.heldMoved()
	}
	return rev, err
}

// commitToMain is CommitToMain's work; the public method tells the app after it.
func (r *Repo) commitToMain(ctx context.Context, ch Change) (string, error) {
	if ch.Base == "" {
		return "", errors.New("gitsync: CommitToMain needs Change.Base")
	}
	ch = r.scope(ch)
	blobs, err := r.writeBlobs(ch.Files)
	if err != nil {
		return "", err
	}
	if r.holding() {
		return r.holdOnMain(ch, blobs)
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

func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// full is a Root-relative path as a repository path.
func (r *Repo) full(p string) string {
	if r.opts.Root == "" {
		return p
	}
	return r.opts.Root + "/" + p
}

// local is a repository path as a Root-relative one; ok is false outside Root.
func (r *Repo) local(p string) (string, bool) {
	if r.opts.Root == "" {
		return p, true
	}
	return strings.CutPrefix(p, r.opts.Root+"/")
}

// scope turns a caller's Root-relative change into repository paths.
func (r *Repo) scope(ch Change) Change {
	if r.opts.Root == "" {
		return ch
	}
	files := make(map[string][]byte, len(ch.Files))
	for p, b := range ch.Files {
		files[r.full(p)] = b
	}
	touch := make([]string, len(ch.Touch))
	for i, p := range ch.Touch {
		touch[i] = r.full(p)
	}
	ch.Files, ch.Touch = files, touch
	return ch
}

// unscope reports a conflict's path relative to Root.
func (r *Repo) unscope(err error) error {
	var ce *ConflictError
	if r.opts.Root == "" || !errors.As(err, &ce) || ce.Path == "" {
		return err
	}
	if p, ok := r.local(ce.Path); ok {
		return &ConflictError{Kind: ce.Kind, Path: p, Msg: strings.Replace(ce.Msg, ce.Path, p, 1)}
	}
	return err
}
