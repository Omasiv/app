package api

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"strconv"

	"github.com/webxsid/pressroom/core/gitsync"
)

// FileChange is one file a draft changes, for the review before publishing.
type FileChange struct {
	Path string `json:"path"`
	Kind string `json:"kind"` // "added", "changed" or "deleted"
	// Size is the file's size in bytes after the change (for a file in Git
	// LFS, the real size its pointer records); 0 for a deleted file.
	Size int64 `json:"size"`
	LFS  bool  `json:"lfs"`
}

// DraftChanges is what publishing a draft would do.
type DraftChanges struct {
	// Behind: the publish branch changed a file the draft touches since the
	// draft began, so publishing is a path conflict until one version is chosen.
	Behind bool         `json:"behind"`
	Files  []FileChange `json:"files"` // sorted by path
	// Message is the commit message Publish uses when it is given none.
	Message string `json:"message"`
}

// defaultPublishMessage names the entry and how many other files the draft
// changes with it, like "Publish content/posts/a.md and 2 other files".
func defaultPublishMessage(entryPath string, files int) string {
	msg := "Publish " + entryPath
	switch {
	case files == 2:
		msg += " and 1 other file"
	case files > 2:
		msg += " and " + strconv.Itoa(files-1) + " other files"
	}
	return msg
}

// GetDraftChanges lists the files draft d changes against the publish branch
// and says whether it is behind it. No network: it reads the last synced state.
func (s *Service) GetDraftChanges(
	ctx context.Context,
	siteID string,
	d DraftRef,
) (DraftChanges, error) {
	out := DraftChanges{Files: []FileChange{}}
	err := s.withSiteRepo(
		siteID,
		"draft changes",
		func(repo *gitsync.Repo, _ string, site fs.FS) error {
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			var dv *draftView
			for i := range drafts {
				if drafts[i].info.Name == d.Name {
					dv = &drafts[i]
				}
			}
			if dv == nil {
				return &ConflictError{
					Kind: ConflictStale,
					Path: d.Entry.Path,
					Msg:  "draft " + d.Name + " was published or discarded elsewhere; reload it",
				}
			}
			if out.Behind, err = repo.DraftBehind(dv.info); err != nil {
				return err
			}
			for _, p := range dv.info.Touched {
				f := FileChange{Path: p, Kind: "changed"}
				_, statErr := fs.Stat(site, p)
				data, rerr := fs.ReadFile(dv.fs, p)
				switch {
				case errors.Is(rerr, fs.ErrNotExist):
					f.Kind = "deleted"
				case rerr != nil:
					// The blob is not stored here (a large file left out of the partial clone): size from the tree.
					if st, serr := fs.Stat(dv.fs, p); serr == nil {
						f.Size = st.Size()
					}
				default:
					f.Size = int64(len(data))
					if size, ok := lfsPointerSize(data); ok {
						f.Size, f.LFS = size, true
					}
				}
				if f.Kind != "deleted" && statErr != nil {
					f.Kind = "added"
				}
				out.Files = append(out.Files, f)
			}
			out.Message = defaultPublishMessage(d.Entry.Path, len(dv.info.Touched))
			return nil
		},
	)
	return out, err
}

// lfsPointerSize reads the size recorded in a Git LFS pointer file.
func lfsPointerSize(data []byte) (int64, bool) {
	if !bytes.HasPrefix(data, []byte("version https://git-lfs.github.com/spec/v1\n")) {
		return 0, false
	}
	for _, line := range bytes.Split(data, []byte("\n")) {
		if v, ok := bytes.CutPrefix(line, []byte("size ")); ok {
			if n, err := strconv.ParseInt(string(v), 10, 64); err == nil {
				return n, true
			}
		}
	}
	return 0, true
}
