package hosts

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// GitLabConfig is how to reach GitLab and which OAuth application to sign in to.
type GitLabConfig struct {
	ClientID string // "" = sign-in is off
	Host     string // the git host accounts are for; "" = gitlab.com
	LoginURL string // "" = https://gitlab.com
	APIURL   string // "" = https://gitlab.com/api/v4
}

// gitlabScope is what the sign-in asks for: the API read-only (who you are, your projects, pipelines)
// and git over HTTPS, read and write.
const gitlabScope = "read_api read_repository write_repository"

// GitLabClient is a client for GitLab's OAuth device flow (gitlab.com, ADR 0051). It uses no client secret:
// the application is registered as not confidential. Safe for concurrent use.
type GitLabClient struct {
	cfg  GitLabConfig
	base *GitHubClient // the transport: form posts, bounded reads, no redirects, secrets scrubbed
}

// NewGitLab returns a client. hc nil = a client with a 30 s timeout.
func NewGitLab(cfg GitLabConfig, hc *http.Client) *GitLabClient {
	if cfg.Host == "" {
		cfg.Host = "gitlab.com"
	}
	if cfg.LoginURL == "" {
		cfg.LoginURL = "https://gitlab.com"
	}
	if cfg.APIURL == "" {
		cfg.APIURL = "https://gitlab.com/api/v4"
	}
	return &GitLabClient{
		cfg: cfg,
		base: NewGitHub(
			GitHubConfig{
				ClientID: cfg.ClientID,
				Host:     cfg.Host,
				LoginURL: cfg.LoginURL,
				APIURL:   cfg.APIURL,
			},
			hc,
		),
	}
}

// Host is the git host this client signs in to ("gitlab.com").
func (g *GitLabClient) Host() string { return g.cfg.Host }

// Configured reports whether a client ID was given.
func (g *GitLabClient) Configured() bool { return g.cfg.ClientID != "" }

func (g *GitLabClient) wrap(err error) error {
	var api *APIError
	if errors.As(err, &api) && api.Host == "" {
		api.Host = "GitLab"
	}
	return err
}

// StartDevice asks GitLab for a device code and the user code to show.
func (g *GitLabClient) StartDevice(ctx context.Context) (DeviceCode, error) {
	if !g.Configured() {
		return DeviceCode{}, ErrNotConfigured
	}
	var out struct {
		oauthError
		DeviceCode      string `json:"device_code"`
		UserCode        string `json:"user_code"`
		VerificationURI string `json:"verification_uri"`
		ExpiresIn       int64  `json:"expires_in"`
		Interval        int64  `json:"interval"`
	}
	status, err := g.base.post(
		ctx,
		"/oauth/authorize_device",
		url.Values{"client_id": {g.cfg.ClientID}, "scope": {gitlabScope}},
		&out,
	)
	if err != nil {
		return DeviceCode{}, fmt.Errorf("hosts: start GitLab sign-in: %w", err)
	}
	if err := out.err(status); err != nil {
		return DeviceCode{}, fmt.Errorf("hosts: start GitLab sign-in: %w", g.wrap(err))
	}
	if out.DeviceCode == "" || out.UserCode == "" || out.VerificationURI == "" {
		return DeviceCode{}, errors.New("hosts: start GitLab sign-in: the answer had no code")
	}
	if out.Interval <= 0 {
		out.Interval = 5
	}
	return DeviceCode{
		DeviceCode: out.DeviceCode, UserCode: out.UserCode, VerificationURI: out.VerificationURI,
		ExpiresIn: time.Duration(
			out.ExpiresIn,
		) * time.Second, Interval: time.Duration(out.Interval) * time.Second,
	}, nil
}

// PollDevice asks once whether the user has finished. ErrPending and ErrSlowDown mean ask again.
func (g *GitLabClient) PollDevice(ctx context.Context, deviceCode string) (Token, error) {
	if !g.Configured() {
		return Token{}, ErrNotConfigured
	}
	t, err := g.token(
		ctx,
		url.Values{
			"client_id":   {g.cfg.ClientID},
			"device_code": {deviceCode},
			"grant_type":  {deviceGrant},
		},
	)
	if err != nil {
		return Token{}, fmt.Errorf("hosts: GitLab sign-in: %w", err)
	}
	return t, nil
}

// Refresh trades a refresh token for a new pair. GitLab invalidates the old pair when it answers, so the
// caller must save the result before anything else.
func (g *GitLabClient) Refresh(ctx context.Context, refreshToken string) (Token, error) {
	if !g.Configured() {
		return Token{}, ErrNotConfigured
	}
	if refreshToken == "" {
		return Token{}, ErrBadRefresh
	}
	t, err := g.token(
		ctx,
		url.Values{
			"client_id":     {g.cfg.ClientID},
			"grant_type":    {"refresh_token"},
			"refresh_token": {refreshToken},
		},
	)
	var api *APIError
	if errors.As(err, &api) && api.Code == "invalid_grant" {
		return Token{}, ErrBadRefresh // used, revoked or expired
	}
	if err != nil {
		return Token{}, fmt.Errorf("hosts: refresh GitLab token: %w", err)
	}
	return t, nil
}

func (g *GitLabClient) token(ctx context.Context, form url.Values) (Token, error) {
	var out struct {
		oauthError
		Access    string `json:"access_token"`
		Refresh   string `json:"refresh_token"`
		ExpiresIn int64  `json:"expires_in"`
	}
	status, err := g.base.post(ctx, "/oauth/token", form, &out)
	if err != nil {
		return Token{}, err
	}
	if err := out.err(status, form.Get("device_code"), form.Get("refresh_token")); err != nil {
		return Token{}, g.wrap(err)
	}
	if out.Access == "" {
		return Token{}, errors.New("the answer had no token")
	}
	return Token{
		Access:    out.Access,
		Refresh:   out.Refresh,
		ExpiresIn: time.Duration(out.ExpiresIn) * time.Second,
	}, nil
}

func (g *GitLabClient) get(
	ctx context.Context,
	access, path string,
	q url.Values,
	out any,
) (http.Header, error) {
	u := g.cfg.APIURL + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	if access != "" {
		req.Header.Set("Authorization", "Bearer "+access)
	}
	req.Header.Set("Accept", "application/json")
	status, h, err := g.base.do(req, out, maxListResponse, access)
	if err != nil {
		return nil, err
	}
	switch status {
	case http.StatusOK:
		return h, nil
	case http.StatusUnauthorized:
		return nil, ErrUnauthorized
	case http.StatusTooManyRequests:
		return nil, ErrRateLimited
	case http.StatusForbidden:
		return nil, ErrForbidden
	case http.StatusNotFound:
		return nil, fmt.Errorf("%w (HTTP 404)", ErrNotFound)
	}
	return nil, fmt.Errorf("unexpected answer (HTTP %d)", status)
}

// User asks GitLab who the access token belongs to. Login is the user name; ID is GitLab's numeric ID.
func (g *GitLabClient) User(ctx context.Context, accessToken string) (User, error) {
	var out struct {
		Username  string `json:"username"`
		ID        int64  `json:"id"`
		AvatarURL string `json:"avatar_url"`
	}
	if _, err := g.get(ctx, accessToken, "/user", nil, &out); err != nil {
		return User{}, fmt.Errorf("hosts: GitLab user: %w", err)
	}
	if out.Username == "" || out.ID == 0 {
		return User{}, errors.New("hosts: GitLab user: the answer had no user")
	}
	avatar := out.AvatarURL
	if !strings.HasPrefix(avatar, "https://") {
		avatar = "" // gravatar and relative uploads are not shown
	}
	return User{Login: out.Username, ID: out.ID, AvatarURL: avatar}, nil
}

// Projects lists the projects the user is a member of with at least Developer access (they can push),
// most recently active first, up to limit; more reports that there were others.
func (g *GitLabClient) Projects(
	ctx context.Context,
	accessToken string,
	limit int,
) (_ []Repository, more bool, _ error) {
	var repos []Repository
	for page := 1; ; page++ {
		var out []struct {
			ID                int64  `json:"id"`
			PathWithNamespace string `json:"path_with_namespace"`
			Path              string `json:"path"`
			HTTPURL           string `json:"http_url_to_repo"`
			WebURL            string `json:"web_url"`
			DefaultBranch     string `json:"default_branch"`
			Visibility        string `json:"visibility"`
			Archived          bool   `json:"archived"`
			Namespace         struct {
				FullPath string `json:"full_path"`
			} `json:"namespace"`
		}
		h, err := g.get(ctx, accessToken, "/projects", url.Values{
			"membership": {"true"}, "min_access_level": {"30"}, "order_by": {"last_activity_at"},
			"per_page": {strconv.Itoa(perPage)}, "page": {strconv.Itoa(page)},
		}, &out)
		if err != nil {
			return nil, false, fmt.Errorf("hosts: GitLab projects: %w", err)
		}
		for _, p := range out {
			if len(repos) == limit {
				return repos, true, nil
			}
			repos = append(repos, Repository{
				ID: p.ID, FullName: p.PathWithNamespace, Owner: p.Namespace.FullPath, Name: p.Path,
				CloneURL: p.HTTPURL, HTMLURL: p.WebURL, DefaultBranch: p.DefaultBranch,
				Private: p.Visibility != "public", Archived: p.Archived, CanPush: !p.Archived,
			})
		}
		if h.Get("X-Next-Page") == "" || len(out) == 0 {
			return repos, false, nil
		}
	}
}

func projectPath(project string) string { return "/projects/" + url.PathEscape(project) }

// Commits lists the newest commits on branch that change path ("" = any), up to limit (at most 100);
// more reports that there are older ones. project is the full path, "group/subgroup/name".
func (g *GitLabClient) Commits(
	ctx context.Context,
	access, project, branch, path string,
	limit int,
) (_ []Commit, more bool, _ error) {
	if limit <= 0 || limit > perPage {
		limit = perPage
	}
	var raw []struct {
		ID            string    `json:"id"`
		Message       string    `json:"message"`
		AuthorName    string    `json:"author_name"`
		CommittedDate time.Time `json:"committed_date"`
		AuthoredDate  time.Time `json:"authored_date"`
		WebURL        string    `json:"web_url"`
	}
	q := url.Values{"ref_name": {branch}, "per_page": {strconv.Itoa(limit + 1)}}
	if path != "" {
		q.Set("path", path)
	}
	if _, err := g.get(ctx, access, projectPath(project)+"/repository/commits", q, &raw); err != nil {
		return nil, false, fmt.Errorf("hosts: list commits: %w", err)
	}
	if len(raw) > limit {
		raw, more = raw[:limit], true
	}
	out := make([]Commit, 0, len(raw))
	for _, r := range raw {
		when := r.AuthoredDate
		if when.IsZero() {
			when = r.CommittedDate
		}
		out = append(
			out,
			Commit{
				SHA:        r.ID,
				Message:    strings.TrimSpace(r.Message),
				AuthorName: r.AuthorName,
				HTMLURL:    r.WebURL,
				Date:       when,
			},
		)
	}
	return out, more, nil
}

// Checks lists what ran on a commit: the jobs of its pipeline and statuses other services posted
// (GitLab Pages shows up as the pipeline's "pages" job). GitLab needs no separate permission for
// them, so denied is always empty.
func (g *GitLabClient) Checks(
	ctx context.Context,
	access, project, sha string,
) (checks []Check, denied []string, _ error) {
	var raw []struct {
		Name        string `json:"name"`
		Status      string `json:"status"`
		TargetURL   string `json:"target_url"`
		Description string `json:"description"`
	}
	if _, err := g.get(ctx, access, projectPath(project)+"/repository/commits/"+url.PathEscape(sha)+"/statuses", url.Values{"per_page": {"100"}}, &raw); err != nil {
		return nil, nil, fmt.Errorf("hosts: commit statuses: %w", err)
	}
	for _, r := range raw {
		state := "neutral"
		switch r.Status {
		case "success":
			state = "success"
		case "failed":
			state = "failure"
		case "created", "pending", "running", "waiting_for_resource", "preparing", "scheduled":
			state = "pending"
		}
		checks = append(
			checks,
			Check{
				Name:   r.Name,
				State:  state,
				URL:    r.TargetURL,
				Detail: strings.TrimSpace(r.Description),
			},
		)
	}
	return checks, nil, nil
}
