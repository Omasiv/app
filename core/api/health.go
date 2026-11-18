package api

import (
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	"github.com/webxsid/pressroom/core/schema"
)

const (
	oldDraftDays      = 30
	largeImageBytes   = 500 << 10
	maxIssuesPerCheck = 500
)

// HealthIssue is one thing on the site that needs attention.
type HealthIssue struct {
	Check  string    `json:"check"` // "draft", "seo", "largeImage" or "missingImage"
	Ref    *EntryRef `json:"ref,omitempty"`
	File   string    `json:"file,omitempty"` // a media file's path
	Title  string    `json:"title"`
	Detail string    `json:"detail"`
	Draft  *DraftRef `json:"draft,omitempty"` // "draft" issues: the draft, for discarding
	// Size is a large image's size in bytes; 0 when only "at least blobLimit" is known.
	Size      int64 `json:"size,omitempty"`
	OverLimit bool  `json:"overLimit,omitempty"` // the file was left out of the clone and is at least blobLimit
	// UsedBy lists up to 3 entries that use a large image.
	UsedBy []EntryRef `json:"usedBy,omitempty"`
}

// HealthReport is what CheckHealth returns.
type HealthReport struct {
	Issues    []HealthIssue `json:"issues"` // never null; grouped by check
	Entries   int           `json:"entries"`
	CheckedAt time.Time     `json:"checkedAt"`
	Rev       string        `json:"rev"`
	Truncated bool          `json:"truncated"` // a check or collection hit its limit
}

// oldDrafts reports drafts last saved more than oldDraftDays days before now, oldest first.
func oldDrafts(ds []DraftSummary, now time.Time) []HealthIssue {
	out := []HealthIssue{}
	cutoff := now.Add(-oldDraftDays * 24 * time.Hour)
	ds = append([]DraftSummary(nil), ds...)
	sort.SliceStable(ds, func(i, j int) bool { return ds[i].UpdatedAt.Before(ds[j].UpdatedAt) })
	for _, d := range ds {
		if d.UpdatedAt.IsZero() || !d.UpdatedAt.Before(cutoff) {
			continue
		}
		draft := d.Draft
		is := HealthIssue{
			Check: "draft", Title: d.Title, Draft: &draft,
			Detail: fmt.Sprintf("Last saved %d days ago", int(now.Sub(d.UpdatedAt).Hours()/24)),
		}
		if d.Collection != "" {
			ref := d.Draft.Entry
			is.Ref = &ref
		}
		out = append(out, is)
	}
	return out
}

// descriptionField is the collection's description-like field, "" when it has none.
func descriptionField(c schema.Collection) string {
	for _, want := range []string{"description", "summary", "excerpt"} {
		for _, f := range c.Fields {
			if f.Name == want {
				return want
			}
		}
	}
	return ""
}

// missingDescriptions flags the collection's entries whose description is empty.
// A collection with no description field has no issues. entries counts every
// entry listed.
func missingDescriptions(site fs.FS, c schema.Collection) (issues []HealthIssue, entries int, truncated bool, err error) {
	issues = []HealthIssue{}
	list, err := listEntries(site, c, nil, maxEntries)
	if err != nil {
		return nil, 0, false, err
	}
	field := descriptionField(c)
	for _, e := range list.Entries {
		if e.Pending != "" {
			continue
		}
		entries++
		if field == "" {
			continue
		}
		if v, _ := e.Fields[field].(string); strings.TrimSpace(v) != "" {
			continue
		}
		ref := e.Ref
		ref.Collection = c.Name
		issues = append(issues, HealthIssue{Check: "seo", Ref: &ref, Title: e.Title, Detail: "No description"})
	}
	return issues, entries, list.Truncated, nil
}
