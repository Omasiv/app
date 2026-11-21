package api

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/hosts"
)

// ErrAppNotInstalled: the GitHub App cannot reach the repository. Either it
// does not exist or the app is not installed on it; GitHub answers both the
// same way.
var ErrAppNotInstalled = errors.New("the GitHub App is not installed on this repository")

// maxRepositories bounds how many repositories ListRepositories returns.
const maxRepositories = 1000

// Repository is a repository the account can reach.
type Repository struct {
	FullName      string `json:"fullName"` // "owner/name"
	CloneURL      string `json:"cloneUrl"`
	HTMLURL       string `json:"htmlUrl"`
	DefaultBranch string `json:"defaultBranch"`
	Private       bool   `json:"private"`
	Archived      bool   `json:"archived"`
	CanPush       bool   `json:"canPush"` // false = the site can be read but not published
	Added         bool   `json:"added"`   // a site already uses this repository (another may still be added from a folder)
}

// RepositoryList is what ListRepositories returns.
type RepositoryList struct {
	Repositories []Repository `json:"repositories"` // sorted by name ignoring case; never null
	InstallURL   string       `json:"installUrl"`   // where to install the app on more repositories; "" if unknown
	Truncated    bool         `json:"truncated"`    // there were more than could be listed
}

// ListRepositories lists the repositories a GitHub sign-in account can reach
// through the app's installations. Accounts with a pasted token are
// ErrNotImplemented: their repository URL is typed in.
func (s *Service) ListRepositories(ctx context.Context, accountID string) (RepositoryList, error) {
	s.mu.Lock()
	a, ok := s.accounts[accountID]
	s.mu.Unlock()
	if !ok {
		return RepositoryList{}, fmt.Errorf("api: account %s: %w", accountID, ErrNotFound)
	}
	if a.Auth != AuthGitHubApp && a.Auth != AuthGitLab {
		return RepositoryList{}, fmt.Errorf(
			"api: listing repositories for account %q: %w (type the repository URL instead)",
			a.Label,
			ErrNotImplemented,
		)
	}
	access, err := s.freshToken(ctx, a)
	if err != nil {
		return RepositoryList{}, err
	}
	if a.Auth == AuthGitLab {
		return s.listGitLabProjects(ctx, a, access)
	}
	signInAgain := func(err error) error {
		if errors.Is(err, hosts.ErrUnauthorized) {
			return fmt.Errorf(
				"%w: GitHub no longer accepts the sign-in of account %q; sign in again",
				ErrAuth,
				a.Label,
			)
		}
		return fmt.Errorf("api: list repositories: %w", err)
	}
	installs, truncated, err := s.gh.Installations(ctx, access)
	if err != nil {
		return RepositoryList{}, signInAgain(err)
	}
	seen := map[int64]bool{}
	repos := []Repository{}
	for _, in := range installs {
		budget := maxRepositories - len(repos)
		if budget <= 0 {
			truncated = true
			break
		}
		list, more, err := s.gh.InstallationRepos(ctx, access, in.ID, budget)
		if err != nil {
			return RepositoryList{}, signInAgain(err)
		}
		truncated = truncated || more
		for _, r := range list {
			if seen[r.ID] {
				continue
			}
			seen[r.ID] = true
			repos = append(repos, Repository{
				FullName: r.FullName, CloneURL: r.CloneURL, HTMLURL: r.HTMLURL, DefaultBranch: r.DefaultBranch,
				Private: r.Private, Archived: r.Archived, CanPush: r.CanPush,
			})
		}
	}

	s.mu.Lock()
	added := map[string]bool{}
	for _, site := range s.sites {
		added[githubRepoKey(site.RepoURL)] = true
	}
	s.mu.Unlock()
	for i := range repos {
		repos[i].Added = added[githubRepoKey(repos[i].CloneURL)]
	}
	sort.SliceStable(repos, func(i, j int) bool {
		return strings.ToLower(repos[i].FullName) < strings.ToLower(repos[j].FullName)
	})
	return RepositoryList{
		Repositories: repos,
		InstallURL:   s.gh.InstallURL(),
		Truncated:    truncated,
	}, nil
}

// githubRepoKey is repoKey with the path case folded: GitHub's owner and
// repository names are not case sensitive.
func githubRepoKey(raw string) string { return strings.ToLower(repoKey(raw)) }

// explainNotInstalled turns a refusal or "not found" for a GitHub sign-in
// account into ErrAppNotInstalled when the app is provably not installed on
// the repository. Anything else returns err as is.
func (s *Service) explainNotInstalled(
	ctx context.Context,
	a *Account,
	repoURL string,
	err error,
) error {
	if a == nil || a.Auth != AuthGitHubApp ||
		!(errors.Is(err, ErrAuth) || errors.Is(err, gitsync.ErrRepoNotFound)) {
		return err
	}
	if s.provablyNotInstalled(ctx, *a, repoURL) {
		return &notInstalledError{
			repo:       parseRepoURL(repoURL).path,
			installURL: s.gh.InstallURL(),
			err:        err,
		}
	}
	return err
}

// requireInstalled refuses a repository a GitHub sign-in account can read but
// the app is provably not installed on: GitHub serves public repositories to
// any user token, so reading works and publishing would not. Other accounts,
// and any doubt, pass.
func (s *Service) requireInstalled(ctx context.Context, a *Account, repoURL string) error {
	if a == nil || a.Auth != AuthGitHubApp || !s.provablyNotInstalled(ctx, *a, repoURL) {
		return nil
	}
	return &notInstalledError{
		repo:       parseRepoURL(repoURL).path,
		installURL: s.gh.InstallURL(),
		readable:   true,
	}
}

// provablyNotInstalled reports whether the app is certainly not installed on
// the repository: no installation on its owner, or the owner's installation
// covers selected repositories and its full list lacks this one. Any failure
// to check, or a list cut short, is false.
func (s *Service) provablyNotInstalled(ctx context.Context, a Account, repoURL string) bool {
	owner, _, ok := strings.Cut(parseRepoURL(repoURL).path, "/")
	if !ok || owner == "" {
		return false
	}
	access, err := s.freshToken(ctx, a)
	if err != nil {
		return false
	}
	installs, truncated, err := s.gh.Installations(ctx, access)
	if err != nil {
		return false
	}
	var mine *hosts.Installation
	for i := range installs {
		if strings.EqualFold(installs[i].Account, owner) {
			mine = &installs[i]
		}
	}
	switch {
	case mine == nil:
		return !truncated
	case mine.AllRepositories:
		return false
	}
	repos, more, err := s.gh.InstallationRepos(ctx, access, mine.ID, maxRepositories)
	if err != nil || more {
		return false
	}
	key := githubRepoKey(repoURL)
	for _, r := range repos {
		if githubRepoKey(r.CloneURL) == key {
			return false
		}
	}
	return true
}

// notInstalledError is ErrAppNotInstalled with the repository, the install
// link and the original failure (which may also be ErrAuth).
type notInstalledError struct {
	repo, installURL string
	readable         bool  // git could read it; only publishing would fail
	err              error // the original failure; nil when readable
}

func (e *notInstalledError) Error() string {
	msg := e.repo + " was not found, or the GitHub App is not installed on it"
	if e.readable {
		msg = "the GitHub App is not installed on " + e.repo + ", so changes could not be published"
	}
	if e.installURL != "" {
		msg += "; install it at " + e.installURL
	}
	if e.readable {
		return msg + ", or add the site without an account to read it only"
	}
	return msg + " (" + e.err.Error() + ")"
}

func (e *notInstalledError) Is(target error) bool { return target == ErrAppNotInstalled }
func (e *notInstalledError) Unwrap() error        { return e.err }
