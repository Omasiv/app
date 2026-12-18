package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/Omasiv/app/core/repo"
)

// Repository is a repository the user can reach through an installation of the app (ADR 0098).
type Repository struct {
	FullName      string
	CloneURL      string
	HTMLURL       string
	DefaultBranch string
	Private       bool
	Archived      bool
	CanPush       bool
}

// RepoList is what the user can add. InstallURL is set when the user has no installation of the app.
type RepoList struct {
	Repositories []Repository
	Truncated    bool
	InstallURL   string
}

const (
	perPage     = 100
	maxPages    = 10
	maxInstalls = 20
)

// Repositories lists the repositories the token can reach through the app's installations, up to limit. slug is the
// app's URL name; "" leaves InstallURL empty.
func Repositories(ctx context.Context, hc *http.Client, api, base, token, slug string, limit int) (RepoList, error) {
	ids, err := installations(ctx, hc, api, token)
	if err != nil {
		return RepoList{}, err
	}
	out := RepoList{}
	if len(ids) == 0 {
		if slug != "" {
			out.InstallURL = base + "/apps/" + slug + "/installations/new"
		}
		return out, nil
	}
	seen := map[string]bool{}
	for i, id := range ids {
		if i == maxInstalls {
			out.Truncated = true
			break
		}
		repos, err := installationRepos(ctx, hc, api, token, id)
		if err != nil {
			return RepoList{}, err
		}
		for _, r := range repos {
			key := strings.ToLower(r.FullName)
			if seen[key] {
				continue
			}
			seen[key] = true
			out.Repositories = append(out.Repositories, r)
		}
	}
	sort.SliceStable(out.Repositories, func(i, j int) bool {
		return strings.ToLower(out.Repositories[i].FullName) < strings.ToLower(out.Repositories[j].FullName)
	})
	if len(out.Repositories) > limit {
		out.Repositories = out.Repositories[:limit]
		out.Truncated = true
	}
	return out, nil
}

// installations lists the ids of the app's installations the token can see.
func installations(ctx context.Context, hc *http.Client, api, token string) ([]int64, error) {
	var ids []int64
	for page := 1; page <= maxPages; page++ {
		var v struct {
			Installations []struct {
				ID int64 `json:"id"`
			} `json:"installations"`
		}
		if err := getJSON(ctx, hc, fmt.Sprintf("%s/user/installations?per_page=%d&page=%d", api, perPage, page), token, &v); err != nil {
			return nil, err
		}
		for _, in := range v.Installations {
			ids = append(ids, in.ID)
		}
		if len(v.Installations) < perPage {
			break
		}
	}
	return ids, nil
}

// installationRepos lists the repositories of one installation.
func installationRepos(ctx context.Context, hc *http.Client, api, token string, id int64) ([]Repository, error) {
	var out []Repository
	for page := 1; page <= maxPages; page++ {
		var v struct {
			Repositories []struct {
				FullName      string `json:"full_name"`
				CloneURL      string `json:"clone_url"`
				HTMLURL       string `json:"html_url"`
				DefaultBranch string `json:"default_branch"`
				Private       bool   `json:"private"`
				Archived      bool   `json:"archived"`
				Permissions   struct {
					Push bool `json:"push"`
				} `json:"permissions"`
			} `json:"repositories"`
		}
		u := fmt.Sprintf("%s/user/installations/%d/repositories?per_page=%d&page=%d", api, id, perPage, page)
		if err := getJSON(ctx, hc, u, token, &v); err != nil {
			return nil, err
		}
		for _, r := range v.Repositories {
			if r.FullName == "" || r.CloneURL == "" {
				continue
			}
			out = append(out, Repository{
				FullName: r.FullName, CloneURL: r.CloneURL, HTMLURL: r.HTMLURL, DefaultBranch: r.DefaultBranch,
				Private: r.Private, Archived: r.Archived, CanPush: r.Permissions.Push,
			})
		}
		if len(v.Repositories) < perPage {
			break
		}
	}
	return out, nil
}

// getJSON reads one GET answer into v. A refused token is auth; the body is never carried in an error.
func getJSON(ctx context.Context, hc *http.Client, u, token string, v any) error {
	status, body, err := do(ctx, hc, http.MethodGet, u, nil, token)
	if err != nil {
		return err
	}
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		return &repo.Error{Code: repo.CodeAuth, Err: errors.New("GitHub refused the token")}
	}
	if status != http.StatusOK {
		return statusError("list GitHub repositories", status)
	}
	if err := json.Unmarshal(body, v); err != nil {
		return &repo.Error{Code: repo.CodeNetwork, Err: errors.New("GitHub sent an unreadable list")}
	}
	return nil
}
