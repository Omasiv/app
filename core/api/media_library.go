package api

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

// MediaQuery filters and pages the site inventory.
type MediaQuery struct {
	BucketWideTargets []string `json:"bucketWideTargets,omitempty"`
	DisabledS3Targets []string `json:"disabledS3Targets,omitempty"`
	Target            string   `json:"target,omitempty"`
	Kind              string   `json:"kind,omitempty"`
	Cursor            string   `json:"cursor,omitempty"`
	Limit             int      `json:"limit,omitempty"`
}

// MediaPage contains a page of site assets.
type MediaPage struct {
	TargetStatuses  []MediaTargetStatus `json:"targetStatuses"`
	UsageIncomplete bool                `json:"usageIncomplete"`
	Items           []MediaItem         `json:"items"`
	NextCursor      string              `json:"nextCursor,omitempty"`
}

// MediaItem describes an asset without loading its payload.
type MediaItem struct {
	Metadata      MediaMetadata  `json:"metadata"`
	MetadataBase  string         `json:"metadataBase"`
	MetadataOwner string         `json:"metadataOwner,omitempty"`
	Source        string         `json:"source"`
	Key           string         `json:"key,omitempty"`
	URL           string         `json:"url,omitempty"`
	Exists        bool           `json:"exists"`
	Usage         []MediaUsage   `json:"usage"`
	ID            string         `json:"id"`
	Path          string         `json:"path"`
	Targets       []string       `json:"targets"`
	Kind          string         `json:"kind"`
	Size          *int64         `json:"size"`
	LFS           string         `json:"lfs,omitempty"`
	Versions      []MediaVersion `json:"versions"`
	// Modified is when the file last changed: the storage's own time for object
	// storage, and for repository files the time this device last uploaded,
	// replaced or edited it. Nil when unknown (shallow clones keep no history).
	Modified *time.Time `json:"modified,omitempty"`
}

// MediaVersion identifies a published or draft copy of an asset.
type MediaVersion struct {
	Deleted       bool           `json:"deleted,omitempty"`
	Metadata      *MediaMetadata `json:"metadata,omitempty"`
	MetadataBase  string         `json:"metadataBase,omitempty"`
	MetadataOwner string         `json:"metadataOwner,omitempty"`
	Rev           string         `json:"rev"`
	Draft         string         `json:"draft,omitempty"`
}

// ListMedia lists assets found in the site's local Git trees.
func (s *Service) ListMedia(
	ctx context.Context,
	siteID string,
	query MediaQuery,
) (MediaPage, error) {
	items := make(map[string]*MediaItem)
	var incomplete bool
	var config schema.Schema
	err := s.withSiteRepo(
		siteID,
		"list media",
		func(repo *gitsync.Repo, rev string, site fs.FS) error {
			var err error
			config, err = schema.Load(site)
			if err != nil {
				return err
			}
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			root := s.siteRoot(siteID)
			add := func(view fs.FS, version MediaVersion, target, name string) {
				id := "git:" + name
				item := items[id]
				if item == nil {
					tracked := lfsTracked(repo, version.Rev, view, root, name)
					size, lfs := localAssetSize(view, name, tracked)
					item = &MediaItem{
						ID:     id,
						Path:   name,
						Source: "repo",
						Exists: true,
						Kind:   mediaKind(name),
						Size:   size,
						LFS:    lfs,
						Usage:  []MediaUsage{},
					}
					items[id] = item
				}
				if target != "" && !slices.Contains(item.Targets, target) {
					item.Targets = append(item.Targets, target)
				}
				if target != "" && item.URL == "" {
					for _, cfg := range config.Media {
						if cfg.Name == target {
							ref := url.URL{
								Path: strings.TrimSuffix(
									cfg.Output,
									"/",
								) + "/" + strings.TrimPrefix(
									name,
									cfg.Input+"/",
								),
							}
							item.URL = ref.EscapedPath()
							break
						}
					}
				}
				if !slices.Contains(item.Versions, version) {
					item.Versions = append(item.Versions, version)
				}
			}
			for _, target := range config.Media {
				if target.Storage != schema.StorageRepo {
					continue
				}
				if _, err := fs.Stat(site, target.Input); !errors.Is(err, fs.ErrNotExist) {
					err := fs.WalkDir(
						site,
						target.Input,
						func(name string, entry fs.DirEntry, err error) error {
							if err != nil {
								return err
							}
							if err := ctx.Err(); err != nil {
								return err
							}
							if entry.Type().IsRegular() {
								add(site, MediaVersion{Rev: rev}, target.Name, name)
							}
							return nil
						},
					)
					if err != nil {
						return err
					}
				}
				for _, draft := range drafts {
					for _, name := range draft.info.Touched {
						if err := ctx.Err(); err != nil {
							return err
						}
						if !strings.HasPrefix(name, target.Input+"/") {
							continue
						}
						info, err := fs.Stat(draft.fs, name)
						if err == nil && info.Mode().IsRegular() {
							add(
								draft.fs,
								MediaVersion{Rev: draft.info.Rev, Draft: draft.info.Name},
								target.Name,
								name,
							)
						}
					}
				}
			}
			incomplete, err = scanMediaUsage(ctx, config, site, rev, drafts, items, add)
			if err != nil {
				return err
			}
			for _, item := range items {
				if item.Source != "repo" {
					continue
				}
				for _, draft := range drafts {
					if !slices.Contains(draft.info.Touched, item.Path) {
						continue
					}
					if _, err := fs.Stat(draft.fs, item.Path); errors.Is(err, fs.ErrNotExist) {
						item.Versions = append(
							item.Versions,
							MediaVersion{
								Rev:     draft.info.Rev,
								Draft:   draft.info.Name,
								Deleted: true,
							},
						)
					}
				}
				published := len(item.Versions) > 0 && item.Versions[0].Draft == ""
				for i := range item.Versions {
					version := &item.Versions[i]
					if version.Deleted {
						continue
					}
					owner := ""
					if !published {
						owner = version.Draft
					}
					loadMediaMetadata(item, owner, rev, site, drafts)
					metadata := item.Metadata
					version.Metadata, version.MetadataBase, version.MetadataOwner = &metadata, item.MetadataBase, owner
					item.Metadata = MediaMetadata{}
				}
				primary := item.Versions[0]
				item.Metadata, item.MetadataBase, item.MetadataOwner = *primary.Metadata, primary.MetadataBase, primary.MetadataOwner
			}
			return nil
		},
	)
	if err != nil {
		return MediaPage{}, err
	}

	times := s.mediaTimesFor(siteID)
	for _, item := range items {
		if t, ok := times[item.Path]; ok && item.Source == "repo" {
			item.Modified = &t
		}
	}
	statuses, err := s.listS3Media(ctx, siteID, config.Media, query, items)
	if err != nil {
		return MediaPage{}, err
	}
	rows := make([]MediaItem, 0, len(items))
	for _, item := range items {
		if (query.Target == "" || slices.Contains(item.Targets, query.Target)) &&
			(query.Kind == "" || item.Kind == query.Kind) {
			rows = append(rows, *item)
		}
	}
	slices.SortFunc(rows, func(a, b MediaItem) int { return strings.Compare(a.ID, b.ID) })
	cursorScope, err := json.Marshal([]string{siteID, query.Target, query.Kind})
	if err != nil {
		return MediaPage{}, err
	}
	cursorPrefix := string(cursorScope) + "\n"
	if query.Cursor != "" {
		id, err := base64.RawURLEncoding.DecodeString(query.Cursor)
		after, scoped := strings.CutPrefix(string(id), cursorPrefix)
		position, found := slices.BinarySearchFunc(
			rows,
			after,
			func(item MediaItem, id string) int {
				return strings.Compare(item.ID, id)
			},
		)
		if err != nil || !scoped || !found {
			return MediaPage{}, fmt.Errorf("invalid media cursor, start again from the first page")
		}
		rows = rows[position+1:]
	}
	limit := query.Limit
	if limit <= 0 {
		limit = 50
	}
	limit = min(limit, 100)
	page := MediaPage{Items: rows, UsageIncomplete: incomplete, TargetStatuses: statuses}
	if len(rows) > limit {
		page.Items = rows[:limit]
		page.NextCursor = base64.RawURLEncoding.EncodeToString(
			[]byte(cursorPrefix + rows[limit-1].ID),
		)
	}
	if slices.ContainsFunc(page.Items, func(item MediaItem) bool { return item.Source == "s3" }) {
		err := s.withSiteRepo(
			siteID,
			"read media metadata",
			func(repo *gitsync.Repo, rev string, site fs.FS) error {
				drafts, err := draftViews(repo)
				if err != nil {
					return err
				}
				for i := range page.Items {
					if page.Items[i].Source == "s3" {
						loadMediaMetadata(&page.Items[i], "", rev, site, drafts)
					}
				}
				return nil
			},
		)
		if err != nil {
			return MediaPage{}, err
		}
	}

	return page, nil
}

func localAssetSize(view fs.FS, name string, tracked bool) (*int64, string) {
	status := ""
	if tracked {
		status = "tracked"
	}
	info, err := fs.Stat(view, name)
	if err != nil {
		return nil, status
	}
	if size := info.Size(); size > 1024 {
		return &size, status
	}
	file, err := view.Open(name)
	if err != nil {
		return nil, status
	}
	defer file.Close()
	info, err = file.Stat()
	if err != nil {
		return nil, status
	}
	size := info.Size()
	if size <= 1024 {
		data, err := io.ReadAll(io.LimitReader(file, 1024))
		if err == nil {
			if objectSize, ok := pointerSize(string(data)); ok {
				return &objectSize, "pointer"
			}
		}
	}
	return &size, status
}

func pointerSize(text string) (int64, bool) {
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	if len(lines) != 3 || lines[0] != "version https://git-lfs.github.com/spec/v1" {
		return 0, false
	}
	oid, ok := strings.CutPrefix(lines[1], "oid sha256:")
	if !ok || len(oid) != 64 {
		return 0, false
	}
	if _, err := hex.DecodeString(oid); err != nil {
		return 0, false
	}
	raw, ok := strings.CutPrefix(lines[2], "size ")
	size, err := strconv.ParseInt(raw, 10, 64)
	return size, ok && err == nil && size >= 0
}

func mediaKind(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".jpg", ".jpeg", ".png", ".gif", ".svg", ".webp", ".avif", ".ico", ".bmp", ".tiff":
		return "image"
	case ".mp4", ".webm", ".mov", ".m4v", ".ogv", ".mkv", ".avi":
		return "video"
	default:
		return "file"
	}
}
