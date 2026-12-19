package deploy

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Omasiv/app/core/repo"
)

// fake serves the host API for one test. want maps a path to its JSON body; the token must be
// the bearer token given.
func fake(t *testing.T, token string, want map[string]any) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer "+token {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		body, ok := want[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func codeOf(err error) repo.Code {
	var re *repo.Error
	if errors.As(err, &re) {
		return re.Code
	}
	return ""
}

func TestRegistryRejectsDuplicates(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("duplicate provider accepted")
		}
	}()
	NewRegistry(NewNetlify(""), NewNetlify(""))
}

func TestRegistryListsProviders(t *testing.T) {
	r := NewRegistry(NewVercel(""), NewNetlify(""))
	if got := strings.Join(r.IDs(), ","); got != "netlify,vercel" {
		t.Fatalf("IDs = %s", got)
	}
	if r.Get("netlify") == nil || r.Get("nope") != nil {
		t.Fatal("Get returned the wrong provider")
	}
}

func TestNetlifyProjectsAndBuilds(t *testing.T) {
	srv := fake(t, "tok", map[string]any{
		"/api/v1/sites": []map[string]any{{
			"id": "s1", "name": "blog", "ssl_url": "https://blog.netlify.app", "account_slug": "me",
		}},
		"/api/v1/sites/s1/deploys": []map[string]any{
			{"id": "d2", "state": "ready", "title": "Post", "created_at": "2026-12-17T10:00:00Z",
				"branch": "main", "commit_ref": "abc123", "deploy_ssl_url": "https://d2--blog.netlify.app"},
			{"id": "d1", "state": "error", "created_at": "2026-12-17T09:00:00Z"},
		},
	})
	n := NewNetlify(srv.URL + "/api/v1")
	ps, err := n.Projects(context.Background(), "tok", "")
	if err != nil || len(ps) != 1 || ps[0].ID != "s1" || ps[0].URL != "https://blog.netlify.app" {
		t.Fatalf("Projects = %+v, %v", ps, err)
	}
	bs, err := n.Builds(context.Background(), "tok", "s1", 10)
	if err != nil || len(bs) != 2 {
		t.Fatalf("Builds = %+v, %v", bs, err)
	}
	if bs[0].Stage != StageDeploy || bs[0].Status != StatusSuccess || bs[0].CommitHash != "abc123" {
		t.Fatalf("ready build = %+v", bs[0])
	}
	if bs[1].Status != StatusFailure || bs[1].Stage != StageBuild {
		t.Fatalf("error build = %+v", bs[1])
	}
	if !bs[0].Created.Equal(time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)) {
		t.Fatalf("created = %v", bs[0].Created)
	}
}

func TestNetlifyLogsAreUnavailable(t *testing.T) {
	_, _, err := NewNetlify("").Log(context.Background(), "t", "s", "d", 10)
	if !errors.Is(err, ErrLogsUnavailable) {
		t.Fatalf("Log = %v, want ErrLogsUnavailable", err)
	}
}

func TestBadTokenIsAuthCode(t *testing.T) {
	srv := fake(t, "right", map[string]any{"/api/v1/user": map[string]any{"id": "u1"}})
	_, err := NewNetlify(srv.URL+"/api/v1").Verify(context.Background(), "wrong", "")
	if codeOf(err) != repo.CodeAuth {
		t.Fatalf("Verify with a wrong token: code %q, err %v", codeOf(err), err)
	}
	if _, err := NewNetlify(srv.URL+"/api/v1").Verify(context.Background(), "right", ""); err != nil {
		t.Fatalf("Verify with the right token: %v", err)
	}
}

func TestMissingSiteIsNotFoundCode(t *testing.T) {
	srv := fake(t, "tok", map[string]any{})
	_, err := NewNetlify(srv.URL+"/api/v1").Builds(context.Background(), "tok", "gone", 5)
	if codeOf(err) != repo.CodeNotFound {
		t.Fatalf("code = %q, err %v", codeOf(err), err)
	}
}

func TestVercelBuildsAndStages(t *testing.T) {
	srv := fake(t, "tok", map[string]any{
		"/v7/deployments": map[string]any{"deployments": []map[string]any{
			{"uid": "dpl_1", "url": "blog-abc.vercel.app", "created": 1797501600000, "readyState": "READY",
				"source": "git", "gitSource": map[string]any{"sha": "f00", "ref": "main"}},
			{"uid": "dpl_2", "url": "blog-def.vercel.app", "created": 1797501500000, "readyState": "ERROR",
				"source": "cli"},
		}},
	})
	bs, err := NewVercel(srv.URL).Builds(context.Background(), "tok", "prj", 10)
	if err != nil || len(bs) != 2 {
		t.Fatalf("Builds = %+v, %v", bs, err)
	}
	if bs[0].Stage != StageDeploy || bs[0].Status != StatusSuccess || bs[0].Trigger != TriggerPush {
		t.Fatalf("ready git build = %+v", bs[0])
	}
	if bs[0].URL != "https://blog-abc.vercel.app" || bs[0].CommitHash != "f00" || bs[0].Branch != "main" {
		t.Fatalf("ready build fields = %+v", bs[0])
	}
	if bs[1].Status != StatusFailure || bs[1].Trigger != TriggerUpload {
		t.Fatalf("error cli build = %+v", bs[1])
	}
}

func TestVercelLogTailsStdoutAndStderr(t *testing.T) {
	srv := fake(t, "tok", map[string]any{
		"/v3/deployments/dpl_1/events": []map[string]any{
			{"type": "command", "payload": map[string]any{"text": "npm run build"}},
			{"type": "stdout", "payload": map[string]any{"text": "line one\nline two"}},
			{"type": "stderr", "payload": map[string]any{"text": "line three"}},
		},
	})
	lines, total, err := NewVercel(srv.URL).Log(context.Background(), "tok", "prj", "dpl_1", 2)
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || len(lines) != 2 || lines[0] != "line two" || lines[1] != "line three" {
		t.Fatalf("lines = %v, total = %d", lines, total)
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	_ = json.NewEncoder(w).Encode(v)
}

func TestVerifyReturnsTheUser(t *testing.T) {
	tests := []struct {
		name string
		path string
		body map[string]any
		host func(base string) Provider
		want Account
		code repo.Code
	}{
		{"netlify", "/user", map[string]any{"id": "u1", "full_name": "Alice", "email": "alice@example.com"},
			func(b string) Provider { return NewNetlify(b) }, Account{"u1", "Alice"}, ""},
		{"netlify with no name", "/user", map[string]any{"id": "u1", "email": "alice@example.com"},
			func(b string) Provider { return NewNetlify(b) }, Account{"u1", "alice@example.com"}, ""},
		{"netlify with no id", "/user", map[string]any{"full_name": "Alice"},
			func(b string) Provider { return NewNetlify(b) }, Account{}, repo.CodeNetwork},
		{"vercel", "/v2/user", map[string]any{"user": map[string]any{"id": "v1", "username": "alice"}},
			func(b string) Provider { return NewVercel(b) }, Account{"v1", "alice"}, ""},
		{"vercel with no id", "/v2/user", map[string]any{"user": map[string]any{}},
			func(b string) Provider { return NewVercel(b) }, Account{}, repo.CodeNetwork},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.host(fake(t, "tok", map[string]any{tt.path: tt.body}).URL).Verify(context.Background(), "tok", "")
			if tt.code != "" {
				if codeOf(err) != tt.code {
					t.Fatalf("Verify = %+v, %v", got, err)
				}
				return
			}
			if err != nil || len(got) != 1 || got[0] != tt.want {
				t.Fatalf("Verify = %+v, %v", got, err)
			}
		})
	}
}

func TestVercelProjectsHaveNoAccountName(t *testing.T) {
	srv := fake(t, "tok", map[string]any{"/v10/projects": map[string]any{
		"projects": []map[string]any{{"id": "prj_1", "name": "blog", "accountId": "acc_x"}}}})
	ps, err := NewVercel(srv.URL).Projects(context.Background(), "tok", "")
	if err != nil || len(ps) != 1 || ps[0].ID != "prj_1" || ps[0].Name != "blog" || ps[0].Account != "" {
		t.Fatalf("projects = %+v, %v", ps, err)
	}
}
