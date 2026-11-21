package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/hosts"
	"github.com/webxsid/pressroom/core/secrets"
)

func TestCloudflareDeployHost(t *testing.T) {
	s, site, shas := historySite(t, false)
	status := "failure"
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(401)
			w.Write([]byte(`{"success":false}`))
			return
		}
		switch r.URL.Path {
		case "/accounts":
			w.Write([]byte(`{"success":true,"result":[{"id":"acc","name":"Me"}]}`))
		case "/accounts/acc/pages/projects":
			w.Write(
				[]byte(`{"success":true,"result":[{"name":"blog","subdomain":"blog.pages.dev"}]}`),
			)
		case "/accounts/acc/pages/projects/blog/deployments":
			json.NewEncoder(w).
				Encode(map[string]any{"success": true, "result": []any{map[string]any{
					"id": "d1", "environment": "production", "created_on": "2026-11-21T10:00:00Z",
					"deployment_trigger": map[string]any{
						"type":     "github:push",
						"metadata": map[string]any{"commit_hash": shas[0]},
					},
					"latest_stage": map[string]any{"name": "build", "status": status},
				}}})
		case "/accounts/acc/pages/projects/blog/deployments/d1/history/logs":
			w.Write(
				[]byte(
					`{"success":true,"result":{"total":2,"data":[{"line":"a"},{"line":"Error: boom"}]}}`,
				),
			)
		default:
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(api.Close)
	s.deployProviders = newDeployProviders(hosts.NewCloudflare(api.URL, nil))
	ctx := context.Background()

	if err := s.SaveDeployHostToken(ctx, DeployHostCloudflare, "bad", ""); err == nil {
		t.Fatal("bad token accepted")
	}
	if err := s.SaveDeployHostToken(ctx, DeployHostCloudflare, "tok", ""); err != nil {
		t.Fatal(err)
	}
	ps, err := s.ListDeployHostProjects(ctx, DeployHostCloudflare)
	if err != nil || len(ps) != 1 || ps[0].Project != "blog" {
		t.Fatalf("projects = %+v, %v", ps, err)
	}
	if err := s.LinkDeployHost(site.ID, DeployHostLink{Host: DeployHostCloudflare, AccountID: "acc", Project: "blog"}); err != nil {
		t.Fatal(err)
	}
	st, err := s.DeployStatus(ctx, site.ID, shas[0])
	var cf *DeployCheck
	for i := range st.Checks {
		if st.Checks[i].Name == "Cloudflare Pages" {
			cf = &st.Checks[i]
		}
	}
	if err != nil || cf == nil || cf.State != "failure" || cf.LogsID != "d1" ||
		st.State != "failure" {
		t.Fatalf("status = %+v, %v", st, err)
	}
	lg, err := s.DeployLog(ctx, site.ID, "d1")
	if err != nil || len(lg.Lines) != 2 || !strings.Contains(lg.Lines[1], "boom") {
		t.Fatalf("log = %+v, %v", lg, err)
	}
	info, _ := s.GetDeployHost(site.ID)
	if len(info.Hosts) != 1 || !info.Hosts[0].HasToken || info.Link == nil {
		t.Fatalf("info = %+v", info)
	}
	if err := s.UnlinkDeployHost(site.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeployLog(ctx, site.ID, "d1"); err == nil {
		t.Fatal("log after unlink")
	}
	_ = secrets.ErrNotFound
}

func TestCloudflareWorkerBuilds(t *testing.T) {
	s, site, shas := historySite(t, false)
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/accounts/acc/builds/workers/tag1/builds":
			json.NewEncoder(w).
				Encode(map[string]any{"success": true, "result": []any{map[string]any{
					"build_uuid": "b1", "status": "stopped", "build_outcome": "failure", "created_on": "2026-11-21T10:00:00Z",
					"build_trigger_metadata": map[string]any{
						"commit_hash": shas[0],
						"branch":      "main",
					},
				}}})
		case "/accounts/acc/builds/builds/b1/logs":
			w.Write(
				[]byte(`{"success":true,"result":{"lines":[{"line":"x"},{"line":"Error: nope"}]}}`),
			)
		default:
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(api.Close)
	s.deployProviders = newDeployProviders(hosts.NewCloudflare(api.URL, nil))
	s.store.Set(deployTokenKey(DeployHostCloudflare), "tok")
	ctx := context.Background()
	if err := s.LinkDeployHost(site.ID, DeployHostLink{Host: DeployHostCloudflare, AccountID: "acc", Project: "w", Kind: "worker", Tag: "tag1"}); err != nil {
		t.Fatal(err)
	}
	st, err := s.DeployStatus(ctx, site.ID, shas[0])
	if err != nil || st.State != "failure" || len(st.Checks) == 0 ||
		st.Checks[len(st.Checks)-1].Name != "Cloudflare Workers" {
		t.Fatalf("status = %+v, %v", st, err)
	}
	lg, err := s.DeployLog(ctx, site.ID, "b1")
	if err != nil || len(lg.Lines) != 2 || lg.Lines[1] != "Error: nope" {
		t.Fatalf("log = %+v, %v", lg, err)
	}
}

func TestDeployHistoryListsRuns(t *testing.T) {
	s, site, shas := historySite(t, false)
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"success": true, "result": []any{
			map[string]any{
				"id":         "d2",
				"created_on": "2026-11-21T10:00:00Z",
				"deployment_trigger": map[string]any{
					"type": "github:push",
					"metadata": map[string]any{
						"commit_hash":    shas[0],
						"commit_message": "Publish\n\nbody",
					},
				},
				"latest_stage": map[string]any{"name": "build", "status": "failure"},
			},
			map[string]any{
				"id":         "d1",
				"created_on": "2026-11-20T10:00:00Z",
				"deployment_trigger": map[string]any{
					"type":     "ad_hoc",
					"metadata": map[string]any{},
				},
				"latest_stage": map[string]any{"name": "deploy", "status": "success"},
			},
		}})
	}))
	t.Cleanup(api.Close)
	s.deployProviders = newDeployProviders(hosts.NewCloudflare(api.URL, nil))
	ctx := context.Background()
	if h, err := s.GetDeployHistory(ctx, site.ID); err != nil || h.Linked || len(h.Runs) != 0 {
		t.Fatalf("unlinked = %+v, %v", h, err)
	}
	s.store.Set(deployTokenKey(DeployHostCloudflare), "tok")
	if err := s.LinkDeployHost(site.ID, DeployHostLink{Host: DeployHostCloudflare, AccountID: "acc", Project: "blog"}); err != nil {
		t.Fatal(err)
	}
	h, err := s.GetDeployHistory(ctx, site.ID)
	if err != nil || len(h.Runs) != 2 || h.Runs[0].State != "failure" ||
		h.Runs[0].Message != "Publish" ||
		h.Runs[0].Trigger != "push" ||
		h.Runs[1].State != "success" ||
		h.Runs[1].Trigger != "direct upload" {
		t.Fatalf("history = %+v, %v", h, err)
	}
}

func TestRefreshDeployStatusFeedsTheOverview(t *testing.T) {
	s, site, shas := historySite(t, false)
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"success": true, "result": []any{map[string]any{
			"id": "d1", "environment": "production", "created_on": "2026-11-21T10:00:00Z",
			"deployment_trigger": map[string]any{
				"type":     "github:push",
				"metadata": map[string]any{"commit_hash": shas[0]},
			},
			"latest_stage": map[string]any{"name": "build", "status": "failure"},
		}}})
	}))
	t.Cleanup(api.Close)
	s.deployProviders = newDeployProviders(hosts.NewCloudflare(api.URL, nil))
	ctx := context.Background()
	if ok, err := s.RefreshDeployStatus(ctx, ""); ok || err != nil {
		t.Fatalf("unlinked refresh = %v, %v", ok, err)
	}
	s.store.Set(deployTokenKey(DeployHostCloudflare), "tok")
	if err := s.LinkDeployHost(site.ID, DeployHostLink{Host: DeployHostCloudflare, AccountID: "acc", Project: "blog"}); err != nil {
		t.Fatal(err)
	}
	if ok, err := s.RefreshDeployStatus(ctx, ""); !ok || err != nil {
		t.Fatalf("refresh = %v, %v", ok, err)
	}
	o, err := s.SiteOverview(site.ID)
	if err != nil || o.Deploy == nil || o.Deploy.Status.State != "failure" {
		t.Fatalf("overview deploy = %+v, %v", o.Deploy, err)
	}
}

// stubProvider is a second host: it shows that a new adapter is all a host needs.
type stubProvider struct{ builds []hosts.DeployBuild }

func (stubProvider) ID() string           { return "stub" }
func (stubProvider) Name() string         { return "Stub" }
func (stubProvider) AccountLabel() string { return "" }
func (stubProvider) AccountHelp() string  { return "" }
func (stubProvider) TokenHelp() string    { return "any" }
func (stubProvider) Verify(_ context.Context, token, _ string) error {
	if token != "ok" {
		return ErrAuth
	}
	return nil
}

func (stubProvider) Accounts(context.Context, string, string) ([]deployAccount, error) {
	return []deployAccount{{ID: "a", Name: "A"}}, nil
}

func (stubProvider) Projects(
	_ context.Context,
	_ string,
	a deployAccount,
) ([]DeployHostProject, error) {
	return []DeployHostProject{
		{AccountID: a.ID, AccountName: a.Name, Project: "site", Kind: "site"},
	}, nil
}
func (stubProvider) Normalize(l *DeployHostLink) error { return nil }
func (p stubProvider) Builds(context.Context, string, DeployHostLink) ([]hosts.DeployBuild, error) {
	return p.builds, nil
}

func (stubProvider) Log(
	context.Context,
	string,
	DeployHostLink,
	string,
	int,
) ([]string, int, error) {
	return []string{"hello"}, 1, nil
}
func (stubProvider) CheckName(DeployHostLink) string       { return "Stub deploys" }
func (stubProvider) Label(DeployHostLink) string           { return "Stub site" }
func (stubProvider) URL(_ DeployHostLink, b string) string { return "https://stub.example/" + b }
func (stubProvider) Err(err error) error                   { return err }

func TestAnotherDeployHostNeedsOnlyAnAdapter(t *testing.T) {
	s, site, shas := historySite(t, false)
	s.deployProviders["stub"] = stubProvider{
		builds: []hosts.DeployBuild{
			{
				ID:          "b1",
				Environment: "production",
				CommitHash:  shas[0],
				Stage:       "deploy",
				Status:      "success",
				Trigger:     "push",
				Created:     time.Now(),
			},
		},
	}
	ctx := context.Background()
	info, _ := s.GetDeployHost(site.ID)
	if len(info.Hosts) != 2 || info.Hosts[1].ID != "stub" {
		t.Fatalf("hosts = %+v", info.Hosts)
	}
	if err := s.SaveDeployHostToken(ctx, "stub", "bad", ""); err == nil {
		t.Fatal("bad token accepted")
	}
	if err := s.SaveDeployHostToken(ctx, "stub", "ok", ""); err != nil {
		t.Fatal(err)
	}
	if ps, err := s.ListDeployHostProjects(ctx, "stub"); err != nil || len(ps) != 1 {
		t.Fatalf("projects = %+v, %v", ps, err)
	}
	if err := s.LinkDeployHost(site.ID, DeployHostLink{Host: "stub", AccountID: "a", Project: "site"}); err != nil {
		t.Fatal(err)
	}
	st, err := s.DeployStatus(ctx, site.ID, shas[0])
	var found bool
	for _, c := range st.Checks {
		if c.Name == "Stub deploys" && c.State == "success" && c.LogsID == "b1" {
			found = true
		}
	}
	if err != nil || !found {
		t.Fatalf("status = %+v, %v", st, err)
	}
	h, _ := s.GetDeployHistory(ctx, site.ID)
	if !h.Linked || h.HostName != "Stub" || h.Label != "Stub site" || len(h.Runs) != 1 ||
		h.Runs[0].State != "success" ||
		h.Runs[0].Trigger != "push" {
		t.Fatalf("history = %+v", h)
	}
	if lg, err := s.DeployLog(ctx, site.ID, "b1"); err != nil || lg.Lines[0] != "hello" {
		t.Fatalf("log = %+v, %v", lg, err)
	}
	if err := s.LinkDeployHost(site.ID, DeployHostLink{Host: "nope", Project: "x"}); err == nil {
		t.Fatal("unknown host linked")
	}
}
