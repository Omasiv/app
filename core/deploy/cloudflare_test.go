package deploy

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/repo"
)

// cfFake answers the Cloudflare paths the provider reads, each under the v4 base. Paths not in
// want answer 404, as the real API does for an unknown project. A number is answered as that status.
func cfFake(t *testing.T, token string, want map[string]any) *Cloudflare {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+token {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		body, ok := want[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		if status, ok := body.(int); ok {
			http.Error(w, "no", status)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		writeJSON(w, body)
	}))
	t.Cleanup(srv.Close)
	return NewCloudflare(srv.URL)
}

func ok(result any) map[string]any {
	return map[string]any{"success": true, "errors": []any{}, "result": result,
		"result_info": map[string]any{"total_pages": 1}}
}

func TestCloudflareProjectsListPagesAndWorkers(t *testing.T) {
	cf := cfFake(t, "tok", map[string]any{
		"/accounts": ok([]any{map[string]any{"id": "acc1", "name": "Me"}}),
		"/accounts/acc1/pages/projects": ok([]any{
			map[string]any{"name": "blog", "subdomain": "blog.pages.dev"},
		}),
		"/accounts/acc1/workers/scripts": ok([]any{
			map[string]any{"id": "site-worker", "tag": "tag1"},
		}),
	})
	ps, err := cf.Projects(context.Background(), "tok", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(ps) != 2 || ps[0].ID != "pages/acc1/blog" || ps[1].ID != "worker/acc1/tag1" || ps[1].Name != "site-worker" ||
		ps[0].Account != "Me" || ps[0].Kind != "" || ps[1].Kind != KindWorker {
		t.Fatalf("projects = %+v", ps)
	}
}

func TestCloudflarePagesBuildsAndLogs(t *testing.T) {
	cf := cfFake(t, "tok", map[string]any{
		"/accounts/acc1/pages/projects/blog/deployments": ok([]any{
			map[string]any{"id": "d2", "created_on": "2026-12-17T10:00:00Z",
				"deployment_trigger": map[string]any{"type": "push",
					"metadata": map[string]any{"branch": "main", "commit_hash": "abc", "commit_message": "Post"}},
				"latest_stage": map[string]any{"name": "deploy", "status": "success"}},
			map[string]any{"id": "d1", "created_on": "2026-12-17T09:00:00Z",
				"deployment_trigger": map[string]any{"type": "ad_hoc"},
				"latest_stage":       map[string]any{"name": "build", "status": "failure"}},
		}),
		"/accounts/acc1/pages/projects/blog/deployments/d1/history/logs": ok(map[string]any{
			"total": 4,
			"data":  []any{"one", "two", "three"},
		}),
	})
	id := "pages/acc1/blog"
	bs, err := cf.Builds(context.Background(), "tok", id, 1)
	if err != nil || len(bs) != 1 {
		t.Fatalf("Builds (limit 1) = %+v, %v", bs, err)
	}
	if bs[0].Stage != StageDeploy || bs[0].Status != StatusSuccess || bs[0].Trigger != TriggerPush || bs[0].CommitHash != "abc" {
		t.Fatalf("newest build = %+v", bs[0])
	}
	lines, total, err := cf.Log(context.Background(), "tok", id, "d1", 2)
	if err != nil || total != 4 || len(lines) != 2 || lines[0] != "two" || lines[1] != "three" {
		t.Fatalf("Log = %v, total %d, %v", lines, total, err)
	}
}

func TestCloudflareWorkerBuildsAndLogs(t *testing.T) {
	cf := cfFake(t, "tok", map[string]any{
		"/accounts/acc1/builds/workers/tag1/builds": ok([]any{
			map[string]any{"build_uuid": "u1", "build_outcome": "success", "created_on": "2026-12-17T10:00:00Z",
				"build_trigger_metadata": map[string]any{"branch": "main", "commit_hash": "f00"}},
		}),
		"/accounts/acc1/builds/builds/u1/logs": ok([]any{
			map[string]any{"line": "built"}, "plain", []any{1797501600000, "pair"},
		}),
	})
	bs, err := cf.Builds(context.Background(), "tok", "worker/acc1/tag1", 10)
	if err != nil || len(bs) != 1 || bs[0].Stage != StageDeploy || bs[0].Status != StatusSuccess {
		t.Fatalf("worker builds = %+v, %v", bs, err)
	}
	lines, total, err := cf.Log(context.Background(), "tok", "worker/acc1/tag1", "u1", 0)
	if err != nil || total != 3 || lines[0] != "built" || lines[1] != "plain" || lines[2] != "pair" {
		t.Fatalf("worker log = %v, %d, %v", lines, total, err)
	}
}

func TestCloudflareEnvelopeFailureIsNetworkWithMessage(t *testing.T) {
	cf := cfFake(t, "tok", map[string]any{
		"/accounts/acc1/pages/projects/blog/deployments": map[string]any{
			"success": false, "errors": []any{map[string]any{"code": 7003, "message": "no such project"}},
		},
	})
	_, err := cf.Builds(context.Background(), "tok", "pages/acc1/blog", 5)
	var re *repo.Error
	if !errors.As(err, &re) || re.Code != repo.CodeNetwork {
		t.Fatalf("err = %v, want a network error", err)
	}
}

func TestCloudflareRefusedTokenIsAuth(t *testing.T) {
	cf := cfFake(t, "right", map[string]any{})
	_, err := cf.Verify(context.Background(), "wrong", "")
	var re *repo.Error
	if !errors.As(err, &re) || re.Code != repo.CodeAuth {
		t.Fatalf("Verify = %v, want auth", err)
	}
}

func TestCloudflareRejectsBadProjectID(t *testing.T) {
	cf := NewCloudflare("http://unused")
	if _, err := cf.Builds(context.Background(), "tok", "blog", 5); err == nil {
		t.Fatal("a project ID without a kind was accepted")
	}
	if _, _, err := cf.Log(context.Background(), "tok", "nope/x/y", "d", 1); err == nil {
		t.Fatal("an unknown kind was accepted")
	}
}

func TestCloudflareVerifyReturnsTheAccounts(t *testing.T) {
	two := ok([]any{map[string]any{"id": "acc1", "name": "Me"}, map[string]any{"id": "acc2", "name": "Work"}})
	pages := ok([]any{})
	tests := []struct {
		name, account string
		want          map[string]any
		got           []Account
		code          repo.Code
	}{
		{"all it can list", "", map[string]any{"/accounts": two}, []Account{{"acc1", "Me"}, {"acc2", "Work"}}, ""},
		{"none to list", "", map[string]any{"/accounts": ok([]any{})}, nil, repo.CodeInvalid},
		{"a typed account it cannot list", "acc1",
			map[string]any{"/accounts": http.StatusForbidden, "/accounts/acc1/pages/projects": pages},
			[]Account{{"acc1", "acc1"}}, ""},
		{"a typed account with a name", "acc2",
			map[string]any{"/accounts": two, "/accounts/acc2/pages/projects": pages}, []Account{{"acc2", "Work"}}, ""},
		{"a typed account it cannot read", "acc9",
			map[string]any{"/accounts": two, "/accounts/acc9/pages/projects": http.StatusForbidden}, nil, repo.CodeAuth},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := cfFake(t, "tok", tt.want).Verify(context.Background(), "tok", tt.account)
			if codeOf(err) != tt.code || (err != nil) != (tt.code != "") || !slices.Equal(got, tt.got) {
				t.Fatalf("Verify = %+v, %v", got, err)
			}
			if tt.code == repo.CodeInvalid && !strings.Contains(err.Error(), "account ID") {
				t.Fatalf("the message does not ask for the account ID: %v", err)
			}
		})
	}
}

func TestCloudflareProjectsWithoutWorkersPermission(t *testing.T) {
	cf := cfFake(t, "tok", map[string]any{
		"/accounts":                      http.StatusForbidden,
		"/accounts/acc1/pages/projects":  ok([]any{map[string]any{"name": "blog"}}),
		"/accounts/acc1/workers/scripts": http.StatusForbidden,
	})
	ps, err := cf.Projects(context.Background(), "tok", "acc1")
	if err != nil || len(ps) != 1 || ps[0].ID != "pages/acc1/blog" || ps[0].Account != "acc1" {
		t.Fatalf("projects = %+v, %v", ps, err)
	}
}
