package api

import (
	"io/fs"
	"sort"
	"time"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

// DraftSummary is one unpublished draft.
type DraftSummary struct {
	Draft      DraftRef  `json:"draft"`
	Title      string    `json:"title"`
	Collection string    `json:"collection"` // "" if the draft changes no entry of any collection
	UpdatedAt  time.Time `json:"updatedAt"`
	New        bool      `json:"new"` // the entry is not on the publish branch yet
	// Action is what publishing does: "edit", "create", "delete" or "move".
	Action string `json:"action"`
	// File names the single file the draft changes (GetFile); "" for entries.
	File string `json:"file,omitempty"`
	// Pending: the draft has saves on this device that are not on the host yet.
	Pending bool `json:"pending,omitempty"`
	// Blocked says why those saves cannot be sent (changed, published or
	// discarded on another device); "" if they can.
	Blocked string `json:"blocked,omitempty"`
}

// ListDrafts lists the site's drafts at the last sync, newest first. No network.
func (s *Service) ListDrafts(siteID string) ([]DraftSummary, error) {
	var out []DraftSummary
	err := s.withSiteRepo(
		siteID,
		"list drafts",
		func(repo *gitsync.Repo, _ string, site fs.FS) error {
			var err error
			out, err = draftSummaries(repo, site)
			return err
		},
	)
	return out, err
}

// draftSummaries lists the drafts newest first, naming them by file when the
// config cannot be read.
func draftSummaries(repo *gitsync.Repo, site fs.FS) ([]DraftSummary, error) {
	out := []DraftSummary{}
	var cols []schema.Collection
	var files []schema.File
	if sch, err := schema.Load(site); err == nil {
		cols, files = sch.Collections, sch.Files
	}
	drafts, err := draftViews(repo)
	if err != nil {
		return nil, err
	}
	for _, d := range drafts {
		out = append(out, summariseDraft(site, cols, files, d))
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out, nil
}

// summariseDraft names the draft by the first entry it changes, or by its
// first changed file when it changes no entry.
func summariseDraft(
	site fs.FS,
	cols []schema.Collection,
	files []schema.File,
	d draftView,
) DraftSummary {
	out := DraftSummary{
		Draft:     DraftRef{Name: d.info.Name, Rev: d.info.Rev},
		UpdatedAt: d.info.When,
		Action:    "edit",
		Pending:   d.info.Pending,
		Blocked:   d.info.Blocked,
	}
	// A delete or move is named by the entry it removes, and points at the
	// moved entry's new file.
	for _, p := range d.info.Touched {
		for _, c := range cols {
			if _, err := checkEntryPath(c, p); err != nil {
				continue
			}
			if pending, to := pendingIn(d, site, p); pending != "" {
				if _, err := fs.Stat(site, p); err != nil {
					continue
				}
				e := summarise(site, p)
				out.Title, out.Collection, out.Action = e.Title, c.Name, pending
				out.Draft.Entry = EntryRef{Collection: c.Name, Path: p}
				if to != "" {
					for _, c2 := range cols {
						if _, err := checkEntryPath(c2, to); err == nil {
							out.Draft.Entry = EntryRef{Collection: c2.Name, Path: to}
							out.Collection = c2.Name
						}
					}
				}
				return out
			}
		}
	}
	for _, p := range d.info.Touched {
		for _, c := range cols {
			if _, err := checkEntryPath(c, p); err != nil {
				continue
			}
			e := summarise(d.fs, p)
			out.Draft.Entry = EntryRef{Collection: c.Name, Path: p}
			out.Title, out.Collection = e.Title, c.Name
			_, err := fs.Stat(site, p)
			out.New = err != nil
			if out.New {
				out.Action = "create"
			}
			return out
		}
	}
	for _, f := range files {
		if fileDraftName(f.Name) == d.info.Name {
			out.Draft.Entry = EntryRef{Path: f.Path}
			out.Title, out.File = f.Label, f.Name
			if _, err := fs.Stat(site, f.Path); err != nil {
				out.New, out.Action = true, "create"
			}
			return out
		}
	}
	for _, p := range d.info.Touched {
		for _, f := range files {
			if f.Path == p {
				out.Draft.Entry = EntryRef{Path: p}
				out.Title, out.File = f.Label, f.Name
				if _, err := fs.Stat(site, p); err != nil {
					out.New, out.Action = true, "create"
				}
				return out
			}
		}
	}
	if len(d.info.Touched) > 0 {
		p := d.info.Touched[0]
		out.Draft.Entry = EntryRef{Path: p}
		out.Title = p
	}
	return out
}
