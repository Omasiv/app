package deploy

import (
	"bufio"
	"context"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// VercelID is the stable ID of the Vercel provider.
const VercelID = "vercel"

const vercelAPI = "https://api.vercel.com"

// The versioned paths, confirmed against the OpenAPI spec in the vercel/sdk repository (2026-12-17):
// /v2/user, /v10/projects, /v7/deployments and /v3/deployments/{idOrUrl}/events.
const (
	vercelUserPath        = "/v2/user"
	vercelProjectsPath    = "/v10/projects"
	vercelDeploymentsPath = "/v7/deployments"
)

// Vercel reads projects and deployments from Vercel's REST API (bearer token). This covers the
// token's personal scope only: team projects need the team ID, which is not yet part of the
// Provider interface.
//
// Paths, field names, state and source values are from the OpenAPI spec. No live account has checked
// them yet; the real-host test does.
type Vercel struct{ c client }

// NewVercel returns the Vercel provider. base is "" for the public API; tests pass a fake.
func NewVercel(base string) *Vercel {
	if base == "" {
		base = vercelAPI
	}
	return &Vercel{c: newClient(base)}
}

func (v *Vercel) ID() string   { return VercelID }
func (v *Vercel) Name() string { return "Vercel" }

func (v *Vercel) Verify(ctx context.Context, token, _ string) ([]Account, error) {
	var out struct {
		User struct {
			ID       string `json:"id"`
			Username string `json:"username"`
			Email    string `json:"email"`
		} `json:"user"`
	}
	if err := v.c.getJSON(ctx, token, vercelUserPath, nil, &out); err != nil {
		return nil, err
	}
	return userAccount(out.User.ID, out.User.Username, out.User.Email)
}

type vercelProjects struct {
	Projects []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"projects"`
}

func (v *Vercel) Projects(ctx context.Context, token, _ string) ([]Project, error) {
	var page vercelProjects
	if err := v.c.getJSON(ctx, token, vercelProjectsPath, url.Values{"limit": {"100"}}, &page); err != nil {
		return nil, err
	}
	out := make([]Project, 0, len(page.Projects))
	for _, p := range page.Projects {
		out = append(out, Project{ID: p.ID, Name: p.Name})
	}
	return out, nil
}

type vercelDeployments struct {
	Deployments []struct {
		UID        string `json:"uid"`
		URL        string `json:"url"`
		Created    int64  `json:"created"` // milliseconds since the epoch
		State      string `json:"state"`
		ReadyState string `json:"readyState"`
		Source     string `json:"source"`
		GitSource  struct {
			SHA string `json:"sha"`
			Ref string `json:"ref"`
		} `json:"gitSource"`
	} `json:"deployments"`
}

func (v *Vercel) Builds(ctx context.Context, token, project string, limit int) ([]Build, error) {
	var page vercelDeployments
	q := url.Values{"projectId": {project}, "limit": {strconv.Itoa(limit)}}
	if err := v.c.getJSON(ctx, token, vercelDeploymentsPath, q, &page); err != nil {
		return nil, err
	}
	out := make([]Build, 0, len(page.Deployments))
	for _, d := range page.Deployments {
		stage, status := vercelStage(d.ReadyState)
		u := d.URL
		if u != "" && !strings.HasPrefix(u, "http") {
			u = "https://" + u
		}
		out = append(out, Build{
			ID:         d.UID,
			Created:    time.UnixMilli(d.Created),
			Trigger:    vercelTrigger(d.Source),
			Branch:     d.GitSource.Ref,
			CommitHash: d.GitSource.SHA,
			Stage:      stage,
			Status:     status,
			URL:        u,
		})
	}
	return out, nil
}

// vercelStage maps Vercel's readyState to the shared stage and status.
func vercelStage(readyState string) (stage, status string) {
	switch readyState {
	case "QUEUED", "INITIALIZING", "BLOCKED":
		return StageQueue, StatusActive
	case "BUILDING":
		return StageBuild, StatusActive
	case "DEPLOYING":
		return StageDeploy, StatusActive
	case "READY":
		return StageDeploy, StatusSuccess
	case "ERROR":
		return StageBuild, StatusFailure
	case "CANCELED":
		return StageBuild, StatusCancel
	case "DELETED":
		return StageBuild, StatusCancel
	}
	return StageBuild, StatusActive
}

// vercelTrigger maps the deployment's source to what started it.
func vercelTrigger(source string) string {
	switch source {
	case "git":
		return TriggerPush
	case "git-deploy-hook", "api-trigger-git-deploy":
		return TriggerHook
	case "cli", "drop":
		return TriggerUpload
	}
	return TriggerUnknown
}

type vercelEvent struct {
	Type    string `json:"type"`
	Text    string `json:"text"`
	Payload struct {
		Text string `json:"text"`
	} `json:"payload"`
}

// line returns the event's text: the top-level field, else the payload's (the spec has both).
func (e vercelEvent) line() string {
	if e.Text != "" {
		return e.Text
	}
	return e.Payload.Text
}

// Log returns the last tail lines of a deployment's build log. The events endpoint takes
// limit=-1 for all events; the lines are the text of the stdout and stderr events, in order.
func (v *Vercel) Log(ctx context.Context, token, project, build string, tail int) ([]string, int, error) {
	var events []vercelEvent
	path := "/v3/deployments/" + url.PathEscape(build) + "/events"
	if err := v.c.getJSON(ctx, token, path,
		url.Values{"limit": {"-1"}}, &events); err != nil {
		return nil, 0, err
	}
	var lines []string
	for _, e := range events {
		if e.Type != "stdout" && e.Type != "stderr" {
			continue
		}
		sc := bufio.NewScanner(strings.NewReader(e.line()))
		for sc.Scan() {
			lines = append(lines, sc.Text())
		}
	}
	total := len(lines)
	if tail > 0 && total > tail {
		lines = lines[total-tail:]
	}
	return lines, total, nil
}
