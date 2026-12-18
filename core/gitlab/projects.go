package gitlab

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/Omasiv/app/core/repo"
)

// Project is a project the signed-in user can push to (ADR 0098).
type Project struct {
	FullName      string
	CloneURL      string
	HTMLURL       string
	DefaultBranch string
	Private       bool
	Archived      bool
}

// Projects lists the projects the token can push to (Developer access or more), most recently active first, up to
// limit. truncated reports that there were more. Archived projects are listed but cannot be pushed to.
func Projects(ctx context.Context, hc *http.Client, base, token string, limit int) (_ []Project, truncated bool, _ error) {
	const pageSize = 100
	var out []Project
	sortProjects := func() {
		sort.SliceStable(out, func(i, j int) bool { return strings.ToLower(out[i].FullName) < strings.ToLower(out[j].FullName) })
	}
	for page := 1; page <= maxPages; page++ {
		status, body, err := do(ctx, hc, http.MethodGet, base+"/api/v4/projects?"+url.Values{
			"membership": {"true"}, "min_access_level": {"30"}, "order_by": {"last_activity_at"},
			"per_page": {strconv.Itoa(pageSize)}, "page": {strconv.Itoa(page)},
		}.Encode(), nil, token)
		if err != nil {
			return nil, false, err
		}
		if status == http.StatusUnauthorized || status == http.StatusForbidden {
			return nil, false, &repo.Error{Code: repo.CodeAuth, Err: errors.New("GitLab refused the token")}
		}
		if status != http.StatusOK {
			return nil, false, statusError("list GitLab projects", status)
		}
		var page0 []struct {
			PathWithNamespace string `json:"path_with_namespace"`
			HTTPURL           string `json:"http_url_to_repo"`
			WebURL            string `json:"web_url"`
			DefaultBranch     string `json:"default_branch"`
			Visibility        string `json:"visibility"`
			Archived          bool   `json:"archived"`
		}
		if err := json.Unmarshal(body, &page0); err != nil {
			return nil, false, &repo.Error{Code: repo.CodeNetwork, Err: errors.New("GitLab sent an unreadable list")}
		}
		for _, p := range page0 {
			if len(out) == limit {
				sortProjects()
				return out, true, nil
			}
			out = append(out, Project{
				FullName: p.PathWithNamespace, CloneURL: p.HTTPURL, HTMLURL: p.WebURL, DefaultBranch: p.DefaultBranch,
				Private: p.Visibility != "public", Archived: p.Archived,
			})
		}
		if len(page0) < pageSize {
			break
		}
	}
	sortProjects()
	return out, false, nil
}

// maxPages bounds how many pages of projects are read.
const maxPages = 10
