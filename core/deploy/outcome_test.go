package deploy

import (
	"testing"
	"time"
)

func TestOutcome(t *testing.T) {
	since := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	build := func(id, commit, stage, status string, minutes int) Build {
		return Build{ID: id, Branch: "main", CommitHash: commit, Stage: stage, Status: status, Created: since.Add(time.Duration(minutes) * time.Minute)}
	}
	preview := build("p", "x", StageBuild, StatusFailure, 9)
	preview.Branch = "preview"
	before := build("before", "old", StageBuild, StatusFailure, -5)
	for name, c := range map[string]struct {
		builds     []Build
		id, status string
	}{
		"no builds":                {nil, "", StatusNone},
		"only an earlier one":      {[]Build{before}, "", StatusNone},
		"a preview":                {[]Build{preview, before}, "", StatusNone},
		"it runs":                  {[]Build{build("1", "mine", StageBuild, StatusActive, 1), before}, "1", StatusActive},
		"a step of it is done":     {[]Build{build("1", "mine", StageBuild, StatusSuccess, 1)}, "1", StatusActive},
		"it is live":               {[]Build{preview, build("1", "mine", StageDeploy, StatusSuccess, 1)}, "1", StatusSuccess},
		"the host's clock is late": {[]Build{build("1", "mine", StageBuild, StatusFailure, -1), before}, "1", StatusFailure},
		"a newer one runs":         {[]Build{build("2", "links", StageQueue, StatusActive, 2), build("1", "mine", StageDeploy, StatusSuccess, 1)}, "2", StatusActive},
		"canceled for a newer one": {[]Build{build("2", "links", StageDeploy, StatusSuccess, 2), build("1", "mine", StageBuild, StatusCancel, 1)}, "2", StatusSuccess},
		"the newer one canceled":   {[]Build{build("2", "links", StageBuild, StatusCancel, 2), build("1", "mine", StageDeploy, StatusSuccess, 1)}, "1", StatusSuccess},
		"canceled":                 {[]Build{build("1", "mine", StageBuild, StatusCancel, 1), before}, "1", StatusCancel},
	} {
		if b, status := Outcome(c.builds, "main", "mine", since); b.ID != c.id || status != c.status {
			t.Errorf("%s = %q %s, want %q %s", name, b.ID, status, c.id, c.status)
		}
	}
	// A host that does not name the commit: an older build is not taken for it.
	if _, status := Outcome([]Build{build("0", "", StageDeploy, StatusSuccess, -9)}, "main", "", since); status != StatusNone {
		t.Errorf("without a commit = %s", status)
	}
}
