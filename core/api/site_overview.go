package api

import (
	"io/fs"
	"time"

	"github.com/omasiv/app/core/gitsync"
)

// HealthSnapshot describes the last successful local health scan.
type HealthSnapshot struct {
	Rev       string    `json:"rev"`
	CheckedAt time.Time `json:"checkedAt"`
	Issues    int       `json:"issues"`
	Truncated bool      `json:"truncated"`
	Skipped   int       `json:"skipped"`
}

// SiteOverview describes locally available site status.
type SiteOverview struct {
	Rev           string          `json:"rev"`
	DraftCount    int             `json:"draftCount"`
	ConflictCount int             `json:"conflictCount"`
	Health        *HealthSnapshot `json:"health"`
	Deploy        *DeploySnapshot `json:"deploy"`
}

// SiteOverview returns site status without contacting the host.
func (s *Service) SiteOverview(siteID string) (SiteOverview, error) {
	var out SiteOverview
	err := s.withSiteRepo(
		siteID,
		"site overview",
		func(repo *gitsync.Repo, rev string, site fs.FS) error {
			// The list is read once, and only the counts are needed: no summaries.
			infos, err := repo.ListDrafts()
			if err != nil {
				return err
			}
			drafts, err := draftViewsOf(repo, infos)
			if err != nil {
				return err
			}
			out.Rev, out.DraftCount = rev, len(drafts)
			behind, err := repo.DraftsBehind(infos)
			if err != nil {
				return err
			}
			for i, draft := range infos {
				if behind[i] || draft.Blocked != "" {
					out.ConflictCount++
				}
			}
			s.overviewMu.Lock()
			defer s.overviewMu.Unlock()
			cached, err := s.readOverviewCache(siteID)
			if err != nil {
				return err
			}
			out.Health, out.Deploy = cached.Health, cached.Deploy

			return nil
		},
	)
	return out, err
}
