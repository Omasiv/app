package bridge

import (
	"strings"
	"testing"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

// historySite is a site whose hello.md has two versions on the publish branch: the original, and one a later commit
// rewrote. It returns the clone (after both commits) and the original's commit.
func historySite(t *testing.T) (dir, original string) {
	t.Helper()
	srv := testgit.New(t)
	url := readSite(t, srv, readFiles())
	original = entryOf(t, cloneFor(t, url), helloPath).Base
	pushChange(t, url, helloPath, "---\ntitle: Hello\n---\nNew text only.\n")
	return cloneFor(t, url), original
}

func TestEntryHistoryListsTheChangesNewestFirst(t *testing.T) {
	dir, original := historySite(t)

	var h wire.History
	mustValue(t, EntryHistory(dir, "main", "omasiv", "", "", "posts", helloPath, 0), &h)
	if len(h.Revisions) != 2 || h.More {
		t.Fatalf("history = %+v", h)
	}
	if !strings.Contains(h.Revisions[0].Message, "change "+helloPath) || h.Revisions[1].Rev != original {
		t.Fatalf("revisions = %+v (original %s)", h.Revisions, original)
	}
	if h.Revisions[0].When == "" || h.Revisions[0].Author == "" {
		t.Fatalf("revision is missing its time or author: %+v", h.Revisions[0])
	}
}

func TestEntryHistoryLimitSaysWhenThereIsMore(t *testing.T) {
	dir, _ := historySite(t)
	var h wire.History
	mustValue(t, EntryHistory(dir, "main", "omasiv", "", "", "posts", helloPath, 1), &h)
	if len(h.Revisions) != 1 || !h.More {
		t.Fatalf("limited history = %+v", h)
	}
}

func TestEntryAtOpensAnEarlierVersionReadOnly(t *testing.T) {
	dir, original := historySite(t)

	var e wire.Entry
	mustValue(t, EntryAt(dir, "main", "omasiv", "", "", "posts", helloPath, original), &e)
	if !strings.Contains(e.Body, "Read [the other one]") || !e.ReadOnly || e.ReadOnlyReason != "an earlier version" {
		t.Fatalf("earlier version = %+v", e)
	}
	if e.Source != "main" {
		t.Fatalf("source = %q, want main", e.Source)
	}
	if now := entryOf(t, dir, helloPath); strings.Contains(now.Body, "Read [the other one]") {
		t.Fatalf("the current version still has the old body: %q", now.Body)
	}
}

func TestEntryAtRejectsAShortRevision(t *testing.T) {
	dir, _ := historySite(t)
	if r := EntryAt(dir, "main", "omasiv", "", "", "posts", helloPath, "abc"); r.Code != "invalid" {
		t.Fatalf("short revision = %q (%s), want invalid", r.Code, r.Message)
	}
}
