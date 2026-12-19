package media

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
)

// omasivYML declares a posts collection with an image field, a gallery, and two media targets: a repository folder and
// an S3 bucket with a public address.
const omasivYML = `version: 1
media:
  - name: default
    input: static/images
    output: /images
  - name: cdn
    storage: s3
    s3:
      bucket: blog
      publicUrl: https://cdn.example.com
      prefix: img/
      endpoint: https://s3.example.com
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    url: /blog/{slug}/
    fields:
      - {name: title, type: string}
      - {name: cover, type: image}
      - {name: gallery, type: list, of: image}
`

// snapOf returns a snapshot of files, with the given drafts.
func snapOf(files fstest.MapFS, drafts ...site.View) content.Snapshot {
	if files == nil {
		files = fstest.MapFS{}
	}
	files["omasiv.yml"] = &fstest.MapFile{Data: []byte(omasivYML)}
	return content.Snapshot{Main: files, Rev: "rev1", Drafts: drafts}
}

// baseFiles is a site with three images in the repository and two entries using some of them.
func baseFiles() fstest.MapFS {
	return fstest.MapFS{
		"static/images/a.jpg":      {Data: []byte("a")},
		"static/images/b.png":      {Data: []byte("b")},
		"static/images/unused.jpg": {Data: []byte("u")},
		"content/posts/hello.md": {Data: []byte("---\ntitle: Hello\ncover: /images/a.jpg\n---\n" +
			"A picture: ![x](/images/b.png) and [a page](/blog/other/).\n")},
		"content/posts/other.md": {Data: []byte("---\ntitle: Other\ngallery:\n  - /images/b.png\n---\nText.\n")},
	}
}

func byID(p Page, id string) (Asset, bool) {
	for _, a := range p.Assets {
		if a.ID == id {
			return a, true
		}
	}
	return Asset{}, false
}

func TestLibraryListsRepoFilesWithTheirUsage(t *testing.T) {
	p, err := Library(context.Background(), snapOf(baseFiles()), nil, Query{})
	if err != nil {
		t.Fatal(err)
	}
	a, ok := byID(p, "repo:static/images/a.jpg")
	if !ok || a.Kind != KindImage || a.URL != "/images/a.jpg" || !a.OnBranch || !a.SizeKnown || a.Size != 1 {
		t.Fatalf("a.jpg = %+v (ok %v)", a, ok)
	}
	if len(a.Usage) != 1 || a.Usage[0] != (Usage{Collection: "posts", Path: "content/posts/hello.md"}) {
		t.Fatalf("a.jpg usage = %+v; the cover field uses it", a.Usage)
	}
	b, _ := byID(p, "repo:static/images/b.png")
	if len(b.Usage) != 2 {
		t.Fatalf("b.png usage = %+v; the body and the gallery both use it", b.Usage)
	}
	u, _ := byID(p, "repo:static/images/unused.jpg")
	if len(u.Usage) != 0 {
		t.Fatalf("unused.jpg usage = %+v", u.Usage)
	}
	if p.Incomplete {
		t.Fatal("a site whose entries all read should not report usage as short")
	}
}

func TestLibraryShowsDraftsThatAddAndDeleteFiles(t *testing.T) {
	files := baseFiles()
	draftFS := fstest.MapFS{
		"static/images/new.jpg": {Data: []byte("n")}, // added in the draft
		// a.jpg is deleted in the draft: absent from its tree
	}
	d := site.View{Name: "posts/new", Touched: []string{"static/images/new.jpg", "static/images/a.jpg"}, FS: draftFS}
	p, _ := Library(context.Background(), snapOf(files, d), nil, Query{})
	n, ok := byID(p, "repo:static/images/new.jpg")
	if !ok || n.OnBranch || len(n.Drafts) != 1 || n.Drafts[0] != (DraftState{Name: "posts/new"}) {
		t.Fatalf("new.jpg = %+v (ok %v); a draft-only file shows as a draft", n, ok)
	}
	a, _ := byID(p, "repo:static/images/a.jpg")
	if len(a.Drafts) != 1 || !a.Drafts[0].Deleted || !a.OnBranch {
		t.Fatalf("a.jpg = %+v; a draft deleting a file on the branch shows as deleted", a)
	}
}

func TestUsageInADraftNamesTheDraft(t *testing.T) {
	files := baseFiles()
	d := site.View{
		Name:    "posts/hello",
		Touched: []string{"content/posts/hello.md"},
		FS: fstest.MapFS{
			"content/posts/hello.md": {Data: []byte("---\ntitle: Hello\ncover: /images/unused.jpg\n---\nText.\n")},
		},
	}
	p, _ := Library(context.Background(), snapOf(files, d), nil, Query{})
	u, _ := byID(p, "repo:static/images/unused.jpg")
	if len(u.Usage) != 1 || u.Usage[0].Draft != "posts/hello" {
		t.Fatalf("unused.jpg usage = %+v; the draft now uses it", u.Usage)
	}
	a, _ := byID(p, "repo:static/images/a.jpg")
	if len(a.Usage) != 0 {
		t.Fatalf("a.jpg usage = %+v; the draft no longer uses it", a.Usage)
	}
}

func TestLibraryPagesByCursor(t *testing.T) {
	ctx := context.Background()
	first, _ := Library(ctx, snapOf(baseFiles()), nil, Query{Limit: 2})
	if len(first.Assets) != 2 || first.NextCursor == "" {
		t.Fatalf("first page = %d assets, cursor %q", len(first.Assets), first.NextCursor)
	}
	second, _ := Library(ctx, snapOf(baseFiles()), nil, Query{Limit: 2, Cursor: first.NextCursor})
	if len(second.Assets) != 1 || second.NextCursor != "" {
		t.Fatalf("second page = %d assets, cursor %q", len(second.Assets), second.NextCursor)
	}
	seen := map[string]bool{}
	for _, a := range append(first.Assets, second.Assets...) {
		if seen[a.ID] {
			t.Fatalf("%s listed twice across pages", a.ID)
		}
		seen[a.ID] = true
	}
}

func TestLibraryFiltersByKindAndTarget(t *testing.T) {
	files := baseFiles()
	files["static/images/paper.pdf"] = &fstest.MapFile{Data: []byte("%PDF")}
	p, _ := Library(context.Background(), snapOf(files), nil, Query{Kind: KindPDF})
	if len(p.Assets) != 1 || p.Assets[0].Path != "static/images/paper.pdf" {
		t.Fatalf("pdf filter = %+v", p.Assets)
	}
	p, _ = Library(context.Background(), snapOf(files), nil, Query{Target: "cdn"})
	for _, a := range p.Assets {
		if a.Target != "cdn" {
			t.Fatalf("target filter let %s through", a.ID)
		}
	}
}

// s3Server answers ListObjectsV2 with the given keys, and refuses the wrong key with 403.
func s3Server(t *testing.T, keys ...string) *httptest.Server {
	t.Helper()
	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("list-type") != "2" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Header.Get("Authorization") == "" || !strings.Contains(r.Header.Get("Authorization"), "AKIA") {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		var b strings.Builder
		b.WriteString(`<?xml version="1.0"?><ListBucketResult><IsTruncated>false</IsTruncated>`)
		for _, k := range keys {
			fmt.Fprintf(&b, "<Contents><Key>%s</Key><Size>%d</Size><LastModified>%s</LastModified></Contents>",
				xmlEscape(k), len(k), time.Unix(0, 0).UTC().Format(time.RFC3339))
		}
		b.WriteString(`</ListBucketResult>`)
		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write([]byte(b.String()))
	}))
	t.Cleanup(ts.Close)
	prev := s3HTTP
	s3HTTP = func() *http.Client { return ts.Client() }
	t.Cleanup(func() { s3HTTP = prev })
	return ts
}

func xmlEscape(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func TestLibraryListsS3ObjectsWithTheirUsage(t *testing.T) {
	ts := s3Server(t, "img/photo.jpg", "img/doc.pdf")
	files := baseFiles()
	files["content/posts/other.md"] = &fstest.MapFile{Data: []byte(
		"---\ntitle: Other\n---\nSee ![p](https://cdn.example.com/img/photo.jpg).\n")}
	ids := []S3Identity{{Target: "cdn", Endpoint: ts.URL, AccessKey: "AKIAEXAMPLE", Secret: "s"}}
	p, err := Library(context.Background(), snapOf(files), ids, Query{Target: "cdn"})
	if err != nil {
		t.Fatal(err)
	}
	ph, ok := byID(p, "s3:cdn:img/photo.jpg")
	if !ok || ph.Source != "s3" || ph.URL != "https://cdn.example.com/img/photo.jpg" || !ph.SizeKnown {
		t.Fatalf("photo = %+v (ok %v)", ph, ok)
	}
	if len(ph.Usage) != 1 || ph.Usage[0].Path != "content/posts/other.md" {
		t.Fatalf("photo usage = %+v", ph.Usage)
	}
	if pdf, _ := byID(p, "s3:cdn:img/doc.pdf"); pdf.Kind != KindPDF {
		t.Fatalf("doc.pdf kind = %q", pdf.Kind)
	}
	if len(p.Statuses) != 1 || !p.Statuses[0].Complete {
		t.Fatalf("statuses = %+v", p.Statuses)
	}
}

func TestLibraryMarksATargetWithoutDeviceStorageIncomplete(t *testing.T) {
	p, err := Library(context.Background(), snapOf(baseFiles()), nil, Query{})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Statuses) != 1 || p.Statuses[0].Complete || p.Statuses[0].Reason == "" {
		t.Fatalf("statuses = %+v; a target with no storage on this device is incomplete, with its reason", p.Statuses)
	}
	if p.Incomplete {
		t.Fatal("an unlisted target is a listing gap, not short usage")
	}
}

func TestLibraryRefusedS3KeysReportTheTargetAndLeakNothing(t *testing.T) {
	ts := s3Server(t)
	ids := []S3Identity{{Target: "cdn", Endpoint: ts.URL, AccessKey: "WRONG", Secret: "very-secret-value"}}
	p, err := Library(context.Background(), snapOf(baseFiles()), ids, Query{Target: "cdn"})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Statuses) != 1 || p.Statuses[0].Complete {
		t.Fatalf("statuses = %+v", p.Statuses)
	}
	if strings.Contains(p.Statuses[0].Reason, "very-secret-value") || strings.Contains(p.Statuses[0].Reason, "WRONG") {
		t.Fatalf("the reason leaks a credential: %q", p.Statuses[0].Reason)
	}
}

func TestResolveFindsTheFileAReferenceNames(t *testing.T) {
	cases := []struct {
		name, entry, ref string
		want             []string
	}{
		{"public path", "content/posts/hello.md", "/images/a.jpg", []string{"repo:static/images/a.jpg"}},
		{"query and fragment dropped", "content/posts/hello.md", "/images/a.jpg?v=2#top", []string{"repo:static/images/a.jpg"}},
		{"percent-encoded", "content/posts/hello.md", "/images/my%20pic.jpg", []string{"repo:static/images/my pic.jpg"}},
		{"external, not a repo file", "content/posts/hello.md", "https://other.example.com/images/a.jpg", nil},
		{"protocol-relative", "content/posts/hello.md", "//cdn.example.com/x.jpg", nil},
		{"bundle relative", "content/posts/hello/index.md", "pic.jpg", []string{"repo:content/posts/hello/pic.jpg"}},
		{"plain entry relative is not a file", "content/posts/hello.md", "pic.jpg", nil},
	}
	media := mediaTargets()
	for _, c := range cases {
		got := resolve(media, c.entry, c.ref)
		if fmt.Sprint(got) != fmt.Sprint(c.want) {
			t.Errorf("%s: resolve(%q) = %v, want %v", c.name, c.ref, got, c.want)
		}
	}
}

// mediaTargets is the two targets pagesYML declares, as the schema reads them.
func mediaTargets() []schema.Media {
	return []schema.Media{
		{Name: "default", Input: "static/images", Output: "/images", Storage: schema.StorageRepo},
		{Name: "cdn", Storage: schema.StorageS3, S3: &schema.S3Config{
			Bucket: "blog", PublicURL: "https://cdn.example.com", Prefix: "img/", Endpoint: "https://s3.example.com"}},
	}
}

func TestUsageReadsAPathInAngleBracketsWithItsSpaces(t *testing.T) {
	files := baseFiles()
	files["static/images/Two Words/c.png"] = &fstest.MapFile{Data: []byte("c")}
	files["static/images/d<e.png"] = &fstest.MapFile{Data: []byte("d")}
	files["content/posts/spaced.md"] = &fstest.MapFile{
		Data: []byte("---\ntitle: Spaced\n---\n![](</images/Two Words/c.png>) and ![](</images/unused.jpg>) ![](/images/d<e.png)\n"),
	}
	p, err := Library(context.Background(), snapOf(files), nil, Query{})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"repo:static/images/Two Words/c.png", "repo:static/images/unused.jpg", "repo:static/images/d<e.png"} {
		a, ok := byID(p, id)
		if !ok || len(a.Usage) != 1 || a.Usage[0].Path != "content/posts/spaced.md" {
			t.Errorf("%s usage = %+v (found %v); the body uses it", id, a.Usage, ok)
		}
	}
}
