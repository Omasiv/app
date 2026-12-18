package bridge

import (
	"time"

	"github.com/Omasiv/app/core/overview"
	"github.com/Omasiv/app/core/wire"
)

// SiteOverview reports the site's status from this device's copy: drafts, the drafts that conflict with the publish
// branch, and what needs attention. It makes no network calls.
func SiteOverview(dir, branch, prefix, username, token string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	o, err := overview.Build(st.s, st.snap, time.Now())
	if err != nil {
		return failureReply(err)
	}
	out := wire.SiteOverview{
		Rev: o.Rev, CheckedAt: o.CheckedAt.UTC().Format(time.RFC3339),
		DraftCount: o.DraftCount, ConflictCount: o.ConflictCount, Conflicts: o.Conflicts,
		Issues: []wire.OverviewIssue{}, Entries: o.Entries, Skipped: o.Skipped,
		Unmeasured: o.Unmeasured, Truncated: o.Truncated,
	}
	for _, is := range o.Issues {
		row := wire.OverviewIssue{
			Check: is.Check, File: is.File, Field: is.Field, Title: is.Title, Detail: is.Detail,
			Draft: is.Draft, Size: is.Size,
		}
		if is.Ref.Path != "" {
			row.HasRef = true
			row.Ref = entryRef(is.Ref)
		}
		out.Issues = append(out.Issues, row)
	}
	return &Reply{Value: encode(out)}
}
