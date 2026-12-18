package bridge

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Omasiv/app/core/wire"
)

// fakeReposBridge points the GitHub and GitLab listing calls at one test server.
func fakeReposBridge(t *testing.T) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer good" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/user/installations":
			_, _ = w.Write([]byte(`{"installations":[]}`))
		case "/api/v4/projects":
			_, _ = w.Write([]byte(`[{"path_with_namespace":"alice/blog","http_url_to_repo":"https://gitlab.com/alice/blog.git","web_url":"https://gitlab.com/alice/blog","default_branch":"main","visibility":"private","archived":false}]`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	oldGB, oldGAPI, oldGLB, oldHC, oldGLHC := githubBase, githubAPI, gitlabBase, newGitHubHTTP, newGitLabHTTP
	githubBase, githubAPI, gitlabBase = srv.URL, srv.URL, srv.URL
	newGitHubHTTP = func() *http.Client { return srv.Client() }
	newGitLabHTTP = func() *http.Client { return srv.Client() }
	t.Cleanup(func() {
		githubBase, githubAPI, gitlabBase = oldGB, oldGAPI, oldGLB
		newGitHubHTTP, newGitLabHTTP = oldHC, oldGLHC
	})
}

func TestGitHubRepositoriesWithNoInstallShowsTheInstallLink(t *testing.T) {
	fakeReposBridge(t)
	r := GitHubRepositories("good", "omasiv")
	if r.Code != "" {
		t.Fatalf("code = %q (%s)", r.Code, r.Message)
	}
	var l wire.RepoList
	if err := json.Unmarshal([]byte(r.Value), &l); err != nil {
		t.Fatal(err)
	}
	if len(l.Repositories) != 0 || l.InstallURL != githubBase+"/apps/omasiv/installations/new" {
		t.Fatalf("list = %+v", l)
	}
}

func TestGitLabRepositoriesAreMappedToChoices(t *testing.T) {
	fakeReposBridge(t)
	r := GitLabRepositories("good")
	if r.Code != "" {
		t.Fatalf("code = %q (%s)", r.Code, r.Message)
	}
	var l wire.RepoList
	if err := json.Unmarshal([]byte(r.Value), &l); err != nil {
		t.Fatal(err)
	}
	if len(l.Repositories) != 1 {
		t.Fatalf("repositories = %+v", l.Repositories)
	}
	got := l.Repositories[0]
	if got.FullName != "alice/blog" || got.CloneURL != "https://gitlab.com/alice/blog.git" || !got.IsPrivate || !got.CanPush {
		t.Fatalf("choice = %+v", got)
	}
	if l.InstallURL != "" {
		t.Fatalf("installURL = %q, want empty for GitLab", l.InstallURL)
	}
}

func TestRepositoriesWithARefusedTokenAreAuth(t *testing.T) {
	fakeReposBridge(t)
	if r := GitHubRepositories("bad", "omasiv"); r.Code != "auth" {
		t.Fatalf("GitHub code = %q, want auth", r.Code)
	}
	if r := GitLabRepositories("bad"); r.Code != "auth" {
		t.Fatalf("GitLab code = %q, want auth", r.Code)
	}
}
