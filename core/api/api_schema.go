package api

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

// GetSchema returns the site's schema at the last synced revision of its
// publish branch: from the site's config file if it has one, else inferred.
// It reads the local clone only; call Sync first for the remote's latest.
// A config file that is invalid is an error naming the file; use
// ProposeSchema to get an inferred schema instead.
func (s *Service) GetSchema(siteID string) (Schema, error) {
	var out Schema
	err := s.withSiteFS(siteID, "get schema", func(site fs.FS) (err error) {
		out, err = schema.Load(site)
		return err
	})
	if err != nil {
		return Schema{}, err
	}
	return out, nil
}

// ProposeSchema infers a schema from the site's files, ignoring any config
// file, so a proposal can be shown next to a broken or foreign config.
func (s *Service) ProposeSchema(siteID string) (Schema, error) {
	var out Schema
	err := s.withSiteFS(siteID, "propose schema", func(site fs.FS) (err error) {
		out, err = schema.Infer(site)
		return err
	})
	if err != nil {
		return Schema{}, err
	}
	return out, nil
}

// withSiteFS runs fn with a read-only view of the site's publish branch at
// its last synced revision, holding the site's lock so no git write runs
// under the reader. An unknown site is ErrNotFound, returned as it is; every
// later failure is wrapped with what was being done.
func (s *Service) withSiteFS(siteID, doing string, fn func(site fs.FS) error) error {
	return s.withSiteRepo(
		siteID,
		doing,
		func(_ *gitsync.Repo, _ string, site fs.FS) error { return fn(site) },
	)
}

// withSiteRepo is withSiteFS that also hands fn the clone and the revision
// of the view, for reading drafts. fn runs under the site's lock.
func (s *Service) withSiteRepo(
	siteID, doing string,
	fn func(repo *gitsync.Repo, mainRev string, site fs.FS) error,
) error {
	sr, err := s.openRepo(siteID)
	if err != nil {
		return err
	}
	s.mu.Lock()
	branch := s.sites[siteID].Branch
	s.mu.Unlock()

	sr.mu.Lock()
	defer sr.mu.Unlock()
	if sr.removed {
		return ErrNotFound
	}
	rev, err := sr.repo.MainRev()
	if errors.Is(err, gitsync.ErrNotFound) {
		err = fmt.Errorf(
			"publish branch %q has not been fetched; sync the site first: %w",
			branch,
			err,
		)
	}
	var site fs.FS
	if err == nil {
		site, err = sr.repo.FS(rev)
	}
	if err == nil {
		err = fn(sr.repo, rev, site)
	}
	if errors.Is(err, gitsync.ErrBlobNotLocal) {
		// The clone leaves out files of blobLimit bytes or more.
		err = fmt.Errorf(
			"%w (the file is too large: %d KiB or more, so it is not kept on this device)",
			err,
			blobLimit>>10,
		)
	}
	if err != nil {
		return fmt.Errorf("api: %s %s: %w", doing, siteID, err)
	}
	return nil
}
