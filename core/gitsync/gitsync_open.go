package gitsync

import (
	"errors"
	"fmt"

	git "github.com/go-git/go-git/v6"
)

// Open reattaches to a clone that Clone made earlier in dir. It does not touch
// the network; call Fetch afterwards to catch up with the remote.
// It returns ErrNotFound if dir holds no repository.
func Open(dir string, opts Options) (*Repo, error) {
	if err := opts.validate(); err != nil {
		return nil, err
	}

	r, err := git.PlainOpen(dir)
	if errors.Is(err, git.ErrRepositoryNotExists) {
		return nil, fmt.Errorf("gitsync: open %s: %w", dir, ErrNotFound)
	}

	if err != nil {
		return nil, fmt.Errorf("gitsync: open %s: %w", dir, err)
	}

	repo := newRepo(r, opts)
	if err := repo.RecoverTransitions(); err != nil {
		return nil, err
	}
	if repo.opts.URL == "" { // device-only or recovered detach
		return repo, nil
	}

	remote, err := r.Remote(remoteName)
	if err != nil {
		return nil, fmt.Errorf("gitsync: origin remote: %w", err)
	}

	conf := remote.Config()

	if len(conf.URLs) == 0 || conf.URLs[0] != opts.URL {
		return nil, fmt.Errorf("gitsync: open %s: %w", dir, ErrRemoteMismatch)
	}

	return repo, nil
}
