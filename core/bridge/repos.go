package bridge

import (
	"context"

	"github.com/Omasiv/app/core/github"
	"github.com/Omasiv/app/core/gitlab"
	"github.com/Omasiv/app/core/wire"
)

// reposLimit is how many repositories a list carries before it is truncated (ADR 0098).
const reposLimit = 200

// GitHubRepositories lists the repositories the GitHub sign-in can reach through the app's installations. appSlug is the
// app's URL name, used for the install link; "" leaves it out.
func GitHubRepositories(token, appSlug string) *Reply {
	l, err := github.Repositories(context.Background(), newGitHubHTTP(), githubAPI, githubBase, token, appSlug, reposLimit)
	if err != nil {
		return failureReply(err)
	}
	out := wire.RepoList{Repositories: []wire.RepoChoice{}, Truncated: l.Truncated, InstallURL: l.InstallURL}
	for _, r := range l.Repositories {
		out.Repositories = append(out.Repositories, wire.RepoChoice{
			FullName: r.FullName, CloneURL: r.CloneURL, HTMLURL: r.HTMLURL, DefaultBranch: r.DefaultBranch,
			IsPrivate: r.Private, Archived: r.Archived, CanPush: r.CanPush,
		})
	}
	return &Reply{Value: encode(out)}
}

// GitLabRepositories lists the projects the GitLab sign-in can push to.
func GitLabRepositories(token string) *Reply {
	ps, truncated, err := gitlab.Projects(context.Background(), newGitLabHTTP(), gitlabBase, token, reposLimit)
	if err != nil {
		return failureReply(err)
	}
	out := wire.RepoList{Repositories: []wire.RepoChoice{}, Truncated: truncated}
	for _, p := range ps {
		out.Repositories = append(out.Repositories, wire.RepoChoice{
			FullName: p.FullName, CloneURL: p.CloneURL, HTMLURL: p.HTMLURL, DefaultBranch: p.DefaultBranch,
			IsPrivate: p.Private, Archived: p.Archived, CanPush: !p.Archived,
		})
	}
	return &Reply{Value: encode(out)}
}
