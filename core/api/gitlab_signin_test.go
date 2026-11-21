package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/hosts"
	"github.com/webxsid/pressroom/core/secrets"
)

// fakeGitLab answers the device flow, the user and the project list.
func fakeGitLab(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var polls, refreshes atomic.Int32
	mux := http.NewServeMux()
	j := func(w http.ResponseWriter, status int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(v)
	}
	mux.HandleFunc("/oauth/authorize_device", func(w http.ResponseWriter, r *http.Request) {
		j(
			w,
			200,
			map[string]any{
				"device_code":      "dev",
				"user_code":        "WXYZ-0001",
				"verification_uri": "https://gitlab.com/oauth/device",
				"expires_in":       600,
				"interval":         5,
			},
		)
	})
	mux.HandleFunc("/oauth/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.Form.Get("grant_type") == "refresh_token" {
			n := refreshes.Add(1)
			j(
				w,
				200,
				map[string]any{
					"access_token":  "access-" + string(rune('1'+n)),
					"refresh_token": "refresh-" + string(rune('1'+n)),
					"expires_in":    7200,
				},
			)
			return
		}
		if polls.Add(1) == 1 {
			j(w, 400, map[string]any{"error": "authorization_pending"})
			return
		}
		j(
			w,
			200,
			map[string]any{
				"access_token":  "access-1",
				"refresh_token": "refresh-1",
				"expires_in":    7200,
			},
		)
	})
	mux.HandleFunc("/api/v4/user", func(w http.ResponseWriter, r *http.Request) {
		j(
			w,
			200,
			map[string]any{"username": "sid", "id": 77, "avatar_url": "https://gitlab.com/a.png"},
		)
	})
	mux.HandleFunc("/api/v4/projects", func(w http.ResponseWriter, r *http.Request) {
		j(
			w,
			200,
			[]any{
				map[string]any{
					"id":                  1,
					"path_with_namespace": "sid/blog",
					"path":                "blog",
					"http_url_to_repo":    "https://gitlab.com/sid/blog.git",
					"web_url":             "https://gitlab.com/sid/blog",
					"default_branch":      "main",
					"visibility":          "private",
					"namespace":           map[string]any{"full_path": "sid"},
				},
			},
		)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, &refreshes
}

func TestGitLabSignInAddsAnAccountListsProjectsAndRefreshes(t *testing.T) {
	srv, refreshes := fakeGitLab(t)
	now := time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC)
	store := secrets.NewMemory()
	s, err := New(t.TempDir(), store, Options{
		GitLab: hosts.GitLabConfig{ClientID: "app", LoginURL: srv.URL, APIURL: srv.URL + "/api/v4"},
		Now:    func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	s.sleep = func(context.Context, time.Duration) error { return nil }
	ctx := context.Background()

	si, err := s.StartSignIn(ctx, StartSignInRequest{Host: "gitlab.com"})
	if err != nil || si.UserCode != "WXYZ-0001" {
		t.Fatalf("StartSignIn = %+v, %v", si, err)
	}
	a, err := s.WaitSignIn(ctx, si.ID)
	if err != nil {
		t.Fatalf("WaitSignIn: %v", err)
	}
	if a.Host != "gitlab.com" || a.Kind != hosts.GitLab || a.Auth != AuthGitLab ||
		a.Username != "sid" ||
		a.RemoteID != "77" ||
		a.Label != "sid@gitlab.com" {
		t.Fatalf("account = %+v", a)
	}

	// The credentials git gets are the OAuth token under GitLab's user name.
	cred, err := s.credentials(a.ID)(ctx)
	if err != nil || cred.Username != "oauth2" || cred.Password != "access-1" {
		t.Fatalf("credentials = %+v, %v", cred, err)
	}

	list, err := s.ListRepositories(ctx, a.ID)
	if err != nil || len(list.Repositories) != 1 || list.Repositories[0].FullName != "sid/blog" ||
		!list.Repositories[0].CanPush ||
		list.InstallURL != "" {
		t.Fatalf("ListRepositories = %+v, %v", list, err)
	}

	// Near expiry the pair is refreshed and saved before it is used.
	now = now.Add(2 * time.Hour)
	cred, err = s.credentials(a.ID)(ctx)
	if err != nil || cred.Password != "access-2" || refreshes.Load() != 1 {
		t.Fatalf("after expiry: %+v, %v (refreshes %d)", cred, err, refreshes.Load())
	}
	st, _ := s.readStoredToken(a.ID)
	if st.Refresh != "refresh-2" {
		t.Fatalf("stored = %+v", st)
	}

	// Signing in again as the same user updates the account instead of adding one.
	si, _ = s.StartSignIn(ctx, StartSignInRequest{Host: "gitlab.com"})
	b, err := s.WaitSignIn(ctx, si.ID)
	if err != nil || b.ID != a.ID {
		t.Fatalf("second sign-in = %+v, %v", b, err)
	}
}

func TestGitLabSignInIsOffWithoutAClientID(t *testing.T) {
	s, err := New(t.TempDir(), secrets.NewMemory(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.StartSignIn(context.Background(), StartSignInRequest{Host: "gitlab.com"})
	if !errors.Is(err, hosts.ErrNotConfigured) {
		t.Fatalf("err = %v", err)
	}
	if _, err = s.StartSignIn(context.Background(), StartSignInRequest{Host: "codeberg.org"}); !errors.Is(
		err,
		ErrNotImplemented,
	) {
		t.Fatalf("other host = %v", err)
	}
}
