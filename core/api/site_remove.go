package api

import (
	"fmt"
	"os"
)

// RemoveSite forgets a site on this device: its settings and its local
// clone. Nothing on the host changes: drafts stay on their branches, and
// adding the site again picks them up. A local site (ADR 0063) keeps the user's folder and
// branches, but its drafts live only in its own refs, which are deleted.
func (s *Service) RemoveSite(siteID string) error {
	s.mu.Lock()
	if _, ok := s.sites[siteID]; !ok {
		s.mu.Unlock()
		return ErrNotFound
	}
	sr := s.repos[siteID]
	s.mu.Unlock()
	s.StopPreview(siteID)
	if sr != nil {
		// Wait for anything running on the clone to finish.
		sr.mu.Lock()
		defer sr.mu.Unlock()
	}
	// A local site: only the app's own refs go, through the shell's git (its ref locking);
	// the user's folder and branches stay. A folder already gone has nothing to drop.
	if site, ok := s.localSiteOf(siteID); ok && site.Unavailable == "" {
		if _, err := os.Stat(site.RepoDir); err == nil {
			if err := s.dropLocalRefs(site); err != nil {
				return fmt.Errorf("api: remove site: %w", err)
			}
		}
	}

	s.mu.Lock()
	site, ok := s.sites[siteID]
	if !ok {
		s.mu.Unlock()
		return ErrNotFound
	}
	delete(s.sites, siteID)
	delete(s.repos, siteID)
	delete(s.previews, siteID)
	delete(s.syncErrs, siteID)
	if err := saveSites(s.dataDir, s.sites); err != nil {
		s.sites[siteID] = site // keep memory and disk in step
		if sr != nil {
			s.repos[siteID] = sr
		}
		s.mu.Unlock()
		return fmt.Errorf("api: remove site: %w", err)
	}
	if sr != nil {
		sr.removed = true // under sr.mu: callers already holding sr see it
	}
	s.mu.Unlock()
	// The clone holds no credentials (hard rule 6), so a folder left behind
	// by a failed delete is only disk space; AddSite never reuses an ID.
	_ = os.RemoveAll(s.previewDir(siteID))
	s.dropAllRequests(siteID)
	s.forgetSiteActivity(siteID)
	s.searchMu.Lock()
	delete(s.searchIndexes, siteID)
	s.searchMu.Unlock()
	s.overviewMu.Lock()
	_ = os.Remove(s.overviewCachePath(siteID))
	delete(s.deployApplied, siteID)
	s.overviewMu.Unlock()
	if err := os.RemoveAll(s.siteDir(siteID)); err != nil {
		return fmt.Errorf(
			"api: the site was removed, but its local copy could not be deleted: %w",
			err,
		)
	}
	return nil
}
