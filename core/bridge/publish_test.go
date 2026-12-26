package bridge

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

const helloPath = "content/posts/hello.md"

// editHello saves a new body for hello.md in the clone at dir and returns the draft's saved state.
func editHello(t *testing.T, dir, body string) wire.Saved {
	t.Helper()
	base := entryOf(t, dir, helloPath).Base
	return savedOf(t, SaveEntry(dir, "main", "omasiv", "", "", "posts", helloPath, base, "", "", body, true, writeName, writeEmail))
}

// originBody reads hello.md from a fresh clone, which shows what origin's publish branch holds now.
func originBody(t *testing.T, url string) string {
	t.Helper()
	return entryOf(t, cloneFor(t, url), helloPath).Body
}

func TestPublishLandsTheDraftOnOrigin(t *testing.T) {
	srv := testgit.New(t)
	url := readSite(t, srv, readFiles())
	dir := cloneFor(t, url)
	s := editHello(t, dir, "Published body\n")

	r := Publish(dir, "main", "omasiv", "", "", "", "", s.Draft, "Edit hello", "", "", writeName, writeEmail)
	if r.Code != "" || len(r.Value) != 40 {
		t.Fatalf("Publish: code %q value %q (%s)", r.Code, r.Value, r.Message)
	}
	if got := originBody(t, url); got != "Published body\n" {
		t.Fatalf("origin body = %q", got)
	}
	var drafts []wire.Draft
	mustValue(t, Drafts(dir, "main", "omasiv", "", ""), &drafts)
	if len(drafts) != 0 {
		t.Fatalf("drafts after publish = %+v", drafts)
	}
}

func TestPublishConflictShowsBothVersionsUntilAChoiceIsGiven(t *testing.T) {
	srv := testgit.New(t)
	url := readSite(t, srv, readFiles())
	a := cloneFor(t, url)
	b := cloneFor(t, url)

	sa := editHello(t, a, "A text\n")
	sb := editHello(t, b, "B text\n")
	if r := Publish(b, "main", "omasiv", "", "", "", "", sb.Draft, "", "", "", writeName, writeEmail); r.Code != "" {
		t.Fatalf("B publish: %s", r.Code)
	}

	r := Publish(a, "main", "omasiv", "", "", "", "", sa.Draft, "", "", "", writeName, writeEmail)
	if r.Code != "conflict" {
		t.Fatalf("code = %q (%s), want conflict", r.Code, r.Message)
	}
	var d wire.ConflictDetail
	if err := json.Unmarshal([]byte(r.DetailJSON), &d); err != nil || len(d.Paths) != 1 {
		t.Fatalf("detail = %q (%v)", r.DetailJSON, err)
	}
	p := d.Paths[0]
	if p.Path != helloPath || !strings.Contains(p.Mine.Text, "A text") || !strings.Contains(p.Theirs.Text, "B text") {
		t.Fatalf("conflict = %+v", p)
	}
	if got := originBody(t, url); got != "B text\n" {
		t.Fatalf("a refused publish changed origin: %q", got)
	}

	// Choosing the draft's version publishes it.
	ok := Publish(a, "main", "omasiv", "", "", "", "", sa.Draft, "", "", `{"`+helloPath+`":{"side":"mine","token":"`+p.Token+`"}}`, writeName, writeEmail)
	if ok.Code != "" {
		t.Fatalf("publish with a choice: %s %s", ok.Code, ok.Message)
	}
	if got := originBody(t, url); got != "A text\n" {
		t.Fatalf("origin after choosing mine = %q", got)
	}
}

func TestPublishRefusesADraftThatMovedSinceItWasRead(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, readFiles()))
	first := editHello(t, dir, "one\n")
	editHello(t, dir, "two\n") // the draft moves on; the caller still holds first.Rev

	r := Publish(dir, "main", "omasiv", "", "", "", "", first.Draft, "", first.Rev, "", writeName, writeEmail)
	if r.Code != wire.CodeDraftMoved {
		t.Fatalf("code = %q (%s), want draftMoved", r.Code, r.Message)
	}
}

func TestBadPublishArgumentsAreInvalid(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, readFiles()))
	s := editHello(t, dir, "x\n")
	if r := Publish(dir, "main", "omasiv", "", "", "", "", s.Draft, "", "not-a-hash", "", writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("short tip = %q", r.Code)
	}
	if r := Publish(dir, "main", "omasiv", "", "", "", "", s.Draft, "", "", `{"`+helloPath+`":"both"}`, writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("unknown side = %q", r.Code)
	}
}

func TestSyncSendsDraftsToOrigin(t *testing.T) {
	srv := testgit.New(t)
	url := readSite(t, srv, readFiles())
	a := cloneFor(t, url)
	s := editHello(t, a, "Synced body\n")

	if r := Sync(a, "main", "omasiv", "", "", "", writeName, writeEmail); r.Code != "" {
		t.Fatalf("Sync: %s %s", r.Code, r.Message)
	}
	// A second device sees the draft after it fetches.
	b := cloneFor(t, url)
	var drafts []wire.Draft
	mustValue(t, Drafts(b, "main", "omasiv", "", ""), &drafts)
	if len(drafts) != 1 || drafts[0].Name != s.Draft {
		t.Fatalf("drafts on the second device = %+v", drafts)
	}
}

func TestSyncClashNeedsAChoiceAndCarriesBothDrafts(t *testing.T) {
	srv := testgit.New(t)
	url := readSite(t, srv, readFiles())
	a := cloneFor(t, url)
	b := cloneFor(t, url)

	sa := editHello(t, a, "From A\n")
	if r := Sync(a, "main", "omasiv", "", "", "", writeName, writeEmail); r.Code != "" {
		t.Fatalf("A sync: %s", r.Code)
	}
	editHello(t, b, "From B\n")

	r := Sync(b, "main", "omasiv", "", "", "", writeName, writeEmail)
	if r.Code != "syncConflict" {
		t.Fatalf("code = %q (%s), want syncConflict", r.Code, r.Message)
	}
	var d wire.SyncDetail
	if err := json.Unmarshal([]byte(r.DetailJSON), &d); err != nil || len(d.Drafts) != 1 || d.Drafts[0].Draft != sa.Draft {
		t.Fatalf("detail = %q (%v)", r.DetailJSON, err)
	}
	if got := d.Drafts[0].Paths[0]; got.Path != helloPath || !strings.Contains(got.Mine.Text, "From B") || !strings.Contains(got.Theirs.Text, "From A") {
		t.Fatalf("clash = %+v", got)
	}

	choice := `{"` + sa.Draft + `":{"` + helloPath + `":{"side":"mine","token":"` + d.Drafts[0].Paths[0].Token + `"}}}`
	if ok := Sync(b, "main", "omasiv", "", "", choice, writeName, writeEmail); ok.Code != "" {
		t.Fatalf("sync with a choice: %s %s", ok.Code, ok.Message)
	}
}

// A choice has to say which versions it is about (ADR 0220).
func TestAChoiceWithoutItsTokenIsInvalid(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, readFiles()))
	d := editHello(t, dir, "text\n").Draft
	for _, choice := range []string{`{"side":"mine"}`, `{"side":"both","token":"a:b"}`, `"mine"`} {
		if r := Publish(dir, "main", "omasiv", "", "", "", "", d, "", "", `{"`+helloPath+`":`+choice+`}`, writeName, writeEmail); r.Code != "invalid" {
			t.Errorf("publish with %s: code %q", choice, r.Code)
		}
		if r := Sync(dir, "main", "omasiv", "", "", `{"`+d+`":{"`+helloPath+`":`+choice+`}}`, writeName, writeEmail); r.Code != "invalid" {
			t.Errorf("sync with %s: code %q", choice, r.Code)
		}
	}
}

// What is typed during a publish is saved on the version it published (ADR 0221): the text reads back as it was saved,
// and a save on its base is a new draft that publishes without a conflict.
func TestAPostIsEditedOnFromItsPublishedVersion(t *testing.T) {
	srv := testgit.New(t)
	url := readSite(t, srv, readFiles())
	dir := cloneFor(t, url)
	for _, body := range []string{"No newline at the end", "\nOne before, two after\n\n"} {
		d := editHello(t, dir, body)
		if r := Publish(dir, "main", "omasiv", "", "", "", "", d.Draft, "", d.Rev, "", writeName, writeEmail); r.Code != "" {
			t.Fatalf("publish: %s %s", r.Code, r.Message)
		}
		var e wire.Entry
		mustValue(t, Entry(dir, "main", "omasiv", "", "", "posts", helloPath), &e)
		if e.Body != body || e.Source != "main" {
			t.Fatalf("after the publish: %q (%s), want %q", e.Body, e.Source, body)
		}
	}
}
