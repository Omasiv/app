package api

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"testing/fstest"
	"time"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/hosts"
)

// Entry history and deploy status (ADR 0020). Clones are shallow, so both
// ask the host: GitHub's and GitLab's APIs list commits and checks, and git
// fetches any old version of a file. Other hosts report that they aren't
// supported yet.

// ErrNoHostAPI: the site's host has no API the app can ask (not GitHub).
var ErrNoHostAPI = errors.New("this needs a site on GitHub or GitLab for now")

// EntryCommit is one change to an entry.
type EntryCommit struct {
	Rev       string    `json:"rev"`
	Message   string    `json:"message"`
	Author    string    `json:"author"`
	Login     string    `json:"login,omitempty"`
	AvatarURL string    `json:"avatarUrl,omitempty"`
	URL       string    `json:"url,omitempty"`
	When      time.Time `json:"when"`
}

// EntryHistory is an entry's changes on the publish branch, newest first.
type EntryHistory struct {
	Commits []EntryCommit `json:"commits"`
	More    bool          `json:"more"` // older changes were left out
}

// DeployCheck is one status or check on a commit.
type DeployCheck struct {
	Name   string `json:"name"`
	State  string `json:"state"` // pending, success, failure, neutral
	URL    string `json:"url,omitempty"`
	Detail string `json:"detail,omitempty"`
	// LogsID names a deployment whose build log can be read with DeployLog.
	LogsID string `json:"logsId,omitempty"`
}

// DeployStatus sums up what ran on a commit of the publish branch.
type DeployStatus struct {
	Rev string `json:"rev"`
	// State is none (nothing reported), pending, success or failure.
	State  string        `json:"state"`
	Checks []DeployCheck `json:"checks"`
	URL    string        `json:"url,omitempty"`    // the commit on the host
	Denied []string      `json:"denied,omitempty"` // what the app may not read: give the GitHub App that permission
}

// githubSite is the site's owner/repo, its branch, a token (possibly ""),
// and the path prefix of its folder.
type githubSite struct {
	owner, repo, branch, root, token string
	gitlab                           bool   // the host is gitlab.com: repo is the project's name and owner its group path
	project                          string // GitLab: the full path, "group/subgroup/name"
}

// hostName is what to call the site's host in messages.
func (g githubSite) hostName() string {
	if g.gitlab {
		return "GitLab"
	}
	return "GitHub"
}

func (s *Service) githubSite(ctx context.Context, siteID string) (githubSite, error) {
	s.mu.Lock()
	site, ok := s.sites[siteID]
	acc, hasAcc := s.accounts[site.AccountID]
	s.mu.Unlock()
	if !ok {
		return githubSite{}, ErrNotFound
	}
	u := parseRepoURL(site.RepoURL)
	owner, repo, okPath := strings.Cut(u.path, "/")
	var g githubSite
	switch {
	case strings.EqualFold(u.host, s.gh.Host()) && okPath && !strings.Contains(repo, "/"):
		g = githubSite{owner: owner, repo: repo, branch: site.Branch, root: site.Root}
	case s.gl != nil && strings.EqualFold(u.host, s.gl.Host()) && okPath && !strings.HasSuffix(u.path, "/"):
		g = githubSite{
			gitlab:  true,
			project: u.path,
			owner:   owner,
			repo:    path.Base(u.path),
			branch:  site.Branch,
			root:    site.Root,
		}
	default:
		return githubSite{}, ErrNoHostAPI
	}
	if hasAcc {
		t, err := s.freshToken(ctx, acc)
		if err != nil {
			return githubSite{}, err
		}
		g.token = t
	}
	return g, nil
}

func (g githubSite) full(p string) string {
	if g.root == "" {
		return p
	}
	return path.Join(g.root, p)
}

func hostErr(err error) error { return hostErrFor("GitHub", err) }

// hostErrFor words a host API failure for the named host.
func hostErrFor(host string, err error) error {
	switch {
	case errors.Is(err, hosts.ErrUnauthorized):
		return fmt.Errorf("%w: %s refused the sign-in; sign in again", ErrAuth, host)
	case errors.Is(err, hosts.ErrRateLimited):
		return fmt.Errorf(
			"%s's API limit is used up for now; try again in a while (signing in raises it)",
			host,
		)
	case errors.Is(err, hosts.ErrForbidden):
		if host == "GitLab" {
			return errors.New(
				"GitLab doesn't let this sign-in read that; sign in again to grant read access",
			)
		}
		return errors.New(
			"GitHub doesn't let this sign-in read that; check the GitHub App's permissions",
		)
	case errors.Is(err, hosts.ErrNotFound):
		return fmt.Errorf(
			"%w: %s doesn't show this repository or commit to this sign-in",
			ErrNotFound,
			host,
		)
	}
	return err
}

// maxHistory bounds one history listing.
const maxHistory = 50

// EntryHistory lists the commits on the publish branch that changed the
// entry's file, newest first. It asks the host, so it needs the network.
func (s *Service) EntryHistory(
	ctx context.Context,
	siteID string,
	ref EntryRef,
) (EntryHistory, error) {
	var p string
	if err := s.withSiteFS(siteID, "entry history", func(site fs.FS) error {
		c, err := findCollection(site, ref.Collection)
		if err != nil {
			return err
		}
		p, err = checkEntryPath(c, ref.Path)
		return err
	}); err != nil {
		return EntryHistory{}, err
	}
	g, err := s.githubSite(ctx, siteID)
	if err != nil {
		return EntryHistory{}, err
	}
	var cs []hosts.Commit
	var more bool
	if g.gitlab {
		cs, more, err = s.gl.Commits(ctx, g.token, g.project, g.branch, g.full(p), maxHistory)
	} else {
		cs, more, err = s.gh.Commits(ctx, g.token, g.owner, g.repo, g.branch, g.full(p), maxHistory)
	}
	if err != nil {
		return EntryHistory{}, hostErrFor(g.hostName(), err)
	}
	out := EntryHistory{Commits: []EntryCommit{}, More: more}
	for _, c := range cs {
		out.Commits = append(out.Commits, EntryCommit{
			Rev: c.SHA, Message: c.Message, Author: c.AuthorName, Login: c.AuthorLogin,
			AvatarURL: c.AvatarURL, URL: c.HTMLURL, When: c.Date,
		})
	}
	return out, nil
}

// GetEntryAt opens the entry as it was at commit rev, read-only. The file is
// fetched if this device never had it.
func (s *Service) GetEntryAt(
	ctx context.Context,
	siteID string,
	ref EntryRef,
	rev string,
) (Entry, error) {
	var out Entry
	err := s.withSiteRepo(
		siteID,
		"open an old version",
		func(repo *gitsync.Repo, _ string, site fs.FS) error {
			c, err := findCollection(site, ref.Collection)
			if err != nil {
				return err
			}
			p, err := checkEntryPath(c, ref.Path)
			if err != nil {
				return err
			}
			b, err := repo.FetchFile(ctx, rev, p)
			if err != nil {
				return fmt.Errorf("entry %s at %s: %w", p, short(rev), authErr(err))
			}
			out, err = readEntry(c, p, fstest.MapFS{p: {Data: b}}, "history", rev)
			out.ReadOnly = true
			return err
		},
	)
	return out, err
}

func short(rev string) string {
	if len(rev) > 7 {
		return rev[:7]
	}
	return rev
}

// RestoreEntry saves the entry as it was at rev to its draft (starting one
// if it has none), like an edit: publish it to restore. base is the entry's
// Base as opened. A page bundle's other files are not restored.
func (s *Service) RestoreEntry(
	ctx context.Context,
	siteID string,
	ref EntryRef,
	rev, base string,
) (SaveResult, error) {
	acc, ok := s.siteAccount(siteID)
	if !ok {
		return SaveResult{}, ErrNotFound
	}
	var out SaveResult
	err := s.withSiteRepo(
		siteID,
		"restore entry",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			c, err := findCollection(site, ref.Collection)
			if err != nil {
				return err
			}
			p, err := checkEntryPath(c, ref.Path)
			if err != nil {
				return err
			}
			old, err := repo.FetchFile(ctx, rev, p)
			if err != nil {
				return fmt.Errorf("entry %s at %s: %w", p, short(rev), authErr(err))
			}
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			src, name, draftBase, err := openForSave(repo, c, p, base, mainRev, site, drafts)
			if err != nil {
				return err
			}
			out.Draft = DraftRef{
				Name:  name,
				Rev:   draftBase,
				Entry: EntryRef{Collection: c.Name, Path: p},
			}
			if string(src) == string(old) {
				if draftBase == "" {
					out.Draft.Rev = base
				}
				return nil
			}
			from := ""
			if draftBase == "" {
				from = base
			}
			r, err := repo.SaveDraft(ctx, name, gitsync.Change{
				Base: draftBase, From: from, Files: map[string][]byte{p: old},
				Message: "Restore " + p + " as of " + short(
					rev,
				), Author: commitAuthor(acc, s.now()),
			})
			if errors.Is(err, gitsync.ErrConflict) {
				return conflictErr(err, p)
			}
			if err != nil {
				return authErr(err)
			}
			out.Draft.Rev, out.Changed = r, true
			return nil
		},
	)
	return out, err
}

// DeployStatus reports what ran on the publish branch's commit rev ("" =
// the newest synced): deploys, builds and checks the host knows about.
func (s *Service) DeployStatus(ctx context.Context, siteID, rev string) (DeployStatus, error) {
	s.overviewMu.Lock()
	s.deploySequence++
	sequence := s.deploySequence
	s.overviewMu.Unlock()
	if rev == "" {
		if err := s.withSiteRepo(siteID, "deploy status", func(_ *gitsync.Repo, mainRev string, _ fs.FS) error {
			rev = mainRev
			return nil
		}); err != nil {
			return DeployStatus{}, err
		}
	}
	out := DeployStatus{Rev: rev, State: "none", Checks: []DeployCheck{}}
	rank := map[string]int{"none": 0, "neutral": 0, "success": 1, "pending": 2, "failure": 3}
	add := func(c DeployCheck) {
		out.Checks = append(out.Checks, c)
		if c.State != "neutral" && rank[c.State] > rank[out.State] {
			out.State = c.State
		}
	}
	g, err := s.githubSite(ctx, siteID)
	switch {
	case err == nil:
		var checks []hosts.Check
		var denied []string
		if g.gitlab {
			checks, denied, err = s.gl.Checks(ctx, g.token, g.project, rev)
			out.URL = "https://" + s.gl.Host() + "/" + g.project + "/-/commit/" + rev
		} else {
			checks, denied, err = s.gh.Checks(ctx, g.token, g.owner, g.repo, rev)
			out.URL = "https://" + s.gh.Host() + "/" + g.owner + "/" + g.repo + "/commit/" + rev
		}
		if err != nil {
			return DeployStatus{}, hostErrFor(g.hostName(), err)
		}
		out.Denied = denied
		for _, c := range checks {
			add(DeployCheck{Name: c.Name, State: c.State, URL: c.URL, Detail: c.Detail})
		}
	case errors.Is(err, ErrNoHostAPI):
		// No host to ask: the build marker, if the site has one, is all there is.
	default:
		return DeployStatus{}, err
	}
	hostChecked := false
	if c, ok := s.deployHostCheck(ctx, siteID, rev); ok {
		add(c)
		hostChecked = true
	}
	if c, ok := s.markerCheck(ctx, siteID, rev); ok {
		add(c)
	} else if err != nil && !hostChecked {
		return DeployStatus{}, err
	}
	err = s.withSiteRepo(
		siteID,
		"cache deploy status",
		func(_ *gitsync.Repo, current string, _ fs.FS) error {
			if current != out.Rev {
				return nil
			}
			s.overviewMu.Lock()
			defer s.overviewMu.Unlock()
			cache, err := s.readOverviewCache(siteID)
			if err != nil {
				return err
			}
			if s.deployApplied == nil {
				s.deployApplied = map[string]uint64{}
			}
			if s.deployApplied[siteID] > sequence {
				return nil
			}
			cache.Deploy = &DeploySnapshot{Status: out, CheckedAt: s.now()}
			if err := s.writeOverviewCache(siteID, cache); err != nil {
				return err
			}
			s.deployApplied[siteID] = sequence
			return nil
		},
	)
	if err != nil {
		return DeployStatus{}, err
	}

	return out, nil
}
