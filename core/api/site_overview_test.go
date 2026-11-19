package api

import "testing"

func TestSiteOverviewLocal(t *testing.T) {
	s, site, _, _ := mediaSite(t, repoMediaYAML, nil)
	got, err := s.SiteOverview(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.DraftCount != 0 || got.Health != nil {
		t.Fatalf("overview = %+v", got)
	}
	report, err := s.CheckHealth(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	got, err = s.SiteOverview(site.ID)
	if err != nil || got.Health == nil || got.Health.Issues != len(report.Issues) {
		t.Fatalf("overview = %+v, %v", got, err)
	}
}
