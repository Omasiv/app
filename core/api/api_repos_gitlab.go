package api

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/webxsid/pressroom/core/hosts"
)

// listGitLabProjects lists the projects a GitLab sign-in account can push to (Developer access or more).
// GitLab has no app installations: the user token reaches what the user can, so there is no install link.
func (s *Service) listGitLabProjects(
	ctx context.Context,
	a Account,
	access string,
) (RepositoryList, error) {
	list, more, err := s.gl.Projects(ctx, access, maxRepositories)
	if err != nil {
		if errors.Is(err, hosts.ErrUnauthorized) {
			return RepositoryList{}, fmt.Errorf(
				"%w: GitLab no longer accepts the sign-in of account %q; sign in again",
				ErrAuth,
				a.Label,
			)
		}
		return RepositoryList{}, fmt.Errorf("api: list repositories: %w", err)
	}
	s.mu.Lock()
	added := map[string]bool{}
	for _, site := range s.sites {
		added[githubRepoKey(site.RepoURL)] = true
	}
	s.mu.Unlock()
	repos := make([]Repository, 0, len(list))
	for _, r := range list {
		repos = append(repos, Repository{
			FullName: r.FullName, CloneURL: r.CloneURL, HTMLURL: r.HTMLURL, DefaultBranch: r.DefaultBranch,
			Private: r.Private, Archived: r.Archived, CanPush: r.CanPush, Added: added[githubRepoKey(r.CloneURL)],
		})
	}
	sort.SliceStable(
		repos,
		func(i, j int) bool { return strings.ToLower(repos[i].FullName) < strings.ToLower(repos[j].FullName) },
	)
	return RepositoryList{Repositories: repos, Truncated: more}, nil
}
