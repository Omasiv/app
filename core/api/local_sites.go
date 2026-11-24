package api

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	git "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"

	"github.com/webxsid/pressroom/core/gitsync"
)

// localAdvancer is the gitsync.Advancer of one local site: it asks the shell to move the branch,
// signing when the site says so at the moment of the write.
type localAdvancer struct {
	s      *Service
	siteID string
}

func (a localAdvancer) Advance(ctx context.Context, branch, from, to string) (string, error) {
	a.s.mu.Lock()
	site := a.s.sites[a.siteID]
	lg := a.s.localGit
	a.s.mu.Unlock()
	if lg == nil {
		return "", ErrLocalGitMissing
	}
	rev, err := lg.Advance(ctx, AdvanceRequest{
		RepoDir: site.RepoDir, Branch: branch, From: from, To: to, Sign: site.SignCommits,
	})
	if errors.Is(err, ErrLocalBranchMoved) {
		return "", fmt.Errorf("%w: %w", gitsync.ErrBranchMoved, err)
	}
	return rev, err
}

func (s *Service) localGitOptions(site SiteSummary) gitsync.Options {
	return gitsync.Options{
		Branch: site.Branch, DraftPrefix: siteDraftPrefix(site.Root), Root: site.Root,
		SquashSaves: site.SaveHistory == SaveHistorySquash,
		Checkout: &gitsync.Checkout{
			Namespace: site.ID,
			Advance:   localAdvancer{s: s, siteID: site.ID},
		},
	}
}

// localAuthorAccount gives a local site with no account its repository's own identity.
func localAuthorAccount(site SiteSummary) *Account {
	if site.Kind != SiteKindLocal || (site.LocalName == "" && site.LocalEmail == "") {
		return nil
	}
	return &Account{AuthorName: site.LocalName, AuthorEmail: site.LocalEmail}
}

// localSiteOf returns siteID's record when it is a local site.
func (s *Service) localSiteOf(siteID string) (SiteSummary, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	site, ok := s.sites[siteID]
	return site, ok && site.Kind == SiteKindLocal
}

func (s *Service) localSyncResult(site SiteSummary) (SyncResult, error) {
	res := SyncResult{Site: site, Published: []string{}, Pushed: []string{}, Blocked: []SyncBlock{}}
	sr, err := s.openRepo(site.ID)
	if err != nil {
		return res, err
	}
	sr.mu.Lock()
	defer sr.mu.Unlock()
	res.MainRev, err = sr.repo.MainRev()
	return res, err
}

// openLocalRepoLocked opens a local site's checkout (s.mu held). The folder and branch are
// checked on every call: the user may move the folder or delete the branch at any time.
func (s *Service) openLocalRepoLocked(site SiteSummary) (*siteRepo, error) {
	if site.Unavailable == "" {
		if _, err := os.Stat(site.RepoDir); err != nil {
			site.Unavailable = folderGoneText(site)
			s.sites[site.ID] = site // in memory; worked out again at start-up
			if sr := s.repos[site.ID]; sr != nil {
				delete(s.repos, site.ID)
			}
		}
	}
	if site.Unavailable != "" {
		return nil, fmt.Errorf("api: site %s: %s: %w", site.ID, site.Unavailable, ErrNotFound)
	}
	sr, ok := s.repos[site.ID]
	if !ok {
		repo, err := gitsync.OpenCheckout(site.RepoDir, s.gitOptions(site))
		if err != nil {
			return nil, fmt.Errorf("api: open site %s: %w", site.ID, err)
		}
		sr = &siteRepo{repo: repo}
		s.repos[site.ID] = sr
	}
	// A ref read on the open repository: no new open under s.mu.
	if _, err := sr.repo.MainRev(); err != nil {
		return nil, fmt.Errorf("api: site %s: %s: %w", site.ID, site.Branch, ErrLocalBranchGone)
	}
	return sr, nil
}

func folderGoneText(site SiteSummary) string {
	return "the folder " + site.Folder + " isn't there any more"
}

// markUnavailable sets Unavailable on local sites whose folder is gone (at start-up).
func markUnavailable(sites map[string]SiteSummary) {
	for id, site := range sites {
		if site.Kind != SiteKindLocal {
			continue
		}
		site.Unavailable = ""
		if _, err := os.Stat(site.RepoDir); err != nil {
			site.Unavailable = folderGoneText(site)
		}
		sites[id] = site
	}
}

// ProbeLocalFolder describes the repository that holds folder, for the add-site flow.
func (s *Service) ProbeLocalFolder(ctx context.Context, folder string) (LocalFolder, error) {
	if s.localGit == nil {
		return LocalFolder{}, ErrLocalGitMissing
	}
	return s.localGit.Probe(ctx, folder)
}

// refusal says why a probed folder can't be a local site; "" = it can.
func refusal(f LocalFolder) string {
	switch {
	case f.Bare:
		return "it is a bare repository, with no working folder"
	case f.Detached || f.Branch == "":
		return "no branch is checked out; check out the branch the site publishes from"
	case f.Shallow:
		return "it is a shallow clone; fetch its full history first (git fetch --unshallow)"
	case f.InProgress:
		return "a rebase or merge is in progress; finish it first"
	case len(f.Unsupported) > 0:
		return "the app can't work with this repository's settings: " + strings.Join(
			f.Unsupported,
			", ",
		)
	}
	return ""
}

// AddLocalSite adds the folder as a local site publishing to branch ("" = the checked-out one).
func (s *Service) AddLocalSite(
	ctx context.Context,
	folder, branch string,
	signCommits bool,
) (SiteSummary, error) {
	f, err := s.ProbeLocalFolder(ctx, folder)
	if err != nil {
		return SiteSummary{}, err
	}
	if why := refusal(f); why != "" {
		return SiteSummary{}, fmt.Errorf("api: can't add %s: %s", folder, why)
	}
	if branch == "" {
		branch = f.Branch
	}
	if !slices.Contains(f.Branches, branch) {
		return SiteSummary{}, fmt.Errorf(
			"api: can't add %s: no branch %s: %w",
			folder,
			branch,
			ErrNotFound,
		)
	}
	root, err := cleanRoot(f.Root)
	if err != nil {
		return SiteSummary{}, err
	}
	id, err := newSiteID()
	if err != nil {
		return SiteSummary{}, err
	}
	site := SiteSummary{
		ID: id, Name: filepath.Base(folder), Host: "local", Branch: branch, Root: root,
		Kind: SiteKindLocal, Folder: folder, RepoDir: f.RepoDir, SignCommits: signCommits,
		LocalName: f.Name, LocalEmail: f.Email, LastSync: time.Now(),
	}
	// The site must be readable before it is saved.
	repo, err := gitsync.OpenCheckout(f.RepoDir, s.gitOptions(site))
	if err != nil {
		return SiteSummary{}, fmt.Errorf("api: add %s: %w", folder, err)
	}
	rev, err := repo.MainRev()
	if err == nil {
		_, err = repo.FS(rev)
	}
	if err != nil {
		return SiteSummary{}, fmt.Errorf("api: add %s: %w", folder, err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for _, o := range s.sites {
		if o.Kind == SiteKindLocal && o.RepoDir == site.RepoDir && rootsOverlap(o.Root, site.Root) {
			return SiteSummary{}, fmt.Errorf("%w: %s (site %s)", ErrSiteExists, folder, o.ID)
		}
	}
	s.sites[id] = site
	s.repos[id] = &siteRepo{repo: repo}
	if err := saveSites(s.dataDir, s.sites); err != nil {
		delete(s.sites, id)
		delete(s.repos, id)
		return SiteSummary{}, err
	}
	return site, nil
}

// updateLocal changes a local site's record and forgets its open repo, so the next use reopens it.
func (s *Service) updateLocal(siteID string, fn func(*SiteSummary) error) (SiteSummary, error) {
	// Wait for work on the open repo to finish, then retire it: work already holding it bails
	// out, and the next call opens one with the new settings (sr.mu before s.mu, as elsewhere).
	s.mu.Lock()
	sr := s.repos[siteID]
	s.mu.Unlock()
	if sr != nil {
		sr.mu.Lock()
		defer sr.mu.Unlock()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	site, ok := s.sites[siteID]
	if !ok || site.Kind != SiteKindLocal {
		return SiteSummary{}, ErrNotFound
	}
	old := site
	if err := fn(&site); err != nil {
		return SiteSummary{}, err
	}
	s.sites[siteID] = site
	if err := saveSites(s.dataDir, s.sites); err != nil {
		s.sites[siteID] = old
		return SiteSummary{}, err
	}
	if cur := s.repos[siteID]; cur != nil && cur == sr {
		sr.removed = true
	}
	delete(s.repos, siteID)
	return site, nil
}

// SetSiteSignCommits turns signing of the app's commits on or off for a local site.
func (s *Service) SetSiteSignCommits(siteID string, on bool) error {
	_, err := s.updateLocal(siteID, func(site *SiteSummary) error {
		site.SignCommits = on
		return nil
	})
	return err
}

// SetLocalSiteBranch makes a local site publish to another branch of its repository.
func (s *Service) SetLocalSiteBranch(siteID, branch string) error {
	_, err := s.updateLocal(siteID, func(site *SiteSummary) error {
		if !branchExists(site.RepoDir, branch) {
			return fmt.Errorf("api: no branch %s in %s: %w", branch, site.Folder, ErrNotFound)
		}
		site.Branch = branch
		return nil
	})
	return err
}

// RelocateLocalSite points a local site at its folder's new place (it was moved).
func (s *Service) RelocateLocalSite(
	ctx context.Context,
	siteID, folder string,
) (SiteSummary, error) {
	f, err := s.ProbeLocalFolder(ctx, folder)
	if err != nil {
		return SiteSummary{}, err
	}
	if why := refusal(f); why != "" {
		return SiteSummary{}, fmt.Errorf("api: can't use %s: %s", folder, why)
	}
	return s.updateLocal(siteID, func(site *SiteSummary) error {
		root, err := cleanRoot(f.Root)
		if err != nil {
			return err
		}
		// The same site in its new place: same branch, same folder inside the repository.
		if !slices.Contains(f.Branches, site.Branch) {
			return fmt.Errorf("api: %s has no branch %s: %w", folder, site.Branch, ErrNotFound)
		}
		if root != site.Root {
			return fmt.Errorf("api: %s is %q in its repository, not %q", folder, root, site.Root)
		}
		for id, o := range s.sites {
			if id != siteID && o.Kind == SiteKindLocal && o.RepoDir == f.RepoDir &&
				rootsOverlap(o.Root, root) {
				return fmt.Errorf("%w: %s (site %s)", ErrSiteExists, folder, id)
			}
		}
		site.Folder, site.RepoDir, site.Root, site.Unavailable = folder, f.RepoDir, root, ""
		return nil
	})
}

func branchExists(repoDir, branch string) bool {
	g, err := git.PlainOpen(repoDir)
	if err != nil {
		return false
	}
	_, err = g.Reference(plumbing.NewBranchReferenceName(branch), true)
	return err == nil
}

// dropLocalRefs deletes a local site's own refs, refs/pressroom/<siteID>/.
func (s *Service) dropLocalRefs(site SiteSummary) error {
	if s.localGit == nil {
		return ErrLocalGitMissing
	}
	return s.localGit.DropRefs(context.Background(), site.RepoDir, "refs/pressroom/"+site.ID+"/")
}
