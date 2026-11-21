package hosts

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ErrForbidden is a request the token may not make: for a GitHub App, a
// permission the app wasn't given.
var ErrForbidden = errors.New("hosts: the token may not do this")

// ErrRateLimited: the host's API limit is used up for now; try again later.
var ErrRateLimited = errors.New(
	"hosts: GitHub's API limit is used up for now; try again in a while",
)

// ErrNotFound is a repository, branch or commit the host doesn't have (or
// won't show this token).
var ErrNotFound = errors.New("hosts: not found")

// Commit is one commit, as GitHub lists it.
type Commit struct {
	SHA, Message, AuthorName, AuthorLogin, AvatarURL, HTMLURL string
	Date                                                      time.Time
}

// get fetches one JSON answer. access "" sends no token (public repositories).
func (g *GitHubClient) get(ctx context.Context, access, path string, q url.Values, out any) error {
	u := g.cfg.APIURL + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return errors.New("bad request URL")
	}
	if access != "" {
		req.Header.Set("Authorization", "Bearer "+access)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", apiVersion)
	status, h, err := g.do(req, out, maxListResponse, access)
	switch {
	case err != nil:
		return err
	case status == http.StatusUnauthorized:
		return ErrUnauthorized
	case status == http.StatusTooManyRequests,
		status == http.StatusForbidden && h != nil && (h.Get("X-Ratelimit-Remaining") == "0" || h.Get("Retry-After") != ""):
		return ErrRateLimited
	case status == http.StatusForbidden:
		return ErrForbidden
	case status == http.StatusNotFound || status == http.StatusUnprocessableEntity:
		return fmt.Errorf("%w (HTTP %d)", ErrNotFound, status)
	case status != http.StatusOK:
		return fmt.Errorf("unexpected answer (HTTP %d)", status)
	}
	return nil
}

func repoPath(owner, repo string) string {
	return "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(repo)
}

// Commits lists the newest commits on branch that change path, up to limit
// (at most 100); more reports that there are older ones.
func (g *GitHubClient) Commits(
	ctx context.Context,
	access, owner, repo, branch, path string,
	limit int,
) (_ []Commit, more bool, _ error) {
	if limit <= 0 || limit > perPage {
		limit = perPage
	}
	var raw []struct {
		SHA     string `json:"sha"`
		HTMLURL string `json:"html_url"`
		Commit  struct {
			Message string `json:"message"`
			Author  struct {
				Name string    `json:"name"`
				Date time.Time `json:"date"`
			} `json:"author"`
		} `json:"commit"`
		Author *struct {
			Login     string `json:"login"`
			AvatarURL string `json:"avatar_url"`
		} `json:"author"`
	}
	q := url.Values{"sha": {branch}, "path": {path}, "per_page": {fmt.Sprint(limit + 1)}}
	if err := g.get(ctx, access, repoPath(owner, repo)+"/commits", q, &raw); err != nil {
		return nil, false, fmt.Errorf("hosts: list commits: %w", err)
	}
	if len(raw) > limit {
		raw, more = raw[:limit], true
	}
	out := make([]Commit, 0, len(raw))
	for _, r := range raw {
		c := Commit{
			SHA:        r.SHA,
			HTMLURL:    r.HTMLURL,
			Message:    r.Commit.Message,
			AuthorName: r.Commit.Author.Name,
			Date:       r.Commit.Author.Date,
		}
		if r.Author != nil {
			c.AuthorLogin, c.AvatarURL = r.Author.Login, r.Author.AvatarURL
		}
		out = append(out, c)
	}
	return out, more, nil
}

// Check is one status or check run on a commit: a deploy, a build, a test.
type Check struct {
	Name   string
	State  string // pending, success, failure, or neutral (skipped, cancelled...)
	URL    string
	Detail string
}

// Checks lists a commit's commit statuses (posted by Netlify, Vercel,
// Cloudflare Pages and others) and check runs (GitHub Actions, Pages).
// Either list may be refused for lack of permission; denied names them.
func (g *GitHubClient) Checks(
	ctx context.Context,
	access, owner, repo, sha string,
) (checks []Check, denied []string, _ error) {
	var st struct {
		Statuses []struct {
			Context     string `json:"context"`
			State       string `json:"state"`
			TargetURL   string `json:"target_url"`
			Description string `json:"description"`
		} `json:"statuses"`
	}
	base := repoPath(owner, repo) + "/commits/" + url.PathEscape(sha)
	switch err := g.get(ctx, access, base+"/status", nil, &st); {
	case errors.Is(err, ErrForbidden):
		denied = append(denied, "commit statuses")
	case err != nil:
		return nil, nil, fmt.Errorf("hosts: commit statuses: %w", err)
	}
	for _, s := range st.Statuses {
		state := s.State
		if state == "error" {
			state = "failure"
		}
		checks = append(
			checks,
			Check{Name: s.Context, State: state, URL: s.TargetURL, Detail: s.Description},
		)
	}
	var runs struct {
		CheckRuns []struct {
			Name       string `json:"name"`
			Status     string `json:"status"`
			Conclusion string `json:"conclusion"`
			HTMLURL    string `json:"html_url"`
			Output     struct {
				Title string `json:"title"`
			} `json:"output"`
		} `json:"check_runs"`
	}
	switch err := g.get(ctx, access, base+"/check-runs", url.Values{"per_page": {"100"}}, &runs); {
	case errors.Is(err, ErrForbidden):
		denied = append(denied, "checks")
	case err != nil:
		return nil, nil, fmt.Errorf("hosts: check runs: %w", err)
	}
	for _, r := range runs.CheckRuns {
		state := "pending"
		if r.Status == "completed" {
			switch r.Conclusion {
			case "success":
				state = "success"
			case "failure", "timed_out", "action_required", "startup_failure":
				state = "failure"
			default:
				state = "neutral"
			}
		}
		checks = append(
			checks,
			Check{
				Name:   r.Name,
				State:  state,
				URL:    r.HTMLURL,
				Detail: strings.TrimSpace(r.Output.Title),
			},
		)
	}
	return checks, denied, nil
}
