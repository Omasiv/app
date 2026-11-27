package gitsync

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sort"

	git "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/config"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/object"
)

// A device-only repository (Options.URL == "") has no remote. It keeps its
// publish branch where a clone keeps the remote-tracking one, so every read
// and write works unchanged: a "push" only moves that ref, and Fetch does
// nothing. AttachRemote later gives it an origin and sends its history there.

// localHold keeps the device-only history safe while AttachRemote works on the tracking ref.
func localHold(branch string) string {
	return "device-only/" + branch
}

// Init creates a device-only repository in dir whose branch holds one commit with files.
func Init(dir string, opts Options, files map[string][]byte, msg string, a Author) (*Repo, error) {
	if opts.URL != "" {
		return nil, errors.New(
			"gitsync: Init makes a repository without a remote; Options.URL must be empty",
		)
	}
	if err := opts.validate(); err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, errors.New("gitsync: Init needs at least one file: a branch needs a commit")
	}
	g, err := git.PlainInit(dir, true)
	if err != nil {
		return nil, fmt.Errorf("gitsync: init %s: %w", dir, err)
	}
	r := newRepo(g, opts)
	blobs, err := r.writeBlobs(files)
	if err != nil {
		return nil, err
	}
	tree, err := r.editTree(plumbing.ZeroHash, blobs)
	if err != nil {
		return nil, err
	}
	sig := object.Signature{Name: a.Name, Email: a.Email, When: a.When}
	c := &object.Commit{Author: sig, Committer: sig, Message: msg, TreeHash: tree}
	o := g.Storer.NewEncodedObject()
	if err := c.Encode(o); err != nil {
		return nil, err
	}
	h, err := g.Storer.SetEncodedObject(o)
	if err != nil {
		return nil, err
	}
	if err := g.Storer.SetReference(plumbing.NewHashReference(r.trackingRef(opts.Branch), h)); err != nil {
		return nil, fmt.Errorf("gitsync: init %s: %w", dir, err)
	}
	return r, nil
}

// pushLocal is a push with no remote: check the lease, then move the refs.
func (r *Repo) pushLocal(refs []pushRef) error {
	for _, p := range refs {
		name := r.trackingRef(p.branch)
		cur, err := r.r.Storer.Reference(name)
		switch {
		case errors.Is(err, plumbing.ErrReferenceNotFound):
			if !p.old.IsZero() {
				return fmt.Errorf("gitsync: %s moved: %w", p.branch, ErrConflict)
			}
		case err != nil:
			return err
		case cur.Hash() != p.old:
			return fmt.Errorf("gitsync: %s moved: %w", p.branch, ErrConflict)
		}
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

// ErrRemoteNotEmpty: the remote already has the files this device-only repository holds, with other content.
var ErrRemoteNotEmpty = errors.New(
	"gitsync: the remote already holds different content at the same paths",
)

// AttachRemote gives a device-only repository an origin and sends its files there.
//
// An empty remote (or one without the publish branch) receives the history as it is. A remote
// whose publish branch exists gets one commit on its tip that adds this device's files, built
// from trees (no merge); if the remote already has one of those paths with other content nothing
// is sent and the error is ErrRemoteNotEmpty. On any failure the repository stays device-only.
//
// branch is the remote's publish branch; "" keeps the repository's own. If it differs the history
// moves to it (a host whose default branch is not the one the repository started on).
func (r *Repo) AttachRemote(
	ctx context.Context,
	url string,
	branch string,
	creds CredentialsFunc,
	msg string,
	a Author,
) (err error) {
	if r.opts.URL != "" {
		return errors.New("gitsync: already has a remote")
	}
	if url == "" {
		return errors.New("gitsync: a remote URL is required")
	}
	oldName := r.trackingRef(r.opts.Branch)
	ref, err := r.r.Storer.Reference(oldName)
	if err != nil {
		return fmt.Errorf("gitsync: attach: %w", ErrNotFound)
	}
	local := ref.Hash()
	if branch == "" {
		branch = r.opts.Branch
	}
	trackName := r.trackingRef(branch)
	info, err := ListRemote(ctx, url, creds)
	if err != nil {
		return err
	}
	have := sort.SearchStrings(info.Branches, branch) < len(info.Branches) &&
		info.Branches[sort.SearchStrings(info.Branches, branch)] == branch

	// Keep the device-only tip under a name nothing prunes, and work as a clone would.
	if err := r.r.Storer.SetReference(plumbing.NewHashReference(r.ownRef(localHold(branch)), local)); err != nil {
		return err
	}
	prev := r.opts
	restore := func() {
		r.opts = prev
		_ = r.r.DeleteRemote(remoteName)
		_ = r.r.Storer.RemoveReference(trackName)
		_ = r.r.Storer.SetReference(plumbing.NewHashReference(oldName, local))
		_ = r.r.Storer.RemoveReference(r.ownRef(localHold(branch)))
	}
	defer func() {
		if err != nil {
			restore()
		}
	}()
	if _, err := r.r.CreateRemote(&config.RemoteConfig{Name: remoteName, URLs: []string{url}}); err != nil {
		return fmt.Errorf("gitsync: attach: %w", err)
	}
	r.opts.URL, r.opts.Credentials, r.opts.Branch = url, creds, branch

	if err := r.r.Storer.RemoveReference(oldName); err != nil {
		return err
	}
	if !have {
		if err := r.push(ctx, []pushRef{{branch, plumbing.ZeroHash, local}}); err != nil {
			return err
		}
		return r.r.Storer.RemoveReference(r.ownRef(localHold(branch)))
	}

	if err := r.Fetch(ctx); err != nil {
		return err
	}
	remote, err := r.tracking(branch)
	if err != nil {
		return err
	}
	blobs, err := r.treeFiles(local)
	if err != nil {
		return err
	}
	rc, err := r.r.CommitObject(remote)
	if err != nil {
		return err
	}
	rt, err := rc.Tree()
	if err != nil {
		return err
	}
	for p, h := range blobs {
		if e, err := rt.FindEntry(p); err == nil && e.Hash != h {
			return fmt.Errorf("%w: %s", ErrRemoteNotEmpty, p)
		}
	}
	c, err := r.commitOn(remote, blobs, msg, a)
	if err != nil {
		return err
	}
	if err := r.push(ctx, []pushRef{{branch, remote, c}}); err != nil {
		return err
	}
	return r.r.Storer.RemoveReference(r.ownRef(localHold(branch)))
}

// treeFiles lists every file of a commit's tree with its blob.
func (r *Repo) treeFiles(commit plumbing.Hash) (map[string]plumbing.Hash, error) {
	c, err := r.r.CommitObject(commit)
	if err != nil {
		return nil, err
	}
	t, err := c.Tree()
	if err != nil {
		return nil, err
	}
	out := map[string]plumbing.Hash{}
	w := object.NewTreeWalker(
		t,
		true,
		nil,
	) // entries only: no blob is opened, so a partial clone's missing ones are fine
	defer w.Close()
	for {
		name, e, err := w.Next()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		if e.Mode.IsFile() {
			out[name] = e.Hash
		}
	}
}

// HasRemote reports whether the repository has an origin to sync with.
func (r *Repo) HasRemote() bool { return r.opts.URL != "" }

// DetachRemote unlinks the repository from its origin and makes it device-only again, keeping every
// file and the history it has. Files the partial clone left on the server are downloaded first, so
// nothing becomes unreadable; if that fails (offline) the repository is left as it was.
func (r *Repo) DetachRemote(ctx context.Context) error {
	if r.opts.URL == "" {
		return errors.New("gitsync: no remote to unlink")
	}
	tip, err := r.effectiveMain()
	if err != nil {
		return err
	}
	files, err := r.treeFiles(tip)
	if err != nil {
		return err
	}
	for p, h := range files {
		if _, err := r.r.Storer.EncodedObject(plumbing.BlobObject, h); err == nil {
			continue
		}
		if err := r.fetchObject(ctx, h); err != nil {
			return fmt.Errorf("gitsync: download %s before unlinking: %w", p, err)
		}
	}
	if err := r.r.DeleteRemote(remoteName); err != nil {
		return fmt.Errorf("gitsync: unlink: %w", err)
	}
	// A held Library tip is device work that has not reached the remote. Make it
	// the device-only branch before clearing the held refs, so future local
	// writes build on every pending file.
	if err := r.setRef(r.trackingRef(r.opts.Branch), tip); err != nil {
		return fmt.Errorf("gitsync: unlink: retain local tip: %w", err)
	}
	if err := r.forgetHeld(); err != nil {
		return fmt.Errorf("gitsync: unlink: clear held refs: %w", err)
	}
	r.opts.URL, r.opts.Credentials = "", nil
	return nil
}
