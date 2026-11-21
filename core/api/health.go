package api

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

const (
	oldDraftDays      = 30
	largeImageBytes   = 500 << 10
	maxIssuesPerCheck = 500
)

// HealthIssue is one thing on the site that needs attention.
type HealthIssue struct {
	Check  string    `json:"check"` // "draft", "seo", "largeImage", "missingImage", "relation" or "validation"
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
	// UsedByCount is how many entries use a large image, UsedBy holding the first 3.
	UsedByCount int `json:"usedByCount,omitempty"`
}

// HealthReport is what CheckHealth returns.
type HealthReport struct {
	Issues    []HealthIssue `json:"issues"` // never null; grouped by check
	Entries   int           `json:"entries"`
	CheckedAt time.Time     `json:"checkedAt"`
	Rev       string        `json:"rev"`
	Truncated bool          `json:"truncated"` // a check hit maxIssuesPerCheck or a collection hit maxEntries
	// Skipped counts entries whose file could not be read or parsed (for
	// example a file left out of the clone), so their images were not checked.
	Skipped int `json:"skipped"`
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
// entry listed. list is the collection's listing of the publish branch.
func missingDescriptions(c schema.Collection, list EntryList) (issues []HealthIssue, entries int) {
	issues = []HealthIssue{}
	field := descriptionField(c)
	for _, e := range list.Entries {
		entries++
		if field == "" {
			continue
		}
		if v, _ := e.Fields[field].(string); strings.TrimSpace(v) != "" {
			continue
		}
		ref := e.Ref
		ref.Collection = c.Name
		issues = append(
			issues,
			HealthIssue{Check: "seo", Ref: &ref, Title: e.Title, Detail: "No description"},
		)
	}
	return issues, entries
}

var imageExts = map[string]bool{
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".gif":  true,
	".webp": true,
	".avif": true,
	".svg":  true,
}

// largeImages reports images in the repository media folders over largeImageBytes.
// An image left out of the clone (at least blobLimit) is reported without a
// size; a Git LFS pointer gives the real size. Object-storage targets are not
// in the tree and are skipped. Biggest first, unmeasured ones before all.
func largeImages(site fs.FS, targets []schema.Media, usedBy map[string][]EntryRef) []HealthIssue {
	out := []HealthIssue{}
	seen := map[string]bool{} // targets may overlap
	for _, m := range targets {
		if m.Storage != schema.StorageRepo || m.Input == "" {
			continue
		}
		_ = fs.WalkDir(site, m.Input, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || seen[p] || !imageExts[strings.ToLower(path.Ext(p))] {
				return nil
			}
			seen[p] = true
			info, err := d.Info()
			if err != nil {
				return nil
			}
			size, over := info.Size(), false
			if size < 1024 {
				data, err := fs.ReadFile(site, p)
				switch {
				case errors.Is(err, gitsync.ErrBlobNotLocal):
					over = true
				case err != nil:
					return nil
				default:
					if n, ok := lfsPointerSize(data); ok {
						size = n
					}
				}
			}
			if !over && size <= largeImageBytes {
				return nil
			}
			is := HealthIssue{
				Check:     "largeImage",
				File:      p,
				Title:     path.Base(p),
				Size:      size,
				OverLimit: over,
			}
			if over {
				is.Size, is.Detail = 0, "over 1 MB"
			} else {
				is.Detail = humanSize(size)
			}
			if u := usedBy[p]; len(u) > 0 {
				is.UsedBy, is.UsedByCount = append([]EntryRef(nil), u[:min(len(u), 3)]...), len(u)
			}
			out = append(out, is)
			return nil
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].OverLimit != out[j].OverLimit {
			return out[i].OverLimit
		}
		return out[i].Size > out[j].Size
	})
	return out
}

// humanSize is "700 KB" below 1 MiB and "2.9 MB" above.
func humanSize(n int64) string {
	if n < 1<<20 {
		return fmt.Sprintf("%d KB", (n+512)>>10)
	}
	return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
}

// checkHealthIn runs every check over the site at rev. drafts are the site's drafts.
func checkHealthIn(
	site fs.FS,
	sch schema.Schema,
	rev string,
	drafts []DraftSummary,
	now time.Time,
) (HealthReport, error) {
	rep := HealthReport{Issues: []HealthIssue{}, CheckedAt: now, Rev: rev}
	capped := func(is []HealthIssue) []HealthIssue {
		if len(is) > maxIssuesPerCheck {
			rep.Truncated = true
			return is[:maxIssuesPerCheck]
		}
		return is
	}
	rep.Issues = append(rep.Issues, capped(oldDrafts(drafts, now))...)
	var seo []HealthIssue
	lists := make([]EntryList, len(sch.Collections))
	for i, c := range sch.Collections {
		list, err := listEntries(site, c, nil, maxEntries)
		if err != nil {
			return HealthReport{}, err
		}
		lists[i] = list
		is, n := missingDescriptions(c, list)
		seo = append(seo, is...)
		rep.Entries += n
		rep.Truncated = rep.Truncated || list.Truncated
	}
	rep.Issues = append(rep.Issues, capped(seo)...)
	scan := scanImageRefs(site, sch, lists)
	rep.Skipped = scan.Skipped
	rep.Issues = append(rep.Issues, capped(largeImages(site, sch.Media, scan.UsedBy))...)
	rep.Issues = append(rep.Issues, capped(scan.Missing)...)
	rep.Issues = append(rep.Issues, capped(brokenRelations(sch, lists))...)
	rep.Issues = append(rep.Issues, capped(validationIssues(site, sch, lists))...)
	return rep, nil
}

// CheckHealth looks for things on the site that need attention: drafts left
// for over 30 days, entries with no description, images over 500 KB, images
// that are not on the site, relations to entries that are gone and values that
// break their field's rules. It reads the last synced revision;
// no network.
func (s *Service) CheckHealth(siteID string) (HealthReport, error) {
	var out HealthReport
	err := s.withSiteRepo(
		siteID,
		"check health",
		func(repo *gitsync.Repo, rev string, site fs.FS) error {
			drafts, err := draftSummaries(repo, site)
			if err != nil {
				return err
			}
			sch, err := schema.Load(site)
			if err != nil {
				return err
			}
			out, err = checkHealthIn(site, sch, rev, drafts, s.now())
			if err == nil {
				s.overviewMu.Lock()
				defer s.overviewMu.Unlock()
				cache, cacheErr := s.readOverviewCache(siteID)
				if cacheErr != nil {
					return cacheErr
				}
				cache.Health = &HealthSnapshot{
					Rev:       out.Rev,
					CheckedAt: out.CheckedAt,
					Issues:    len(out.Issues),
					Truncated: out.Truncated,
					Skipped:   out.Skipped,
				}
				if err := s.writeOverviewCache(siteID, cache); err != nil {
					return err
				}
			}
			return err
		},
	)
	return out, err
}
