package api

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/hosts"
	"github.com/webxsid/pressroom/core/internal/testgit"
	"github.com/webxsid/pressroom/core/schema"
)

// onServer is the file at rev ("" = missing) on the remote.
func onServer(t *testing.T, srv *testgit.Server, rev, path string) string {
	t.Helper()
	cmd := exec.Command("git", "show", rev+":"+path)
	cmd.Dir = srv.Dir("site")
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return string(out)
}

// syncUp sends the site's unsynced saves to the host, as the background sync
// does, and fails the test if any draft is blocked.
func syncUp(t *testing.T, s *Service, siteID string) SyncResult {
	t.Helper()
	r, err := s.Sync(context.Background(), siteID)
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if len(r.Blocked) != 0 {
		t.Fatalf("Sync blocked %+v", r.Blocked)
	}
	return r
}

func draftBranch(name string) string { return draftPrefix + "/drafts/" + name }

func open(t *testing.T, s *Service, siteID, collection, path string) Entry {
	t.Helper()
	e, err := s.GetEntry(siteID, EntryRef{Collection: collection, Path: path})
	if err != nil {
		t.Fatalf("GetEntry %s: %v", path, err)
	}
	return e
}

func strp(s string) *string { return &s }

func save(t *testing.T, s *Service, siteID string, e EntryEdit) SaveResult {
	t.Helper()
	r, err := s.SaveDraft(context.Background(), siteID, e)
	if err != nil {
		t.Fatalf("SaveDraft: %v", err)
	}
	return r
}

// Review Focus 1: one field changed, every other byte kept.
func TestSaveDraftEditsOneField(t *testing.T) {
	srv, _, s, site := contentSite(t)
	for _, c := range []struct{ collection, path, want string }{
		{"posts", "content/posts/2026-01-05-hello.md", "---\ntitle: Hello, world\ndate: 2026-01-05\n# a comment\ntags: [a, b]\n---\n\nHello body.\n"},
		{"posts", "content/posts/crlf.md", "---\r\ntitle: Hello, world\r\ndate: 2026-02-01\r\n---\r\n\r\nCRLF body.\r\n"},
		{"pages", "content/pages/about.md", "+++\ntitle = \"Hello, world\"\ndate = 2024-06-01\n+++\nAbout us.\n"},
	} {
		e := open(t, s, site.ID, c.collection, c.path)
		fields := map[string]any{}
		for k, v := range e.Fields {
			fields[k] = v // the whole form, as the interface sends it
		}
		fields["title"] = "Hello, world"
		r := save(
			t,
			s,
			site.ID,
			EntryEdit{Ref: e.Ref, Base: e.Base, Fields: fields, Body: strp(e.Body)},
		)
		if !r.Changed || r.Draft.Entry != e.Ref || r.Draft.Rev == "" {
			t.Fatalf("%s: result %+v", c.path, r)
		}
		syncUp(t, s, site.ID)
		if got := onServer(t, srv, draftBranch(r.Draft.Name), c.path); got != c.want {
			t.Errorf("%s on the draft branch:\n%q\nwant\n%q", c.path, got, c.want)
		}
		if got := onServer(t, srv, "main", c.path); got != contentFiles[c.path] {
			t.Errorf("%s changed on main", c.path)
		}
	}
}

func TestSaveDraftNoChange(t *testing.T) {
	srv, _, s, site := contentSite(t)
	e := open(t, s, site.ID, "posts", "content/posts/crlf.md")
	before := srv.Requests()
	r := save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: e.Fields, Body: strp(e.Body)},
	)
	if r.Changed || srv.Requests() != before {
		t.Fatalf("a save with nothing changed: %+v, %d requests", r, srv.Requests()-before)
	}
}

func TestSaveDraftBodyDatesUnknownAndDelete(t *testing.T) {
	srv, _, s, site := contentSite(t)
	e := open(t, s, site.ID, "posts", "content/posts/2026-01-05-hello.md")
	r := save(t, s, site.ID, EntryEdit{
		Ref: e.Ref, Base: e.Base,
		Fields: map[string]any{
			"date":     "2026-02-01",
			"subtitle": "2026-03-01",
			"count":    float64(3),
			"draft":    true,
		},
		Delete: []string{"tags"},
		Body:   strp("\nNew body.\n"),
	})
	syncUp(t, s, site.ID)
	got := onServer(t, srv, draftBranch(r.Draft.Name), e.Ref.Path)
	// date is a date field: unquoted. subtitle is not in the schema: a string, quoted.
	// title, the comment and key order are kept; tags is gone.
	want := "---\ntitle: Hello\ndate: 2026-02-01\n# a comment\ncount: 3\ndraft: true\nsubtitle: \"2026-03-01\"\n---\n\nNew body.\n"
	if got != want {
		t.Fatalf("saved:\n%q\nwant\n%q", got, want)
	}
	page := open(t, s, site.ID, "pages", "content/pages/about.md")
	r = save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: page.Ref, Base: page.Base, Fields: map[string]any{"date": "2024-07-01"}},
	)
	syncUp(t, s, site.ID)
	if got := onServer(t, srv, draftBranch(r.Draft.Name), page.Ref.Path); got != "+++\ntitle = \"About\"\ndate = 2024-07-01\n+++\nAbout us.\n" {
		t.Fatalf("TOML date saved as %q, want a TOML date", got)
	}
}

func TestSaveDraftTwiceUsesTheDraft(t *testing.T) {
	srv, _, s, site := contentSite(t)
	e := open(t, s, site.ID, "posts", "content/posts/crlf.md")
	r1 := save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "One"}},
	)
	e = open(t, s, site.ID, "posts", e.Ref.Path)
	if e.Source != "draft" || e.Base != r1.Draft.Rev {
		t.Fatalf(
			"after a save the entry opens from %s at %s, want the draft at %s",
			e.Source,
			e.Base,
			r1.Draft.Rev,
		)
	}
	r2 := save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Two"}},
	)
	if r2.Draft.Name != r1.Draft.Name || r2.Draft.Name != "posts/crlf" {
		t.Fatalf("draft names %q, %q", r1.Draft.Name, r2.Draft.Name)
	}
	syncUp(t, s, site.ID)
	if parent := cli(t, srv.Dir("site"), "rev-parse", draftBranch(r2.Draft.Name)+"^"); parent != r1.Draft.Rev {
		t.Fatalf("second save's parent = %s, want the first save %s", parent, r1.Draft.Rev)
	}
}

func TestSaveDraftConflict(t *testing.T) { // Review Focus 3
	srv, url, s, site := contentSite(t)
	e := open(t, s, site.ID, "posts", "content/posts/crlf.md")
	r1 := save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Mine 1"}},
	)
	syncUp(t, s, site.ID)
	mine := open(t, s, site.ID, "posts", e.Ref.Path) // opened at r1

	// Another device continues the same draft and pushes.
	other := otherDevice(t, url)
	if err := other.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
	theirs := "---\r\ntitle: Theirs\r\n---\r\n"
	if _, err := savePushed(other, context.Background(), r1.Draft.Name, gitsync.Change{
		Base: r1.Draft.Rev, Message: "draft",
		Files: map[string][]byte{e.Ref.Path: []byte(theirs)},
	}); err != nil {
		t.Fatal(err)
	}
	// This device does not know yet, so its next save is local and fine...
	r2, err := s.SaveDraft(
		context.Background(),
		site.ID,
		EntryEdit{Ref: mine.Ref, Base: mine.Base, Fields: map[string]any{"title": "Mine 2"}},
	)
	if err != nil || !r2.Changed {
		t.Fatalf("a local save: %+v %v", r2, err)
	}
	// ...and the sync, which learns of the other device's save, does not overwrite it.
	sr, err := s.Sync(context.Background(), site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(sr.Pushed) != 0 || len(sr.Blocked) != 1 || sr.Blocked[0].Draft != r1.Draft.Name ||
		!strings.Contains(sr.Blocked[0].Message, "another device") {
		t.Fatalf("sync = %+v", sr)
	}
	if got := onServer(t, srv, draftBranch(r1.Draft.Name), e.Ref.Path); got != theirs {
		t.Fatalf("their save was lost: %q", got)
	}
	// The work here is kept and still what this device shows.
	if kept := open(t, s, site.ID, "posts", e.Ref.Path); kept.Fields["title"] != "Mine 2" {
		t.Fatalf("local work: %v", kept.Fields)
	}

	// Main moved under an entry opened from main: refused too.
	fresh := open(t, s, site.ID, "posts", "content/posts/nodate.md")
	w := t.TempDir()
	cli(t, w, "clone", url, ".")
	cli(t, w, "config", "core.autocrlf", "false")
	writeFile(t, w, "content/posts/nodate.md", "---\ntitle: Changed on main\n---\n")
	cli(t, w, "commit", "-am", "edit on main")
	cli(t, w, "push", "origin", "HEAD:main")
	if _, err := s.Sync(context.Background(), site.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveDraft(context.Background(), site.ID, EntryEdit{Ref: fresh.Ref, Base: fresh.Base, Fields: map[string]any{"title": "Mine"}}); !errors.Is(
		err,
		ErrConflict,
	) {
		t.Fatalf("saving an entry changed on main since it was opened = %v, want ErrConflict", err)
	}
}

func TestSaveDraftReadOnly(t *testing.T) {
	srv, _, s, site := contentSite(t)
	e := open(t, s, site.ID, "posts", "content/posts/data.md")
	before := srv.Requests()
	if _, err := s.SaveDraft(context.Background(), site.ID, EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "x"}}); !errors.Is(
		err,
		ErrReadOnly,
	) {
		t.Fatalf("saving JSON frontmatter = %v, want ErrReadOnly", err)
	}
	mdx := open(t, s, site.ID, "posts", "content/posts/comp.mdx")
	if _, err := s.SaveDraft(context.Background(), site.ID, EntryEdit{Ref: mdx.Ref, Base: mdx.Base, Fields: map[string]any{"title": "x"}}); !errors.Is(
		err,
		ErrReadOnly,
	) {
		t.Fatalf("saving MDX = %v, want ErrReadOnly", err)
	}
	if srv.Requests() != before {
		t.Fatal("a read-only save reached the network")
	}
}

func TestSaveDraftNew(t *testing.T) {
	srv, _, s, site := contentSite(t)
	s.now = func() time.Time { return time.Date(2027, 1, 15, 9, 0, 0, 0, time.Local) }
	r := save(t, s, site.ID, EntryEdit{
		Ref: EntryRef{Collection: "posts"}, New: true, Slug: "My Post!",
		Fields: map[string]any{"title": "My Post", "date": "2027-01-15"}, Body: strp("Hello.\n"),
	})
	p := "content/posts/2027-01-15-my-post.md"
	if r.Draft.Entry.Path != p || r.Draft.Name != "posts/my-post" || !r.Changed {
		t.Fatalf("new entry = %+v", r)
	}
	syncUp(t, s, site.ID)
	if got := onServer(t, srv, draftBranch(r.Draft.Name), p); got != "---\ntitle: My Post\ndate: 2027-01-15\n---\nHello.\n" {
		t.Fatalf("new file = %q", got)
	}
	list, _ := s.ListEntries(site.ID, "posts")
	if list.Entries[0].Ref.Path != p || !list.Entries[0].DraftOnly {
		t.Fatalf("new entry not listed first as draft-only: %+v", list.Entries[0])
	}
	if _, err := s.SaveDraft(context.Background(), site.ID, EntryEdit{Ref: EntryRef{Collection: "posts"}, New: true, Slug: "my post", Fields: map[string]any{}}); !errors.Is(
		err,
		ErrExists,
	) {
		t.Fatalf("creating it again = %v, want ErrExists", err)
	}
	// Same slug as an older dated post: allowed (Jekyll), with its own draft name.
	s.now = func() time.Time { return time.Date(2027, 2, 1, 9, 0, 0, 0, time.Local) }
	again := save(
		t,
		s,
		site.ID,
		EntryEdit{
			Ref:    EntryRef{Collection: "posts"},
			New:    true,
			Slug:   "hello",
			Fields: map[string]any{"title": "Hello again"},
		},
	)
	if again.Draft.Entry.Path != "content/posts/2027-02-01-hello.md" ||
		again.Draft.Name != "posts/hello" {
		t.Fatalf("second hello = %+v", again)
	}
	old := open(t, s, site.ID, "posts", "content/posts/2026-01-05-hello.md")
	if r := save(t, s, site.ID, EntryEdit{Ref: old.Ref, Base: old.Base, Fields: map[string]any{"title": "Old hello"}}); r.Draft.Name != "posts/hello-2" {
		t.Fatalf(
			"the older hello's draft = %q, want posts/hello-2 (posts/hello is taken)",
			r.Draft.Name,
		)
	}
	// A TOML collection creates TOML; a slug that exists on main is refused.
	page := save(
		t,
		s,
		site.ID,
		EntryEdit{
			Ref:    EntryRef{Collection: "pages"},
			New:    true,
			Slug:   "contact",
			Fields: map[string]any{"title": "Contact"},
		},
	)
	syncUp(t, s, site.ID)
	if got := onServer(t, srv, draftBranch(page.Draft.Name), "content/pages/contact.md"); got != "+++\ntitle = \"Contact\"\n+++\n" {
		t.Fatalf("new TOML file = %q", got)
	}
	if _, err := s.SaveDraft(context.Background(), site.ID, EntryEdit{Ref: EntryRef{Collection: "pages"}, New: true, Slug: "About", Fields: map[string]any{}}); !errors.Is(
		err,
		ErrExists,
	) {
		t.Fatalf("creating an entry that exists on main = %v, want ErrExists", err)
	}
}

func TestSaveDraftBadPath(t *testing.T) { // Review Focus 2
	srv, _, s, site := contentSite(t)
	main := open(t, s, site.ID, "posts", "content/posts/crlf.md").Base
	before := srv.Requests()
	for _, p := range []string{"content/posts/../../pressroom.yml", "/etc/passwd", "content/pages/about.md", ".git/config"} {
		_, err := s.SaveDraft(
			context.Background(),
			site.ID,
			EntryEdit{
				Ref:    EntryRef{Collection: "posts", Path: p},
				Base:   main,
				Fields: map[string]any{"title": "x"},
			},
		)
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("SaveDraft(%q) = %v, want ErrNotFound", p, err)
		}
	}
	if srv.Requests() != before {
		t.Fatal("a refused path reached the network")
	}
}

func TestCommitAuthor(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	for _, c := range []struct {
		a           *Account
		name, email string
	}{
		{&Account{Auth: AuthGitHubApp, Kind: hosts.GitHub, Host: "github.com", Username: "octocat", RemoteID: "42"}, "octocat", "42+octocat@users.noreply.github.com"},
		{&Account{Auth: AuthToken, Kind: hosts.Gitea, Host: "codeberg.org", Username: "sam", Label: "sam@codeberg.org"}, "sam", "sam@codeberg.org"},
		{&Account{Auth: AuthToken, Kind: hosts.Generic, Host: "git.example.com", Label: "work"}, "work", "work@git.example.com"},
		{nil, defaultAuthorName, defaultAuthorEmail},
	} {
		got := commitAuthor(c.a, now)
		if got.Name != c.name || got.Email != c.email || !got.When.Equal(now) {
			t.Errorf("commitAuthor(%+v) = %+v, want %s <%s>", c.a, got, c.name, c.email)
		}
	}
}

func TestCommitAuthorOverride(t *testing.T) {
	w, a, site := signedInSite(t)
	name, email := "  Sam Writer ", "sam@example.com"
	if _, err := w.s.UpdateAccount(a.ID, AccountUpdate{AuthorName: &name, AuthorEmail: &email}); err != nil {
		t.Fatal(err)
	}
	e := open(t, w.s, site.ID, "posts", "content/posts/hello.md")
	r := save(
		t,
		w.s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "By Sam"}},
	)
	syncUp(t, w.s, site.ID)
	if got := cli(t, w.git.Dir("octocat/site"), "log", "-1", "--format=%an <%ae>", draftBranch(r.Draft.Name)); got != "Sam Writer <sam@example.com>" {
		t.Fatalf("author = %q", got)
	}
	empty := ""
	if _, err := w.s.UpdateAccount(a.ID, AccountUpdate{AuthorName: &empty, AuthorEmail: &empty}); err != nil {
		t.Fatal(err)
	}
	e = open(t, w.s, site.ID, "posts", "content/posts/hello.md")
	r = save(
		t,
		w.s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Default again"}},
	)
	syncUp(t, w.s, site.ID)
	if got := cli(t, w.git.Dir("octocat/site"), "log", "-1", "--format=%an <%ae>", draftBranch(r.Draft.Name)); got != "octocat <42+octocat@users.noreply.github.com>" {
		t.Fatalf("author after clearing = %q", got)
	}
	// Validation.
	bad, blank := "not-an-email", "  "
	if _, err := w.s.UpdateAccount(a.ID, AccountUpdate{AuthorEmail: &bad}); err == nil {
		t.Error("a bad email was accepted")
	}
	if _, err := w.s.UpdateAccount(a.ID, AccountUpdate{Label: &blank}); err == nil {
		t.Error("an empty label was accepted")
	}
	label := "Personal"
	if got, err := w.s.UpdateAccount(a.ID, AccountUpdate{Label: &label}); err != nil ||
		got.Label != "Personal" {
		t.Fatalf("label update = %+v, %v", got, err)
	}
	if _, err := w.s.UpdateAccount("nope", AccountUpdate{}); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown account: %v", err)
	}
}

func TestSaveDraftWithGitHubSignIn(t *testing.T) {
	w, a, site := signedInSite(t)
	e := open(t, w.s, site.ID, "posts", "content/posts/hello.md")
	w.clock.Advance(7*time.Hour + 58*time.Minute) // the token needs a refresh first
	r := save(
		t,
		w.s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Signed in"}},
	)
	if !r.Changed || refreshes(w) != 0 {
		t.Fatalf("a save needs no token: result %+v, %d refreshes", r, refreshes(w))
	}
	syncUp(t, w.s, site.ID) // the sync is what needs it
	if refreshes(w) != 1 {
		t.Fatalf("%d refreshes", refreshes(w))
	}
	author := cli(
		t,
		w.git.Dir("octocat/site"),
		"log",
		"-1",
		"--format=%an <%ae>",
		draftBranch(r.Draft.Name),
	)
	if author != "octocat <42+octocat@users.noreply.github.com>" {
		t.Fatalf("author = %q", author)
	}
	_ = a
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

// Main changed on the server but this device has not synced. A save is local, so
// it succeeds; the conflict shows when the draft is published (which fetches).
func TestSaveDraftConflictUnsyncedMain(t *testing.T) {
	srv, url, s, site := contentSite(t)
	e := open(t, s, site.ID, "posts", "content/posts/nodate.md")
	w := t.TempDir()
	cli(t, w, "clone", url, ".")
	cli(t, w, "config", "core.autocrlf", "false")
	theirs := "---\ntitle: Changed on main\nextra: kept\n---\nTheir body.\n"
	writeFile(t, w, "content/posts/nodate.md", theirs)
	cli(t, w, "commit", "-am", "edit on main")
	cli(t, w, "push", "origin", "HEAD:main")
	r, err := s.SaveDraft(
		context.Background(),
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Mine"}},
	)
	if err != nil {
		t.Fatalf("a local save over an unsynced main change: %v", err)
	}
	_, err = s.Publish(context.Background(), site.ID, r.Draft, PublishOptions{})
	wantConflict(t, err, ConflictPath)
	if got := onServer(t, srv, "main", e.Ref.Path); got != theirs {
		t.Fatalf("main = %q", got)
	}
}

// overJSON is an Entry as the interface gets it, over JSON.
func overJSON(t *testing.T, e Entry) Entry {
	t.Helper()
	b, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	var out Entry
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// The interface sends the whole form back, over JSON.
func TestSaveDraftFullFormOverJSON(t *testing.T) {
	srv, _, s, site := contentSite(t)
	for _, p := range []string{"content/posts/big.md", "content/posts/hugo.md", "content/posts/2026-01-05-hello.md", "content/posts/crlf.md"} {
		e := overJSON(t, open(t, s, site.ID, "posts", p))
		before := srv.Requests()
		r := save(
			t,
			s,
			site.ID,
			EntryEdit{Ref: e.Ref, Base: e.Base, Fields: e.Fields, Body: strp(e.Body)},
		)
		if r.Changed || srv.Requests() != before {
			t.Errorf("%s: unchanged full form made a commit", p)
		}
		e.Fields["title"] = "Edited"
		r = save(
			t,
			s,
			site.ID,
			EntryEdit{Ref: e.Ref, Base: e.Base, Fields: e.Fields, Body: strp(e.Body)},
		)
		syncUp(t, s, site.ID)
		want := contentFiles[p]
		for _, old := range []string{`title = "Hugo"`, "title: Windows", "title: Big", "title: Hello"} {
			want = strings.Replace(
				want,
				old,
				map[bool]string{true: `title = "Edited"`, false: "title: Edited"}[strings.HasPrefix(old, "title =")],
				1,
			)
		}
		if got := onServer(t, srv, draftBranch(r.Draft.Name), p); got != want {
			t.Errorf("%s after a title edit:\n%q\nwant\n%q", p, got, want)
		}
	}
}

// Filename tokens naming a field are filled from the new entry's values.
func TestSaveDraftNewFieldTokens(t *testing.T) {
	files := map[string]string{
		"pressroom.yml": `version: 1
collections:
  - name: now
    path: now
    filename: "{updatedAt}.md"
    fields: [{name: updatedAt, type: date}, {name: title, type: string}]
  - name: work
    path: work
    filename: "{fields.title}.md"
    fields: [{name: title, type: string}]
`,
	}
	_, url := seedFiles(t, files)
	s := newService(t, t.TempDir())
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	r := save(
		t,
		s,
		site.ID,
		EntryEdit{
			Ref:    EntryRef{Collection: "now"},
			New:    true,
			Slug:   "ignored",
			Fields: map[string]any{"updatedAt": "2026-11-16"},
		},
	)
	if r.Draft.Entry.Path != "now/2026-11-16.md" {
		t.Errorf("now path = %q", r.Draft.Entry.Path)
	}
	r = save(
		t,
		s,
		site.ID,
		EntryEdit{
			Ref:    EntryRef{Collection: "work"},
			New:    true,
			Slug:   "x",
			Fields: map[string]any{"title": "Big Co!"},
		},
	)
	if r.Draft.Entry.Path != "work/big-co.md" {
		t.Errorf("work path = %q", r.Draft.Entry.Path)
	}
	if _, err := s.SaveDraft(context.Background(), site.ID, EntryEdit{Ref: EntryRef{Collection: "now"}, New: true, Slug: "y", Fields: map[string]any{}}); err == nil ||
		!strings.Contains(err.Error(), "updatedAt") {
		t.Errorf("missing token field = %v, want an error naming updatedAt", err)
	}
}

// A new entry with only a body, as in a "raw" collection, is written without a front matter block.
func TestApplyEditNewBodyOnlyHasNoFrontMatter(t *testing.T) {
	body := "hello\n"
	got, err := applyEdit(
		schema.Collection{Name: "notes", Format: schema.YAMLFrontmatter},
		nil,
		EntryEdit{Body: &body},
	)
	if err != nil || string(got) != "hello\n" {
		t.Fatalf("got %q, %v", got, err)
	}
}
