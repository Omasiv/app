package api

import (
	"context"
	"fmt"
	"io/fs"
	"strings"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/media"
	"github.com/webxsid/pressroom/core/schema"
)

// DeleteStorageMedia removes objects from a media target that uses object
// storage. Only keys inside the target's configured prefix are accepted, so a
// bucket shared with other things can't lose files the site doesn't own.
// Entries that still use the objects are not changed (as with DeleteMedia);
// the caller shows what refers to them first. Deleting is permanent: unlike
// the repository, a bucket has no history to restore from.
func (s *Service) DeleteStorageMedia(
	ctx context.Context,
	siteID, target string,
	keys []string,
) error {
	if _, ok := s.siteAuthor(siteID); !ok {
		return ErrNotFound
	}
	if len(keys) == 0 {
		return nil
	}
	return s.withSiteRepo(
		siteID,
		"remove stored media",
		func(_ *gitsync.Repo, _ string, site fs.FS) error {
			sch, err := schema.Load(site)
			if err != nil {
				return err
			}
			cfg, err := mediaTarget(sch, target)
			if err != nil {
				return err
			}
			if cfg.Storage != schema.StorageS3 {
				return fmt.Errorf("media %q is not object storage; use DeleteMedia", cfg.Name)
			}
			for _, k := range keys {
				if strings.Contains(k, "..") || !matchesS3Prefix(cfg.S3.Prefix, k) {
					return fmt.Errorf("%q is outside the folder media %q uses", k, cfg.Name)
				}
			}
			x, secret, err := s.storageFor(siteID, cfg, &MediaRef{})
			if err != nil {
				return err
			}
			client := media.S3{
				Endpoint: x.Endpoint, Bucket: cfg.S3.Bucket, Region: x.Region, PublicURL: cfg.S3.PublicURL,
				AccessKey: secret.AccessKey, Secret: secret.Secret, Client: s.httpc, Now: s.now,
			}
			for _, k := range keys {
				if err := client.Delete(ctx, k); err != nil {
					return offlineErr(err)
				}
			}
			return nil
		},
	)
}
