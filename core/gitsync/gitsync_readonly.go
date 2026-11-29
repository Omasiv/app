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

	// Same rule as mainTips: a tip is held only when both the local and the synced ref exist.
	// A lone local ref is an interrupted transition; recovering it would write, so read the
	// fetched tip instead.
	rev := plumbing.ZeroHash
	held := false
	for i, suffix := range []string{mainLocalSuffix, mainSyncedSuffix} {
		ref, err := gr.Reference(r.ownRef(suffix), true)
		if errors.Is(err, plumbing.ErrReferenceNotFound) {
			held = false
			break
		}
		if err != nil {
			return nil, err
		}
		if i == 0 {
			rev = ref.Hash()
		}
		held = true
	}
	if !held {
		var err error
		if rev, err = r.tracking(branch); err != nil {
			return nil, err
		}
	}
	return r.readFile(rev.String(), path)
}
