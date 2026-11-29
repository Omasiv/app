package gitsync

import (
	"errors"
	"fmt"

	git "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
)

// ReadFileAtMain reads path from the publish branch of the clone in dir without changing
// anything: it does not fetch, does not finish an interrupted transition and writes no refs
// or objects, so another process may call it while the app owns the clone. It reads the held
// local tip when there is one (the app commits subscription edits there), else the fetched
// tip. It returns ErrNotFound if dir holds no repository, the branch or the file.
func ReadFileAtMain(dir, branch, path string) ([]byte, error) {
	opts := Options{Branch: branch}
	gr, err := git.PlainOpen(dir)
	if errors.Is(err, git.ErrRepositoryNotExists) {
		return nil, fmt.Errorf("gitsync: open %s: %w", dir, ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("gitsync: open %s: %w", dir, err)
	}
	r := newRepo(gr, opts)

	rev := plumbing.ZeroHash
	ref, err := gr.Reference(r.ownRef(mainLocalSuffix), true)
	switch {
	case err == nil:
		rev = ref.Hash()
	case errors.Is(err, plumbing.ErrReferenceNotFound):
		if rev, err = r.tracking(branch); err != nil {
			return nil, err
		}
	default:
		return nil, err
	}
	return r.readFile(rev.String(), path)
}
