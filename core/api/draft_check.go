package api

import (
	"context"
	"io/fs"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

const maxDescription = 160

// DraftIssue is one thing to fix in an entry before publishing a draft.
type DraftIssue struct {
	Check  string   `json:"check"` // "link", "description", "relation" or "validation"
	Ref    EntryRef `json:"ref"`
	Title  string   `json:"title"`
	Detail string   `json:"detail"`
	Line   int      `json:"line,omitempty"` // link: the body line
	URL    string   `json:"url,omitempty"`  // link: as written
}

// DraftCheck is what CheckDraft found.
type DraftCheck struct {
	Issues  []DraftIssue `json:"issues"`  // never null
	Entries int          `json:"entries"` // entries the draft changes, which were checked
}

// CheckDraft checks the entries a draft changes, as the draft has them, for
// what would be wrong once published: broken internal links and headings,
// external links the device has found dead (cached results only; no network),
// a missing or over-long description, and relations to entries that are gone.
// Entries the draft does not touch are not reported. A draft that was
// published or discarded elsewhere is a stale ConflictError.
func (s *Service) CheckDraft(ctx context.Context, siteID string, d DraftRef) (DraftCheck, error) {
	out := DraftCheck{Issues: []DraftIssue{}}
	s.mu.Lock()
	_, known := s.sites[siteID]
	s.mu.Unlock()
	if !known {
		return out, ErrNotFound
	}
	results, ignored, err := s.linkStoreFor(siteID).Results()
	if err != nil {
		return out, err
	}
	err = s.withSiteRepo(
		siteID,
		"check draft",
		func(repo *gitsync.Repo, _ string, site fs.FS) error {
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			var dv *draftView
			for i := range drafts {
				if drafts[i].info.Name == d.Name {
					dv = &drafts[i]
				}
			}
			if dv == nil {
				return &ConflictError{
					Kind: ConflictStale,
					Path: d.Entry.Path,
					Msg:  "draft " + d.Name + " was published or discarded elsewhere; reload it",
				}
			}
			sch, err := schema.Load(site)
			if err != nil {
				return err
			}
			touched := map[string]bool{}
			for _, p := range dv.info.Touched {
				touched[p] = true
			}
			lists := make([]EntryList, len(sch.Collections))
			changed := map[string]string{} // path -> title
			for i, c := range sch.Collections {
				if lists[i], err = listEntries(dv.fs, c, nil, maxEntries); err != nil {
					return err
				}
				for _, e := range lists[i].Entries {
					if touched[e.Ref.Path] {
						changed[e.Ref.Path] = e.Title
					}
				}
			}
			out.Entries = len(changed)
			add := func(i DraftIssue) {
				i.Title = changed[i.Ref.Path]
				out.Issues = append(out.Issues, i)
			}

			scan := scanLinks(dv.fs, sch, lists)
			for _, l := range scan.Internal {
				if _, ok := changed[l.Ref.Path]; ok &&
					(l.Status == "broken" || l.Status == "anchor") &&
					!ignored[l.URL] {
					add(
						DraftIssue{
							Check:  "link",
							Ref:    l.Ref,
							Detail: l.Detail,
							Line:   l.BodyLine,
							URL:    l.URL,
						},
					)
				}
			}
			for _, l := range scan.External {
				r, ok := results[l.URL]
				if _, in := changed[l.Ref.Path]; in && ok &&
					(r.Status == "broken" || r.Status == "unreachable") &&
					!ignored[l.URL] {
					add(
						DraftIssue{
							Check:  "link",
							Ref:    l.Ref,
							Detail: r.Detail,
							Line:   l.BodyLine,
							URL:    l.URL,
						},
					)
				}
			}
			for i, c := range sch.Collections {
				field := descriptionField(c)
				if field == "" {
					continue
				}
				for _, e := range lists[i].Entries {
					if _, ok := changed[e.Ref.Path]; !ok {
						continue
					}
					ref := EntryRef{Collection: c.Name, Path: e.Ref.Path}
					v, _ := e.Fields[field].(string)
					switch {
					case strings.TrimSpace(v) == "":
						add(DraftIssue{Check: "description", Ref: ref, Detail: "No description"})
					case utf8.RuneCountInString(v) > maxDescription:
						add(
							DraftIssue{
								Check:  "description",
								Ref:    ref,
								Detail: "Over 160 characters; search results cut it short",
							},
						)
					}
				}
			}
			for i, c := range sch.Collections {
				issues, _ := collectionIssues(
					c,
					lists[i],
					func(p string) (map[string]any, bool) { return readValues(dv.fs, p) },
					func(p string) bool { _, ok := changed[p]; return ok },
				)
				for _, is := range issues {
					add(DraftIssue{Check: "validation", Ref: is.Ref, Detail: is.Issue.Message})
				}
			}
			for _, is := range brokenRelations(sch, lists) {
				if is.Ref != nil {
					if _, ok := changed[is.Ref.Path]; ok {
						add(DraftIssue{Check: "relation", Ref: *is.Ref, Detail: is.Detail})
					}
				}
			}
			return nil
		},
	)
	order := map[string]int{"link": 0, "description": 1, "relation": 2, "validation": 3}
	sort.SliceStable(out.Issues, func(i, j int) bool {
		a, b := out.Issues[i], out.Issues[j]
		if a.Ref.Path != b.Ref.Path {
			return a.Ref.Path < b.Ref.Path
		}
		if a.Check != b.Check {
			return order[a.Check] < order[b.Check]
		}
		return a.Line < b.Line
	})
	return out, err
}
