package api

import (
	"context"
	"io/fs"
	"slices"
	"strings"

	"github.com/webxsid/pressroom/core/frontmatter"
	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

type (
	searchTag      struct{ field, value string }
	searchDocument struct {
		ref         EntryRef
		title, body string
		draft       bool
		tags        []searchTag
	}
)

type searchIndex struct {
	fingerprint string
	documents   []searchDocument
	coverage    SearchCoverage
}

func searchFingerprintIn(repo *gitsync.Repo, rev string) (string, error) {
	drafts, err := repo.ListDrafts()
	if err != nil {
		return "", err
	}
	parts := make([]string, 0, len(drafts))
	for _, draft := range drafts {
		parts = append(parts, draft.Name+"\x00"+draft.Rev)
	}
	slices.Sort(parts)
	return rev + "\x00" + strings.Join(parts, "\x00"), nil
}

// loadSearchIndex builds a replacement while holding the repository lock.
func (s *Service) loadSearchIndex(ctx context.Context, siteID string) (searchIndex, error) {
	var out searchIndex
	err := s.withSiteRepo(
		siteID,
		"search index",
		func(repo *gitsync.Repo, rev string, view fs.FS) error {
			fingerprint, err := searchFingerprintIn(repo, rev)
			if err != nil {
				return err
			}
			s.searchMu.Lock()
			cached, ok := s.searchIndexes[siteID]
			s.searchMu.Unlock()
			if ok && cached.fingerprint == fingerprint {
				out = cached
				return nil
			}
			sch, err := schema.Load(view)
			if err != nil {
				return err
			}
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			next := searchIndex{
				fingerprint: fingerprint,
				coverage:    SearchCoverage{SiteID: siteID, Complete: true},
			}
			for _, col := range sch.Collections {
				list, err := listEntries(view, col, drafts, maxEntries)
				if err != nil {
					return err
				}
				ownersByPath := map[string]int{}
				for _, draft := range drafts {
					for _, name := range draft.info.Touched {
						if _, err := checkEntryPath(col, name); err == nil {
							ownersByPath[name]++
						}
					}
				}
				for _, count := range ownersByPath {
					if count > 1 {
						next.coverage.Complete = false
						next.coverage.Skipped++
					}
				}
				if list.Truncated {
					next.coverage.Complete = false
					next.coverage.Reason = "entry limit reached"
				}
				for _, row := range list.Entries {
					if err := ctx.Err(); err != nil {
						return err
					}
					source := view
					owners := 0
					for _, draft := range drafts {
						if slices.Contains(draft.info.Touched, row.Ref.Path) {
							owners++
							source = draft.fs
						}
					}
					if owners > 1 {
						continue
					}
					if row.Pending != "" {
						continue
					}
					data, err := fs.ReadFile(source, row.Ref.Path)
					if err != nil {
						next.coverage.Complete = false
						next.coverage.Skipped++
						continue
					}
					doc, err := frontmatter.Parse(data)
					if err != nil {
						next.coverage.Complete = false
						next.coverage.Skipped++
						continue
					}
					record := searchDocument{
						ref:   row.Ref,
						title: row.Title,
						body:  markdownText(doc.Body()),
						draft: owners > 0,
					}
					fields := doc.Fields()
					for _, field := range col.Fields {
						if field.Type != schema.List ||
							(field.Of != "" && field.Of != schema.String) {
							continue
						}
						switch values := fields[field.Name].(type) {
						case []any:
							for _, value := range values {
								if text, ok := value.(string); ok {
									tag := searchTag{field: field.Name, value: text}
									if !slices.Contains(record.tags, tag) {
										record.tags = append(record.tags, tag)
									}
								}
							}
						case string:
							record.tags = append(record.tags, searchTag{field: field.Name, value: values})
						}
					}
					next.documents = append(next.documents, record)
				}
			}
			s.searchMu.Lock()
			if s.searchIndexes == nil {
				s.searchIndexes = map[string]searchIndex{}
			}
			s.searchIndexes[siteID] = next
			s.searchMu.Unlock()
			out = next
			return nil
		},
	)
	return out, err
}
