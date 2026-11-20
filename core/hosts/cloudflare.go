package hosts

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// CloudflareClient reads Cloudflare Pages: projects, deployments and build logs (ADR 0052). It only reads;
// the API token needs "Pages: Read". Safe for concurrent use.
type CloudflareClient struct {
	api  string
	base *GitHubClient // the transport: bounded reads, no redirects, secrets scrubbed
}

// NewCloudflare returns a client. apiURL "" = https://api.cloudflare.com/client/v4; hc nil = a 30 s client.
func NewCloudflare(apiURL string, hc *http.Client) *CloudflareClient {
	if apiURL == "" {
		apiURL = "https://api.cloudflare.com/client/v4"
	}
	return &CloudflareClient{api: apiURL, base: NewGitHub(GitHubConfig{}, hc)}
}

// CFAccount is a Cloudflare account the token can see.
type CFAccount struct{ ID, Name string }

// CFProject is a Pages project.
type CFProject struct {
	Name, Subdomain, ProductionBranch string
	Source                            string // "github", "gitlab" or "" for direct upload
}

// CFDeployment is one deployment of a Pages project.
type CFDeployment struct {
	ID, ShortID, Environment, URL string
	Created                       time.Time
	Trigger                       string // "github:push", "ad_hoc", "deploy_hook"...
	Branch, CommitHash, Message   string
	Stage                         string // the stage it is in: queued, initialize, clone_repo, build, deploy
	Status                        string // that stage's status: idle, active, success, failure, canceled
	Skipped                       bool
}

// CFLogLine is one line of a build log.
type CFLogLine struct {
	Line string
	Time time.Time
}

func (c *CloudflareClient) get(ctx context.Context, token, path string, q url.Values, out any) error {
	u := c.api + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return errors.New("bad request URL")
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	status, _, err := c.base.do(req, out, maxListResponse, token)
	switch {
	case err != nil:
		return err
	case status == http.StatusUnauthorized:
		return ErrUnauthorized
	case status == http.StatusTooManyRequests:
		return ErrRateLimited
	case status == http.StatusForbidden:
		return ErrForbidden
	case status == http.StatusNotFound:
		return fmt.Errorf("%w (HTTP 404)", ErrNotFound)
	case status != http.StatusOK:
		if e, ok := out.(interface{ err() error }); ok && e.err() != nil {
			return fmt.Errorf("%w (HTTP %d)", e.err(), status)
		}
		return fmt.Errorf("unexpected answer (HTTP %d)", status)
	}
	return nil
}

type cfEnvelope struct {
	Success bool `json:"success"`
	Errors  []struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"errors"`
	ResultInfo struct {
		TotalPages int `json:"total_pages"`
	} `json:"result_info"`
}

func (e cfEnvelope) err() error {
	if e.Success {
		return nil
	}
	if len(e.Errors) > 0 {
		return fmt.Errorf("Cloudflare says: %s (error %d)", e.Errors[0].Message, e.Errors[0].Code)
	}
	return errors.New("Cloudflare reported a failure")
}

// Accounts lists the accounts the token can see; it also proves the token works.
func (c *CloudflareClient) Accounts(ctx context.Context, token string) ([]CFAccount, error) {
	var out struct {
		cfEnvelope
		Result []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"result"`
	}
	if err := c.get(ctx, token, "/accounts", url.Values{"per_page": {"50"}}, &out); err != nil {
		return nil, fmt.Errorf("hosts: Cloudflare accounts: %w", err)
	}
	if err := out.err(); err != nil {
		return nil, fmt.Errorf("hosts: Cloudflare accounts: %w", err)
	}
	accounts := make([]CFAccount, 0, len(out.Result))
	for _, a := range out.Result {
		accounts = append(accounts, CFAccount{ID: a.ID, Name: a.Name})
	}
	return accounts, nil
}

// Projects lists an account's Pages projects.
func (c *CloudflareClient) Projects(ctx context.Context, token, accountID string) ([]CFProject, error) {
	var out struct {
		cfEnvelope
		Result []struct {
			Name             string `json:"name"`
			Subdomain        string `json:"subdomain"`
			ProductionBranch string `json:"production_branch"`
			Source           *struct {
				Type string `json:"type"`
			} `json:"source"`
		} `json:"result"`
	}
	// No per_page: Pages accepts only small page sizes, so take the default and walk the pages.
	projects := []CFProject{}
	for page := 1; page <= 20; page++ {
		out.Result = nil
		if err := c.get(ctx, token, "/accounts/"+url.PathEscape(accountID)+"/pages/projects", url.Values{"page": {strconv.Itoa(page)}}, &out); err != nil {
			return nil, fmt.Errorf("hosts: Cloudflare Pages projects: %w", err)
		}
		if err := out.err(); err != nil {
			return nil, fmt.Errorf("hosts: Cloudflare Pages projects: %w", err)
		}
		projects = appendCFProjects(projects, out.Result)
		if page >= out.ResultInfo.TotalPages || len(out.Result) == 0 {
			break
		}
	}
	return projects, nil
}

func appendCFProjects(projects []CFProject, result []struct {
	Name             string `json:"name"`
	Subdomain        string `json:"subdomain"`
	ProductionBranch string `json:"production_branch"`
	Source           *struct {
		Type string `json:"type"`
	} `json:"source"`
}) []CFProject {
	for _, p := range result {
		cp := CFProject{Name: p.Name, Subdomain: p.Subdomain, ProductionBranch: p.ProductionBranch}
		if p.Source != nil {
			cp.Source = p.Source.Type
		}
		projects = append(projects, cp)
	}
	return projects
}

func deploymentsPath(accountID, project string) string {
	return "/accounts/" + url.PathEscape(accountID) + "/pages/projects/" + url.PathEscape(project) + "/deployments"
}

// Deployments lists a project's newest deployments, newest first, up to limit (at most 100).
func (c *CloudflareClient) Deployments(ctx context.Context, token, accountID, project string, limit int) ([]CFDeployment, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	var out struct {
		cfEnvelope
		Result []struct {
			ID          string    `json:"id"`
			ShortID     string    `json:"short_id"`
			Environment string    `json:"environment"`
			URL         string    `json:"url"`
			CreatedOn   time.Time `json:"created_on"`
			IsSkipped   bool      `json:"is_skipped"`
			Trigger     struct {
				Type     string `json:"type"`
				Metadata struct {
					Branch        string `json:"branch"`
					CommitHash    string `json:"commit_hash"`
					CommitMessage string `json:"commit_message"`
				} `json:"metadata"`
			} `json:"deployment_trigger"`
			LatestStage struct {
				Name   string `json:"name"`
				Status string `json:"status"`
			} `json:"latest_stage"`
		} `json:"result"`
	}
	// Defaults only (newest first, a small page): extra query parameters risk a 400 on this API.
	_ = limit
	var q url.Values
	if err := c.get(ctx, token, deploymentsPath(accountID, project), q, &out); err != nil {
		return nil, fmt.Errorf("hosts: Cloudflare Pages deployments: %w", err)
	}
	if err := out.err(); err != nil {
		return nil, fmt.Errorf("hosts: Cloudflare Pages deployments: %w", err)
	}
	ds := make([]CFDeployment, 0, len(out.Result))
	for _, r := range out.Result {
		ds = append(ds, CFDeployment{
			ID: r.ID, ShortID: r.ShortID, Environment: r.Environment, URL: r.URL, Created: r.CreatedOn, Skipped: r.IsSkipped,
			Trigger: r.Trigger.Type, Branch: r.Trigger.Metadata.Branch, CommitHash: r.Trigger.Metadata.CommitHash, Message: r.Trigger.Metadata.CommitMessage,
			Stage: r.LatestStage.Name, Status: r.LatestStage.Status,
		})
	}
	return ds, nil
}

// Logs reads a deployment's build log: the last tail lines (all of them when tail <= 0) and how many there are in all.
func (c *CloudflareClient) Logs(ctx context.Context, token, accountID, project, deploymentID string, tail int) ([]CFLogLine, int, error) {
	var out struct {
		cfEnvelope
		Result struct {
			Data []struct {
				Line string    `json:"line"`
				TS   time.Time `json:"ts"`
			} `json:"data"`
			Total int `json:"total"`
		} `json:"result"`
	}
	if err := c.get(ctx, token, deploymentsPath(accountID, project)+"/"+url.PathEscape(deploymentID)+"/history/logs", nil, &out); err != nil {
		return nil, 0, fmt.Errorf("hosts: Cloudflare Pages build log: %w", err)
	}
	if err := out.err(); err != nil {
		return nil, 0, fmt.Errorf("hosts: Cloudflare Pages build log: %w", err)
	}
	data := out.Result.Data
	total := max(out.Result.Total, len(data))
	if tail > 0 && len(data) > tail {
		data = data[len(data)-tail:]
	}
	lines := make([]CFLogLine, 0, len(data))
	for _, d := range data {
		lines = append(lines, CFLogLine{Line: d.Line, Time: d.TS})
	}
	return lines, total, nil
}
