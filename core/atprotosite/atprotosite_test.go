package atprotosite

import (
	"context"
	"errors"
	"github.com/Omasiv/app/core/schema"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Omasiv/app/core/atproto"
	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/internal/fakepds"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/site"
	"github.com/Omasiv/app/core/standardsite"
)

var (
	now    = time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	author = repo.Signature{Name: "Test", Email: "test@example.invalid", When: time.Unix(1700000000, 0)}
)

const blogYAML = `version: 1
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    url: /blog/{slug}/
    fields:
      - {name: title, type: string}
      - {name: body, type: markdown}
`

// seed makes origin hold a blog, plus any extra files.
func seed(t *testing.T, srv *testgit.Server, extra map[string]string) string {
	t.Helper()
	url := srv.InitBare("blog")
	src := t.TempDir()
	files := map[string]string{
		"omasiv.yml":             blogYAML,
		"content/posts/hello.md": "---\ntitle: Hello\n---\nbody\n",
	}
	for p, c := range extra {
		files[p] = c
	}
	gitIn(t, src, "init", "-q", "-b", "main")
	for p, c := range files {
		writeFile(t, src, p, c)
	}
	gitIn(t, src, "add", "-A")
	gitIn(t, src, "commit", "-q", "-m", "seed")
	gitIn(t, src, "push", "-q", url, "main")
	return url
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=Test", "-c", "user.email=test@example.invalid"}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func writeFile(t *testing.T, dir, p, content string) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(p))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// moveOrigin commits a file to origin's publish branch, as another device would.
func moveOrigin(t *testing.T, url, p, content string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "w")
	if out, err := exec.Command("git", "clone", "-q", "-b", "main", url, dir).CombinedOutput(); err != nil {
		t.Fatalf("clone: %v\n%s", err, out)
	}
	writeFile(t, dir, p, content)
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "another device")
	gitIn(t, dir, "push", "-q", url, "main")
}

// open clones origin and fetches the files the flow reads.
func open(t *testing.T, url string) *site.Site {
	t.Helper()
	r, err := repo.Clone(context.Background(), url, filepath.Join(t.TempDir(), "clone.git"), repo.Options{})
	if err != nil {
		t.Fatalf("Clone: %v", err)
	}
	s, err := site.New(r, site.Config{Branch: "main", Prefix: "omasiv"})
	if err != nil {
		t.Fatal(err)
	}
	rev, _, err := s.Published()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"omasiv.yml", "content/posts/hello.md"} {
		if _, err := r.FetchFile(context.Background(), rev.String(), p); err != nil {
			t.Fatalf("FetchFile %s: %v", p, err)
		}
	}
	// Files that may or may not exist on this revision: fetched when they do.
	for _, p := range []string{standardsite.SettingsFile, WellKnownName, "static/" + WellKnownName} {
		if _, err := r.FetchFile(context.Background(), rev.String(), p); err != nil && !errors.Is(err, repo.ErrNotFound) {
			t.Fatalf("FetchFile %s: %v", p, err)
		}
	}
	return s
}

func snap(t *testing.T, s *site.Site) content.Snapshot {
	t.Helper()
	sn, err := content.Current(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	return sn
}

func signedIn(t *testing.T) (*fakepds.Server, *atproto.Client, *atproto.Session) {
	t.Helper()
	f := fakepds.New()
	c := atproto.New(atproto.Options{HTTP: &http.Client{Transport: f.Transport()}, LookupTXT: f.LookupTXT})
	ctx := context.Background()
	id, err := c.ResolveHandle(ctx, fakepds.Handle)
	if err != nil {
		t.Fatal(err)
	}
	p, authURL, err := c.Begin(ctx, id, fakepds.Redirect, atproto.ScopesFor(atproto.CapabilityStandardSitePublication, atproto.CapabilityBlobs))
	if err != nil {
		t.Fatal(err)
	}
	code, state, iss, err := f.Approve(authURL)
	if err != nil {
		t.Fatal(err)
	}
	s, err := c.Finish(ctx, p, atproto.Callback{Code: code, State: state, Issuer: iss})
	if err != nil {
		t.Fatal(err)
	}
	return f, c, &s
}

func input() Input {
	return Input{Name: "My Site", Description: "notes", URL: "https://example.com/"}
}

func fileAt(t *testing.T, sn content.Snapshot, p string) (string, bool) {
	t.Helper()
	b, err := fs.ReadFile(sn.Main, p)
	if errors.Is(err, fs.ErrNotExist) {
		return "", false
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(b), true
}

func TestEnableWritesSettingsAndWellKnownAndTheRecord(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seed(t, srv, nil))
	f, client, sess := signedIn(t)
	var tids atproto.TIDClock
	target := Target{Site: s, Client: client, Session: sess}

	settings, err := Enable(context.Background(), target, snap(t, s), input(), author, now, &tids)
	if err != nil {
		t.Fatalf("Enable: %v", err)
	}
	if f.Records() != 1 {
		t.Fatalf("records = %d, want the publication record", f.Records())
	}
	sn := snap(t, s)
	got, found, err := standardsite.LoadSettings(sn.Main)
	if err != nil || !found || got.Publication != settings.Publication || got.URL != "https://example.com" {
		t.Fatalf("settings on main = %+v, found %t, %v", got, found, err)
	}
	wk, ok := fileAt(t, sn, standardsite.SettingsFile)
	if !ok || !strings.Contains(wk, settings.Publication) {
		t.Fatalf("settings file = %q", wk)
	}
	body, ok := fileAt(t, sn, WellKnownName)
	if !ok || body != settings.Publication {
		t.Fatalf("well-known file = %q, %t; want the publication URI", body, ok)
	}
	if got.Collections["posts"].URL != "/posts/{slug}/" {
		t.Fatalf("suggested collection = %+v", got.Collections)
	}
}

func TestEnableRefusesWhenOnAndWhenSignedOut(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seed(t, srv, nil))
	f, client, sess := signedIn(t)
	var tids atproto.TIDClock
	if _, err := Enable(context.Background(), Target{Site: s}, snap(t, s), input(), author, now, &tids); !errors.Is(err, ErrSignedOut) {
		t.Fatalf("signed out = %v", err)
	}
	if _, err := Enable(context.Background(), Target{Site: s, Client: client, Session: sess}, snap(t, s), input(), author, now, &tids); err != nil {
		t.Fatal(err)
	}
	if _, err := Enable(context.Background(), Target{Site: s, Client: client, Session: sess}, snap(t, s), input(), author, now, &tids); !errors.Is(err, ErrOn) {
		t.Fatalf("second enable = %v, want ErrOn", err)
	}
	if f.Records() != 1 {
		t.Fatalf("records = %d; a refused enable must not write a record", f.Records())
	}
}

func TestEnableWithABadInputWritesNothing(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seed(t, srv, nil))
	f, client, sess := signedIn(t)
	var tids atproto.TIDClock
	bad := input()
	bad.URL = "http://example.com"
	if _, err := Enable(context.Background(), Target{Site: s, Client: client, Session: sess}, snap(t, s), bad, author, now, &tids); err == nil {
		t.Fatal("an http address was accepted")
	}
	noName := input()
	noName.Name = "  "
	if _, err := Enable(context.Background(), Target{Site: s, Client: client, Session: sess}, snap(t, s), noName, author, now, &tids); err == nil {
		t.Fatal("a site with no name was accepted")
	}
	if f.Records() != 0 {
		t.Fatalf("a refused input wrote %d records", f.Records())
	}
}

func TestEnableTakesTheRecordBackWhenTheCommitFails(t *testing.T) {
	srv := testgit.New(t)
	url := seed(t, srv, nil)
	s := open(t, url)
	f, client, sess := signedIn(t)
	var tids atproto.TIDClock
	// Another device commits to the publish branch after this one opened it.
	moveOrigin(t, url, "about.md", "about")
	_, err := Enable(context.Background(), Target{Site: s, Client: client, Session: sess}, snap(t, s), input(), author, now, &tids)
	if !errors.Is(err, site.ErrPublishMoved) {
		t.Fatalf("Enable on a moved branch = %v, want ErrPublishMoved", err)
	}
	if f.Records() != 0 {
		t.Fatalf("the publication record was left behind: %d", f.Records())
	}
}

func TestEnableSuggestsTheStaticFolderForTheWellKnownFile(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seed(t, srv, map[string]string{"static/.keep": ""}))
	_, client, sess := signedIn(t)
	var tids atproto.TIDClock
	settings, err := Enable(context.Background(), Target{Site: s, Client: client, Session: sess}, snap(t, s), input(), author, now, &tids)
	if err != nil {
		t.Fatal(err)
	}
	if settings.WellKnown != "static/"+WellKnownName {
		t.Fatalf("a site with static/ should put the well-known file there, got %q", settings.WellKnown)
	}
}

func TestUpdateChangesURLAndWellKnownAndRefusesAKeyChange(t *testing.T) {
	srv := testgit.New(t)
	url := seed(t, srv, map[string]string{"static/.keep": ""})
	s := open(t, url)
	_, client, sess := signedIn(t)
	var tids atproto.TIDClock
	target := Target{Site: s, Client: client, Session: sess}
	first, err := Enable(context.Background(), target, snap(t, s), input(), author, now, &tids)
	if err != nil {
		t.Fatal(err)
	}

	// Pick up the enable's commit, then update.
	s = open(t, url)
	target.Site = s
	upd := Input{Name: "Renamed", URL: "https://new.example.com/", WellKnown: WellKnownName}
	updated, err := Update(context.Background(), target, snap(t, s), upd, author)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.URL != "https://new.example.com" || updated.Publication != first.Publication {
		t.Fatalf("updated = %+v", updated)
	}
	sn := snap(t, s)
	if _, ok := fileAt(t, sn, "static/"+WellKnownName); ok {
		t.Fatal("the old well-known file was left behind after it moved")
	}
	if body, ok := fileAt(t, sn, WellKnownName); !ok || body != first.Publication {
		t.Fatalf("the well-known file moved to %q (%t)", body, ok)
	}
	if _, err := Update(context.Background(), target, sn, Input{Name: "x", URL: "https://x.example", Key: "other"}, author); err == nil {
		t.Fatal("a key change was accepted")
	}
}

func TestDisableRemovesFilesAndTheRecord(t *testing.T) {
	srv := testgit.New(t)
	url := seed(t, srv, nil)
	s := open(t, url)
	f, client, sess := signedIn(t)
	var tids atproto.TIDClock
	target := Target{Site: s, Client: client, Session: sess}
	if _, err := Enable(context.Background(), target, snap(t, s), input(), author, now, &tids); err != nil {
		t.Fatal(err)
	}
	if f.Records() != 1 {
		t.Fatalf("records after enable = %d", f.Records())
	}
	s = open(t, url)
	target.Site = s
	if err := Disable(context.Background(), target, snap(t, s), author); err != nil {
		t.Fatalf("Disable: %v", err)
	}
	sn := snap(t, s)
	if _, ok := fileAt(t, sn, standardsite.SettingsFile); ok {
		t.Fatal("the settings file is still on the publish branch")
	}
	if _, ok := fileAt(t, sn, WellKnownName); ok {
		t.Fatal("the well-known file is still on the publish branch")
	}
	if f.Records() != 0 {
		t.Fatalf("the publication record survived: %d", f.Records())
	}
	if err := Disable(context.Background(), target, sn, author); !errors.Is(err, ErrOff) {
		t.Fatalf("second disable = %v, want ErrOff", err)
	}
}

func TestDisableWithoutASessionStillTurnsOff(t *testing.T) {
	srv := testgit.New(t)
	url := seed(t, srv, nil)
	s := open(t, url)
	f, client, sess := signedIn(t)
	var tids atproto.TIDClock
	if _, err := Enable(context.Background(), Target{Site: s, Client: client, Session: sess}, snap(t, s), input(), author, now, &tids); err != nil {
		t.Fatal(err)
	}
	s = open(t, url)
	if err := Disable(context.Background(), Target{Site: s}, snap(t, s), author); err != nil {
		t.Fatalf("Disable signed out: %v", err)
	}
	if _, found, _ := standardsite.LoadSettings(snap(t, s).Main); found {
		t.Fatal("the site is still on")
	}
	if f.Records() != 1 {
		t.Fatalf("signed out, the record should stay: %d", f.Records())
	}
}

func TestCheckLiveComparesTheServedPublication(t *testing.T) {
	const pub = "at://" + fakepds.DID + "/site.standard.publication/3kpub"
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/site.standard.publication" {
			_, _ = w.Write([]byte(pub + "\n"))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	s := standardsite.Settings{URL: srv.URL, Publication: pub}
	live, err := CheckLive(context.Background(), srv.Client(), s)
	if err != nil || !live.OK {
		t.Fatalf("CheckLive = %+v, %v", live, err)
	}
	s.Publication = "at://" + fakepds.DID + "/site.standard.publication/other"
	live, err = CheckLive(context.Background(), srv.Client(), s)
	if err != nil || live.OK || !strings.Contains(live.Detail, "different publication") {
		t.Fatalf("mismatch = %+v, %v", live, err)
	}
}

func TestSuggestedWellKnownFollowsTheSiteFolders(t *testing.T) {
	if got := suggestWellKnown(schema.Schema{Public: "public"}); got != "public/"+WellKnownName {
		t.Fatalf("public site = %q", got)
	}
	if got := suggestWellKnown(schema.Schema{Public: schema.PublicRoot}); got != WellKnownName {
		t.Fatalf("plain site = %q", got)
	}
}
