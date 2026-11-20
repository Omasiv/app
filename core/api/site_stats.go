package api

// SiteStats combines a site with the locally available overview.
type SiteStats struct {
	Site        SiteSummary   `json:"site"`
	Overview    *SiteOverview `json:"overview"`
	Unavailable string        `json:"unavailable,omitempty"`
}

// SiteStatsPage contains sites even when an individual clone is unavailable.
type SiteStatsPage struct {
	Sites []SiteStats `json:"sites"`
}

// ListSitesWithStats returns local counts for registered sites.
func (s *Service) ListSitesWithStats() (SiteStatsPage, error) {
	sites, err := s.ListSites()
	if err != nil {
		return SiteStatsPage{}, err
	}
	out := SiteStatsPage{Sites: []SiteStats{}}
	for _, site := range sites {
		row := SiteStats{Site: site}
		overview, err := s.SiteOverview(site.ID)
		if err != nil {
			row.Unavailable = "site status unavailable"
		} else {
			row.Overview = &overview
		}
		out.Sites = append(out.Sites, row)
	}
	return out, nil
}
