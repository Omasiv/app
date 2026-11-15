package api

import (
	"fmt"
	"io/fs"

	"github.com/webxsid/pressroom/core/schema"
)

// GetSchema returns the site's schema at the last synced revision of its
// publish branch: from the site's config file if it has one, else inferred.
// It reads the local clone only; call Sync first for the remote's latest.
// A config file that is invalid is an error naming the file; use
// ProposeSchema to get an inferred schema instead.
func (s *Service) GetSchema(siteID string) (Schema, error) {
	var out Schema
	err := s.withSiteFS(siteID, func(site fs.FS) (err error) {
		out, err = schema.Load(site)
		return err
	})
	if err != nil {
		return Schema{}, wrapSite("get schema", siteID, err)
	}
	return out, nil
}

// ProposeSchema infers a schema from the site's files, ignoring any config
// file, so a proposal can be shown next to a broken or foreign config.
func (s *Service) ProposeSchema(siteID string) (Schema, error) {
	var out Schema
	err := s.withSiteFS(siteID, func(site fs.FS) (err error) {
		out, err = schema.Infer(site)
		return err
	})
	if err != nil {
		return Schema{}, wrapSite("propose schema", siteID, err)
	}
	return out, nil
}

// withSiteFS runs fn with a read-only view of the site's publish branch at
// its last synced revision, holding the site's lock so no git write runs
// under the reader.
func (s *Service) withSiteFS(siteID string, fn func(site fs.FS) error) error {
	sr, err := s.openRepo(siteID)
	if err != nil {
		return err
	}
	sr.mu.Lock()
	defer sr.mu.Unlock()
	rev, err := sr.repo.MainRev()
	if err != nil {
		return err
	}
	site, err := sr.repo.FS(rev)
	if err != nil {
		return err
	}
	return fn(site)
}

// wrapSite adds what was being done, except to ErrNotFound for an unknown
// site, which callers compare against directly.
func wrapSite(doing, siteID string, err error) error {
	if err == ErrNotFound {
		return err
	}
	return fmt.Errorf("api: %s %s: %w", doing, siteID, err)
}
