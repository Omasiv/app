package api

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"net/url"
	"strings"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

// MediaFocalPoint is a normalized position measured from the top left.
type MediaFocalPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// MediaMetadata contains defaults for inserting and previewing an asset.
type MediaMetadata struct {
	Alt   *string          `json:"alt"`
	Focal *MediaFocalPoint `json:"focal"`
}

// MediaMetadataEdit replaces the defaults for an asset at the observed base.
type MediaMetadataEdit struct {
	ID       string        `json:"id"`
	Base     string        `json:"base"`
	Owner    string        `json:"owner,omitempty"`
	Metadata MediaMetadata `json:"metadata"`
}

type mediaSidecar struct {
	ID string `json:"id"`
	MediaMetadata
}

func mediaSidecarNames(id string) (file, draft string) {
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(id)))
	return ".pressroom/media/" + hash + ".json", "_media/" + hash
}

func metadataView(
	id, owner, mainRev string,
	site fs.FS,
	drafts []draftView,
) (view fs.FS, base string, draft string) {
	_, draft = mediaSidecarNames(id)
	if owner != "" {
		draft = owner
	}
	for _, d := range drafts {
		if d.info.Name == draft {
			return d.fs, d.info.Rev, draft
		}
	}
	return site, mainRev, draft
}

func loadMediaMetadata(item *MediaItem, owner, rev string, site fs.FS, drafts []draftView) {
	view, base, _ := metadataView(item.ID, owner, rev, site, drafts)
	item.MetadataBase = base
	item.MetadataOwner = owner
	file, _ := mediaSidecarNames(item.ID)
	if data, err := fs.ReadFile(view, file); err == nil {
		var stored mediaSidecar
		if json.Unmarshal(data, &stored) == nil && stored.ID == item.ID {
			item.Metadata = stored.MediaMetadata
		}
	}
}

// SaveMediaMetadata commits an asset's defaults to a local draft.
func (s *Service) SaveMediaMetadata(
	ctx context.Context,
	siteID string,
	edit MediaMetadataEdit,
) (DraftRef, error) {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return DraftRef{}, ErrNotFound
	}
	if p := edit.Metadata.Focal; p != nil &&
		(math.IsNaN(p.X) || math.IsNaN(p.Y) || p.X < 0 || p.X > 1 || p.Y < 0 || p.Y > 1) {
		return DraftRef{}, fmt.Errorf("media focal point coordinates must be between 0 and 1")
	}
	var out DraftRef
	err := s.withSiteRepo(
		siteID,
		"save media metadata",
		func(repo *gitsync.Repo, rev string, site fs.FS) error {
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			view, base, name := metadataView(edit.ID, edit.Owner, rev, site, drafts)
			file, standalone := mediaSidecarNames(edit.ID)
			if edit.Base != base || (edit.Owner != "" && base == rev) {
				return &ConflictError{
					Kind: ConflictStale,
					Path: file,
					Msg:  "media metadata changed since it was opened; reload it",
				}
			}
			switch {
			case strings.HasPrefix(edit.ID, "git:"):
				asset := strings.TrimPrefix(edit.ID, "git:")
				info, err := fs.Stat(view, asset)
				if err != nil || !info.Mode().IsRegular() {
					return ErrNotFound
				}
				if edit.Owner != "" {
					if _, err := fs.Stat(site, asset); !errors.Is(err, fs.ErrNotExist) {
						return ErrNotFound
					}
					ownsAsset := false
					for _, d := range drafts {
						if d.info.Name == edit.Owner && d.info.Rev == base {
							for _, touched := range d.info.Touched {
								ownsAsset = ownsAsset || touched == asset
							}
						}
					}
					if !ownsAsset {
						return ErrNotFound
					}
				}
			case strings.HasPrefix(edit.ID, "s3:") && edit.Owner == "":
				name, key, ok := strings.Cut(strings.TrimPrefix(edit.ID, "s3:"), ":")
				name, decodeErr := url.QueryUnescape(name)
				if !ok || decodeErr != nil {
					return ErrNotFound
				}
				config, err := schema.Load(site)
				if err != nil {
					return err
				}
				target, err := mediaTarget(config, name)
				if err != nil || target.Storage != schema.StorageS3 ||
					!matchesS3Prefix(target.S3.Prefix, key) {
					return ErrNotFound
				}
			default:
				return ErrNotFound
			}
			data, err := json.Marshal(mediaSidecar{ID: edit.ID, MediaMetadata: edit.Metadata})
			if err != nil {
				return err
			}
			change := gitsync.Change{
				Base:    base,
				Files:   map[string][]byte{file: append(data, '\n')},
				Message: "Update media metadata",
				Author:  author,
			}
			if base == rev && name == standalone {
				change.Base, change.From = "", rev
			}
			tip, err := repo.SaveDraft(ctx, name, change)
			if err != nil {
				if errors.Is(err, gitsync.ErrConflict) {
					return conflictErr(err, file)
				}
				return err
			}
			out = DraftRef{Name: name, Rev: tip, Entry: EntryRef{Path: file}}
			if edit.Owner != "" {
				for _, draft := range drafts {
					if draft.info.Name == edit.Owner {
						config, _ := schema.Load(site)
						out.Entry = summariseDraft(
							site,
							config.Collections,
							config.Files,
							draft,
						).Draft.Entry
						break
					}
				}
			}
			return nil
		},
	)
	return out, err
}
