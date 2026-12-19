package repo

import (
	"errors"
	"fmt"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
)

// Init makes an empty bare repository at dir with no remote: a repository that lives on the device only until a remote is
// added (AddRemote). It is a repository with no history yet; Commit and SetRef give it some.
func Init(dir string, opts Options) (*Repo, error) {
	r, err := git.PlainInit(dir, true)
	if err != nil {
		return nil, newErr(CodeInvalid, fmt.Errorf("init %s: %w", dir, err))
	}
	return &Repo{git: r, dir: dir, opts: opts}, nil
}

// OpenLocal opens a repository made by Init or Clone, with or without a remote. Unlike Open it does not require
// a remote; URL is "" when there is none. It does not touch the network.
func OpenLocal(dir string, opts Options) (*Repo, error) {
	r, err := git.PlainOpen(dir)
	if err != nil {
		return nil, newErr(CodeNotFound, err)
	}
	out := &Repo{git: r, dir: dir, opts: opts}
	if rem, err := r.Remote(remoteName); err == nil {
		out.url = rem.Config().URLs[0]
	}
	return out, nil
}

// HasRemote reports whether the repository has an origin remote.
func (r *Repo) HasRemote() bool { return r.url != "" }

// AddRemote gives a device-only repository its origin remote. It is refused when there is one already; it moves no ref
// and makes no network call (Push does that).
func (r *Repo) AddRemote(url string) error {
	if r.url != "" {
		return newErr(CodeInvalid, errors.New("the repository already has a remote"))
	}
	if _, err := r.git.CreateRemote(&config.RemoteConfig{Name: remoteName, URLs: []string{url}}); err != nil {
		return newErr(CodeInvalid, fmt.Errorf("add %s remote: %w", remoteName, err))
	}
	r.url = url
	return nil
}

// RemoveRemote takes the origin remote away and forgets its remote-tracking refs. Local branches are kept, so the
// repository is device-only again.
func (r *Repo) RemoveRemote() error {
	if r.url == "" {
		return newErr(CodeNotFound, errors.New("the repository has no remote"))
	}
	if err := r.git.DeleteRemote(remoteName); err != nil {
		return newErr(CodeNotFound, fmt.Errorf("remove %s remote: %w", remoteName, err))
	}
	tracking, err := r.Refs("refs/remotes/" + remoteName + "/")
	if err != nil {
		return err
	}
	for name := range tracking {
		if err := r.DeleteRef(name); err != nil {
			return err
		}
	}
	r.url = ""
	return nil
}

// Dir is the repository's folder on disk.
func (r *Repo) Dir() string { return r.dir }
