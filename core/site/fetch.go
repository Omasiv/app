package site

import (
	"context"

	"github.com/Omasiv/app/core/repo"
	"github.com/go-git/go-git/v5/plumbing"
)

// Fetch makes the named files of rev readable. A blob-free clone has the trees but not the files, so a file
// that a caller reads must be fetched first. A file the revision does not have is skipped.
func (s *Site) Fetch(ctx context.Context, rev plumbing.Hash, paths ...string) error {
	for _, p := range paths {
		if _, err := s.r.FetchFile(ctx, rev.String(), p); err != nil && repo.CodeOf(err) != repo.CodeNotFound {
			return err
		}
	}
	return nil
}
