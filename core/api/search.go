package api

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/webxsid/pressroom/core/gitsync"
)

// SearchQuery specifies literal text and optional site and result scopes.
type SearchQuery struct {
	Text   string   `json:"text"`
	SiteID string   `json:"siteId,omitempty"`
	Kinds  []string `json:"kinds,omitempty"`
	Limit  int      `json:"limit,omitempty"`
}

// SearchHit identifies a matching local site, entry or tag.
type SearchHit struct {
	SiteID     string    `json:"siteId"`
	Kind       string    `json:"kind"`
	Title      string    `json:"title"`
	Snippet    string    `json:"snippet,omitempty"`
	Entry      *EntryRef `json:"entry,omitempty"`
	Collection string    `json:"collection,omitempty"`
	Field      string    `json:"field,omitempty"`
	Draft      bool      `json:"draft,omitempty"`
	score      int
}

// SearchCoverage reports whether every entry in a site was scanned.
type SearchCoverage struct {
	SiteID   string `json:"siteId"`
	Complete bool   `json:"complete"`
	Skipped  int    `json:"skipped"`
	Reason   string `json:"reason,omitempty"`
}

// SearchPage holds ranked results and their coverage.
type SearchPage struct {
	Hits     []SearchHit      `json:"hits"`
	Coverage []SearchCoverage `json:"coverage"`
}

// SearchAll searches locally available sites and their effective draft entries.
func (s *Service) SearchAll(ctx context.Context, query SearchQuery) (SearchPage, error) {
	return s.searchAll(ctx, query, true)
}

func (s *Service) searchAll(
	ctx context.Context,
	query SearchQuery,
	mayRetry bool,
) (SearchPage, error) {
	unstable := false
	out := SearchPage{Hits: []SearchHit{}, Coverage: []SearchCoverage{}}
	text := strings.TrimSpace(query.Text)
	if utf8.RuneCountInString(text) > 200 {
		return out, fmt.Errorf("search query is too long")
	}
	for _, kind := range query.Kinds {
		if kind != "site" && kind != "entry" && kind != "tag" {
			return out, fmt.Errorf("unknown search kind %q", kind)
		}
	}

	needle := strings.ToLower(text)
	include := func(kind string) bool { return len(query.Kinds) == 0 || slices.Contains(query.Kinds, kind) }
	fingerprints := map[string]string{}
	sites, err := s.ListSites()
	if err != nil {
		return out, err
	}
	if query.SiteID != "" &&
		!slices.ContainsFunc(
			sites,
			func(site SiteSummary) bool { return site.ID == query.SiteID },
		) {
		return out, ErrNotFound
	}
	if text == "" {
		return out, nil
	}
	tagSeen := map[string]bool{}
	for _, site := range sites {
		if query.SiteID != "" && site.ID != query.SiteID {
			continue
		}
		siteStart := len(out.Hits)
		before, fingerprintErr := s.searchFingerprint(site.ID)
		if err := ctx.Err(); err != nil {
			return out, err
		}
		if include("site") && strings.Contains(strings.ToLower(site.Name), needle) {
			out.Hits = append(
				out.Hits,
				SearchHit{SiteID: site.ID, Kind: "site", Title: site.Name, score: 2},
			)
		}
		coverage := SearchCoverage{SiteID: site.ID, Complete: true}
		index, err := s.loadSearchIndex(ctx, site.ID)
		if err == nil {
			coverage = index.coverage
			for _, doc := range index.documents {
				if err := ctx.Err(); err != nil {
					return SearchPage{}, err
				}
				lowerTitle, lowerBody := strings.ToLower(doc.title), strings.ToLower(doc.body)
				if include("entry") {
					score := 0
					switch {
					case lowerTitle == needle:
						score = 5
					case strings.HasPrefix(lowerTitle, needle):
						score = 4
					case strings.Contains(lowerTitle, needle):
						score = 3
					case strings.Contains(lowerBody, needle):
						score = 1
					}
					if score > 0 {
						ref := doc.ref
						out.Hits = append(
							out.Hits,
							SearchHit{
								SiteID:  site.ID,
								Kind:    "entry",
								Title:   doc.title,
								Snippet: truncateRunes(doc.body, 180),
								Entry:   &ref,
								Draft:   doc.draft,
								score:   score,
							},
						)
					}
				}
				if include("tag") {
					for _, tag := range doc.tags {
						if strings.Contains(strings.ToLower(tag.value), needle) {
							identity := site.ID + "\x00" + doc.ref.Collection + "\x00" + tag.field + "\x00" + tag.value
							if tagSeen[identity] {
								continue
							}
							tagSeen[identity] = true
							ref := doc.ref
							out.Hits = append(
								out.Hits,
								SearchHit{
									SiteID:     site.ID,
									Kind:       "tag",
									Title:      tag.value,
									Entry:      &ref,
									Collection: doc.ref.Collection,
									Field:      tag.field,
									score:      2,
								},
							)
						}
					}
				}
			}
		}

		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return SearchPage{}, err
			}
			coverage.Complete = false
			coverage.Reason = "site unavailable"
		}
		after, afterErr := s.searchFingerprint(site.ID)
		if fingerprintErr == nil && afterErr == nil && before != after {
			unstable = true
		}
		if fingerprintErr != nil || afterErr != nil || before != after {
			out.Hits = append(
				out.Hits[:siteStart],
				slices.DeleteFunc(
					out.Hits[siteStart:],
					func(hit SearchHit) bool { return hit.Kind != "site" },
				)...)
			coverage.Complete = false
			coverage.Reason = "site changed during search; retry"
		}
		if err == nil && fingerprintErr == nil && afterErr == nil && before == after {
			fingerprints[site.ID] = after
		}
		out.Coverage = append(out.Coverage, coverage)
	}
	for i := range out.Coverage {
		coverage := &out.Coverage[i]
		fingerprint, tracked := fingerprints[coverage.SiteID]
		if !tracked {
			continue
		}
		current, err := s.searchFingerprint(coverage.SiteID)
		if err != nil || current != fingerprint {
			coverage.Complete = false
			if err == nil && current != fingerprint {
				unstable = true
			}
			coverage.Reason = "site changed during search; retry"
			out.Hits = slices.DeleteFunc(
				out.Hits,
				func(hit SearchHit) bool { return hit.SiteID == coverage.SiteID },
			)
		}
	}
	liveSites, err := s.ListSites()
	if err != nil {
		return SearchPage{}, err
	}
	live := map[string]bool{}
	for _, site := range liveSites {
		live[site.ID] = true
	}
	for _, site := range sites {
		if !live[site.ID] {
			out.Hits = slices.DeleteFunc(
				out.Hits,
				func(hit SearchHit) bool { return hit.SiteID == site.ID },
			)
			unstable = true
		}
	}
	if query.SiteID == "" {
		known := map[string]bool{}
		for _, site := range sites {
			known[site.ID] = true
		}
		for _, site := range liveSites {
			if !known[site.ID] {
				unstable = true
				out.Coverage = append(
					out.Coverage,
					SearchCoverage{
						SiteID:   site.ID,
						Complete: false,
						Reason:   "site added during search; retry",
					},
				)
			}
		}
	}
	if unstable && mayRetry {
		return s.searchAll(ctx, query, false)
	}
	slices.SortStableFunc(out.Hits, func(a, b SearchHit) int {
		if a.score != b.score {
			return b.score - a.score
		}
		if n := strings.Compare(a.SiteID, b.SiteID); n != 0 {
			return n
		}
		ap, bp := "", ""
		if a.Entry != nil {
			ap = a.Entry.Path
		}
		if b.Entry != nil {
			bp = b.Entry.Path
		}
		if n := strings.Compare(ap, bp); n != 0 {
			return n
		}
		return strings.Compare(a.Kind, b.Kind)
	})
	limit := query.Limit
	if limit <= 0 {
		limit = 30
	}
	if limit > 100 {
		limit = 100
	}
	if len(out.Hits) > limit {
		out.Hits = out.Hits[:limit]
	}
	return out, nil
}

func (s *Service) searchFingerprint(siteID string) (string, error) {
	var fingerprint string
	err := s.withSiteRepo(
		siteID,
		"search snapshot",
		func(repo *gitsync.Repo, rev string, _ fs.FS) error {
			var err error
			fingerprint, err = searchFingerprintIn(repo, rev)
			return err
		},
	)
	return fingerprint, err
}
