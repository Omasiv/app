package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/hosts"
	"github.com/webxsid/pressroom/core/internal/testgit"
	"github.com/webxsid/pressroom/core/secrets"
)

// gitlabHistorySite is a site whose host is "gitlab.com" for the app (a fake API answers for it).
func gitlabHistorySite(t *testing.T) (*Service, SiteSummary, []string) {
	t.Helper()
	srv := testgit.New(t)
	repoURL := srv.InitBare("grp/sub/site")
	w := t.TempDir()
	cli(t, w, "clone", repoURL, ".")
	cli(t, w, "config", "core.autocrlf", "false")
	for p, c := range contentFiles {
		os.MkdirAll(filepath.Dir(filepath.Join(w, p)), 0o755)
		os.WriteFile(filepath.Join(w, p), []byte(c), 0o644)
	}
	cli(t, w, "add", ".")
	cli(t, w, "commit", "-m", "seed")
	os.WriteFile(filepath.Join(w, helloPath), []byte("---\ntitle: Hello v2\n---\nSecond.\n"), 0o644)
	cli(t, w, "commit", "-am", "Second hello")
	cli(t, w, "push", "origin", "HEAD:main")
	out, err := exec.Command("git", "-C", w, "log", "--format=%H", "--", helloPath).Output()
	if err != nil {
		t.Fatal(err)
	}
	shas := strings.Fields(string(out))

	api := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Content-Type", "application/json")
		p := r.URL.EscapedPath()
		switch {
		case p == "/api/v4/projects/grp%2Fsub%2Fsite/repository/commits":
			if r.URL.Query().Get("path") != helloPath || r.URL.Query().Get("ref_name") != "main" {
				rw.Write([]byte("[]"))
				return
			}
			var list []map[string]any
			for i, sha := range shas {
				list = append(
					list,
					map[string]any{
						"id":            sha,
						"message":       []string{"Second hello", "seed"}[i] + "\n",
						"author_name":   "Sid",
						"authored_date": "2026-11-1" + string(rune('7'-i)) + "T10:00:00Z",
						"web_url":       "https://gitlab.com/grp/sub/site/-/commit/" + sha,
					},
				)
			}
			json.NewEncoder(rw).Encode(list)
		case strings.HasSuffix(p, "/statuses"):
			rw.Write(
				[]byte(
					`[{"name":"pages","status":"running","target_url":"https://gitlab.com/p/1","description":""},{"name":"test","status":"success","target_url":"","description":"ok"}]`,
				),
			)
		default:
			rw.WriteHeader(http.StatusNotFound)
			rw.Write([]byte(`{}`))
		}
	}))
	t.Cleanup(api.Close)
	u, _ := url.Parse(repoURL)
	s, err := New(
		t.TempDir(),
		secrets.NewMemory(),
		Options{
			GitLab: hosts.GitLabConfig{ClientID: "x", Host: u.Host, APIURL: api.URL + "/api/v4"},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	site, err := s.AddSite(context.Background(), repoURL, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	return s, site, shas
}

func TestGitLabEntryHistoryAndDeployStatus(t *testing.T) {
	s, site, shas := gitlabHistorySite(t)
	ctx := context.Background()
	h, err := s.EntryHistory(ctx, site.ID, EntryRef{Collection: "posts", Path: helloPath})
	if err != nil || len(h.Commits) != 2 || h.Commits[0].Rev != shas[0] ||
		h.Commits[0].Message != "Second hello" ||
		h.Commits[0].Author != "Sid" ||
		h.More {
		t.Fatalf("history = %+v, %v", h, err)
	}
	st, err := s.DeployStatus(ctx, site.ID, "")
	if err != nil || st.Rev != shas[0] || st.State != "pending" || len(st.Checks) != 2 ||
		st.Checks[0].Name != "pages" ||
		st.Checks[1].State != "success" {
		t.Fatalf("status = %+v, %v", st, err)
	}
	if !strings.Contains(st.URL, "/grp/sub/site/-/commit/"+shas[0]) {
		t.Fatalf("commit link = %q", st.URL)
	}
	// The old version is fetched through git, like for GitHub.
	if old, err := s.GetEntryAt(ctx, site.ID, EntryRef{Collection: "posts", Path: helloPath}, shas[1]); err != nil ||
		old.Fields["title"] != "Hello" {
		t.Fatalf("old = %+v, %v", old, err)
	}
}
