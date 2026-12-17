package site

import "github.com/Omasiv/app/core/repo"

// History lists, newest first, the publish-branch commits that changed path (see repo.FileHistory). limit (> 0)
// caps the list; more says whether there are further changes past it.
func (s *Site) History(path string, limit int) ([]repo.FileRevision, bool, error) {
	h, _, err := s.Published()
	if err != nil {
		return nil, false, err
	}
	return s.r.FileHistory(h.String(), path, limit)
}
