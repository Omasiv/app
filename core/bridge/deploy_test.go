package bridge

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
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

// deployLists serves a user and some projects for each host. It refuses any token but deployToken.
func deployLists(t *testing.T) (srv *httptest.Server, requests *atomic.Int32) {
	t.Helper()
	requests = &atomic.Int32{}
	bodies := map[string]string{
		"/netlify/user": `{"id":"u1","full_name":"Alice"}`,
		"/netlify/sites": `[{"id":"s2","name":"zebra","account_slug":"home"},{"id":"s1","name":"Blog","account_slug":"work"},` +
			`{"id":"s3","name":"apple","account_slug":"Work"}]`,
		"/vercel/v2/user":                   `{"user":{"id":"v1","username":"alice"}}`,
		"/vercel/v10/projects":              `{"projects":[]}`,
		"/cf/accounts":                      `{"success":true,"result":[{"id":"acc1","name":"Me"}]}`,
		"/cf/accounts/acc1/pages/projects":  `{"success":true,"result":[{"name":"blog"}]}`,
		"/cf/accounts/acc1/workers/scripts": `{"success":true,"result":[{"id":"api","tag":"tag1"}]}`,
	}
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Header.Get("Authorization") != "Bearer "+deployToken {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		body, ok := bodies[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	prev := newDeployRegistry
	newDeployRegistry = func() *deploy.Registry {
		return deploy.NewRegistry(deploy.NewNetlify(srv.URL+"/netlify"), deploy.NewVercel(srv.URL+"/vercel"),
			deploy.NewCloudflare(srv.URL+"/cf"))
	}
	t.Cleanup(func() { newDeployRegistry = prev })
	return srv, requests
}

func TestDeployAccountsAndProjects(t *testing.T) {
	deployLists(t)
	tests := []struct{ host, accounts, projects string }{
		{"netlify", `[{"id":"u1","name":"Alice"}]`,
			`[{"id":"s2","name":"zebra","account":"home","kind":""},{"id":"s3","name":"apple","account":"Work","kind":""},` +
				`{"id":"s1","name":"Blog","account":"work","kind":""}]`},
		{"vercel", `[{"id":"v1","name":"alice"}]`, `[]`},
		{"cloudflare-pages", `[{"id":"acc1","name":"Me"}]`,
			`[{"id":"worker/acc1/tag1","name":"api","account":"Me","kind":"worker"},` +
				`{"id":"pages/acc1/blog","name":"blog","account":"Me","kind":""}]`},
	}
	for _, tt := range tests {
		t.Run(tt.host, func(t *testing.T) {
			if r := DeployAccounts(tt.host, deployToken, ""); r.Code != "" || r.Value != tt.accounts {
				t.Errorf("accounts: %q %q %s", r.Code, r.Message, r.Value)
			}
			if r := DeployProjects(tt.host, deployToken, ""); r.Code != "" || r.Value != tt.projects {
				t.Errorf("projects: %q %q %s", r.Code, r.Message, r.Value)
			}
		})
	}
}

func TestDeployAccountsAndProjectsFailures(t *testing.T) {
	srv, requests := deployLists(t)
	const wrong = "the-wrong-token-value"
	calls := map[string]func(host, token, account string) *Reply{"accounts": DeployAccounts, "projects": DeployProjects}
	for name, call := range calls {
		for _, host := range []string{"netlify", "vercel", "cloudflare-pages"} {
			r := call(host, wrong, "")
			if r.Code != string(repo.CodeAuth) || strings.Contains(r.Message+r.DetailJSON, wrong) {
				t.Errorf("%s on %s, refused: %q %q", name, host, r.Code, r.Message)
			}
		}
		before := requests.Load()
		if r := call("nope", deployToken, ""); r.Code != string(repo.CodeInvalid) {
			t.Errorf("%s, unknown host: %q", name, r.Code)
		}
		if r := call("netlify", "", ""); r.Code != string(repo.CodeInvalid) {
			t.Errorf("%s, no token: %q", name, r.Code)
		}
		if requests.Load() != before {
			t.Errorf("%s: a bad call reached the host", name)
		}
	}
	srv.Close()
	for name, call := range calls {
		if r := call("netlify", deployToken, ""); r.Code != string(repo.CodeNetwork) || strings.Contains(r.Message, deployToken) {
			t.Errorf("%s, closed server: %q %q", name, r.Code, r.Message)
		}
	}
}
