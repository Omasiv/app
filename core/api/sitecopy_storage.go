package api

import (
	"fmt"
	"path"
	"strings"

	"github.com/webxsid/pressroom/core/media"
	"github.com/webxsid/pressroom/core/schema"
)

// siteCopyS3 resolves a configured media target using existing bindings without
// settling or writing them. Preparation and review must remain read-only.
func (s *Service) siteCopyS3(siteID string, cfg schema.Media) (media.S3, error) {
	if cfg.Storage != schema.StorageS3 || cfg.S3 == nil {
		return media.S3{}, fmt.Errorf("media target is not object storage")
	}
	s.mu.Lock()
	site, ok := s.sites[siteID]
	if !ok {
		s.mu.Unlock()
		return media.S3{}, ErrNotFound
	}
	var identity StorageIdentity
	var found bool
	if id := site.StorageBindings[cfg.Name]; id != "" {
		identity, found = s.storage[id]
	} else {
		var fit []StorageIdentity
		for _, x := range s.storage {
			if cfg.S3.Endpoint != "" && sameEndpoint(cfg.S3.Endpoint, x.Endpoint) {
				fit = append(fit, x)
			}
		}
		if cfg.S3.Endpoint == "" && len(s.storage) == 1 {
			for _, x := range s.storage {
				fit = append(fit, x)
			}
		}
		if len(fit) == 1 {
			identity, found = fit[0], true
		}
	}
	s.mu.Unlock()
	if !found {
		return media.S3{}, fmt.Errorf("media %q: %w", cfg.Name, ErrStorageNotBound)
	}
	if err := endpointsAgree(cfg, identity); err != nil {
		return media.S3{}, err
	}
	keys, ok := s.storageKeys(identity.ID)
	if !ok {
		return media.S3{}, fmt.Errorf("storage %q has no keys on this device", identity.Label)
	}
	return media.S3{
		Endpoint:  identity.Endpoint,
		Bucket:    cfg.S3.Bucket,
		Region:    identity.Region,
		PublicURL: cfg.S3.PublicURL,
		AccessKey: keys.AccessKey,
		Secret:    keys.Secret,
		Client:    s.httpc,
		Now:       s.now,
	}, nil
}

func mediaConfig(schemaValue schema.Schema, name string) (schema.Media, bool) {
	for _, m := range schemaValue.Media {
		if m.Name == name {
			return m, true
		}
	}
	return schema.Media{}, false
}

func siteCopyMediaFilename(asset SiteCopyAsset) string {
	name := asset.SourcePath
	if name == "" {
		name = asset.ObjectKey
	}
	name = strings.TrimSuffix(name, "/")
	name = path.Base(name)
	if name == "" || name == "." {
		return "asset"
	}
	return name
}
