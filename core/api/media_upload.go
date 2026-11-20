package api

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/media"
	"github.com/webxsid/pressroom/core/schema"
)

// MediaFileUpload is an image added from the Media library, which belongs to
// no entry.
type MediaFileUpload struct {
	Name string `json:"name"` // the original file name
	Data []byte `json:"data"` // base64 over JSON
	// Media names the target; "" = the default.
	Media string `json:"media,omitempty"`
	// Folder is a subfolder of the target's folder ("" = the folder itself); repository storage only.
	Folder string `json:"folder,omitempty"`
}

// UploadMedia adds an image to the site from the Media library. Repository
// storage is resized, stripped of metadata and committed straight to the
// publish branch (there is no entry whose draft could carry it); object
// storage is uploaded at once, as with AddMedia.
func (s *Service) UploadMedia(ctx context.Context, siteID string, m MediaFileUpload) (MediaRef, error) {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return MediaRef{}, ErrNotFound
	}
	folder := strings.Trim(strings.TrimSpace(m.Folder), "/")
	if folder != "" && (!fs.ValidPath(folder) || strings.Contains(folder, `\`)) {
		return MediaRef{}, fmt.Errorf("the folder %q must be a path inside the media folder, like 2026/travel", m.Folder)
	}
	var out MediaRef
	err := s.withSiteRepo(siteID, "upload image", func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
		sch, err := schema.Load(site)
		if err != nil {
			return err
		}
		cfg, err := mediaTarget(sch, m.Media)
		if err != nil {
			return err
		}
		s.settleBindings(siteID, sch)
		maxWidth := cfg.MaxWidth
		if maxWidth == 0 {
			maxWidth = schema.DefaultMaxWidth
		}
		img, err := media.Process(m.Data, media.Options{MaxWidth: maxWidth})
		if err != nil {
			return err
		}
		out.Width, out.Height = img.Width, img.Height
		if cfg.Inferred {
			out.Warnings = append(out.Warnings, fmt.Sprintf("no media folder is configured; the image went to %s, guessed from the site's folders", cfg.Input))
		}
		if cfg.Storage == schema.StorageS3 {
			return s.uploadS3(ctx, siteID, cfg, m.Name, img, &out)
		}
		dir := path.Join(cfg.Input, folder)
		if lfsTracked(repo, mainRev, site, s.siteRoot(siteID), path.Join(dir, "x"+img.Ext)) {
			return ErrLFS
		}
		drafts, err := draftViews(repo)
		if err != nil {
			return err
		}
		file := media.FileName(m.Name, img.Ext, func(n string) bool {
			target := path.Join(dir, n)
			if _, err := fs.Stat(site, target); err == nil {
				return true
			}
			for _, d := range drafts {
				if _, err := fs.Stat(d.fs, target); err == nil {
					return true
				}
			}
			return false
		})
		imgPath := path.Join(dir, file)
		if _, err := repo.CommitToMain(ctx, gitsync.Change{
			Base: mainRev, Files: map[string][]byte{imgPath: img.Data}, Message: "Add image " + imgPath, Author: author,
		}); err != nil {
			if errors.Is(err, gitsync.ErrConflict) {
				return conflictErr(err, imgPath)
			}
			return authErr(err)
		}
		out.URL = strings.TrimSuffix(cfg.Output, "/") + "/" + path.Join(folder, file)
		out.Path = imgPath
		return nil
	})
	return out, err
}
