package api

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net"
	"net/url"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/omasiv/app/core/gitsync"
)

// draftPrefix namespaces draft branches: <draftPrefix>/drafts/<collection>/<slug>.
const draftPrefix = "omasiv"

// blobLimit: blobs larger than this stay on the server until FetchFile asks for them.
const blobLimit = 1 << 20 // 1 MiB

// siteDir is where a site's bare clone lives.
func (s *Service) siteDir(id string) string {
	return filepath.Join(s.dataDir, "sites", id)
}

// gitOptions are the gitsync options for a site. Clone and Open must agree.
// The credentials callback reads the site's account from the secrets store at
// each network operation; nothing about it is written to the clone.
func (s *Service) gitOptions(site SiteSummary) gitsync.Options {
	o := s.siteGitOptions(site)
	o.OnHeldChange = func() { s.notifyHeld(site.ID) }
	return o
}

// siteGitOptions are the gitsync options for a site, without the app's hooks.
func (s *Service) siteGitOptions(site SiteSummary) gitsync.Options {
	if site.Kind == SiteKindLocal {
		return s.localGitOptions(site)
	}
	return gitsync.Options{
		URL: site.RepoURL, Branch: site.Branch, DraftPrefix: siteDraftPrefix(site.Root), BlobLimit: blobLimit, Root: site.Root,
		Credentials: s.credentials(
			site.AccountID,
		), SquashSaves: site.SaveHistory == SaveHistorySquash,
		HoldMain: true, // ADR 0062: publish-branch writes wait for Push changes or Publish
	}
}

// notifyHeld tells the app that a site's changes waiting to push may have moved.
func (s *Service) notifyHeld(siteID string) {
	if s.onHeldChanged != nil {
		s.onHeldChanged(siteID)
	}
}

// newSiteID returns a random 16-hex-character ID.
func newSiteID() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("api: site id: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

// repoURL is a repo address split into the parts core cares about.
type repoURL struct {
	host   string // host with port, lower-cased; "" for local paths
	path   string // repo path without leading or trailing "/" or a ".git" suffix
	secret bool   // carries a password or token
}

// scpURL matches git's scp-like form: [user@]host:path.
var scpURL = regexp.MustCompile(`^(?:[^@/:]+@)?([^@/:]+):([^/].*)$`)

// parseRepoURL understands URLs (https://, ssh://, ...), git's scp-like form
// (git@github.com:me/blog.git) and local paths.
func parseRepoURL(raw string) repoURL {
	raw = strings.TrimSpace(raw)
	trim := func(p string) string {
		return strings.TrimPrefix(strings.TrimSuffix(strings.TrimRight(p, "/"), ".git"), "/")
	}
	if !strings.Contains(raw, "://") {
		if m := scpURL.FindStringSubmatch(raw); m != nil {
			return repoURL{host: strings.ToLower(m[1]), path: trim(m[2])}
		}
		return repoURL{path: strings.TrimSuffix(strings.TrimRight(raw, "/"), ".git")}
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		// Unparseable: if it has userinfo at all, assume the worst.
		return repoURL{
			path:   strings.TrimSuffix(strings.TrimRight(raw, "/"), ".git"),
			secret: strings.Contains(raw, "@"),
		}
	}
	r := repoURL{host: strings.ToLower(u.Host), path: trim(u.Path)}
	if u.User != nil {
		// A user name is normal for SSH (git@host); a password never is, and
		// over HTTP a bare "user" is usually a token.
		_, hasPassword := u.User.Password()
		scheme := strings.ToLower(u.Scheme)
		r.secret = hasPassword || scheme == "http" || scheme == "https"
	}
	return r
}

// siteName guesses a display name from the repo URL: ".../example/blog.git" -> "blog".
func siteName(raw string) string {
	name := path.Base(filepath.ToSlash(parseRepoURL(raw).path))
	if name == "" || name == "." || name == "/" {
		return raw
	}
	return name
}

// siteHost is the URL's host name without port (e.g. "github.com"), or "" if it has none.
func siteHost(raw string) string {
	host := parseRepoURL(raw).host
	if h, _, err := net.SplitHostPort(host); err == nil {
		return h
	}
	return strings.Trim(host, "[]")
}

// checkNewRepo returns ErrSiteExists if repoURL is already a site, whatever its branch.
func (s *Service) checkNewRepo(repoURL, root string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.checkNewRepoLocked(repoURL, root)
}

// checkNewRepoLocked is checkNewRepo for callers already holding s.mu. One
// repository may hold several sites in different folders, but not two sites
// where one's folder contains the other's: their files would overlap.
func (s *Service) checkNewRepoLocked(repoURL, root string) error {
	key := repoKey(repoURL)
	for _, site := range s.sites {
		if repoKey(site.RepoURL) == key && rootsOverlap(site.Root, root) {
			where := ""
			if site.Root != "" {
				where = " in " + site.Root
			}
			return fmt.Errorf("%w: %s%s (site %s)", ErrSiteExists, repoURL, where, site.ID)
		}
	}
	return nil
}

// rootsOverlap: one folder is the other or inside it ("" is the whole repository).
func rootsOverlap(a, b string) bool {
	return a == "" || b == "" || a == b || strings.HasPrefix(a, b+"/") ||
		strings.HasPrefix(b, a+"/")
}

// siteDraftPrefix keeps the draft branches of sites sharing a repository
// apart: <draftPrefix>/roots/<root>/drafts/... for a site in a folder.
func siteDraftPrefix(root string) string {
	if root == "" {
		return draftPrefix
	}
	return draftPrefix + "/roots/" + root
}

// cleanRoot normalises a site's folder: "", or a relative path like apps/blog.
func cleanRoot(root string) (string, error) {
	root = strings.Trim(strings.TrimSpace(strings.ReplaceAll(root, "\\", "/")), "/")
	if root == "" || root == "." {
		return "", nil
	}
	if !fs.ValidPath(root) || strings.ContainsAny(root, " ~^:?*[@") ||
		strings.Contains(root, "..") ||
		strings.HasSuffix(root, ".lock") {
		return "", fmt.Errorf(
			"api: site folder %q must be a relative path in the repository, like apps/blog",
			root,
		)
	}
	for _, part := range strings.Split(root, "/") {
		if strings.HasPrefix(part, ".") || strings.HasSuffix(part, ".lock") {
			return "", fmt.Errorf(
				"api: site folder %q: folder names can't start with a dot or end in .lock",
				root,
			)
		}
	}
	for _, c := range root {
		if c < 0x20 || c == 0x7f {
			return "", fmt.Errorf("api: site folder %q has control characters", root)
		}
	}
	return root, nil
}

// repoKey normalises a repo URL so spellings of the same repo compare equal:
// the host is case-insensitive, a trailing "/" or ".git" is ignored, and the
// transport does not matter (https://github.com/me/blog, ssh://git@github.com/me/blog
// and git@github.com:me/blog are one repo).
func repoKey(raw string) string {
	r := parseRepoURL(raw)
	if r.host == "" {
		return r.path
	}
	return r.host + "/" + r.path
}

// siteRepo is one site's open clone. Its lock serialises git operations on
// that clone (go-git's object store is not safe for concurrent writers) while
// other sites stay free.
type siteRepo struct {
	mu   sync.Mutex
	repo *gitsync.Repo
	// lists is the last entry list read per collection, guarded by mu (written under it) and
	// listsMu (read without it): while a sync holds mu over the network, a list is answered
	// from here instead of waiting.
	listsMu sync.Mutex
	lists   map[string]EntryList
	// removed: RemoveSite deleted the clone; callers holding this siteRepo
	// must not touch it (go-git would recreate the folder).
	removed bool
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
	if site.Kind == SiteKindLocal {
		return s.openLocalRepoLocked(site)
	}
	if sr, ok := s.repos[siteID]; ok {
		return sr, nil
	}
	// Open only reads local config, so holding s.mu here is cheap.
	repo, err := gitsync.Open(s.siteDir(siteID), s.gitOptions(site))
	if err != nil {
		return nil, fmt.Errorf("api: open site %s: %w", siteID, err)
	}
	sr := &siteRepo{repo: repo}
	s.repos[siteID] = sr
	return sr, nil
}
