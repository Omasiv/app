package github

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

// fakeInstalls serves two installations: 1 with two repositories (one shared with installation 2) and 2 with one.
func fakeInstalls(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer good" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/user/installations":
			if r.URL.Query().Get("page") != "1" {
				_, _ = w.Write([]byte(`{"installations":[]}`))
				return
			}
			_, _ = w.Write([]byte(`{"installations":[{"id":1},{"id":2}]}`))
		case "/user/installations/1/repositories":
			_, _ = w.Write([]byte(`{"repositories":[
				{"full_name":"octocat/Zeta","clone_url":"https://github.com/octocat/Zeta.git","html_url":"https://github.com/octocat/Zeta","default_branch":"main","private":false,"archived":true,"permissions":{"push":true}},
				{"full_name":"octocat/blog","clone_url":"https://github.com/octocat/blog.git","html_url":"https://github.com/octocat/blog","default_branch":"trunk","private":true,"archived":false,"permissions":{"push":true}}
			]}`))
		case "/user/installations/2/repositories":
			_, _ = w.Write([]byte(`{"repositories":[
				{"full_name":"acme/blog","clone_url":"https://github.com/acme/blog.git","html_url":"https://github.com/acme/blog","default_branch":"main","private":false,"archived":false,"permissions":{"push":false}},
				{"full_name":"OCTOCAT/blog","clone_url":"https://github.com/octocat/blog.git","html_url":"x","default_branch":"main","private":true,"archived":false,"permissions":{"push":true}}
			]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestRepositoriesListsEachInstallationOnceAndSorted(t *testing.T) {
	srv := fakeInstalls(t)
	got, err := Repositories(context.Background(), srv.Client(), srv.URL, "https://github.com", "good", "omasiv", 200)
	if err != nil {
		t.Fatalf("Repositories: %v", err)
	}
	var names []string
	for _, r := range got.Repositories {
		names = append(names, r.FullName)
	}
	if strings.Join(names, ",") != "acme/blog,octocat/blog,octocat/Zeta" {
		t.Fatalf("names = %v", names)
	}
	acme := got.Repositories[0]
	if acme.CanPush || acme.Private || acme.DefaultBranch != "main" {
		t.Fatalf("acme/blog = %+v", acme)
	}
	if blog := got.Repositories[1]; !blog.Private || !blog.CanPush || blog.DefaultBranch != "trunk" {
		t.Fatalf("octocat/blog = %+v (the first installation's copy should win)", blog)
	}
	if zeta := got.Repositories[2]; !zeta.Archived || !zeta.CanPush {
		t.Fatalf("octocat/Zeta = %+v", zeta)
	}
	if got.InstallURL != "" || got.Truncated {
		t.Fatalf("install = %q, truncated = %v", got.InstallURL, got.Truncated)
	}
}

func TestRepositoriesWithNoInstallationGivesTheInstallLink(t *testing.T) {
	empty := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"installations":[]}`))
	}))
	t.Cleanup(empty.Close)
	got, err := Repositories(context.Background(), empty.Client(), empty.URL, "https://github.com", "good", "omasiv", 200)
	if err != nil {
		t.Fatalf("Repositories: %v", err)
	}
	if len(got.Repositories) != 0 || got.InstallURL != "https://github.com/apps/omasiv/installations/new" {
		t.Fatalf("got = %+v", got)
	}
}

func TestRepositoriesWithoutASlugHasNoInstallLink(t *testing.T) {
	empty := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"installations":[]}`))
	}))
	t.Cleanup(empty.Close)
	got, err := Repositories(context.Background(), empty.Client(), empty.URL, "https://github.com", "good", "", 200)
	if err != nil || got.InstallURL != "" {
		t.Fatalf("got = %+v, err = %v", got, err)
	}
}

func TestRepositoriesOverTheLimitAreTruncated(t *testing.T) {
	srv := fakeInstalls(t)
	got, err := Repositories(context.Background(), srv.Client(), srv.URL, "https://github.com", "good", "omasiv", 2)
	if err != nil {
		t.Fatalf("Repositories: %v", err)
	}
	if len(got.Repositories) != 2 || !got.Truncated {
		t.Fatalf("got %d repositories, truncated = %v", len(got.Repositories), got.Truncated)
	}
}

func TestRepositoriesWithARefusedTokenIsAuth(t *testing.T) {
	srv := fakeInstalls(t)
	_, err := Repositories(context.Background(), srv.Client(), srv.URL, "https://github.com", "bad", "omasiv", 200)
	var re *repo.Error
	if !errors.As(err, &re) || re.Code != repo.CodeAuth {
		t.Fatalf("err = %v, want auth", err)
	}
}

func TestRepositoriesPageThroughAFullPage(t *testing.T) {
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/user/installations" {
			_, _ = w.Write([]byte(`{"repositories":[]}`))
			return
		}
		calls++
		if r.URL.Query().Get("page") == "1" {
			var b strings.Builder
			b.WriteString(`{"installations":[`)
			for i := 0; i < perPage; i++ {
				if i > 0 {
					b.WriteString(",")
				}
				fmt.Fprintf(&b, `{"id":%d}`, i+1)
			}
			b.WriteString(`]}`)
			_, _ = w.Write([]byte(b.String()))
			return
		}
		_, _ = w.Write([]byte(`{"installations":[{"id":500}]}`))
	}))
	t.Cleanup(srv.Close)
	ids, err := installations(context.Background(), srv.Client(), srv.URL, "good")
	if err != nil {
		t.Fatalf("installations: %v", err)
	}
	if len(ids) != perPage+1 || calls != 2 {
		t.Fatalf("ids = %d, calls = %d; a full first page should fetch page 2 too", len(ids), calls)
	}
}

// A full page of repositories with real-sized descriptions is larger than 64 KB. It must still decode (the body cap
// once cut it off, and the list failed as "unreadable").
func TestRepositoriesAFullPageLargerThan64KBStillDecodes(t *testing.T) {
	long := strings.Repeat("x", 900)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/user/installations":
			_, _ = w.Write([]byte(`{"installations":[{"id":1}]}`))
		case "/user/installations/1/repositories":
			var b strings.Builder
			b.WriteString(`{"repositories":[`)
			for i := 0; i < 100; i++ {
				if i > 0 {
					b.WriteString(",")
				}
				fmt.Fprintf(&b, `{"full_name":"o/r%03d","clone_url":"https://github.com/o/r%03d.git","html_url":"https://github.com/o/r%03d","default_branch":"main","private":false,"archived":false,"permissions":{"push":true},"description":"%s"}`, i, i, i, long)
			}
			b.WriteString(`]}`)
			_, _ = w.Write([]byte(b.String()))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	l, err := Repositories(context.Background(), srv.Client(), srv.URL, srv.URL, "tok", "", 200)
	if err != nil {
		t.Fatalf("Repositories: %v", err)
	}
	if len(l.Repositories) != 100 {
		t.Fatalf("got %d repositories, want 100", len(l.Repositories))
	}
}

// An answer over the body cap is reported as too large, not as unreadable.
func TestRepositoriesAnAnswerOverTheCapIsTooLarge(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"installations":[`))
		_, _ = w.Write([]byte(strings.Repeat(" ", maxBody)))
		_, _ = w.Write([]byte(`]}`))
	}))
	t.Cleanup(srv.Close)
	_, err := Repositories(context.Background(), srv.Client(), srv.URL, srv.URL, "tok", "", 200)
	if err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("err = %v, want a too-large error", err)
	}
}
