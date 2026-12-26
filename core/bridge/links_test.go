package bridge

import (
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

func TestSiteLinksAreListedCheckedAndFixed(t *testing.T) {
	dir := cloneFor(t, readSite(t, testgit.New(t), fstest.MapFS{
		"omasiv.yml":                  {Data: []byte(mediaConfig)},
		"content/posts/hello.md":      {Data: []byte("---\ntitle: Hello\n---\n[a](/blog/oter-post/) [b](https://gone.example/)\n")},
		"content/posts/other-post.md": {Data: []byte("---\ntitle: Other\n---\nX.\n")},
	}))
	read := func(results, ignored string) (l wire.SiteLinks) {
		mustValue(t, SiteLinks(dir, "main", "omasiv", "", "", results, ignored), &l)
		return l
	}
	first := read("", "")
	if len(first.Problems) != 1 || first.Problems[0].Fix != "/blog/other-post/" || len(first.ToCheck) != 1 || first.External != 1 {
		t.Fatalf("links = %+v", first)
	}
	gone := `[{"url":"https://gone.example/","status":"broken","detail":"404","checked":"2999-01-01T00:00:00Z"}]`
	if l := read(gone, ""); len(l.Problems) != 2 || len(l.ToCheck) != 0 {
		t.Fatalf("with a result = %+v", l)
	}
	if l := read(gone, `["https://gone.example/"]`); !l.Problems[1].Ignored || l.External != 0 {
		t.Fatalf("ignored = %+v", l)
	}

	// No request is made to a local address, and the result says which link it is for.
	var checked []wire.LinkResult
	mustValue(t, CheckLinks(`["http://127.0.0.1/x"]`), &checked)
	if len(checked) != 1 || checked[0].URL != "http://127.0.0.1/x" || checked[0].Status != "unknown" {
		t.Fatalf("checked = %+v", checked)
	}

	var address string
	mustValue(t, PostAddress(dir, "main", "omasiv", "", "", "posts", "content/posts/other-post.md"), &address)
	p := first.Problems[0]
	fix := func(old string) *Reply {
		return FixLink(dir, "main", "omasiv", "", "", p.Ref.Collection, p.Ref.Path, p.BodyLine, p.Col, old, address, "Test", "t@example.invalid")
	}
	var saved wire.Saved
	mustValue(t, fix(p.URL), &saved)
	if !saved.Changed || !read("", "").Problems[0].Fixed {
		t.Fatalf("saved = %+v; the fixed link is still listed as broken", saved)
	}
	if r := fix(p.URL); r.Code != "entryConflict" {
		t.Fatalf("again: code = %q, want entryConflict", r.Code)
	}
}
