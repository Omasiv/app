// Package repo is the git layer of omasiv (ADR 0005): git terms only. It clones and fetches a
// site repository as a bare partial clone (ADR 0003, 0004), reads any revision from the object
// database, builds commits from file changes without a worktree, and pushes with per-ref
// expected values (ADR 0007). It knows nothing about drafts, publish or conflicts; those live in
// the product layer above.
package repo

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"

	git "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/config"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/client"
	"github.com/go-git/go-git/v6/plumbing/object"
	"github.com/go-git/go-git/v6/plumbing/protocol/packp"
	"github.com/go-git/go-git/v6/plumbing/transport"
	xhttp "github.com/go-git/go-git/v6/plumbing/transport/http"
)

const remoteName = "origin"

// Credential is a username and password for HTTP basic auth, as hosts use for tokens.
type Credential struct{ Username, Password string }

// CredentialsFunc returns the credential for one network operation. It is called once per
// operation and never cached, so a refreshed token takes effect at once (pressroom ADR 0009).
type CredentialsFunc func(ctx context.Context) (Credential, error)

// Options configures a clone or an open. The zero value is valid for a public repository.
type Options struct {
	// Credentials, if set, is called for each network operation. The credential is sent only to
	// the origin of the repository URL.
	Credentials CredentialsFunc
	// Events receives progress and started or finished events for clone, fetch, object fetch and
	// push (ADR 0010). nil = none.
	Events EventSink
}

// run executes one network operation, bracketed by started and finished (or failed) events. The
// progress text the server sends in the meantime becomes events too.
// The error is returned as f returned it; the caller classifies it.
func (o Options) run(op string, f func(progress io.Writer) error) error {
	emit(o.Events, Event{Operation: op, Phase: "started"})
	err := f(newProgressWriter(o.Events, op))
	if err != nil && !errors.Is(err, git.NoErrAlreadyUpToDate) {
		emit(o.Events, Event{Operation: op, Phase: "failed"})
		return err
	}
	emit(o.Events, Event{Operation: op, Phase: "finished"})
	return err
}

// Repo is a bare, partial clone of a site repository with full history and no worktree.
type Repo struct {
	git  *git.Repository
	dir  string
	url  string
	opts Options
}

// Open opens a clone made by Clone. It does not touch the network.
func Open(dir string, opts Options) (*Repo, error) {
	r, err := git.PlainOpen(dir)
	if err != nil {
		return nil, newErr(CodeNotFound, err)
	}
	rem, err := r.Remote(remoteName)
	if err != nil {
		return nil, newErr(CodeInvalid, fmt.Errorf("no %s remote: %w", remoteName, err))
	}
	return &Repo{git: r, dir: dir, url: rem.Config().URLs[0], opts: opts}, nil
}

// Clone makes a bare partial clone of url into dir: every branch, full commit history, blobs
// left out (filter=blob:none). Blobs are fetched with FetchFile. There is no worktree.
func Clone(ctx context.Context, url, dir string, opts Options) (*Repo, error) {
	a, err := opts.access(ctx)
	if err != nil {
		return nil, err
	}
	var r *git.Repository
	err = opts.run("clone", func(progress io.Writer) error {
		var cerr error
		r, cerr = git.PlainCloneContext(ctx, dir, &git.CloneOptions{
			URL:           url,
			RemoteName:    remoteName,
			Bare:          true,
			Filter:        packp.FilterBlobNone(),
			Tags:          git.NoTags,
			ClientOptions: a.opts,
			Progress:      progress,
		})
		return cerr
	})
	if err != nil {
		return nil, a.classify(err, url)
	}
	return &Repo{git: r, dir: dir, url: url, opts: opts}, nil
}

// access is the client option and the secrets to scrub, for one operation.
type access struct {
	opts    []client.Option
	secrets []string
}

// access asks the credentials func for one operation.
func (o Options) access(ctx context.Context) (access, error) {
	if o.Credentials == nil {
		return access{}, nil
	}
	c, err := o.Credentials(ctx)
	if err != nil {
		return access{}, newErr(CodeAuth, fmt.Errorf("credentials: %w", err))
	}
	if c == (Credential{}) {
		return access{}, nil
	}
	a := access{opts: []client.Option{
		client.WithHTTPAuth(&xhttp.BasicAuth{Username: c.Username, Password: c.Password}),
	}}
	if c.Password != "" {
		a.secrets = []string{
			c.Password,
			base64.StdEncoding.EncodeToString([]byte(c.Username + ":" + c.Password)),
		}
	}
	return a, nil
}

// classify turns a go-git error into a *Error. A credential is removed from the message, because
// go-git can quote the server's response, and a server may echo the request it received.
func (a access) classify(err error, url string) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, git.NoErrAlreadyUpToDate):
		return nil
	case errors.Is(err, transport.ErrAuthenticationRequired),
		errors.Is(err, transport.ErrAuthorizationFailed):
		return a.scrub(newErr(CodeAuth, err))
	case errors.Is(err, transport.ErrRepositoryNotFound):
		return a.scrub(newErr(CodeRepoNotFound, err))
	}
	return a.scrub(newErr(CodeNetwork, err))
}

func (a access) scrub(e *Error) *Error {
	if e.Err == nil {
		return e
	}
	msg := e.Err.Error()
	clean := msg
	for _, s := range a.secrets {
		clean = strings.ReplaceAll(clean, s, "[removed]")
	}
	if clean != msg {
		e.Err = errors.New(clean)
	}
	return e
}

// Fetch updates the remote-tracking branches (refs/remotes/origin/*) from the server. It does
// not move any local branch.
func (r *Repo) Fetch(ctx context.Context) error {
	a, err := r.opts.access(ctx)
	if err != nil {
		return err
	}
	err = r.opts.run("fetch", func(progress io.Writer) error {
		return r.git.FetchContext(ctx, &git.FetchOptions{
			RemoteName: remoteName,
			// Prune: the tracking namespace is ours, so a branch the server deleted goes too.
			RefSpecs:      []config.RefSpec{config.RefSpec("+refs/heads/*:refs/remotes/origin/*")},
			Tags:          git.NoTags,
			Force:         true,
			Prune:         true,
			ClientOptions: a.opts,
			Progress:      progress,
		})
	})
	if err != nil && !errors.Is(err, git.NoErrAlreadyUpToDate) {
		return a.classify(err, r.url)
	}
	return nil
}

// resolve turns a revision (a full hash, a ref name or a revision expression) into a commit.
func (r *Repo) resolve(rev string) (*object.Commit, error) {
	if rev == "" {
		return nil, newErr(CodeInvalid, errors.New("empty revision"))
	}
	h, err := r.git.ResolveRevision(plumbing.Revision(rev))
	if err != nil {
		return nil, &Error{Code: CodeNotFound, Err: fmt.Errorf("revision %s: %w", rev, err)}
	}
	c, err := r.git.CommitObject(*h)
	if err != nil {
		return nil, &Error{Code: CodeNotFound, Err: fmt.Errorf("revision %s: %w", rev, err)}
	}
	return c, nil
}
