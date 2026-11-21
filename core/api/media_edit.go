package api

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/media"
	"github.com/webxsid/pressroom/core/schema"
)

// ImageEdit identifies an image in a repository or a named object storage target.
type ImageEdit struct {
	// Target and Key identify an object in a configured storage target.
	Target string `json:"target,omitempty"`
	Key    string `json:"key,omitempty"`
	// Original requests the source bytes for the editor canvas.
	Original bool `json:"original,omitempty"`
	// Path is the image's repository path.
	Path string     `json:"path"`
	Edit media.Edit `json:"edit"`
}

// ImagePreview is what an edit would produce, for showing before saving.
type ImagePreview struct {
	MIME         string `json:"mime"`
	Ext          string `json:"ext"`  // ".webp", ".jpg" and so on, for naming the result
	Data         []byte `json:"data"` // base64 over JSON
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	Size         int    `json:"size"`         // bytes of the result
	OriginalSize int    `json:"originalSize"` // bytes of the file being edited
}

func (s *Service) editSource(
	siteID string,
	p string,
	fn func(repo *gitsync.Repo, mainRev string, site fs.FS, cfgPath string, data []byte) error,
) error {
	return s.withSiteRepo(
		siteID,
		"edit image",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			sch, err := schema.Load(site)
			if err != nil {
				return err
			}
			_, clean, err := checkMediaPath(sch, p)
			if err != nil {
				return err
			}
			data, err := fs.ReadFile(site, clean)
			if err != nil {
				return fmt.Errorf("%s: %w", clean, ErrNotFound)
			}
			return fn(repo, mainRev, site, clean, data)
		},
	)
}

// PreviewImageEdit applies an edit in memory and returns the result, with its
// size next to the original's. Nothing is saved.
func (s *Service) PreviewImageEdit(
	ctx context.Context,
	siteID string,
	e ImageEdit,
) (ImagePreview, error) {
	if e.Target != "" {
		_, data, err := s.storageImageSource(ctx, siteID, e)
		if err != nil {
			return ImagePreview{}, err
		}
		if e.Original {
			return ImagePreview{
				MIME:         media.MIMEOf(data),
				Data:         data,
				Size:         len(data),
				OriginalSize: len(data),
			}, nil
		}
		return applyImagePreview(data, e.Edit)
	}
	var out ImagePreview
	err := s.editSource(
		siteID,
		e.Path,
		func(_ *gitsync.Repo, _ string, _ fs.FS, _ string, data []byte) error {
			var err error
			out, err = applyImagePreview(data, e.Edit)
			return err
		},
	)
	return out, err
}

// PreviewImageData applies an edit to an image that is not stored yet (a file about to be uploaded) and
// returns the result. Nothing is saved and no site is involved; the UI uploads the result like any file.
func (s *Service) PreviewImageData(
	_ context.Context,
	data []byte,
	edit media.Edit,
) (ImagePreview, error) {
	return applyImagePreview(data, edit)
}

// SaveImageEdit applies an edit and saves the result next to the original,
// which is kept: the new file gets the original's name with the new extension,
// or "-edited" added when the extension is the same, and a number if that
// name is taken. It goes straight to the publish branch, like an upload.
func (s *Service) SaveImageEdit(ctx context.Context, siteID string, e ImageEdit) (MediaRef, error) {
	if e.Target != "" {
		cfg, data, err := s.storageImageSource(ctx, siteID, e)
		if err != nil {
			return MediaRef{}, err
		}
		result, err := media.Apply(data, e.Edit)
		if err != nil {
			return MediaRef{}, err
		}
		name := strings.TrimSuffix(path.Base(e.Key), path.Ext(e.Key)) + "-edited"
		out := MediaRef{Width: result.Width, Height: result.Height}
		err = s.uploadS3(ctx, siteID, cfg, name, result, &out)
		return out, err
	}
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return MediaRef{}, ErrNotFound
	}
	var out MediaRef
	err := s.editSource(
		siteID,
		e.Path,
		func(repo *gitsync.Repo, mainRev string, site fs.FS, clean string, data []byte) error {
			sch, err := schema.Load(site)
			if err != nil {
				return err
			}
			cfg, _, err := checkMediaPath(sch, clean)
			if err != nil {
				return err
			}
			r, err := media.Apply(data, e.Edit)
			if err != nil {
				return err
			}
			dir := path.Dir(clean)
			stem := strings.TrimSuffix(path.Base(clean), path.Ext(clean))
			if strings.EqualFold(path.Ext(clean), r.Ext) ||
				(r.Ext == ".jpg" && strings.EqualFold(path.Ext(clean), ".jpeg")) {
				stem += "-edited"
			}
			if lfsTracked(repo, mainRev, site, s.siteRoot(siteID), path.Join(dir, "x"+r.Ext)) {
				return ErrLFS
			}
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			file := media.FileName(stem, r.Ext, func(n string) bool {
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
			saved := path.Join(dir, file)
			if _, err := repo.CommitToMain(ctx, gitsync.Change{
				Base: mainRev, Files: map[string][]byte{saved: r.Data}, Message: "Edit image " + clean + " as " + saved, Author: author,
			}); err != nil {
				if errors.Is(err, gitsync.ErrConflict) {
					return conflictErr(err, saved)
				}
				return authErr(err)
			}
			out = MediaRef{
				URL: strings.TrimSuffix(
					cfg.Output,
					"/",
				) + "/" + strings.TrimPrefix(
					saved,
					strings.TrimSuffix(cfg.Input, "/")+"/",
				),
				Path:   saved,
				Width:  r.Width,
				Height: r.Height,
			}
			return nil
		},
	)
	s.noteMediaTime(siteID, out.Path, err)
	return out, err
}

func applyImagePreview(data []byte, edit media.Edit) (ImagePreview, error) {
	result, err := media.Apply(data, edit)
	if err != nil {
		return ImagePreview{}, err
	}
	return ImagePreview{
		MIME:         result.MIME,
		Ext:          result.Ext,
		Data:         result.Data,
		Width:        result.Width,
		Height:       result.Height,
		Size:         len(result.Data),
		OriginalSize: len(data),
	}, nil
}

func (s *Service) storageImageSource(
	ctx context.Context,
	siteID string,
	edit ImageEdit,
) (schema.Media, []byte, error) {
	if !fs.ValidPath(edit.Key) || strings.Contains(edit.Key, `\`) {
		return schema.Media{}, nil, ErrNotFound
	}
	var cfg schema.Media
	err := s.withSiteRepo(
		siteID,
		"find object storage image",
		func(_ *gitsync.Repo, _ string, site fs.FS) error {
			sch, err := schema.Load(site)
			if err != nil {
				return err
			}
			cfg, err = mediaTarget(sch, edit.Target)
			return err
		},
	)
	if err != nil {
		return cfg, nil, err
	}
	data, err := s.readStoragePreview(ctx, siteID, cfg, edit.Key)
	if err != nil {
		return cfg, nil, err
	}
	if !slices.Contains([]string{"jpeg", "png", "webp", "avif"}, media.Sniff(data)) {
		return cfg, nil, fmt.Errorf("choose a JPEG, PNG, WebP, or AVIF image")
	}
	return cfg, data, nil
}
