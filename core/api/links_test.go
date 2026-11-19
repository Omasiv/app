package api

import (
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/webxsid/pressroom/core/schema"
)

func linkTestSchema(rule string) schema.Schema {
	f := []schema.Field{{Name: "title", Type: schema.String}}
	return schema.Schema{Collections: []schema.Collection{
		{Name: "posts", Path: "content/posts", URL: rule, Format: schema.YAMLFrontmatter, Fields: f},
		{Name: "pages", Path: "content/pages", Format: schema.YAMLFrontmatter, Fields: f},
	}}
}

func entryFile(title, extra string, body ...string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte("---\ntitle: " + title + "\n" + extra + "---\n" + strings.Join(body, "\n") + "\n")}
}

func scanTestSite(files map[string]*fstest.MapFile, rule string) linkScan {
	site := fstest.MapFS(files)
	sch := linkTestSchema(rule)
	var lists []EntryList
	for _, c := range sch.Collections {
		l, _ := listEntries(site, c, nil, maxEntries)
		lists = append(lists, l)
	}
	return scanLinks(site, sch, lists)
}

func TestScanLinksInternal(t *testing.T) {
	helloBody := []string{
		"[a](/posts/other/)",     // 1 ok
		"[a](/posts/missing/)",   // 2 broken
		"[a](other.md)",          // 3 ok
		"[a](missing.md)",        // 4 broken
		"[a](/files/a.pdf)",      // 5 ok
		"[a](/files/gone.pdf)",   // 6 broken
		"[a](/pages/about/)",     // 7 unknown
		"[a](/posts/)",           // 8 ok
		"[a](/old-alias/)",       // 9 ok
		"[a](/nowhere/)",         // 10 unknown
		"[a](mailto:a@b.c)",      // 11 dropped
		"[a](#top)",              // 12 ok
		"[a]({{< ref \"x\" >}})", // 13 dropped: a template, not a link
	}
	got := scanTestSite(map[string]*fstest.MapFile{
		"content/posts/hello.md":   entryFile("Hello", "", helloBody...),
		"content/posts/other.md":   entryFile("Other", "", "# Setup"),
		"content/posts/aliased.md": entryFile("Aliased", "aliases: [/old-alias/]\n", "Body"),
		"content/pages/about.md":   entryFile("About", "", "Body"),
		"static/files/a.pdf":       {Data: []byte("pdf")},
	}, "/posts/{slug}/")

	if got.Total != 11 {
		t.Errorf("Total = %d, want 11", got.Total)
	}
	want := map[string][2]string{ // url -> status, detail
		"/posts/missing/": {"broken", "Entry not found"},
		"missing.md":      {"broken", "File not found"},
		"/files/gone.pdf": {"broken", "File not found"},
		"/pages/about/":   {"unknown", "Can't check links to Pages yet"},
		"/nowhere/":       {"unknown", "Can't tell"},
	}
	if len(got.Internal) != len(want) {
		t.Fatalf("internal = %d links, want %d: %+v", len(got.Internal), len(want), got.Internal)
	}
	for _, l := range got.Internal {
		w, ok := want[l.URL]
		if !ok || l.Status != w[0] || l.Detail != w[1] || l.Kind != "internal" {
			t.Errorf("%s: %+v, want %v", l.URL, l, w)
		}
		if l.Title != "Hello" || l.Ref != (EntryRef{Collection: "posts", Path: "content/posts/hello.md"}) {
			t.Errorf("%s: entry %+v %q", l.URL, l.Ref, l.Title)
		}
	}
	first := got.Internal[0] // ordered by position: body line 2
	if first.URL != "/posts/missing/" || first.BodyLine != 2 || first.Line != 2+3 || first.Col != 4 || first.Text != "a" {
		t.Errorf("position: %+v", first)
	}
	if fmt.Sprint(got.Unchecked) != "[pages]" {
		t.Errorf("Unchecked = %v", got.Unchecked)
	}
}

func TestScanLinksInCodeNotIndexed(t *testing.T) {
	got := scanTestSite(map[string]*fstest.MapFile{
		"content/posts/hello.md": entryFile("Hello", "", "```", "[a](/posts/missing/)", "```", "plain"),
	}, "/posts/{slug}/")
	if got.Total != 0 || len(got.Internal) != 0 || len(got.External) != 0 {
		t.Errorf("%+v", got)
	}
}

func TestScanLinksSelfFragment(t *testing.T) {
	got := scanTestSite(map[string]*fstest.MapFile{
		"content/posts/hello.md": entryFile("Hello", "", "# Top", "[x](#top)"),
	}, "/posts/{slug}/")
	if got.Total != 1 || len(got.Internal) != 0 {
		t.Errorf("%+v", got)
	}
}

func TestScanLinksExternalCollected(t *testing.T) {
	got := scanTestSite(map[string]*fstest.MapFile{
		"content/posts/hello.md": entryFile("Hello", "", "[a](https://e.test/a)", "again https://e.test/a"),
	}, "/posts/{slug}/")
	if len(got.External) != 2 || got.Total != 2 || len(got.Internal) != 0 {
		t.Fatalf("%+v", got)
	}
	for _, l := range got.External {
		if l.URL != "https://e.test/a" || l.Status != "" || l.Kind != "external" {
			t.Errorf("%+v", l)
		}
	}
}

func TestScanLinksNoRuleNeverBroken(t *testing.T) {
	got := scanTestSite(map[string]*fstest.MapFile{
		"content/posts/hello.md": entryFile("Hello", "", "[a](/posts/anything/)"),
	}, "")
	if len(got.Internal) != 1 || got.Internal[0].Status != "unknown" {
		t.Fatalf("%+v", got.Internal)
	}
	if fmt.Sprint(got.Unchecked) != "[posts pages]" {
		t.Errorf("Unchecked = %v", got.Unchecked)
	}
}
