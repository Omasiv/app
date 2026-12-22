package bridge

import (
	"bytes"
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

// publishedBytes reads an entry as the publish branch has it.
func publishedBytes(t *testing.T, dir, p string) []byte {
	t.Helper()
	st, err := loadState(dir, "main", "omasiv", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.snap.Ensure(p); err != nil {
		t.Fatal(err)
	}
	b, err := fs.ReadFile(st.snap.Main, p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestCrossPostMarkSkipsAndUnskipsLeavingTheFileAsItWas(t *testing.T) {
	dir, _, _, _ := bskySite(t)
	const hello = "content/posts/hello.md"
	before := publishedBytes(t, dir, hello)
	mark := func(change string) *Reply {
		return CrossPostMark(dir, "main", "omasiv", "", "", "posts", hello, "bluesky", change, writeName, writeEmail)
	}
	if r := mark("skip"); r.Code != "" || r.Value == "" {
		t.Fatalf("skip: %s (%s)", r.Code, r.Message)
	}
	var got []wire.CrossPostPreview
	mustValue(t, CrossPostPreviews(dir, "main", "omasiv", "", "", "", "posts", hello), &got)
	if len(got) != 1 || !got[0].Skipped {
		t.Fatalf("after skip: %+v", got)
	}
	if !bytes.Contains(publishedBytes(t, dir, hello), []byte("bluesky: false")) {
		t.Fatalf("after skip:\n%s", publishedBytes(t, dir, hello))
	}
	if r := mark("skip"); r.Code != "" || r.Value != "" {
		t.Fatalf("a second skip wrote: %+v", r)
	}
	if r := mark("unskip"); r.Code != "" || r.Value == "" {
		t.Fatalf("unskip: %s (%s)", r.Code, r.Message)
	}
	if after := publishedBytes(t, dir, hello); !bytes.Equal(after, before) {
		t.Fatalf("skip then unskip changed the file:\n%s\nwas:\n%s", after, before)
	}
	if r := mark("nonsense"); r.Code != "invalid" {
		t.Fatalf("unknown change: code %q", r.Code)
	}
	if r := CrossPostMark(dir, "main", "omasiv", "", "", "posts", hello, "devto", "skip", writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("a destination the site doesn't post to: code %q", r.Code)
	}
}

func TestCrossPostMarkUnlinksOnlyTheLink(t *testing.T) {
	_, _, _, _ = bskySite(t) // the fake PDS for the site below
	files := readFiles()
	files[".omasiv/bluesky.yml"] = &fstest.MapFile{Data: []byte(bskyFile)}
	const hello = "content/posts/hello.md"
	plain := files[hello].Data
	files[hello] = &fstest.MapFile{Data: bytes.Replace(plain, []byte("---\n"),
		[]byte("---\nbluesky:\n  url: https://bsky.app/profile/x/post/1\n"), 1)}
	dir := cloneFor(t, readSite(t, testgit.New(t), files))
	var got []wire.CrossPostPreview
	mustValue(t, CrossPostPreviews(dir, "main", "omasiv", "", "", "", "posts", hello), &got)
	if len(got) != 1 || got[0].Posted == "" {
		t.Fatalf("before: %+v", got)
	}
	if r := CrossPostMark(dir, "main", "omasiv", "", "", "posts", hello, "bluesky", "unlink", writeName, writeEmail); r.Code != "" {
		t.Fatalf("unlink: %s (%s)", r.Code, r.Message)
	}
	if after := publishedBytes(t, dir, hello); !bytes.Equal(after, plain) {
		t.Fatalf("unlink left:\n%s\nwant:\n%s", after, plain)
	}
	mustValue(t, CrossPostPreviews(dir, "main", "omasiv", "", "", "", "posts", hello), &got)
	if got[0].Posted != "" {
		t.Fatalf("after: %+v", got)
	}
}

func TestCrossPostMarkRefusesAPostWithADraft(t *testing.T) {
	dir, _, _, _ := bskySite(t)
	const hello = "content/posts/hello.md"
	var e wire.Entry
	mustValue(t, Entry(dir, "main", "omasiv", "", "", "posts", hello), &e)
	if r := SaveEntry(dir, "main", "omasiv", "", "", "posts", hello, e.Base, "{}", "", "Changed.\n", true, writeName, writeEmail); r.Code != "" {
		t.Fatalf("save: %s (%s)", r.Code, r.Message)
	}
	if r := CrossPostMark(dir, "main", "omasiv", "", "", "posts", hello, "bluesky", "skip", writeName, writeEmail); r.Code != "draftPending" {
		t.Fatalf("code %q", r.Code)
	}
}
