package bridge

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/deploy"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

const deployToken = "test-deploy-token"

// deployHost serves a Netlify site's deploys and a Vercel project's deployments from one test server. It refuses any
// token but deployToken, as the real hosts do.
func deployHost(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+deployToken {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/sites/site1/deploys":
			// A failed preview is newest; the publish branch's last build is a success behind it.
			_, _ = w.Write([]byte(`[
				{"id":"d3","state":"error","branch":"preview","title":"Try a theme","created_at":"2026-12-18T09:00:00Z","commit_ref":"ccc"},
				{"id":"d2","state":"ready","branch":"main","title":"Fix links","created_at":"2026-12-17T10:00:00Z","commit_ref":"bbb","deploy_ssl_url":"https://site.example"}
			]`))
		case "/sites/site2/deploys":
			_, _ = w.Write([]byte(`[
				{"id":"d9","state":"building","branch":"main","title":"Publish","created_at":"2026-12-18T11:00:00Z","commit_ref":"ddd"}
			]`))
		case "/sites/site3/deploys":
			_, _ = w.Write([]byte(`[{"id":"d1","state":"error","branch":"main","title":"Broken build","created_at":"2026-12-16T08:00:00Z","commit_ref":"aaa"}]`))
		case "/sites/empty/deploys":
			_, _ = w.Write([]byte(`[]`))
		case "/v7/deployments":
			_, _ = w.Write([]byte(`{"deployments":[
				{"uid":"v1","readyState":"READY","created":1797580800000,"source":"git","url":"site.vercel.app","gitSource":{"ref":"main","sha":"eee"}}
			]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// useDeployHosts points the app's deploy hosts at srv for one test.
func useDeployHosts(t *testing.T, srv *httptest.Server) {
	t.Helper()
	prev := newDeployRegistry
	newDeployRegistry = func() *deploy.Registry {
		return deploy.NewRegistry(deploy.NewNetlify(srv.URL), deploy.NewVercel(srv.URL))
	}
	t.Cleanup(func() { newDeployRegistry = prev })
}

func decodeDeploy(t *testing.T, r *Reply) wire.DeployStatus {
	t.Helper()
	var out wire.DeployStatus
	if err := json.Unmarshal([]byte(r.Value), &out); err != nil {
		t.Fatalf("decode %q: %v", r.Value, err)
	}
	return out
}

func TestDeployStatusReadsThePublishBranchNotAPreview(t *testing.T) {
	srv := deployHost(t)
	useDeployHosts(t, srv)
	r := DeployStatus("netlify", deployToken, "site1", "main")
	if r.Code != "" {
		t.Fatalf("code %q: %s", r.Code, r.Message)
	}
	got := decodeDeploy(t, r)
	want := wire.DeployStatus{
		Host: "netlify", Known: true, BuildID: "d2", Stage: deploy.StageDeploy, Status: deploy.StatusSuccess,
		Branch: "main", CommitHash: "bbb", CommitMessage: "Fix links", CreatedAt: "2026-12-17T10:00:00Z",
		URL: "https://site.example",
	}
	if got != want {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

func TestDeployStatusMapsStatuses(t *testing.T) {
	srv := deployHost(t)
	useDeployHosts(t, srv)
	tests := []struct {
		name, host, project, branch string
		wantStatus, wantStage       string
		wantKnown                   bool
	}{
		{"a running build", "netlify", "site2", "main", deploy.StatusActive, deploy.StageBuild, true},
		{"a failed build", "netlify", "site3", "main", deploy.StatusFailure, deploy.StageBuild, true},
		{"vercel ready", "vercel", "proj", "main", deploy.StatusSuccess, deploy.StageDeploy, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := DeployStatus(tt.host, deployToken, tt.project, tt.branch)
			if r.Code != "" {
				t.Fatalf("code %q: %s", r.Code, r.Message)
			}
			got := decodeDeploy(t, r)
			if got.Known != tt.wantKnown || got.Status != tt.wantStatus || got.Stage != tt.wantStage {
				t.Fatalf("got known=%v status=%q stage=%q", got.Known, got.Status, got.Stage)
			}
		})
	}
}

func TestDeployStatusWithNoBuildOnTheBranchIsNotAnError(t *testing.T) {
	srv := deployHost(t)
	useDeployHosts(t, srv)
	tests := []struct {
		name, project, branch string
	}{
		{"a project with no builds", "empty", "main"},
		{"a branch with no build", "site1", "release"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := DeployStatus("netlify", deployToken, tt.project, tt.branch)
			if r.Code != "" {
				t.Fatalf("code %q: %s", r.Code, r.Message)
			}
			got := decodeDeploy(t, r)
			if got.Known || !strings.Contains(got.Message, "No builds of "+tt.branch) {
				t.Fatalf("got known=%v message=%q", got.Known, got.Message)
			}
		})
	}
}

func TestDeployStatusRejectsBadInput(t *testing.T) {
	srv := deployHost(t)
	useDeployHosts(t, srv)
	tests := []struct {
		name, host, project, branch string
	}{
		{"unknown host", "nope", "site1", "main"},
		{"no project", "netlify", "", "main"},
		{"no branch", "netlify", "site1", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := DeployStatus(tt.host, deployToken, tt.project, tt.branch)
			if r.Code != string(repo.CodeInvalid) {
				t.Fatalf("code %q, want invalid: %s", r.Code, r.Message)
			}
		})
	}
}

func TestDeployStatusNeverPutsTheTokenInAnError(t *testing.T) {
	srv := deployHost(t)
	useDeployHosts(t, srv)
	const wrong = "the-wrong-token-value"
	r := DeployStatus("netlify", wrong, "site1", "main")
	if r.Code == "" {
		t.Fatalf("a refused token gave no error")
	}
	if strings.Contains(r.Message, wrong) {
		t.Fatalf("the error carries the token: %q", r.Message)
	}
}
