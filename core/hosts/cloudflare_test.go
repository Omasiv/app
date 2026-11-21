package hosts

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func cloudflareServer(t *testing.T) *CloudflareClient {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			writeJSON(
				w,
				401,
				map[string]any{"success": false, "errors": []any{map[string]any{"code": 10000}}},
			)
			return
		}
		p := r.URL.EscapedPath()
		switch {
		case p == "/accounts":
			writeJSON(
				w,
				200,
				map[string]any{
					"success": true,
					"result":  []any{map[string]any{"id": "acc1", "name": "Sid"}},
				},
			)
		case p == "/accounts/acc1/pages/projects":
			writeJSON(w, 200, map[string]any{"success": true, "result": []any{
				map[string]any{
					"name":              "blog",
					"subdomain":         "blog.pages.dev",
					"production_branch": "main",
					"source":            map[string]any{"type": "github"},
				},
				map[string]any{
					"name":              "direct",
					"subdomain":         "direct.pages.dev",
					"production_branch": "main",
				},
			}})
		case p == "/accounts/acc1/pages/projects/blog/deployments":
			writeJSON(w, 200, map[string]any{"success": true, "result": []any{
				map[string]any{
					"id": "d2", "short_id": "d2", "environment": "production", "url": "https://d2.blog.pages.dev", "created_on": "2026-11-21T10:00:00Z",
					"deployment_trigger": map[string]any{
						"type": "github:push",
						"metadata": map[string]any{
							"branch":         "main",
							"commit_hash":    "abc123",
							"commit_message": "Publish",
						},
					},
					"latest_stage": map[string]any{"name": "build", "status": "failure"},
				},
				map[string]any{
					"id": "d1", "environment": "production", "created_on": "2026-11-20T10:00:00Z",
					"deployment_trigger": map[string]any{
						"type":     "ad_hoc",
						"metadata": map[string]any{},
					},
					"latest_stage": map[string]any{"name": "deploy", "status": "success"},
				},
			}})
		case p == "/accounts/acc1/pages/projects/blog/deployments/d2/history/logs":
			writeJSON(
				w,
				200,
				map[string]any{"success": true, "result": map[string]any{"total": 3, "data": []any{
					map[string]any{"line": "Cloning", "ts": "2026-11-21T10:00:01Z"},
					map[string]any{"line": "npm run build", "ts": "2026-11-21T10:00:05Z"},
					map[string]any{"line": "Error: build failed", "ts": "2026-11-21T10:00:09Z"},
				}}},
			)
		default:
			writeJSON(w, 404, map[string]any{"success": false})
		}
	}))
	t.Cleanup(srv.Close)
	return NewCloudflare(srv.URL, nil)
}

func TestCloudflarePages(t *testing.T) {
	c := cloudflareServer(t)
	ctx := context.Background()
	if _, err := c.Accounts(ctx, "bad"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("bad token = %v", err)
	}
	accs, err := c.Accounts(ctx, "tok")
	if err != nil || len(accs) != 1 || accs[0].ID != "acc1" {
		t.Fatalf("Accounts = %+v, %v", accs, err)
	}
	ps, err := c.Projects(ctx, "tok", "acc1")
	if err != nil || len(ps) != 2 || ps[0].Source != "github" || ps[1].Source != "" ||
		ps[0].Subdomain != "blog.pages.dev" {
		t.Fatalf("Projects = %+v, %v", ps, err)
	}
	ds, err := c.Deployments(ctx, "tok", "acc1", "blog", 10)
	if err != nil || len(ds) != 2 || ds[0].CommitHash != "abc123" || ds[0].Status != "failure" ||
		ds[0].Stage != "build" ||
		ds[1].Trigger != "ad_hoc" ||
		ds[1].CommitHash != "" {
		t.Fatalf("Deployments = %+v, %v", ds, err)
	}
	lines, total, err := c.Logs(ctx, "tok", "acc1", "blog", "d2", 2)
	if err != nil || total != 3 || len(lines) != 2 ||
		!strings.Contains(lines[1].Line, "build failed") {
		t.Fatalf("Logs = %+v, %d, %v", lines, total, err)
	}
	if _, err := c.Deployments(ctx, "tok", "acc1", "missing", 10); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing project = %v", err)
	}
}

func TestParseLogLinesShapes(t *testing.T) {
	for name, raw := range map[string]string{
		"pairs":   `{"lines":[[1700000000000,"a"],[1700000001000,"Error: b"]],"truncated":false}`,
		"objects": `[{"line":"a"},{"message":"Error: b"}]`,
		"strings": `{"data":["a","Error: b"]}`,
	} {
		got := parseLogLines([]byte(raw))
		if len(got) != 2 || got[1].Line != "Error: b" {
			t.Errorf("%s: %+v", name, got)
		}
	}
	if l := parseLogLines([]byte(`{"lines":[[1700000000000,"a"]]}`)); l[0].Time.IsZero() {
		t.Error("pair timestamp lost")
	}
}
