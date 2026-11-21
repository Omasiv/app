package api

import (
	"context"
	"errors"
	"io/fs"
	"strings"

	"github.com/webxsid/pressroom/core/feed"
	"github.com/webxsid/pressroom/core/gitsync"
)

// Sitemap, robots.txt and social sharing tags (ADR 0021).

type (
	SEOStatus = feed.SEOStatus
	SEOChange = feed.SEOChange
)

// SEOEdit is a change from Settings > SEO. Seen is SEOStatus.Key as the
// form opened: if the site changed since, the save is a stale conflict.
type SEOEdit struct {
	Seen   string         `json:"seen"`
	Change feed.SEOChange `json:"change"`
}

// GetSEO reports the site's sitemap, robots.txt and sharing tags.
func (s *Service) GetSEO(siteID string) (SEOStatus, error) {
	var out SEOStatus
	err := s.withSiteFS(siteID, "get SEO", func(site fs.FS) (err error) {
		out, err = feed.DetectSEO(site, siteCollections(site))
		return err
	})
	return out, err
}

// SaveSEO sets up what the edit asks for and commits it to the publish branch.
func (s *Service) SaveSEO(ctx context.Context, siteID string, e SEOEdit) (SEOStatus, error) {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return SEOStatus{}, ErrNotFound
	}
	err := s.withSiteRepo(
		siteID,
		"save SEO",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			cs := siteCollections(site)
			cur, err := feed.DetectSEO(site, cs)
			if err != nil {
				return err
			}
			if cur.Key != e.Seen {
				return &ConflictError{
					Kind: ConflictStale,
					Path: "SEO",
					Msg:  "the site's SEO setup changed since it was opened; reload it",
				}
			}
			files, err := feed.ApplySEO(site, cs, e.Change)
			if err != nil {
				return err
			}
			if len(files) == 0 {
				return nil
			}
			var did []string
			if e.Change.Sitemap != nil {
				did = append(
					did,
					map[bool]string{true: "turn on the sitemap", false: "turn off the sitemap"}[*e.Change.Sitemap],
				)
			}
			if e.Change.Robots {
				did = append(did, "add robots.txt")
			}
			if e.Change.Social {
				did = append(did, "add sharing tags")
			}
			msg := strings.Join(did, ", ")
			msg = strings.ToUpper(msg[:1]) + msg[1:]
			if _, err := repo.CommitToMain(ctx, gitsync.Change{Base: mainRev, Files: files, Message: msg, Author: author}); err != nil {
				if errors.Is(err, gitsync.ErrConflict) {
					return conflictErr(err, "SEO")
				}
				return authErr(err)
			}
			return nil
		},
	)
	if err != nil {
		return SEOStatus{}, err
	}
	return s.GetSEO(siteID)
}
