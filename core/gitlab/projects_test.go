package gitlab

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/repo"
)

func TestProjectsSendsTheQueryAndMapsEachProject(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v4/projects" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer good" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		q := r.URL.Query()
		if q.Get("membership") != "true" || q.Get("min_access_level") != "30" || q.Get("order_by") != "last_activity_at" {
			http.Error(w, "bad query", http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`[
			{"path_with_namespace":"alice/zeta","http_url_to_repo":"https://gitlab.com/alice/zeta.git","web_url":"https://gitlab.com/alice/zeta","default_branch":"main","visibility":"private","archived":true},
			{"path_with_namespace":"Acme/blog","http_url_to_repo":"https://gitlab.com/acme/blog.git","web_url":"https://gitlab.com/acme/blog","default_branch":"trunk","visibility":"public","archived":false}
		]`))
	}))
	t.Cleanup(srv.Close)

	got, truncated, err := Projects(context.Background(), srv.Client(), srv.URL, "good", 200)
	if err != nil {
		t.Fatalf("Projects: %v", err)
	}
	if truncated || len(got) != 2 {
		t.Fatalf("got %d, truncated = %v", len(got), truncated)
	}
	if got[0].FullName != "Acme/blog" || got[0].Private || got[0].DefaultBranch != "trunk" {
		t.Fatalf("first = %+v", got[0])
	}
	if got[1].FullName != "alice/zeta" || !got[1].Private || !got[1].Archived {
		t.Fatalf("second = %+v", got[1])
	}
}

func TestProjectsPagesUntilAShortPage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		if page == "1" {
			var b strings.Builder
			b.WriteString("[")
			for i := 0; i < 100; i++ {
				if i > 0 {
					b.WriteString(",")
				}
				fmt.Fprintf(&b, `{"path_with_namespace":"p/%03d","http_url_to_repo":"https://h/p%03d.git","visibility":"public"}`, i, i)
			}
			b.WriteString("]")
			_, _ = w.Write([]byte(b.String()))
			return
		}
		_, _ = w.Write([]byte(`[{"path_with_namespace":"p/last","http_url_to_repo":"https://h/last.git","visibility":"public"}]`))
	}))
	t.Cleanup(srv.Close)
	got, truncated, err := Projects(context.Background(), srv.Client(), srv.URL, "good", 200)
	if err != nil || truncated || len(got) != 101 {
		t.Fatalf("got %d, truncated = %v, err = %v", len(got), truncated, err)
	}
}

func TestProjectsOverTheLimitAreTruncatedAndSorted(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[
			{"path_with_namespace":"c/three","http_url_to_repo":"https://h/3.git","visibility":"public"},
			{"path_with_namespace":"a/one","http_url_to_repo":"https://h/1.git","visibility":"public"},
			{"path_with_namespace":"b/two","http_url_to_repo":"https://h/2.git","visibility":"public"}
		]`))
	}))
	t.Cleanup(srv.Close)
	got, truncated, err := Projects(context.Background(), srv.Client(), srv.URL, "good", 2)
	if err != nil || !truncated || len(got) != 2 {
		t.Fatalf("got %d, truncated = %v, err = %v", len(got), truncated, err)
	}
	if got[0].FullName != "a/one" || got[1].FullName != "c/three" {
		t.Fatalf("order = %s, %s; the kept rows are sorted", got[0].FullName, got[1].FullName)
	}
}

func TestProjectsWithARefusedTokenIsAuth(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)
	_, _, err := Projects(context.Background(), srv.Client(), srv.URL, "bad", 200)
	var re *repo.Error
	if !errors.As(err, &re) || re.Code != repo.CodeAuth {
		t.Fatalf("err = %v, want auth", err)
	}
}
