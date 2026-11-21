package api

import (
	"context"
	"io/fs"
	"math"
	"time"

	"github.com/webxsid/pressroom/core/frontmatter"
	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

// BulkPost is one post a bulk send would make, shown in the review before anything is sent.
type BulkPost struct {
	Ref      EntryRef `json:"ref"`
	Title    string   `json:"title"`
	Dest     string   `json:"dest"`
	Name     string   `json:"name"`
	Text     string   `json:"text"`
	Count    int      `json:"count"`
	Limit    int      `json:"limit"`
	Warnings []string `json:"warnings,omitempty"`
	// Retry: this post failed before; sending it again posts it, nothing was posted then.
	Retry bool `json:"retry,omitempty"`
}

// BulkPlan is what a bulk send would do: the posts, and what was left out and why.
type BulkPlan struct {
	Send []BulkPost `json:"send"` // never null
	// Posted, Skipped, Drafts and SignedOut count the posts left out: already posted, skipped
	// for the entry, held back by unpublished changes, and for a destination that is signed out.
	Posted    int `json:"posted"`
	Skipped   int `json:"skipped"`
	Drafts    int `json:"drafts"`
	SignedOut int `json:"signedOut"`
	// NeedEdit counts the posts with a warning (over the limit, shortcodes).
	NeedEdit int `json:"needEdit"`
	// Seconds is how long the send takes at the Outbox's pace.
	Seconds int `json:"seconds"`
}

// planCrosspost builds the plan for the given entries and destinations (none = all), reading
// the publish branch and the drafts with no network call.
func (s *Service) planCrosspost(
	repo *gitsync.Repo,
	site fs.FS,
	siteID string,
	refs []EntryRef,
	dests []string,
) (BulkPlan, error) {
	plan := BulkPlan{Send: []BulkPost{}}
	want := map[string]bool{}
	for _, d := range dests {
		want[d] = true
	}
	drafts, err := draftViews(repo)
	if err != nil {
		return plan, err
	}
	jobs := s.outboxJobsByKey(siteID)
	perDest := map[string]int{}
	for _, ref := range refs {
		st, err := s.crossStateIn(site, siteID, ref, jobs)
		if err != nil || !st.exists {
			continue // a deleted or draft-only entry has nothing to send
		}
		_, _, p, _ := entryContext(site, ref)
		_, hasDraft := draftFor(drafts, p)
		title := entrySlug(p)
		if data, err := fs.ReadFile(site, p); err == nil {
			if doc, err := frontmatter.Parse(data); err == nil {
				if t := firstText(doc.Fields(), "title", "name", "heading"); t != "" {
					title = t
				}
			}
		}
		for _, d := range st.Destinations {
			if (len(want) > 0 && !want[d.ID]) || !postsOn(d.Mode) || d.State == "off" {
				continue
			}
			switch {
			case d.Post != nil:
				plan.Posted++
			case d.Skipped:
				plan.Skipped++
			case hasDraft:
				plan.Drafts++
			case d.State == "signedout":
				plan.SignedOut++
			case d.Queued == JobWaiting || d.Queued == JobSending || d.Queued == JobRateLimited ||
				d.Queued == JobStopped:
				// already in the Outbox: sending again would only repeat it
			default:
				dest, _ := destByID(d.ID)
				pv, err := dest.preview(s, repo, site, ref)
				if err != nil {
					continue
				}
				post := BulkPost{
					Ref: ref, Title: title, Dest: d.ID, Name: d.Name, Text: pv.Text,
					Count: pv.Count, Limit: pv.Limit, Warnings: pv.Warnings,
					Retry: d.Queued == JobFailed,
				}
				if len(pv.Warnings) > 0 {
					plan.NeedEdit++
				}
				plan.Send = append(plan.Send, post)
				perDest[d.ID]++
			}
		}
	}
	longest := 0
	for _, n := range perDest {
		longest = max(longest, n)
	}
	plan.Seconds = int(math.Ceil((time.Duration(longest) * s.outboxPace).Seconds()))
	return plan, nil
}

// PlanCrosspost shows what sending the given entries' cross-posts would do (dests empty = every
// destination that posts for them). It sends nothing.
func (s *Service) PlanCrosspost(
	_ context.Context,
	siteID string,
	refs []EntryRef,
	dests []string,
) (BulkPlan, error) {
	var out BulkPlan
	err := s.withSiteRepo(
		siteID,
		"plan cross-posts",
		func(repo *gitsync.Repo, _ string, site fs.FS) error {
			var err error
			out, err = s.planCrosspost(repo, site, siteID, refs, dests)
			return err
		},
	)
	return out, err
}

// publishedRefs lists every published entry of every collection.
func (s *Service) publishedRefs(repo *gitsync.Repo, site fs.FS) ([]EntryRef, error) {
	sch, err := schema.Load(site)
	if err != nil {
		return nil, err
	}
	drafts, err := draftViews(repo)
	if err != nil {
		return nil, err
	}
	var refs []EntryRef
	for _, c := range sch.Collections {
		l, err := listEntries(site, c, drafts, maxEntries)
		if err != nil {
			return nil, err
		}
		for _, e := range l.Entries {
			if !e.DraftOnly && e.Pending == "" {
				refs = append(refs, e.Ref)
			}
		}
	}
	return refs, nil
}

// PlanCatchUp shows what sending a destination everything it never got would do: every
// published entry of the collections it posts for. It sends nothing.
func (s *Service) PlanCatchUp(_ context.Context, siteID, dest string) (BulkPlan, error) {
	if _, ok := destByID(dest); !ok {
		return BulkPlan{}, ErrNotFound
	}
	var out BulkPlan
	err := s.withSiteRepo(
		siteID,
		"plan catch up",
		func(repo *gitsync.Repo, _ string, site fs.FS) error {
			refs, err := s.publishedRefs(repo, site)
			if err != nil {
				return err
			}
			out, err = s.planCrosspost(repo, site, siteID, refs, []string{dest})
			return err
		},
	)
	return out, err
}

// ListCrosspostStatus reports every entry's destinations in a collection, for the list's status
// column and filters. A destination also carries the Outbox's word when it has one. No network.
func (s *Service) ListCrosspostStatus(
	_ context.Context,
	siteID, collection string,
) (map[string][]CrossDest, error) {
	out := map[string][]CrossDest{}
	err := s.withSiteRepo(
		siteID,
		"list cross-post status",
		func(repo *gitsync.Repo, _ string, site fs.FS) error {
			c, err := findCollection(site, collection)
			if err != nil {
				return err
			}
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			l, err := listEntries(site, c, drafts, maxEntries)
			if err != nil {
				return err
			}
			jobs := s.outboxJobsByKey(siteID)
			for _, e := range l.Entries {
				if e.DraftOnly {
					continue
				}
				st, err := s.crossStateIn(site, siteID, e.Ref, jobs)
				if err != nil {
					continue
				}
				// a skip saved in the entry's draft counts at once, not only once it is published
				var skips map[string]bool
				if dv, ok := draftFor(drafts, e.Ref.Path); ok {
					if data, err := fs.ReadFile(dv.fs, e.Ref.Path); err == nil {
						if doc, err := frontmatter.Parse(data); err == nil {
							skips = schema.CrosspostSkips(doc.Fields())
						}
					}
				}
				var list []CrossDest
				for _, d := range st.Destinations {
					if skips != nil {
						d.Skipped = skips[d.ID]
					}
					if d.State != "off" {
						list = append(list, d)
					}
				}
				if len(list) > 0 {
					out[e.Ref.Path] = list
				}
			}
			return nil
		},
	)
	return out, err
}
