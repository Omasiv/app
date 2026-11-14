// Package api is the one public surface of the core, shared by desktop (Wails) and mobile (Expo) shells.
package api

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/webxsid/pressroom/core/gitsync"
)

var (
	ErrNotFound = errors.New("not found")
	// ErrSiteExists: a site for this repository is already added (on any branch).
	ErrSiteExists = errors.New("site already exists")
	// ErrCredentialsInURL: the repo URL carries a password or token. Credentials
	// only go through core/secrets, never into the site list or the clone's config.
	ErrCredentialsInURL = errors.New("repo URL must not contain credentials")
	// ErrNotImplemented: the method's milestone has not landed yet (docs/plan.md).
	ErrNotImplemented = errors.New("not implemented")
)

// Service is implemented once in core and exposed by each shell.
// Sites and sync are real; methods whose milestone has not landed return
// ErrNotImplemented (docs/plan.md).
type Service struct {
	dataDir string

	mu    sync.Mutex // guards sites and repos; shells may call methods concurrently
	sites map[string]SiteSummary
	repos map[string]*siteRepo // open clones, by site ID; filled lazily
}

// New returns a Service that keeps its clones and site list under dataDir,
// loading any sites saved there before. The shell picks dataDir (e.g. the OS
// app-data folder); core never guesses it.
func New(dataDir string) (*Service, error) {
	sites, err := loadSites(dataDir)
	if err != nil {
		return nil, err
	}
	return &Service{dataDir: dataDir, sites: sites, repos: map[string]*siteRepo{}}, nil
}

func (s *Service) Version() string { return "0.0.0-dev" }

// ListSites returns the saved sites, ordered by ID.
func (s *Service) ListSites() ([]SiteSummary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return sortedSites(s.sites), nil
}

// AddSite clones repoURL into dataDir and saves the site.
func (s *Service) AddSite(ctx context.Context, repoURL, branch string) (SiteSummary, error) {
	if repoURL == "" || branch == "" {
		return SiteSummary{}, errors.New("api: repo URL and branch are required")
	}
	repoURL = strings.TrimSpace(repoURL)
	if parseRepoURL(repoURL).secret {
		// Not wrapped with the URL: the error may be logged or shown.
		return SiteSummary{}, ErrCredentialsInURL
	}
	if err := s.checkNewRepo(repoURL); err != nil {
		return SiteSummary{}, err
	}
	id, err := newSiteID()
	if err != nil {
		return SiteSummary{}, err
	}
	site := SiteSummary{
		ID:      id,
		Name:    siteName(repoURL),
		Host:    siteHost(repoURL),
		RepoURL: repoURL,
		Branch:  branch,
	}

	// Clone outside the lock: it is slow and touches only its own new folder.
	dir := s.siteDir(id)
	repo, err := gitsync.Clone(ctx, dir, gitOptions(site))
	if err != nil {
		_ = os.RemoveAll(dir)
		return SiteSummary{}, fmt.Errorf("api: add site: %w", err)
	}
	site.LastSync = time.Now()

	s.mu.Lock()
	defer s.mu.Unlock()
	// Check again: another AddSite for the same repo may have finished while we cloned.
	if err := s.checkNewRepoLocked(repoURL); err != nil {
		_ = os.RemoveAll(dir)
		return SiteSummary{}, err
	}
	s.sites[id] = site
	s.repos[id] = &siteRepo{repo: repo}
	if err := saveSites(s.dataDir, s.sites); err != nil {
		delete(s.sites, id)
		delete(s.repos, id)
		_ = os.RemoveAll(dir)
		return SiteSummary{}, err
	}
	return site, nil
}

// GetSchema will return the site's collections and fields (M2).
func (s *Service) GetSchema(siteID string) (Schema, error) {
	s.mu.Lock()
	_, ok := s.sites[siteID]
	s.mu.Unlock()
	if !ok {
		return Schema{}, ErrNotFound
	}
	return Schema{}, fmt.Errorf("api: get schema: %w", ErrNotImplemented)
}

// SaveDraft will commit the entry to its draft branch (M4).
func (s *Service) SaveDraft(ctx context.Context, siteID string, e Entry) (DraftRef, error) {
	s.mu.Lock()
	_, ok := s.sites[siteID]
	s.mu.Unlock()
	if !ok {
		return DraftRef{}, ErrNotFound
	}
	return DraftRef{}, fmt.Errorf("api: save draft: %w", ErrNotImplemented)
}

// SyncResult is what Sync found on the remote.
type SyncResult struct {
	Site    SiteSummary `json:"site"`
	MainRev string      `json:"mainRev"` // publish-branch revision after the fetch
}

// Sync fetches the site's publish branch and drafts.
func (s *Service) Sync(ctx context.Context, siteID string) (SyncResult, error) {
	sr, err := s.openRepo(siteID)
	if err != nil {
		return SyncResult{}, err
	}

	// Fetch under the site's own lock only, so other sites and ListSites stay responsive.
	sr.mu.Lock()
	err = sr.repo.Fetch(ctx)
	var rev string
	if err == nil {
		rev, err = sr.repo.MainRev()
	}
	sr.mu.Unlock()
	if err != nil {
		return SyncResult{}, fmt.Errorf("api: sync %s: %w", siteID, err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	site, ok := s.sites[siteID]
	if !ok { // removed while we fetched
		return SyncResult{}, ErrNotFound
	}
	site.LastSync = time.Now()
	s.sites[siteID] = site
	if err := saveSites(s.dataDir, s.sites); err != nil {
		return SyncResult{}, err
	}
	return SyncResult{Site: site, MainRev: rev}, nil
}
