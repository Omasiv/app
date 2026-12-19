package deploy

import (
	"context"
	"net/url"
	"strconv"
	"time"
)

// NetlifyID is the stable ID of the Netlify provider.
const NetlifyID = "netlify"

// netlifyAPI is Netlify's API root.
const netlifyAPI = "https://api.netlify.com/api/v1"

// Netlify reads sites and deploys from Netlify's API (REST, bearer token).
//
// Confirmed against Netlify's official OpenAPI Go client (github.com/netlify/open-api/v3, v3.1.1, 2026-12-17):
// GET /user, GET /sites, GET /sites/{site_id}/deploys, the Bearer header, and the deploy fields used
// here. The only build-log path is POST /builds/{build_id}/log, a write, so Log returns
// ErrLogsUnavailable. Not confirmed: the deploy state values, which the spec does not enumerate.
//
// The official client is not imported: its models pull in 51 packages, its porcelain 75 (including
// the MongoDB BSON driver), against the 3 endpoints used here.
type Netlify struct{ c client }

// NewNetlify returns the Netlify provider. base is "" for the public API; tests pass a fake.
func NewNetlify(base string) *Netlify {
	if base == "" {
		base = netlifyAPI
	}
	return &Netlify{c: newClient(base)}
}

func (n *Netlify) ID() string   { return NetlifyID }
func (n *Netlify) Name() string { return "Netlify" }

func (n *Netlify) Verify(ctx context.Context, token, _ string) ([]Account, error) {
	var u struct {
		ID       string `json:"id"`
		FullName string `json:"full_name"`
		Email    string `json:"email"`
	}
	if err := n.c.getJSON(ctx, token, "/user", nil, &u); err != nil {
		return nil, err
	}
	return userAccount(u.ID, u.FullName, u.Email)
}

type netlifySite struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	SSLURL      string `json:"ssl_url"`
	URL         string `json:"url"`
	AccountSlug string `json:"account_slug"`
}

func (n *Netlify) Projects(ctx context.Context, token, _ string) ([]Project, error) {
	var sites []netlifySite
	if err := n.c.getJSON(ctx, token, "/sites", url.Values{"filter": {"all"}}, &sites); err != nil {
		return nil, err
	}
	out := make([]Project, 0, len(sites))
	for _, s := range sites {
		u := s.SSLURL
		if u == "" {
			u = s.URL
		}
		out = append(out, Project{ID: s.ID, Name: s.Name, Account: s.AccountSlug, URL: u})
	}
	return out, nil
}

type netlifyDeploy struct {
	ID        string    `json:"id"`
	State     string    `json:"state"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	Branch    string    `json:"branch"`
	CommitRef string    `json:"commit_ref"`
	SSLURL    string    `json:"ssl_url"`
	URL       string    `json:"deploy_ssl_url"`
}

func (n *Netlify) Builds(ctx context.Context, token, project string, limit int) ([]Build, error) {
	var ds []netlifyDeploy
	q := url.Values{"per_page": {strconv.Itoa(limit)}}
	if err := n.c.getJSON(ctx, token, "/sites/"+url.PathEscape(project)+"/deploys", q, &ds); err != nil {
		return nil, err
	}
	out := make([]Build, 0, len(ds))
	for _, d := range ds {
		stage, status := netlifyStage(d.State)
		u := d.URL
		if u == "" {
			u = d.SSLURL
		}
		out = append(out, Build{
			ID: d.ID, Created: d.CreatedAt, Trigger: TriggerUnknown,
			Branch: d.Branch, CommitHash: d.CommitRef, Message: d.Title,
			Stage: stage, Status: status, URL: u,
		})
	}
	return out, nil
}

// netlifyStage maps Netlify's deploy state to the shared stage and status.
func netlifyStage(state string) (stage, status string) {
	switch state {
	case "new", "enqueued", "retrying":
		return StageQueue, StatusActive
	case "building":
		return StageBuild, StatusActive
	case "processing":
		return StageDeploy, StatusActive
	case "ready":
		return StageDeploy, StatusSuccess
	case "error":
		return StageBuild, StatusFailure
	case "cancelled", "canceled":
		return StageBuild, StatusCancel
	}
	return StageBuild, StatusActive
}

func (n *Netlify) Log(context.Context, string, string, string, int) ([]string, int, error) {
	return nil, 0, ErrLogsUnavailable
}
