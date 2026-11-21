package hosts

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func gitlabServer(t *testing.T, h http.HandlerFunc) *GitLabClient {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return NewGitLab(
		GitLabConfig{ClientID: "app-id", LoginURL: srv.URL, APIURL: srv.URL + "/api/v4"},
		nil,
	)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func TestGitLabDeviceFlow(t *testing.T) {
	polls := 0
	g := gitlabServer(t, func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		switch r.URL.Path {
		case "/oauth/authorize_device":
			if r.Form.Get("client_id") != "app-id" ||
				!strings.Contains(r.Form.Get("scope"), "write_repository") {
				t.Errorf("start form = %v", r.Form)
			}
			writeJSON(
				w,
				200,
				map[string]any{
					"device_code":      "dev",
					"user_code":        "ABCD-1234",
					"verification_uri": "https://gitlab.com/oauth/device",
					"expires_in":       300,
					"interval":         5,
				},
			)
		case "/oauth/token":
			if r.Form.Get("grant_type") == "refresh_token" {
				if r.Form.Get("refresh_token") == "used" {
					writeJSON(
						w,
						400,
						map[string]any{
							"error":             "invalid_grant",
							"error_description": "The provided authorization grant is invalid",
						},
					)
					return
				}
				writeJSON(
					w,
					200,
					map[string]any{"access_token": "a2", "refresh_token": "r2", "expires_in": 7200},
				)
				return
			}
			polls++
			switch polls {
			case 1:
				writeJSON(w, 400, map[string]any{"error": "authorization_pending"})
			case 2:
				writeJSON(w, 400, map[string]any{"error": "slow_down"})
			case 3:
				writeJSON(w, 400, map[string]any{"error": "access_denied"})
			default:
				writeJSON(
					w,
					200,
					map[string]any{
						"access_token":  "a1",
						"refresh_token": "r1",
						"expires_in":    7200,
						"created_at":    1,
					},
				)
			}
		}
	})
	ctx := context.Background()
	dc, err := g.StartDevice(ctx)
	if err != nil || dc.UserCode != "ABCD-1234" || dc.Interval.Seconds() != 5 {
		t.Fatalf("StartDevice = %+v, %v", dc, err)
	}
	if _, err := g.PollDevice(ctx, "dev"); !errors.Is(err, ErrPending) {
		t.Fatalf("poll 1 = %v", err)
	}
	if _, err := g.PollDevice(ctx, "dev"); !errors.Is(err, ErrSlowDown) {
		t.Fatalf("poll 2 = %v", err)
	}
	if _, err := g.PollDevice(ctx, "dev"); !errors.Is(err, ErrDenied) {
		t.Fatalf("poll 3 = %v", err)
	}
	tok, err := g.PollDevice(ctx, "dev")
	if err != nil || tok.Access != "a1" || tok.Refresh != "r1" || tok.ExpiresIn.Hours() != 2 {
		t.Fatalf("token = %+v, %v", tok, err)
	}
	if tok, err = g.Refresh(ctx, "r1"); err != nil || tok.Access != "a2" {
		t.Fatalf("Refresh = %+v, %v", tok, err)
	}
	if _, err = g.Refresh(ctx, "used"); !errors.Is(err, ErrBadRefresh) {
		t.Fatalf("Refresh(used) = %v", err)
	}
}

func TestGitLabNotConfiguredAndBadClient(t *testing.T) {
	if _, err := NewGitLab(GitLabConfig{}, nil).StartDevice(context.Background()); !errors.Is(
		err,
		ErrNotConfigured,
	) {
		t.Fatalf("err = %v", err)
	}
	g := gitlabServer(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(
			w,
			401,
			map[string]any{
				"error":             "invalid_client",
				"error_description": "Client authentication failed",
			},
		)
	})
	_, err := g.StartDevice(context.Background())
	var api *APIError
	if !errors.As(err, &api) ||
		!strings.Contains(err.Error(), "GitLab does not accept this app's client ID") {
		t.Fatalf("err = %v", err)
	}
}

func TestGitLabUserAndProjects(t *testing.T) {
	g := gitlabServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			writeJSON(w, 401, map[string]any{"message": "401 Unauthorized"})
			return
		}
		switch r.URL.Path {
		case "/api/v4/user":
			writeJSON(
				w,
				200,
				map[string]any{
					"username":   "sid",
					"id":         42,
					"avatar_url": "https://gitlab.com/uploads/a.png",
				},
			)
		case "/api/v4/projects":
			if r.URL.Query().Get("min_access_level") != "30" ||
				r.URL.Query().Get("membership") != "true" {
				t.Errorf("query = %v", r.URL.Query())
			}
			p := func(name string) map[string]any {
				return map[string]any{
					"id":                  1,
					"path_with_namespace": "sid/" + name,
					"path":                name,
					"http_url_to_repo":    "https://gitlab.com/sid/" + name + ".git",
					"web_url":             "https://gitlab.com/sid/" + name,
					"default_branch":      "main",
					"visibility":          "private",
					"namespace":           map[string]any{"full_path": "sid"},
				}
			}
			if r.URL.Query().Get("page") == "1" {
				w.Header().Set("X-Next-Page", "2")
				writeJSON(w, 200, []any{p("a"), p("b")})
				return
			}
			writeJSON(w, 200, []any{p("c")})
		}
	})
	ctx := context.Background()
	u, err := g.User(ctx, "tok")
	if err != nil || u.Login != "sid" || u.ID != 42 || u.AvatarURL == "" {
		t.Fatalf("User = %+v, %v", u, err)
	}
	if _, err := g.User(ctx, "bad"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("bad token = %v", err)
	}
	repos, more, err := g.Projects(ctx, "tok", 10)
	if err != nil || more || len(repos) != 3 || repos[2].FullName != "sid/c" || !repos[0].CanPush ||
		!repos[0].Private {
		t.Fatalf("Projects = %+v, %v, %v", repos, more, err)
	}
	if repos, more, _ = g.Projects(ctx, "tok", 2); !more || len(repos) != 2 {
		t.Fatalf("limited = %d, more %v", len(repos), more)
	}
}
