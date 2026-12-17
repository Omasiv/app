package bridge

import (
	"testing"

	"github.com/Omasiv/app/core/wire"
)

func TestSiteOverviewReportsDraftsAndIssues(t *testing.T) {
	dir := mediaSite(t)
	var o wire.SiteOverview
	mustValue(t, SiteOverview(dir, "main", "omasiv", "", ""), &o)
	if o.Rev == "" || o.CheckedAt == "" {
		t.Fatalf("overview has no revision or check time: %+v", o)
	}
	if o.Issues == nil || o.Conflicts == nil {
		t.Fatal("lists must not be null")
	}
}
