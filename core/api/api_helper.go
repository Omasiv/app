package api

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"
	"path"
	"path/filepath"
	"strings"
	"sync"

	"github.com/webxsid/pressroom/core/gitsync"
)

// draftPrefix namespaces draft branches: <draftPrefix>/drafts/<collection>/<slug>.
const draftPrefix = "pressroom"

// blobLimit: blobs larger than this stay on the server until FetchFile asks for them.
const blobLimit = 1 << 20 // 1 MiB

// siteDir is where a site's bare clone lives.
func (s *Service) siteDir(id string) string {
	return filepath.Join(s.dataDir, "sites", id)
}

// gitOptions are the gitsync options for a site. Clone and Open must agree.
func gitOptions(site SiteSummary) gitsync.Options {
	return gitsync.Options{URL: site.RepoURL, Branch: site.Branch, DraftPrefix: draftPrefix, BlobLimit: blobLimit}
}

// newSiteID returns a random 16-hex-character ID.
func newSiteID() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("api: site id: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

// siteName guesses a display name from the repo URL: ".../example/blog.git" -> "blog".
func siteName(repoURL string) string {
	p := repoURL
	if u, err := url.Parse(repoURL); err == nil && u.Path != "" {
		p = u.Path
	}
	name := strings.TrimSuffix(path.Base(strings.TrimRight(p, "/")), ".git")
	if name == "" || name == "." || name == "/" {
		return repoURL
	}
	return name
}

// siteHost is the URL's host name (e.g. "github.com"), or "" if it has none.
func siteHost(repoURL string) string {
	if u, err := url.Parse(repoURL); err == nil {
		return u.Hostname()
	}
	return ""
}

// checkNewRepo returns ErrSiteExists if repoURL is already a site, whatever its branch.
func (s *Service) checkNewRepo(repoURL string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.checkNewRepoLocked(repoURL)
}

// checkNewRepoLocked is checkNewRepo for callers already holding s.mu.
func (s *Service) checkNewRepoLocked(repoURL string) error {
	key := repoKey(repoURL)
	for _, site := range s.sites {
		if repoKey(site.RepoURL) == key {
			return fmt.Errorf("%w: %s (site %s)", ErrSiteExists, repoURL, site.ID)
		}
	}
	return nil
}

// repoKey normalises a repo URL so spellings of the same repo compare equal:
// scheme and host are case-insensitive, and a trailing "/" or ".git" is ignored.
func repoKey(repoURL string) string {
	u, err := url.Parse(strings.TrimSpace(repoURL))
	if err != nil || u.Host == "" {
		return strings.TrimSuffix(strings.TrimRight(repoURL, "/"), ".git")
	}
	p := strings.TrimSuffix(strings.TrimRight(u.Path, "/"), ".git")
	return strings.ToLower(u.Scheme) + "://" + strings.ToLower(u.Host) + p
}

// siteRepo is one site's open clone. Its lock serialises git operations on
// that clone (go-git's object store is not safe for concurrent writers) while
// other sites stay free.
type siteRepo struct {
	mu   sync.Mutex
	repo *gitsync.Repo
}

// openRepo returns the site's open clone, opening it from disk the first time
// (e.g. after a restart). Unknown sites are ErrNotFound.
func (s *Service) openRepo(siteID string) (*siteRepo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	site, ok := s.sites[siteID]
	if !ok {
		return nil, ErrNotFound
	}
	if sr, ok := s.repos[siteID]; ok {
		return sr, nil
	}
	// Open only reads local config, so holding s.mu here is cheap.
	repo, err := gitsync.Open(s.siteDir(siteID), gitOptions(site))
	if err != nil {
		return nil, fmt.Errorf("api: open site %s: %w", siteID, err)
	}
	sr := &siteRepo{repo: repo}
	s.repos[siteID] = sr
	return sr, nil
}
