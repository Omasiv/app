package schema

import (
	"fmt"
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

func describe(cs []Collection) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.Path + " " + c.Name + " " + c.Filename
	}
	return out
}

func TestScanCollections(t *testing.T) {
	post := yamlFile("title: T")
	site := fstest.MapFS{
		"content/posts/b.md":             post,
		"content/posts/a.md":             post,
		"content/posts/_index.md":        yamlFile("only_index: true"),
		"content/docs/guides/intro.md":   post,
		"content/docs/api.md":            post,
		"content/gallery/trip/index.md":  yamlFile("title: Trip\nplace: Goa"),
		"content/gallery/home/index.md":  post,
		"content/gallery/trip/photo.jpg": {Data: []byte("jpg")},
		"content/empty/readme.txt":       {Data: []byte("text")},
		"content/node_modules/pkg/x.md":  post,
		"content/.obsidian/x.md":         post,
		"_posts/2026-01-01-x.md":         post,
	}
	cs, warnings, err := ScanCollections(
		site,
		ScanOptions{
			Roots:     []string{"content", "_posts", "missing"},
			SkipFiles: []string{"_index.md"},
		},
	)
	if err != nil || len(warnings) != 0 {
		t.Fatalf("err %v, warnings %q", err, warnings)
	}
	want := []string{
		"_posts posts {slug}.md",
		"content/docs docs {slug}.md",
		"content/docs/guides docs-guides {slug}.md",
		"content/gallery gallery {slug}/index.md",
		"content/posts content-posts {slug}.md",
	}
	if got := describe(cs); !reflect.DeepEqual(got, want) {
		t.Fatalf("collections:\ngot  %q\nwant %q", got, want)
	}
	if got := shapes(cs[3].Fields); !reflect.DeepEqual(
		got,
		[]string{"title: string required", "place: string", "body: markdown"},
	) {
		t.Errorf("gallery fields from its bundles: %q", got)
	}
	if got := shapes(cs[4].Fields); !reflect.DeepEqual(
		got,
		[]string{"title: string required", "body: markdown"},
	) {
		t.Errorf("posts fields (must not read _index.md): %q", got)
	}
	if cs[0].Label != "Posts" || cs[0].Format != YAMLFrontmatter {
		t.Errorf("_posts = %+v", cs[0])
	}

	// Options: a fixed filename, extra skipped folders, other extensions.
	cs, _, err = ScanCollections(
		site,
		ScanOptions{
			Roots:    []string{"content"},
			SkipDirs: []string{"docs", "gallery"},
			Filename: "{year}-{slug}.md",
		},
	)
	if got := describe(cs); err != nil ||
		!reflect.DeepEqual(got, []string{"content/posts posts {year}-{slug}.md"}) {
		t.Errorf("with options: %q, %v", got, err)
	}
	cs, _, _ = ScanCollections(
		site,
		ScanOptions{Roots: []string{"content"}, Extensions: []string{".txt"}},
	)
	if got := describe(cs); !reflect.DeepEqual(got, []string{"content/empty empty {slug}.txt"}) {
		t.Errorf("with .txt: %q", got)
	}

	// Mostly .mdx files give an .mdx filename; a root that holds files is named after itself.
	mdx := fstest.MapFS{
		"src/content/a.mdx": post,
		"src/content/b.mdx": post,
		"src/content/c.md":  post,
	}
	cs, _, _ = ScanCollections(mdx, ScanOptions{Roots: []string{"src/content"}})
	if got := describe(cs); !reflect.DeepEqual(got, []string{"src/content content {slug}.mdx"}) {
		t.Errorf("mdx: %q", got)
	}

	// A folder reached from two roots is proposed once; the site root itself is never a collection.
	over := fstest.MapFS{"README.md": post, "posts/a.md": post, "posts/drafts/b.md": post}
	cs, _, _ = ScanCollections(over, ScanOptions{Roots: []string{"posts", "posts/drafts", "."}})
	if got := describe(cs); !reflect.DeepEqual(
		got,
		[]string{"posts posts {slug}.md", "posts/drafts drafts {slug}.md"},
	) {
		t.Errorf("overlapping roots: %q", got)
	}

	// A root that is a file is skipped; a broken file gives a warning naming it.
	odd := fstest.MapFS{
		"content":     post,
		"blog/a.md":   post,
		"blog/bad.md": {Data: []byte("---\nt: [x\n---\n")},
	}
	cs, warnings, err = ScanCollections(odd, ScanOptions{Roots: []string{"content", "blog"}})
	if err != nil || len(cs) != 1 || len(warnings) != 1 ||
		!strings.Contains(warnings[0], "blog/bad.md") {
		t.Errorf("odd site: %q, warnings %q, err %v", describe(cs), warnings, err)
	}
}

// mdCountingFS counts how many .md files are opened.
type mdCountingFS struct {
	fs.FS
	opens int
}

func (c *mdCountingFS) Open(name string) (fs.File, error) {
	if strings.HasSuffix(name, ".md") {
		c.opens++
	}
	return c.FS.Open(name)
}

func TestScanCollectionsLimits(t *testing.T) { // Review Focus 3
	post := yamlFile("title: T")
	deep := fstest.MapFS{}
	dir := "content"
	for i := 1; i <= 8; i++ {
		deep[dir+"/x.md"] = post
		dir += fmt.Sprintf("/d%d", i)
	}
	cs, _, err := ScanCollections(deep, ScanOptions{Roots: []string{"content"}})
	if err != nil || len(cs) != MaxScanDepth+1 {
		t.Fatalf(
			"deep tree: %d collections, want %d: %q, %v",
			len(cs),
			MaxScanDepth+1,
			describe(cs),
			err,
		)
	}
	for _, c := range cs {
		if strings.Count(c.Path, "/") > MaxScanDepth {
			t.Errorf("collection %q is below depth %d", c.Path, MaxScanDepth)
		}
	}

	wide := fstest.MapFS{}
	for i := range 60 {
		wide[fmt.Sprintf("content/s%02d/x.md", i)] = post
	}
	cs, warnings, err := ScanCollections(wide, ScanOptions{Roots: []string{"content"}})
	if err != nil || len(cs) != MaxCollections || len(warnings) != 1 ||
		!strings.Contains(warnings[0], "50") {
		t.Errorf("wide tree: %d collections, warnings %q, err %v", len(cs), warnings, err)
	}

	big := fstest.MapFS{}
	for i := range 5000 {
		big[fmt.Sprintf("content/posts/%04d.md", i)] = yamlFile(fmt.Sprintf("n: %d", i))
	}
	counting := &mdCountingFS{FS: big}
	cs, _, err = ScanCollections(counting, ScanOptions{Roots: []string{"content"}})
	if err != nil || len(cs) != 1 || counting.opens > MaxSamples {
		t.Errorf(
			"big folder: %d collections, %d files opened (want at most %d), err %v",
			len(cs),
			counting.opens,
			MaxSamples,
			err,
		)
	}
}

// The newest files are sampled: names sorted descending.
func TestScanCollectionsSamplesNewest(t *testing.T) {
	site := fstest.MapFS{}
	for i := range 30 {
		site[fmt.Sprintf("_posts/2026-01-%02d-x.md", i+1)] = yamlFile(
			fmt.Sprintf("day%d: true", i+1),
		)
	}
	cs, _, _ := ScanCollections(site, ScanOptions{Roots: []string{"_posts"}})
	if len(cs) != 1 || cs[0].Fields[0].Name != "day30" || field(cs[0].Fields, "day10").Name != "" ||
		field(cs[0].Fields, "day11").Name == "" {
		t.Errorf("fields: %q", shapes(cs[0].Fields))
	}
}

// dirCountingFS counts how many folders are read.
type dirCountingFS struct {
	fs.FS
	dirs int
}

func (c *dirCountingFS) Open(name string) (fs.File, error) {
	f, err := c.FS.Open(name)
	if err == nil {
		if info, serr := f.Stat(); serr == nil && info.IsDir() {
			c.dirs++
		}
	}
	return f, err
}
