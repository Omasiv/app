package api

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"

	"github.com/webxsid/pressroom/core/gitsync"
)

// LibrarySyncState describes pending local writes and whole-file conflicts.
type LibrarySyncState struct {
	Pending   int                   `json:"pending"`
	Conflicts []LibraryFileConflict `json:"conflicts"`
	Revision  string                `json:"revision"`
}

// LibraryFileConflict includes both full-text versions for comparison/export.
type LibraryFileConflict struct {
	Path          string `json:"path"`
	Local         string `json:"local"`
	Remote        string `json:"remote"`
	LocalDeleted  bool   `json:"localDeleted"`
	RemoteDeleted bool   `json:"remoteDeleted"`
}

// LibraryFileChoice selects the complete local or remote version of a path.
type LibraryFileChoice struct {
	Path   string `json:"path"`
	Choice string `json:"choice"`
}

// GetLibrarySyncState returns held Library work and path-level conflicts.
func (s *Service) GetLibrarySyncState() (LibrarySyncState, error) {
	var state LibrarySyncState
	err := s.withLibrary(func(lib *library) error {
		local, err := lib.repo.MainRev()
		if err != nil {
			return err
		}
		remote := ""
		if lib.cfg.RepoURL != "" {
			remote, err = lib.repo.RemoteMainRev()
			if err != nil {
				return err
			}
		}
		h := sha256.Sum256([]byte(local + "\x00" + remote))
		state.Revision = hex.EncodeToString(h[:])
		held, err := lib.repo.HeldMain()
		if err != nil {
			return err
		}
		state.Pending = len(held)
		items, err := lib.repo.MainConflictFiles()
		if err != nil {
			return err
		}
		state.Conflicts = make([]LibraryFileConflict, 0, len(items))
		for _, item := range items {
			state.Conflicts = append(
				state.Conflicts,
				LibraryFileConflict{
					Path:          item.Path,
					Local:         string(item.Local),
					Remote:        string(item.Remote),
					LocalDeleted:  item.LocalDeleted,
					RemoteDeleted: item.RemoteDeleted,
				},
			)
		}
		sort.Slice(
			state.Conflicts,
			func(i, j int) bool { return state.Conflicts[i].Path < state.Conflicts[j].Path },
		)
		return nil
	})
	return state, err
}

// ResolveLibraryFiles applies explicit whole-file choices if the local and
// fetched remote tips still match the revision shown to the user.
func (s *Service) ResolveLibraryFiles(
	expectedRevision string,
	choices []LibraryFileChoice,
) (LibrarySyncState, error) {
	err := s.withLibrary(func(lib *library) error {
		local, err := lib.repo.MainRev()
		if err != nil {
			return err
		}
		remote := ""
		if lib.cfg.RepoURL != "" {
			remote, err = lib.repo.RemoteMainRev()
			if err != nil {
				return err
			}
		}
		h := sha256.Sum256([]byte(local + "\x00" + remote))
		if expectedRevision != hex.EncodeToString(h[:]) {
			return fmt.Errorf("api: Library conflict view is stale: %w", gitsync.ErrConflict)
		}
		selected := make(map[string]string, len(choices))
		for _, choice := range choices {
			if choice.Path == "" || (choice.Choice != "local" && choice.Choice != "remote") {
				return fmt.Errorf("api: invalid Library file choice for %q", choice.Path)
			}
			if _, exists := selected[choice.Path]; exists {
				return fmt.Errorf("api: duplicate Library file choice for %q", choice.Path)
			}
			selected[choice.Path] = choice.Choice
		}
		if err := lib.repo.ResolveMainFiles(local, remote, selected); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return LibrarySyncState{}, err
	}
	return s.GetLibrarySyncState()
}
