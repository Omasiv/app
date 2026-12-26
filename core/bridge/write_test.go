package bridge

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

const writeName, writeEmail = "Test", "test@example.invalid"

// gitIn runs git in dir with a fixed identity, failing the test on error.
func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=Test", "-c", "user.email=test@example.invalid"}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// pushChange adds one commit to the site at url that rewrites the given file.
func pushChange(t *testing.T, url, file, content string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "work")
	gitIn(t, t.TempDir(), "clone", "-q", url, dir)
	if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(file)), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "commit", "-q", "-am", "change "+file)
	gitIn(t, dir, "push", "-q", "origin", "main")
}

// entryOf reads an entry and fails the test if the read does not succeed.
func entryOf(t *testing.T, dir, path string) wire.Entry {
	t.Helper()
	var e wire.Entry
	mustValue(t, Entry(dir, "main", "omasiv", "", "", "posts", path), &e)
	return e
}

// savedOf decodes a write's Value.
func savedOf(t *testing.T, r *Reply) wire.Saved {
	t.Helper()
	var s wire.Saved
	mustValue(t, r, &s)
	return s
}

func TestSaveWritesADraftThatReadsBack(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, readFiles()))
	base := entryOf(t, dir, "content/posts/hello.md").Base

	body := "Changed body\n"
	s := savedOf(t, SaveEntry(dir, "main", "omasiv", "", "", "posts", "content/posts/hello.md", base,
		`{"title":"Hello again"}`, "", body, true, writeName, writeEmail))
	if s.Draft == "" || !s.Changed || s.Rev == "" {
		t.Fatalf("saved = %+v", s)
	}

	e := entryOf(t, dir, "content/posts/hello.md")
	if e.Source != "draft" || e.Body != body || !strings.Contains(e.FieldsJSON, "Hello again") {
		t.Fatalf("draft entry = %+v", e)
	}
	var drafts []wire.Draft
	mustValue(t, Drafts(dir, "main", "omasiv", "", ""), &drafts)
	if len(drafts) != 1 || drafts[0].Name != s.Draft {
		t.Fatalf("drafts = %+v", drafts)
	}
}

func TestSaveOnAnOldBaseIsAnEntryConflict(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, readFiles()))
	base := entryOf(t, dir, "content/posts/hello.md").Base
	savedOf(t, SaveEntry(dir, "main", "omasiv", "", "", "posts", "content/posts/hello.md", base, "", "", "One\n", true, writeName, writeEmail))

	// A second editor that opened the entry before the first save still holds the old base.
	r := SaveEntry(dir, "main", "omasiv", "", "", "posts", "content/posts/hello.md", base, "", "", "Two\n", true, writeName, writeEmail)
	if r.Code != wire.CodeEntryConflict {
		t.Fatalf("code = %q (%s), want entryConflict", r.Code, r.Message)
	}
	var d wire.EntryConflictDetail
	if err := json.Unmarshal([]byte(r.DetailJSON), &d); err != nil || d.Kind == "" {
		t.Fatalf("detail = %q (%v)", r.DetailJSON, err)
	}
	if r.Path != "content/posts/hello.md" {
		t.Fatalf("path = %q", r.Path)
	}
}

func TestNewDuplicateAndDeleteEditTheDraft(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, readFiles()))

	if s := savedOf(t, NewEntry(dir, "main", "omasiv", "", "", "posts", "fresh", `{"title":"Fresh"}`, "Body\n", writeName, writeEmail)); s.Path != "content/posts/fresh.md" {
		t.Fatalf("new path = %q", s.Path)
	}
	if e := entryOf(t, dir, "content/posts/fresh.md"); e.Source != "draft" || !strings.Contains(e.FieldsJSON, "Fresh") {
		t.Fatalf("new entry = %+v", e)
	}

	other := entryOf(t, dir, "content/posts/other.md")
	if s := savedOf(t, DuplicateEntry(dir, "main", "omasiv", "", "", "posts", "content/posts/other.md", "other-copy", writeName, writeEmail)); s.Path != "content/posts/other-copy.md" {
		t.Fatalf("copy path = %q", s.Path)
	}
	if e := entryOf(t, dir, "content/posts/other-copy.md"); e.Body != other.Body {
		t.Fatalf("copy body = %q, want %q", e.Body, other.Body)
	}

	hello := entryOf(t, dir, "content/posts/hello.md")
	savedOf(t, DeleteEntry(dir, "main", "omasiv", "", "", "posts", "content/posts/hello.md", hello.Base, writeName, writeEmail))
	var list wire.EntryList
	mustValue(t, Entries(dir, "main", "omasiv", "", "", "posts", 0), &list)
	for _, e := range list.Entries {
		if e.Ref.Path == "content/posts/hello.md" && e.Pending != "delete" {
			t.Fatalf("hello pending = %q, want delete", e.Pending)
		}
	}
}

func TestMoveRenamesAnEntryInItsDraft(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, readFiles()))
	hello := entryOf(t, dir, "content/posts/hello.md")
	savedOf(t, MoveEntry(dir, "main", "omasiv", "", "", "posts", "content/posts/hello.md", "content/posts/hi.md", hello.Base, writeName, writeEmail))
	if e := entryOf(t, dir, "content/posts/hi.md"); !strings.Contains(e.Body, "Read [the other one]") {
		t.Fatalf("moved entry = %+v", e)
	}
}

func TestRestoreBringsBackAnOlderVersion(t *testing.T) {
	srv := testgit.New(t)
	url := readSite(t, srv, readFiles())
	dir := cloneFor(t, url)
	old := entryOf(t, dir, "content/posts/hello.md")

	// The site moves on: the body changes on the publish branch, and the clone fetches it.
	pushChange(t, url, "content/posts/hello.md", "---\ntitle: Hello\n---\nNew text only.\n")
	if r := Fetch(dir, "", "", nil); r.Code != "" {
		t.Fatalf("Fetch: %s", r.Code)
	}
	current := entryOf(t, dir, "content/posts/hello.md")
	if !strings.Contains(current.Body, "New text only") {
		t.Fatalf("published body = %q", current.Body)
	}

	savedOf(t, RestoreEntry(dir, "main", "omasiv", "", "", "posts", "content/posts/hello.md", old.Base, current.Base, writeName, writeEmail))
	if e := entryOf(t, dir, "content/posts/hello.md"); e.Source != "draft" || !strings.Contains(e.Body, "Read [the other one]") {
		t.Fatalf("restored entry = %+v", e)
	}
}

func TestDiscardDropsTheDraft(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, readFiles()))
	base := entryOf(t, dir, "content/posts/hello.md").Base
	s := savedOf(t, SaveEntry(dir, "main", "omasiv", "", "", "posts", "content/posts/hello.md", base, "", "", "Gone\n", true, writeName, writeEmail))

	if r := DiscardDraft(dir, "main", "omasiv", "", "", s.Draft); r.Code != "" {
		t.Fatalf("DiscardDraft: %s %s", r.Code, r.Message)
	}
	var drafts []wire.Draft
	mustValue(t, Drafts(dir, "main", "omasiv", "", ""), &drafts)
	if len(drafts) != 0 {
		t.Fatalf("drafts after discard = %+v", drafts)
	}
	if e := entryOf(t, dir, "content/posts/hello.md"); e.Source != "main" {
		t.Fatalf("entry after discard source = %q", e.Source)
	}
	if r := DiscardDraft(dir, "main", "omasiv", "", "", s.Draft); r.Code != "noDraft" {
		t.Fatalf("discarding again = %q, want noDraft", r.Code)
	}
}

func TestBadFieldJSONIsInvalid(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, readFiles()))
	base := entryOf(t, dir, "content/posts/hello.md").Base
	if r := SaveEntry(dir, "main", "omasiv", "", "", "posts", "content/posts/hello.md", base, "{not json", "", "", false, writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("code = %q, want invalid", r.Code)
	}
}

// A rename says where the entry went, so the shell can open it, and discarding it puts the entry back (ADR 0222).
func TestRenameSaysWhereTheEntryWent(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, readFiles()))
	hello := entryOf(t, dir, helloPath)
	s := savedOf(t, MoveEntryTo(dir, "main", "omasiv", "", "", "posts", "posts", helloPath, "hi", hello.Base, writeName, writeEmail))
	if s.Path != "content/posts/hi.md" || entryOf(t, dir, s.Path).Body != hello.Body {
		t.Fatalf("saved = %+v", s)
	}
	if r := DiscardDraft(dir, "main", "omasiv", "", "", s.Draft); r.Code != "" {
		t.Fatalf("DiscardDraft: %s %s", r.Code, r.Message)
	}
	if e := entryOf(t, dir, helloPath); e.Source != "main" || e.Pending != "" {
		t.Fatalf("after the discard = %+v", e)
	}
}
