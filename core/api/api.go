// Package api is the one public surface of the core, shared by desktop (Wails) and mobile (Expo) shells.
package api

import (
	"context"
	"errors"
	"time"
)

type SiteSummary struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Host     string    `json:"host"`
	RepoURL  string    `json:"repoUrl"`
	Branch   string    `json:"branch"`
	LastSync time.Time `json:"lastSync"`
}

type FieldType string

const (
	FieldString   FieldType = "string"
	FieldMarkdown FieldType = "markdown"
	FieldDate     FieldType = "date"
	FieldImage    FieldType = "image"
)

type Field struct {
	Name     string    `json:"name"`
	Type     FieldType `json:"type"`
	Required bool      `json:"required,omitempty"`
	Options  []string  `json:"options,omitempty"`
}

type Collection struct {
	Name   string  `json:"name"`
	Label  string  `json:"label"`
	Path   string  `json:"path"`
	Fields []Field `json:"fields"`
}

type Schema struct {
	Source      string       `json:"source"` // pressroom.yml | .pages.yml | decap | inferred
	Collections []Collection `json:"collections"`
}

type EntryRef struct {
	Collection string `json:"collection"`
	Slug       string `json:"slug"`
}

type Entry struct {
	Ref    EntryRef       `json:"ref"`
	Fields map[string]any `json:"fields"`
	Body   string         `json:"body"`
	Draft  bool           `json:"draft"`
}

type DraftRef struct {
	Branch string   `json:"branch"`
	Entry  EntryRef `json:"entry"`
}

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
