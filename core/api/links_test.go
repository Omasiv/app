package api

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/webxsid/pressroom/core/schema"
)

func linkTestSchema(rule string) schema.Schema {
	f := []schema.Field{{Name: "title", Type: schema.String}}
	return schema.Schema{Collections: []schema.Collection{
		{
			Name:   "posts",
			Path:   "content/posts",
			URL:    rule,
			Format: schema.YAMLFrontmatter,
			Fields: f,
		},
		{Name: "pages", Path: "content/pages", Format: schema.YAMLFrontmatter, Fields: f},
	}}
}

func entryFile(title, extra string, body ...string) *fstest.MapFile {
	return &fstest.MapFile{
		Data: []byte(
			"---\ntitle: " + title + "\n" + extra + "---\n" + strings.Join(body, "\n") + "\n",
		),
	}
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
		"# Top",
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
		if l.Title != "Hello" ||
			l.Ref != (EntryRef{Collection: "posts", Path: "content/posts/hello.md"}) {
			t.Errorf("%s: entry %+v %q", l.URL, l.Ref, l.Title)
		}
	}
	first := got.Internal[0] // ordered by position: body line 2
	if first.URL != "/posts/missing/" || first.BodyLine != 2 || first.Line != 2+3 ||
		first.Col != 4 ||
		first.Text != "a" {
		t.Errorf("position: %+v", first)
	}
	if fmt.Sprint(got.Unchecked) != "[pages]" {
		t.Errorf("Unchecked = %v", got.Unchecked)
	}
}

func TestScanLinksInCodeNotIndexed(t *testing.T) {
	got := scanTestSite(map[string]*fstest.MapFile{
		"content/posts/hello.md": entryFile(
			"Hello",
			"",
			"```",
			"[a](/posts/missing/)",
			"```",
			"plain",
		),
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
		"content/posts/hello.md": entryFile(
			"Hello",
			"",
			"[a](https://e.test/a)",
			"again https://e.test/a",
		),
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

func TestScanLinksAnchors(t *testing.T) {
	got := scanTestSite(map[string]*fstest.MapFile{
		"content/posts/hello.md": entryFile("Hello", "", "# Own",
			"[a](/posts/other/#setup)",   // ok
			"[b](/posts/other/#nope)",    // anchor
			"[c](#nope)",                 // anchor, own entry
			"[d](#own)",                  // ok
			"[e](/files/a.pdf#page=2)",   // file: fragment ignored
			"[f](/posts/missing/#setup)", // broken, not anchor
			"[g](other.md#nope)",         // relative entry file: anchor
		),
		"content/posts/other.md": entryFile("Other", "", "## Setup"),
		"static/files/a.pdf":     {Data: []byte("pdf")},
	}, "/posts/{slug}/")
	want := map[string][2]string{
		"/posts/other/#nope":    {"anchor", "Heading #nope not found"},
		"#nope":                 {"anchor", "Heading #nope not found"},
		"/posts/missing/#setup": {"broken", "Entry not found"},
		"other.md#nope":         {"anchor", "Heading #nope not found"},
	}
	if len(got.Internal) != len(want) {
		t.Fatalf("%+v", got.Internal)
	}
	target := map[string]string{ // anchor links say which entry lacks the heading
		"/posts/other/#nope": "content/posts/other.md",
		"#nope":              "content/posts/hello.md",
		"other.md#nope":      "content/posts/other.md",
	}
	for _, l := range got.Internal {
		if w := want[l.URL]; l.Status != w[0] || l.Detail != w[1] {
			t.Errorf("%s: %s %q, want %v", l.URL, l.Status, l.Detail, w)
		}
		if tp, ok := target[l.URL]; ok {
			if l.Target == nil || l.Target.Path != tp || l.Target.Collection != "posts" {
				t.Errorf("%s: Target = %+v, want %s", l.URL, l.Target, tp)
			}
		} else if l.Target != nil {
			t.Errorf("%s: Target = %+v, want none", l.URL, l.Target)
		}
	}
}

func TestEntryHeadings(t *testing.T) {
	files := map[string]string{}
	for k, v := range contentFiles {
		files[k] = v
	}
	files["content/posts/2026-01-05-hello.md"] = "---\ntitle: Hello\ndate: 2026-01-05\n---\n# Intro\n\n## Setup\ntext\n## Setup\n"
	_, url := seedFiles(t, files)
	s := newService(t, t.TempDir())
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.EntryHeadings(
		site.ID,
		EntryRef{Collection: "posts", Path: "content/posts/2026-01-05-hello.md"},
	)
	if err != nil || strings.Join(got, ",") != "intro,setup,setup-1" {
		t.Errorf("headings = %v, %v", got, err)
	}
	_, err = s.EntryHeadings(site.ID, EntryRef{Collection: "posts", Path: "content/posts/nope.md"})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("missing entry: %v", err)
	}
}

func TestCheckLinksService(t *testing.T) {
	s, site := linkSite(t, Options{}, []string{"/posts/missing/", "https://ext.test/a"})
	rep, err := s.CheckLinks(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Links) != 1 || rep.Links[0].URL != "/posts/missing/" ||
		rep.Links[0].Status != "broken" {
		t.Fatalf("links = %+v", rep.Links)
	}
	if rep.UncheckedExternal != 1 || rep.Total != 2 || rep.Rev == "" || rep.Unchecked == nil ||
		rep.ExternalAt != nil ||
		rep.CheckedAt.IsZero() {
		t.Errorf("report = %+v", rep)
	}
	at := time.Now().Add(-time.Hour)
	if err := openLinkStore(s.dataDir, site.ID).Put("https://ext.test/a", linkResult{Status: "broken", Detail: "404", Checked: at}); err != nil {
		t.Fatal(err)
	}
	rep, err = s.CheckLinks(site.ID)
	if err != nil || len(rep.Links) != 2 || rep.UncheckedExternal != 0 {
		t.Fatalf("with cache: %+v %v", rep, err)
	}
	ext := rep.Links[1]
	if ext.Kind != "external" || ext.Status != "broken" || ext.Title != "Post" ||
		ext.Ref.Path != "content/posts/post.md" {
		t.Errorf("external = %+v", ext)
	}
	if rep.ExternalAt == nil || !rep.ExternalAt.Equal(at) {
		t.Errorf("ExternalAt = %v, want %v", rep.ExternalAt, at)
	}
	if _, err := s.CheckLinks("nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown site: %v", err)
	}
}

func TestIgnoreLink(t *testing.T) {
	s, site := linkSite(
		t,
		Options{},
		[]string{"/posts/missing/", "/posts/missing/", "/posts/other-missing/"},
	)
	if err := s.IgnoreLink(site.ID, "/posts/missing/", true); err != nil {
		t.Fatal(err)
	}
	rep, _ := s.CheckLinks(site.ID)
	got := map[string]int{}
	for _, l := range rep.Links {
		if l.Ignored {
			got[l.URL]++
		}
	}
	if len(rep.Links) != 3 || got["/posts/missing/"] != 2 || len(got) != 1 {
		t.Fatalf("ignored = %v of %+v", got, rep.Links)
	}
	if err := s.IgnoreLink(site.ID, "/posts/missing/", false); err != nil {
		t.Fatal(err)
	}
	rep, _ = s.CheckLinks(site.ID)
	for _, l := range rep.Links {
		if l.Ignored {
			t.Errorf("still ignored: %+v", l)
		}
	}
	if err := s.IgnoreLink("nope", "x", true); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown site: %v", err)
	}
}

func TestCheckLinksCapsPerStatus(t *testing.T) {
	var urls []string
	for i := 0; i < 520; i++ {
		urls = append(urls, fmt.Sprintf("/posts/missing-%d/", i))
	}
	urls = append(urls, "/nowhere/")
	s, site := linkSite(t, Options{}, urls)
	rep, err := s.CheckLinks(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	n := map[string]int{}
	for _, l := range rep.Links {
		n[l.Status]++
	}
	if n["broken"] != 500 || n["unknown"] != 1 || rep.Total != 521 || !rep.Truncated {
		t.Errorf("per status %v, total %d, truncated %v", n, rep.Total, rep.Truncated)
	}
}

func TestCheckLinksEmptySite(t *testing.T) {
	_, url := seedFiles(t, map[string]string{"pressroom.yml": contentConfig})
	s := newService(t, t.TempDir())
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	rep, err := s.CheckLinks(site.ID)
	if err != nil || rep.Total != 0 || rep.Links == nil || rep.Unchecked == nil || rep.Truncated {
		t.Errorf("%+v %v", rep, err)
	}
}
