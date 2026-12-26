package bridge

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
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
	mustValue(t, MediaAddToEntry(dir, "main", "omasiv", "", "", "", root, file, "", "", "posts", "content/posts/hello.md", "",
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
	if r := MediaAddToEntry(dir, "main", "omasiv", "", "", "", root, file, "", "", "posts", "content/posts/hello.md", "", opened,
		false, writeName, writeEmail); r.Code != wire.CodeEntryConflict {
		t.Fatalf("a stale base: code = %q (%s), want %q", r.Code, r.Message, wire.CodeEntryConflict)
	}
	var added wire.MediaAdded
	mustValue(t, MediaAddToEntry(dir, "main", "omasiv", "", "", "", root, file, "", "", "posts", "content/posts/hello.md", "",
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
	mustValue(t, MediaAddToEntry(dir, "main", "omasiv", "", "", "", root, file, "", "", "posts", "content/posts/hello.md", "",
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
	if r := MediaAddToEntry(dir, "main", "omasiv", "", "", "", root, outside, "", "", "posts", "content/posts/hello.md", "",
		openedBase(t, dir), false, writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("code = %q (%s), want invalid", r.Code, r.Message)
	}
	var drafts []wire.Draft
	mustValue(t, Drafts(dir, "main", "omasiv", "", ""), &drafts)
	if len(drafts) != 0 {
		t.Fatalf("a refused upload made a draft: %+v", drafts)
	}
}

func TestMediaAddToEntryPutsAPictureInTheSitesBucket(t *testing.T) {
	ts, seen := storageServer(t, 200, "")
	dir := cloneFor(t, readSite(t, testgit.New(t), fstest.MapFS{
		"omasiv.yml": {Data: []byte("version: 1\nmedia:\n  - name: cdn\n    storage: s3\n    s3:\n      bucket: photos\n" +
			"      publicUrl: https://cdn.example.com\n      prefix: blog\n      endpoint: " + ts.URL + "\n" +
			"collections:\n  - name: posts\n    path: content/posts\n    filename: \"{slug}.md\"\n    url: /blog/{slug}/\n" +
			"    fields:\n      - {name: title, type: string}\n")},
		"content/posts/hello.md": {Data: []byte("---\ntitle: Hello\n---\nText.\n")},
	}))
	root, file := uploadFolder(t)
	add := func(identities string) *Reply {
		return MediaAddToEntry(dir, "main", "omasiv", "", "", identities, root, file, "", "", "posts",
			"content/posts/hello.md", "", openedBase(t, dir), false, writeName, writeEmail)
	}
	if r := add("[]"); r.Code != wire.CodeNoStorage {
		t.Fatalf("without the bucket's keys: code = %q (%s), want %q", r.Code, r.Message, wire.CodeNoStorage)
	}
	var added wire.MediaAdded
	mustValue(t, add(encode([]wire.MediaS3Identity{{
		Target: "cdn", Endpoint: ts.URL, Region: "auto", AccessKey: storageKey, Secret: storageSecret,
	}})), &added)
	if added.Ref.URL != "https://cdn.example.com/blog/holiday-photo.jpg" || added.Ref.Key != "blog/holiday-photo.jpg" {
		t.Fatalf("ref = %+v", added.Ref)
	}
	if added.Draft != "" || added.Rev != "" {
		t.Fatalf("added = %+v; an object in storage is in no draft", added)
	}
	if len(*seen) != 1 || (*seen)[0].Method != http.MethodPut {
		t.Fatalf("%d requests; want the one that stores the picture", len(*seen))
	}
}

func TestMediaAddToEntryPutsAPictureInTheOpenFolder(t *testing.T) {
	dir := mediaSite(t)
	root, file := uploadFolder(t)
	var added wire.MediaAdded
	mustValue(t, MediaAddToEntry(dir, "main", "omasiv", "", "", "", root, file, "", "2026/trip", "posts",
		"content/posts/hello.md", "", openedBase(t, dir), false, writeName, writeEmail), &added)
	if added.Ref.Path != "static/images/2026/trip/holiday-photo.jpg" || added.Ref.URL != "/images/2026/trip/holiday-photo.jpg" {
		t.Fatalf("ref = %+v", added.Ref)
	}
	if r := MediaAddToEntry(dir, "main", "omasiv", "", "", "", root, file, "", "../../content", "posts",
		"content/posts/hello.md", "", added.Rev, false, writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("a folder outside the target: code = %q (%s), want invalid", r.Code, r.Message)
	}
}
