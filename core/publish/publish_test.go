package publish

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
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
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
	"github.com/Omasiv/app/core/standardsite"
)

var (
	now    = time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	author = repo.Signature{Name: "Test", Email: "test@example.invalid", When: time.Unix(1700000000, 0)}
)

const (
	blogYAML = `version: 1
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    url: /blog/{slug}/
    fields:
      - {name: title, type: string}
      - {name: body, type: markdown}
`
	settingsYAML = `did: ` + fakepds.DID + `
publication: at://` + fakepds.DID + `/site.standard.publication/3kpub
url: https://example.com
collections:
  posts:
    publish: all
    url: /blog/{slug}/
`
)

// seedOrigin makes origin hold a blog, with atproto settings when withSettings is set.
func seedOrigin(t *testing.T, srv *testgit.Server, withSettings bool) string {
	t.Helper()
	url := srv.InitBare("blog")
	src := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", src, "-c", "user.name=Test", "-c", "user.email=test@example.invalid"}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	files := map[string]string{
		"omasiv.yml":             blogYAML,
		"content/posts/hello.md": "---\ntitle: Hello\n---\nHello body\n",
		"content/posts/gone.md":  "---\ntitle: Gone\n---\nGone body\n",
	}
	if withSettings {
		files[standardsite.SettingsFile] = settingsYAML
	}
	run("init", "-q", "-b", "main")
	for p, c := range files {
		full := filepath.Join(src, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run("add", "-A")
	run("commit", "-q", "-m", "seed")
	run("push", "-q", url, "main")
	return url
}

// open clones origin and fetches every file the publish reads, since a blob-free clone has no contents yet.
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
	for _, p := range []string{"omasiv.yml", standardsite.SettingsFile, "content/posts/hello.md", "content/posts/gone.md"} {
		_, _ = r.FetchFile(context.Background(), rev.String(), p) // absent in some sites
	}
	return s
}

// signedIn returns a fake PDS, a client for it and a session for the test account.
func signedIn(t *testing.T) (*fakepds.Server, *atproto.Client, atproto.Session) {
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
	return f, c, s
}

// editHello saves a title change to hello in a draft and returns the draft's name.
func editHello(t *testing.T, s *site.Site, title string) {
	t.Helper()
	snap, err := content.Current(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	c, err := content.FindCollection(snap.Main, "posts")
	if err != nil {
		t.Fatal(err)
	}
	e, err := content.Open(snap, c, "content/posts/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := content.Save(s, snap, c, content.Edit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": title}}, author); err != nil {
		t.Fatal(err)
	}
}

func current(t *testing.T, s *site.Site) content.Snapshot {
	t.Helper()
	snap, err := content.Current(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	return snap
}

// mainFile reads a file of the publish branch as the clone has it now.
func mainFile(t *testing.T, s *site.Site, p string) string {
	t.Helper()
	snap := current(t, s)
	b, err := readFS(snap, p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func readFS(snap content.Snapshot, p string) (string, error) {
	data, err := fs.ReadFile(snap.Main, p)
	return string(data), err
}

// setOrigin commits a new content for one file on origin's publish branch, as another device would.
func setOrigin(t *testing.T, srv *testgit.Server, url, content string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "w")
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=Test", "-c", "user.email=test@example.invalid"}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if out, err := exec.Command("git", "clone", "-q", "-b", "main", url, dir).CombinedOutput(); err != nil {
		t.Fatalf("clone: %v\n%s", err, out)
	}
	if err := os.MkdirAll(filepath.Join(dir, ".omasiv"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(standardsite.SettingsFile)), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "-A")
	run("commit", "-q", "-m", "settings")
	run("push", "-q", url, "main")
}

func TestPublishWritesTheLinkAndTheRecord(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seedOrigin(t, srv, true))
	_, client, sess := signedIn(t)
	var tids atproto.TIDClock

	editHello(t, s, "Edited hello")
	snap := current(t, s)
	plan, err := Prepare(snap, "posts/hello", now, &tids)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	if len(plan.Puts) != 1 || plan.Puts[0].Err != nil || plan.Puts[0].RKey == "" {
		t.Fatalf("plan puts = %+v", plan.Puts)
	}
	if !strings.Contains(string(plan.Overrides["content/posts/hello.md"]), "atproto:") {
		t.Fatalf("the planned file has no link: %q", plan.Overrides["content/posts/hello.md"])
	}

	target := Target{Site: s, Client: client, Session: &sess}
	res, err := Publish(context.Background(), target, plan, author, "Publish hello")
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if len(res.Outcomes) != 1 || res.Outcomes[0].State != Published || res.Outcomes[0].URI == "" {
		t.Fatalf("outcomes = %+v", res.Outcomes)
	}
	if !strings.Contains(mainFile(t, s, "content/posts/hello.md"), "uri: at://") {
		t.Fatal("the publish branch does not carry the link")
	}
	got, _, err := client.GetRecord(context.Background(), *target.Session, fakepds.DID, standardsite.CollectionDocument, plan.Puts[0].RKey)
	if err != nil {
		t.Fatalf("GetRecord: %v", err)
	}
	if !strings.Contains(string(got.Value), "Edited hello") {
		t.Fatalf("the record = %s", got.Value)
	}
}

// A file that keeps the published version gets no link, and its record is not written (ADR 0220).
func TestAFileKeptAsPublishedLeavesThePlan(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seedOrigin(t, srv, true))
	var tids atproto.TIDClock
	editHello(t, s, "Edited hello")
	plan, err := Prepare(current(t, s), "posts/hello", now, &tids)
	if err != nil {
		t.Fatal(err)
	}
	plan.LeavePublished(map[string]site.Choice{"content/posts/hello.md": {Side: site.Mine}})
	if len(plan.Puts) != 1 || len(plan.Overrides) != 1 {
		t.Fatalf("the draft's version left the plan: %+v", plan)
	}
	plan.LeavePublished(map[string]site.Choice{"content/posts/hello.md": {Side: site.Theirs}})
	if len(plan.Puts) != 0 || len(plan.Overrides) != 0 {
		t.Fatalf("plan = %+v", plan)
	}
}

func TestSignedOutEntriesPublishAndRetryLater(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seedOrigin(t, srv, true))
	_, client, sess := signedIn(t)
	var tids atproto.TIDClock

	editHello(t, s, "Later")
	plan, err := Prepare(current(t, s), "posts/hello", now, &tids)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Publish(context.Background(), Target{Site: s}, plan, author, "")
	if err != nil {
		t.Fatalf("Publish signed out: %v", err)
	}
	if res.Outcomes[0].State != SignedOut {
		t.Fatalf("outcome = %+v", res.Outcomes[0])
	}
	// The entry is published with its link; the record waits.
	if !strings.Contains(mainFile(t, s, "content/posts/hello.md"), "uri: at://") {
		t.Fatal("the link must be on the publish branch even when the record waits")
	}

	out, err := Retry(context.Background(), Target{Site: s, Client: client, Session: &sess}, current(t, s),
		content.Ref{Collection: "posts", Path: "content/posts/hello.md"}, now, &tids)
	if err != nil || out.State != Published {
		t.Fatalf("Retry = %+v, %v", out, err)
	}
}

func TestDeletingAnEntryDeletesItsRecord(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seedOrigin(t, srv, true))
	_, client, sess := signedIn(t)
	var tids atproto.TIDClock
	target := Target{Site: s, Client: client, Session: &sess}

	// Publish the entry first, so it has a record.
	editHello(t, s, "Published")
	plan, err := Prepare(current(t, s), "posts/hello", now, &tids)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Publish(context.Background(), target, plan, author, ""); err != nil {
		t.Fatal(err)
	}
	rkey := plan.Puts[0].RKey

	// Delete the entry in a draft and publish that.
	snap := current(t, s)
	c, _ := content.FindCollection(snap.Main, "posts")
	e, err := content.Open(snap, c, "content/posts/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := content.Delete(s, snap, c, e.Ref, e.Base, author); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	plan, err = Prepare(current(t, s), "posts/hello", now, &tids)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Deletes) != 1 {
		t.Fatalf("deletes = %+v", plan.Deletes)
	}
	res, err := Publish(context.Background(), target, plan, author, "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcomes[0].State != Deleted {
		t.Fatalf("outcome = %+v", res.Outcomes[0])
	}
	if _, _, err := client.GetRecord(context.Background(), *target.Session, fakepds.DID, standardsite.CollectionDocument, rkey); !errors.Is(err, atproto.ErrRecordNotFound) {
		t.Fatalf("the record survived its entry's deletion: %v", err)
	}
}

func TestPendingRecordKeepsTheLinkAndSaysWhy(t *testing.T) {
	srv := testgit.New(t)
	// Settings without a publication record yet: the entry publishes, its record cannot be built.
	url := seedOrigin(t, srv, false)
	settings := strings.Replace(settingsYAML, "publication: at://"+fakepds.DID+"/site.standard.publication/3kpub\n", "", 1)
	setOrigin(t, srv, url, settings)
	s := open(t, url)
	_, client, sess := signedIn(t)
	var tids atproto.TIDClock

	editHello(t, s, "Pending")
	plan, err := Prepare(current(t, s), "posts/hello", now, &tids)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Publish(context.Background(), Target{Site: s, Client: client, Session: &sess}, plan, author, "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcomes[0].State != Pending || !strings.Contains(res.Outcomes[0].Detail, "publication") {
		t.Fatalf("outcome = %+v", res.Outcomes[0])
	}
	if !strings.Contains(mainFile(t, s, "content/posts/hello.md"), "uri: at://") {
		t.Fatal("the link must be on the publish branch while the record is pending")
	}
}

func TestSiteWithoutSettingsOnlyPublishes(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seedOrigin(t, srv, false))
	var tids atproto.TIDClock
	editHello(t, s, "Plain")
	plan, err := Prepare(current(t, s), "posts/hello", now, &tids)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Overrides) != 0 || len(plan.Puts) != 0 || len(plan.Deletes) != 0 {
		t.Fatalf("a site with no settings planned records: %+v", plan)
	}
	if _, err := Publish(context.Background(), Target{Site: s}, plan, author, ""); err != nil {
		t.Fatal(err)
	}
}

func TestPublishRefusesADraftThatMovedAfterPlanning(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seedOrigin(t, srv, true))
	var tids atproto.TIDClock
	editHello(t, s, "First")
	plan, err := Prepare(current(t, s), "posts/hello", now, &tids)
	if err != nil {
		t.Fatal(err)
	}
	editHello(t, s, "Second")
	_, err = Publish(context.Background(), Target{Site: s}, plan, author, "")
	if !errors.Is(err, site.ErrDraftMoved) {
		t.Fatalf("Publish of a moved draft = %v, want ErrDraftMoved", err)
	}
	if strings.Contains(mainFile(t, s, "content/posts/hello.md"), "uri:") {
		t.Fatal("a refused publish linked the entry")
	}
}

func TestPrepareRefusesAMissingDraft(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seedOrigin(t, srv, true))
	var tids atproto.TIDClock
	if _, err := Prepare(current(t, s), "posts/nothing", now, &tids); !errors.Is(err, repo.ErrNotFound) {
		t.Fatalf("Prepare of no draft = %v", err)
	}
}

func TestPrepareNamesABrokenSettingsFile(t *testing.T) {
	srv := testgit.New(t)
	url := seedOrigin(t, srv, false)
	setOrigin(t, srv, url, "did: nope\n")
	s := open(t, url)
	var tids atproto.TIDClock
	editHello(t, s, "x")
	_, err := Prepare(current(t, s), "posts/hello", now, &tids)
	if err == nil || !strings.Contains(err.Error(), standardsite.SettingsFile) {
		t.Fatalf("broken settings = %v; the error must name the file", err)
	}
}

func TestPublishKeepsTheBlueskyReferenceOnTheRecord(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seedOrigin(t, srv, true))
	_, client, sess := signedIn(t)
	var tids atproto.TIDClock
	target := Target{Site: s, Client: client, Session: &sess}

	editHello(t, s, "Posted")
	plan, err := Prepare(current(t, s), "posts/hello", now, &tids)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Publish(context.Background(), target, plan, author, ""); err != nil {
		t.Fatal(err)
	}
	rkey := plan.Puts[0].RKey

	// The Bluesky flow adds the reference to the record; the entry's file does not carry it.
	rec, _, err := client.GetRecord(context.Background(), *target.Session, fakepds.DID, standardsite.CollectionDocument, rkey)
	if err != nil {
		t.Fatal(err)
	}
	var v map[string]any
	if err := json.Unmarshal(rec.Value, &v); err != nil {
		t.Fatal(err)
	}
	v["bskyPostRef"] = map[string]any{"uri": "at://" + fakepds.DID + "/app.bsky.feed.post/3post", "cid": "bafyposted"}
	if _, _, err := client.PutRecord(context.Background(), *target.Session, standardsite.CollectionDocument, rkey, v); err != nil {
		t.Fatal(err)
	}

	// A republish of the edited entry keeps the reference.
	editHello(t, s, "Edited again")
	plan, err = Prepare(current(t, s), "posts/hello", now, &tids)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Publish(context.Background(), target, plan, author, ""); err != nil {
		t.Fatal(err)
	}
	rec, _, err = client.GetRecord(context.Background(), *target.Session, fakepds.DID, standardsite.CollectionDocument, rkey)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rec.Value), "bafyposted") || !strings.Contains(string(rec.Value), "Edited again") {
		t.Fatalf("the republished record lost its Bluesky reference or its edit: %s", rec.Value)
	}
}

// commitFiles commits files to origin's publish branch, as another device would.
func commitFiles(t *testing.T, url string, files map[string]string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "w")
	if out, err := exec.Command("git", "clone", "-q", "-b", "main", url, dir).CombinedOutput(); err != nil {
		t.Fatalf("clone: %v\n%s", err, out)
	}
	for p, c := range files {
		full := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "another device")
	gitIn(t, dir, "push", "-q", url, "main")
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=Test", "-c", "user.email=test@example.invalid"}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestPublishTakesTheBlueskyReferenceFromTheEntry(t *testing.T) {
	srv := testgit.New(t)
	url := seedOrigin(t, srv, true)
	commitFiles(t, url, map[string]string{
		schema.BlueskyFile:       "did: " + fakepds.DID + "\nurl: https://example.com\n",
		"content/posts/hello.md": "---\ntitle: Hello\nbluesky:\n  uri: at://" + fakepds.DID + "/app.bsky.feed.post/3post\n  cid: bafyposted\n---\nHello body\n",
	})
	s := open(t, url)
	_, client, sess := signedIn(t)
	var tids atproto.TIDClock
	target := Target{Site: s, Client: client, Session: &sess}

	editHello(t, s, "With post")
	plan, err := Prepare(current(t, s), "posts/hello", now, &tids)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Publish(context.Background(), target, plan, author, ""); err != nil {
		t.Fatal(err)
	}
	rec, _, err := client.GetRecord(context.Background(), *target.Session, fakepds.DID, standardsite.CollectionDocument, plan.Puts[0].RKey)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rec.Value), `"bafyposted"`) {
		t.Fatalf("the record does not carry the entry's Bluesky reference: %s", rec.Value)
	}
}

func TestChooseIncludesAPublishedEntryAndLeavesItOut(t *testing.T) {
	srv := testgit.New(t)
	url := seedOrigin(t, srv, true)
	setOrigin(t, srv, url, strings.Replace(settingsYAML, "publish: all", "publish: explicit", 1))
	s := open(t, url)
	fake, client, sess := signedIn(t)
	var tids atproto.TIDClock
	target := Target{Site: s, Client: client, Session: &sess}
	ref := content.Ref{Collection: "posts", Path: "content/posts/hello.md"}

	out, err := Choose(context.Background(), target, current(t, s), ref, true, author, now, &tids)
	if err != nil || out.State != Published || out.URI == "" {
		t.Fatalf("include = %+v, %v", out, err)
	}
	if f := mainFile(t, s, ref.Path); !strings.Contains(f, "uri: at://") || !strings.Contains(f, "publish: true") {
		t.Fatalf("the publish branch after including:\n%s", f)
	}
	records := fake.Records()
	out, err = Choose(context.Background(), target, current(t, s), ref, false, author, now, &tids)
	if err != nil || out.State != Deleted {
		t.Fatalf("leave out = %+v, %v", out, err)
	}
	if got := fake.Records(); got != records-1 {
		t.Fatalf("records after leaving out = %d, want %d", got, records-1)
	}
	// Leaving it out again deletes again, so a delete that failed can be retried; a missing record is no error.
	if out, err := Choose(context.Background(), target, current(t, s), ref, false, author, now, &tids); err != nil || out.State != Deleted {
		t.Fatalf("leave out again = %+v, %v", out, err)
	}
	if f := mainFile(t, s, ref.Path); !strings.Contains(f, "publish: false") || !strings.Contains(f, "uri: at://") {
		t.Fatalf("the publish branch after leaving out:\n%s", f)
	}
	editHello(t, s, "Changed")
	if _, err := Choose(context.Background(), target, current(t, s), ref, true, author, now, &tids); !errors.Is(err, ErrDraft) {
		t.Fatalf("with a draft: %v", err)
	}
}
