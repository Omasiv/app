// Package api is the one public surface of the core, shared by desktop (Wails) and mobile (Expo) shells.
package api

import (
	"context"
	"errors"
	"time"
)

var ErrNotFound = errors.New("not found")

// Service is implemented once in core and exposed by each shell.
// This is a stub with in-memory data; real implementations land milestone by milestone (docs/plan.md).
type Service struct {
	sites map[string]SiteSummary
}

func New() *Service { return &Service{sites: map[string]SiteSummary{}} }

func (s *Service) Version() string { return "0.0.0-dev" }

func (s *Service) ListSites() ([]SiteSummary, error) {
	out := []SiteSummary{}
	for _, v := range s.sites {
		out = append(out, v)
	}
	return out, nil
}

func (s *Service) AddSite(ctx context.Context, repoURL, branch string) (SiteSummary, error) {
	site := SiteSummary{ID: "s1", Name: "demo", Host: "github", RepoURL: repoURL, Branch: branch, LastSync: time.Now()}
	s.sites[site.ID] = site
	return site, nil
}

func (s *Service) GetSchema(siteID string) (Schema, error) {
	if _, ok := s.sites[siteID]; !ok {
		return Schema{}, ErrNotFound
	}
	return Schema{Source: "inferred", Collections: []Collection{{Name: "posts", Label: "Posts", Path: "content/posts",
		Fields: []Field{{Name: "title", Type: FieldString, Required: true}, {Name: "body", Type: FieldMarkdown}}}}}, nil
}

func (s *Service) SaveDraft(ctx context.Context, siteID string, e Entry) (DraftRef, error) {
	return DraftRef{Branch: "pressroom/drafts/" + e.Ref.Collection + "/" + e.Ref.Slug, Entry: e.Ref}, nil
}
