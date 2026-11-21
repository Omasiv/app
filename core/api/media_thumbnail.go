package api

import (
	"context"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/media"
	"github.com/webxsid/pressroom/core/schema"
)

// PDFThumbnail renders the first page of an asset using the shell's renderer.
// An empty target selects a repository path. Otherwise name is a storage key.
func (s *Service) PDFThumbnail(
	ctx context.Context,
	siteID, target, name, revision string,
) (MediaData, error) {
	if s.renderPDF == nil || !fs.ValidPath(name) || strings.Contains(name, `\`) ||
		!strings.EqualFold(path.Ext(name), ".pdf") {
		return MediaData{}, ErrNotFound
	}
	var data []byte
	var storage schema.Media
	err := s.withSiteRepo(
		siteID,
		"read PDF preview",
		func(repo *gitsync.Repo, main string, site fs.FS) error {
			var err error
			if target != "" {
				sch, err := schema.Load(site)
				if err != nil {
					return err
				}
				storage, err = mediaTarget(sch, target)
				return err
			}
			if revision == "" {
				revision = main
			}
			if revision != main {
				drafts, err := draftViews(repo)
				if err != nil {
					return err
				}
				found := false
				for _, draft := range drafts {
					if draft.info.Rev == revision {
						found = true
						break
					}
				}
				if !found {
					return ErrNotFound
				}
			}
			data, err = repo.FetchFile(ctx, revision, name)
			return err
		},
	)
	if err != nil {
		return MediaData{}, err
	}
	if target != "" {
		data, err = s.readStoragePreview(ctx, siteID, storage, name)
		if err != nil {
			return MediaData{}, err
		}
	}
	if _, err := media.Attachment(name, data); err != nil {
		return MediaData{}, err
	}
	png, err := s.renderPDF(ctx, data)
	if err != nil {
		return MediaData{}, fmt.Errorf("render PDF thumbnail: %w", err)
	}
	return MediaData{MIME: "image/png", Data: png}, nil
}

func (s *Service) readStoragePreview(
	ctx context.Context,
	siteID string,
	cfg schema.Media,
	key string,
) ([]byte, error) {
	if cfg.Storage != schema.StorageS3 || cfg.S3 == nil || !matchesS3Prefix(cfg.S3.Prefix, key) {
		return nil, ErrNotFound
	}
	id, bound := s.boundStorage(siteID, cfg.Name)
	if !bound {
		return nil, ErrStorageNotBound
	}
	s.mu.Lock()
	identity := s.storage[id]
	s.mu.Unlock()
	if err := endpointsAgree(cfg, identity); err != nil {
		return nil, err
	}
	keys, ok := s.storageKeys(id)
	if !ok {
		return nil, ErrStorageNotBound
	}
	client := media.S3{
		Endpoint:  identity.Endpoint,
		Bucket:    cfg.S3.Bucket,
		Region:    identity.Region,
		AccessKey: keys.AccessKey,
		Secret:    keys.Secret,
		Client:    s.httpc,
		Now:       s.now,
	}
	return client.ReadPreview(ctx, key)
}
