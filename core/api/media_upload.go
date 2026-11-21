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

// MediaFileUpload is an asset added from the Media library without an entry.
type MediaFileUpload struct {
	Attachment bool   `json:"attachment,omitempty"`
	Name       string `json:"name"` // the original file name
	Data       []byte `json:"data"` // base64 over JSON
	// Media names the target; "" = the default.
	Media string `json:"media,omitempty"`
	// Folder is a subfolder of the target's folder ("" = the folder itself); repository storage only.
	Folder string `json:"folder,omitempty"`
}

// UploadMedia adds an asset from the Media library to the publish branch
// or directly to object storage.
func (s *Service) UploadMedia(
	ctx context.Context,
	siteID string,
	m MediaFileUpload,
) (MediaRef, error) {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return MediaRef{}, ErrNotFound
	}
	folder := strings.Trim(strings.TrimSpace(m.Folder), "/")
	if folder != "" && (!fs.ValidPath(folder) || strings.Contains(folder, `\`)) {
		return MediaRef{}, fmt.Errorf(
			"the folder %q must be a path inside the media folder, like 2026/travel",
			m.Folder,
		)
	}
	var out MediaRef
	err := s.withSiteRepo(
		siteID,
		"upload media",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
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
			img, err := processUpload(m.Name, m.Data, maxWidth, m.Attachment)
			if err != nil {
				return err
			}
			out.Width, out.Height = img.Width, img.Height
			if cfg.Inferred {
				out.Warnings = append(
					out.Warnings,
					fmt.Sprintf(
						"no media folder is configured; the file went to %s, guessed from the site's folders",
						cfg.Input,
					),
				)
			}
			if cfg.Storage == schema.StorageS3 {
				return s.uploadS3(ctx, siteID, cfg, m.Name, img, &out)
			}
			dir := path.Join(cfg.Input, folder)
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
			if lfsTracked(repo, mainRev, site, s.siteRoot(siteID), imgPath) {
				return ErrLFS
			}
			if _, err := repo.CommitToMain(ctx, gitsync.Change{
				Base: mainRev, Files: map[string][]byte{imgPath: img.Data}, Message: "Add media " + imgPath, Author: author,
			}); err != nil {
				if errors.Is(err, gitsync.ErrConflict) {
					return conflictErr(err, imgPath)
				}
				return authErr(err)
			}
			out.URL = strings.TrimSuffix(cfg.Output, "/") + "/" + path.Join(folder, file)
			out.Path = imgPath
			return nil
		},
	)
	s.noteMediaTime(siteID, out.Path, err)
	return out, err
}

// repoMediaFor is the repository media target whose folder holds p.
func repoMediaFor(sch schema.Schema, p string) (schema.Media, bool) {
	for _, m := range sch.Media {
		if m.Storage == schema.StorageRepo && m.Input != "" &&
			strings.HasPrefix(p, strings.TrimSuffix(m.Input, "/")+"/") {
			return m, true
		}
	}
	return schema.Media{}, false
}

// checkMediaPath is p as a clean path inside a repository media folder.
func checkMediaPath(sch schema.Schema, p string) (schema.Media, string, error) {
	p = strings.TrimPrefix(path.Clean("/"+strings.TrimSpace(p)), "/")
	if p == "" || !fs.ValidPath(p) {
		return schema.Media{}, "", fmt.Errorf("%q is not a path in the site", p)
	}
	m, ok := repoMediaFor(sch, p)
	if !ok {
		return schema.Media{}, "", fmt.Errorf(
			"%s is not in a repository media folder, so the app will not change it",
			p,
		)
	}
	return m, p, nil
}

// DeleteMedia removes files from the site's repository media folders with one
// commit on the publish branch. Entries that still use them are not changed:
// the caller shows what refers to a file before asking. Object storage is not
// deleted from here.
func (s *Service) DeleteMedia(ctx context.Context, siteID string, paths []string) error {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return ErrNotFound
	}
	if len(paths) == 0 {
		return nil
	}
	return s.withSiteRepo(
		siteID,
		"remove media",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			sch, err := schema.Load(site)
			if err != nil {
				return err
			}
			files := map[string][]byte{}
			for _, p := range paths {
				_, clean, err := checkMediaPath(sch, p)
				if err != nil {
					return err
				}
				if _, err := fs.Stat(site, clean); err != nil {
					return fmt.Errorf("%s: %w", clean, ErrNotFound)
				}
				files[clean] = nil
			}
			msg := "Remove image"
			if len(files) > 1 {
				msg = fmt.Sprintf("Remove %d images", len(files))
			} else {
				for p := range files {
					msg += " " + p
				}
			}
			if _, err := repo.CommitToMain(ctx, gitsync.Change{Base: mainRev, Files: files, Message: msg, Author: author}); err != nil {
				if errors.Is(err, gitsync.ErrConflict) {
					return conflictErr(err, paths[0])
				}
				return authErr(err)
			}
			return nil
		},
	)
}

// MediaReplace is new bytes for a file already in a media folder.
type MediaReplace struct {
	Path string `json:"path"`
	Data []byte `json:"data"` // base64 over JSON
}

// ReplaceMedia overwrites a repository media file in place, keeping its path so
// every link to it still works. The new file is processed like an upload and
// must be the same kind of image as the old one (a PNG cannot take a .jpg's place).
func (s *Service) ReplaceMedia(
	ctx context.Context,
	siteID string,
	m MediaReplace,
) (MediaRef, error) {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return MediaRef{}, ErrNotFound
	}
	var out MediaRef
	err := s.withSiteRepo(
		siteID,
		"replace media",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			sch, err := schema.Load(site)
			if err != nil {
				return err
			}
			cfg, p, err := checkMediaPath(sch, m.Path)
			if err != nil {
				return err
			}
			old, err := fs.ReadFile(site, p)
			if err != nil {
				return fmt.Errorf("%s: %w", p, ErrNotFound)
			}
			maxWidth := cfg.MaxWidth
			if maxWidth == 0 {
				maxWidth = schema.DefaultMaxWidth
			}
			img, err := media.Process(m.Data, media.Options{MaxWidth: maxWidth})
			if err != nil {
				return err
			}
			if media.MIMEOf(old) != "" && media.MIMEOf(old) != img.MIME {
				return fmt.Errorf(
					"the new file is %s but %s is %s: keep the same type so links keep working",
					img.MIME,
					path.Base(p),
					media.MIMEOf(old),
				)
			}
			if lfsTracked(repo, mainRev, site, s.siteRoot(siteID), p) {
				return ErrLFS
			}
			if _, err := repo.CommitToMain(ctx, gitsync.Change{Base: mainRev, Files: map[string][]byte{p: img.Data}, Message: "Replace image " + p, Author: author}); err != nil {
				if errors.Is(err, gitsync.ErrConflict) {
					return conflictErr(err, p)
				}
				return authErr(err)
			}
			out = MediaRef{
				URL: strings.TrimSuffix(
					cfg.Output,
					"/",
				) + "/" + strings.TrimPrefix(
					p,
					strings.TrimSuffix(cfg.Input, "/")+"/",
				),
				Path:   p,
				Width:  img.Width,
				Height: img.Height,
			}
			return nil
		},
	)
	s.noteMediaTime(siteID, out.Path, err)
	return out, err
}

func processUpload(name string, data []byte, maxWidth int, attachment bool) (media.Result, error) {
	if attachment {
		return media.Attachment(name, data)
	}
	return media.Process(data, media.Options{MaxWidth: maxWidth})
}
