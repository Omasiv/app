package api

import (
	"context"
	"encoding/json"
	"errors"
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

// historySite is the content site at acme/site with a second commit to
// hello, and a fake GitHub API that lists the real commits and two checks.
func historySite(t *testing.T, denyChecks bool) (*Service, SiteSummary, []string) {
	t.Helper()
	srv := testgit.New(t)
	repoURL := srv.InitBare("acme/site")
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
	shas := strings.Fields(string(out)) // newest first

	api := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/repos/acme/site/commits":
			if r.URL.Query().Get("path") != helloPath || r.URL.Query().Get("sha") != "main" {
				rw.Write([]byte("[]"))
				return
			}
			var list []map[string]any
			for i, sha := range shas {
				list = append(list, map[string]any{
					"sha": sha, "html_url": "https://x/" + sha,
					"commit": map[string]any{
						"message": []string{"Second hello", "seed"}[i],
						"author": map[string]any{
							"name": "Sid",
							"date": "2026-11-1" + string(rune('7'-i)) + "T10:00:00Z",
						},
					},
					"author": map[string]any{"login": "sid", "avatar_url": "https://a/sid"},
				})
			}
			json.NewEncoder(rw).Encode(list)
		case strings.HasSuffix(r.URL.Path, "/status"):
			rw.Write(
				[]byte(
					`{"state":"success","statuses":[{"context":"netlify/deploy","state":"success","target_url":"https://app.netlify.com/x","description":"Deploy ready"}]}`,
				),
			)
		case strings.HasSuffix(r.URL.Path, "/check-runs"):
			if denyChecks {
				rw.WriteHeader(http.StatusForbidden)
				rw.Write([]byte(`{"message":"Resource not accessible by integration"}`))
				return
			}
			rw.Write(
				[]byte(
					`{"check_runs":[{"name":"build","status":"in_progress","html_url":"https://x/run"}]}`,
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
		Options{GitHub: hosts.GitHubConfig{Host: u.Host, APIURL: api.URL}},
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

func TestEntryHistoryAndRestore(t *testing.T) {
	s, site, shas := historySite(t, false)
	ctx := context.Background()
	ref := EntryRef{Collection: "posts", Path: helloPath}
	h, err := s.EntryHistory(ctx, site.ID, ref)
	if err != nil || len(h.Commits) != 2 || h.Commits[0].Rev != shas[0] ||
		h.Commits[0].Message != "Second hello" ||
		h.Commits[1].Login != "sid" {
		t.Fatalf("history = %+v, %v", h, err)
	}
	// The first version: this shallow clone never had it.
	old, err := s.GetEntryAt(ctx, site.ID, ref, shas[1])
	if err != nil || old.Fields["title"] != "Hello" || !old.ReadOnly || old.Source != "history" {
		t.Fatalf("old = %+v, %v", old, err)
	}
	cur, _ := s.GetEntry(site.ID, ref)
	r, err := s.RestoreEntry(ctx, site.ID, ref, shas[1], cur.Base)
	if err != nil || !r.Changed {
		t.Fatalf("restore = %+v, %v", r, err)
	}
	got, _ := s.GetEntry(site.ID, ref)
	if got.Source != "draft" || got.Fields["title"] != "Hello" || got.Body != "\nHello body.\n" {
		t.Fatalf("restored = %+v", got)
	}
}

func TestDeployStatus(t *testing.T) {
	s, site, shas := historySite(t, false)
	st, err := s.DeployStatus(context.Background(), site.ID, "")
	if err != nil || st.Rev != shas[0] || st.State != "pending" || len(st.Checks) != 2 ||
		st.Checks[0].Detail != "Deploy ready" {
		t.Fatalf("status = %+v, %v", st, err)
	}
	s, site, _ = historySite(t, true)
	st, err = s.DeployStatus(context.Background(), site.ID, "")
	if err != nil || st.State != "success" || len(st.Denied) != 1 || st.Denied[0] != "checks" {
		t.Fatalf("denied = %+v, %v", st, err)
	}
}

func TestHistoryNeedsGitHub(t *testing.T) {
	_, _, s, site := contentSite(t)
	if _, err := s.EntryHistory(context.Background(), site.ID, EntryRef{Collection: "posts", Path: helloPath}); err == nil ||
		!strings.Contains(err.Error(), "GitHub") {
		t.Fatalf("err = %v", err)
	}
}

func TestRateLimitIsNotDenied(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("X-Ratelimit-Remaining", "0")
		rw.WriteHeader(http.StatusForbidden)
		rw.Write([]byte(`{"message":"API rate limit exceeded"}`))
	}))
	defer api.Close()
	g := hosts.NewGitHub(hosts.GitHubConfig{APIURL: api.URL, Host: "github.com"}, api.Client())
	_, denied, err := g.Checks(context.Background(), "", "a", "b", strings.Repeat("a", 40))
	if !errors.Is(err, hosts.ErrRateLimited) || len(denied) != 0 {
		t.Fatalf("checks: %v %v", denied, err)
	}
}
