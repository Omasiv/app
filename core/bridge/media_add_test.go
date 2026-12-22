package bridge

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Omasiv/app/core/wire"
)

// openedBase is the base an editor opening the post has.
func openedBase(t *testing.T, dir string) string {
	t.Helper()
	var e wire.Entry
	mustValue(t, Entry(dir, "main", "omasiv", "", "", "posts", "content/posts/hello.md"), &e)
	return e.Base
}

func TestMediaAddToEntryGoesInThePostsDraft(t *testing.T) {
	dir := mediaSite(t)
	root, file := uploadFolder(t)
	var added wire.MediaAdded
	mustValue(t, MediaAddToEntry(dir, "main", "omasiv", "", "", "", root, file, "", "posts", "content/posts/hello.md",
		openedBase(t, dir), false, writeName, writeEmail), &added)
	if added.Ref.Path != "static/images/holiday-photo.jpg" || added.Ref.URL != "/images/holiday-photo.jpg" {
		t.Fatalf("ref = %+v", added.Ref)
	}
	if added.Draft == "" || added.Rev == "" {
		t.Fatalf("no draft in %+v", added)
	}
	var drafts []wire.Draft
	mustValue(t, Drafts(dir, "main", "omasiv", "", ""), &drafts)
	if len(drafts) != 1 || drafts[0].Name != added.Draft || drafts[0].Tip != added.Rev {
		t.Fatalf("drafts = %+v", drafts)
	}
	for _, p := range []string{"static/images/holiday-photo.jpg", "content/posts/hello.md"} {
		if !slices.Contains(drafts[0].Touched, p) {
			t.Fatalf("the draft does not touch %s: %+v", p, drafts[0].Touched)
		}
	}
	// The post's draft is now its base: the next save goes on from the revision the reply gave.
	var saved wire.Saved
	mustValue(t, SaveEntry(dir, "main", "omasiv", "", "", "posts", "content/posts/hello.md", added.Rev, "{}", "",
		"Text.\n\n![holiday photo](/images/holiday-photo.jpg)\n", true, writeName, writeEmail), &saved)
	if saved.Draft != added.Draft {
		t.Fatalf("the save went to %q, not the picture's draft %q", saved.Draft, added.Draft)
	}
}

func TestMediaAddToEntryUsesThePostsDraftAndRefusesAStaleBase(t *testing.T) {
	dir := mediaSite(t)
	opened := openedBase(t, dir)
	var saved wire.Saved
	mustValue(t, SaveEntry(dir, "main", "omasiv", "", "", "posts", "content/posts/hello.md", opened, "{}", "",
		"Changed.\n", true, writeName, writeEmail), &saved)
	root, file := uploadFolder(t)
	if r := MediaAddToEntry(dir, "main", "omasiv", "", "", "", root, file, "", "posts", "content/posts/hello.md", opened,
		false, writeName, writeEmail); r.Code != wire.CodeEntryConflict {
		t.Fatalf("a stale base: code = %q (%s), want %q", r.Code, r.Message, wire.CodeEntryConflict)
	}
	var added wire.MediaAdded
	mustValue(t, MediaAddToEntry(dir, "main", "omasiv", "", "", "", root, file, "", "posts", "content/posts/hello.md",
		saved.Rev, false, writeName, writeEmail), &added)
	if added.Draft != saved.Draft {
		t.Fatalf("the picture went to %q, not the post's draft %q", added.Draft, saved.Draft)
	}
	// A second picture of the same name gets a free one: the first is in the draft, not on the publish branch.
	again := filepath.Join(root, "again.jpg")
	if err := os.WriteFile(again, jpegBytes(t), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(again, file); err != nil {
		t.Fatal(err)
	}
	var second wire.MediaAdded
	mustValue(t, MediaAddToEntry(dir, "main", "omasiv", "", "", "", root, file, "", "posts", "content/posts/hello.md",
		added.Rev, false, writeName, writeEmail), &second)
	if second.Ref.Path == added.Ref.Path {
		t.Fatalf("the second picture took the first's name %s", second.Ref.Path)
	}
}

func TestMediaAddToEntryRefusesAFileOutsideTheUploadFolder(t *testing.T) {
	dir := mediaSite(t)
	root, _ := uploadFolder(t)
	outside := filepath.Join(t.TempDir(), "secret.jpg")
	if err := os.WriteFile(outside, jpegBytes(t), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := MediaAddToEntry(dir, "main", "omasiv", "", "", "", root, outside, "", "posts", "content/posts/hello.md",
		openedBase(t, dir), false, writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("code = %q (%s), want invalid", r.Code, r.Message)
	}
	var drafts []wire.Draft
	mustValue(t, Drafts(dir, "main", "omasiv", "", ""), &drafts)
	if len(drafts) != 0 {
		t.Fatalf("a refused upload made a draft: %+v", drafts)
	}
}
