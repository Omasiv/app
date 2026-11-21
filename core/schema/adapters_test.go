package schema

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

var update = flag.Bool("update", false, "rewrite testdata/inferred snapshots")

func TestDetect(t *testing.T) {
	for _, name := range []string{"astro", "eleventy", "jekyll", "zola", "hugo"} {
		s, err := Infer(os.DirFS(fixtures + name))
		if err != nil || s.Generator != name {
			t.Errorf("%s: generator %q, err %v", name, s.Generator, err)
		}
	}
	if s, err := Infer(os.DirFS(fixtures + "edge")); err != nil || s.Generator != "generic" {
		t.Errorf("edge: generator %q, err %v", s.Generator, err)
	}

	post := yamlFile("title: T")
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	tests := []struct {
		name string
		site fstest.MapFS
		want string
	}{
		{
			"config.toml with base_url",
			fstest.MapFS{
				"config.toml":  file("title = \"x\"\nbase_url = \"x\"\n"),
				"content/a.md": post,
			},
			"zola",
		},
		{
			"config.toml with baseURL",
			fstest.MapFS{"config.toml": file("baseURL = \"x\"\n"), "content/a.md": post},
			"hugo",
		},
		{
			"config.toml and templates",
			fstest.MapFS{
				"config.toml":          file(""),
				"templates/index.html": file(""),
				"content/a.md":         post,
			},
			"zola",
		},
		{"hugo.yaml", fstest.MapFS{"hugo.yaml": file(""), "content/a.md": post}, "hugo"},
		{
			"config/_default",
			fstest.MapFS{"config/_default/hugo.toml": file(""), "content/a.md": post},
			"hugo",
		},
		{
			"astro.config.ts",
			fstest.MapFS{"astro.config.ts": file(""), "src/content/blog/a.md": post},
			"astro",
		},
		{
			"eleventy.config.mjs",
			fstest.MapFS{"eleventy.config.mjs": file(""), "posts/a.md": post},
			"eleventy",
		},
		{
			"_config.yaml",
			fstest.MapFS{"_config.yaml": file(""), "_posts/2026-01-01-a.md": post},
			"jekyll",
		},
		{
			"astro wins over a stray _config.yml",
			fstest.MapFS{
				"astro.config.mjs":      file(""),
				"_config.yml":           file(""),
				"src/content/blog/a.md": post,
			},
			"astro",
		},
		{
			"a folder named like a marker",
			fstest.MapFS{"hugo.toml/x": file(""), "content/a.md": post},
			"generic",
		},
		{
			"hugo with content elsewhere",
			fstest.MapFS{"hugo.toml": file(""), "posts/a.md": post},
			"generic",
		},
		{"nothing", fstest.MapFS{"content/a.md": post}, "generic"},
	}
	for _, tt := range tests {
		s, err := Infer(tt.site)
		if err != nil || s.Generator != tt.want || len(s.Collections) != 1 {
			t.Errorf(
				"%s: generator %q (want %q), %d collections, err %v",
				tt.name,
				s.Generator,
				tt.want,
				len(s.Collections),
				err,
			)
		}
	}
}

func inferFixture(t *testing.T, name string) Schema {
	t.Helper()
	s, err := Infer(os.DirFS(fixtures + name))
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if err := s.Validate(); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return s
}

func wantShape(t *testing.T, c Collection, name, want string) {
	t.Helper()
	if got := shape(field(c.Fields, name)); got != want {
		t.Errorf("%s.%s is %q, want %q", c.Name, name, got, want)
	}
}

func TestInferFixtures(t *testing.T) {
	hugo := inferFixture(t, "hugo")
	if got := describe(hugo.Collections); !reflect.DeepEqual(
		got,
		[]string{"content/posts posts {slug}.md"},
	) {
		t.Fatalf("hugo: %q", got)
	}
	posts := hugo.Collections[0]
	wantShape(t, posts, "title", "string required")
	wantShape(t, posts, "date", "datetime required")
	wantShape(t, posts, "draft", "boolean required")
	wantShape(t, posts, "tags", "list of string required")
	wantShape(t, posts, "weight", "number required")
	wantShape(t, posts, "lastmod", "date")
	if last := posts.Fields[len(posts.Fields)-1]; last.Name != "body" || last.Type != Markdown {
		t.Errorf("hugo: last field is %+v", last)
	}

	zola := inferFixture(t, "zola")
	if got := describe(zola.Collections); !reflect.DeepEqual(
		got,
		[]string{"content/blog blog {slug}.md"},
	) ||
		zola.Collections[0].Format != TOMLFrontmatter {
		t.Fatalf("zola: %q, %q", got, zola.Collections[0].Format)
	}
	blog := zola.Collections[0]
	wantShape(t, blog, "date", "date")
	wantShape(t, blog, "updated", "datetime")
	wantShape(t, blog, "draft", "boolean")
	wantShape(t, blog, "taxonomies", "object {categories:list of string, tags:list of string}")
	wantShape(t, blog, "extra", "object {lead:text, math:boolean}")

	jekyll := inferFixture(t, "jekyll")
	want := []string{"_posts posts {year}-{month}-{day}-{slug}.md", "_recipes recipes {slug}.md"}
	if got := describe(jekyll.Collections); !reflect.DeepEqual(got, want) {
		t.Fatalf("jekyll: %q", got)
	}
	wantShape(t, jekyll.Collections[0], "date", "datetime")

	astro := inferFixture(t, "astro")
	if got := describe(astro.Collections); !reflect.DeepEqual(
		got,
		[]string{"src/content/blog blog {slug}.md"},
	) {
		t.Fatalf("astro: %q", got)
	}
	wantShape(t, astro.Collections[0], "heroImage", "image")
	if len(astro.Warnings) != 1 || !strings.Contains(astro.Warnings[0], "Zod") ||
		!strings.Contains(astro.Warnings[0], "src/content.config.ts") {
		t.Errorf("astro warnings: %q", astro.Warnings)
	}

	eleventy := inferFixture(t, "eleventy")
	if got := describe(eleventy.Collections); !reflect.DeepEqual(
		got,
		[]string{"posts posts {slug}.md"},
	) {
		t.Fatalf("eleventy: %q", got)
	}
	wantShape(t, eleventy.Collections[0], "eleventyNavigation", "object {key:string, order:number}")

	for name, s := range map[string]Schema{"hugo": hugo, "zola": zola, "jekyll": jekyll, "astro": astro, "eleventy": eleventy} {
		got, err := json.MarshalIndent(s, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, '\n')
		path := "testdata/inferred/" + name + ".json"
		if *update {
			if err := os.WriteFile(path, got, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%v (run with -update to write it)", err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s differs from %s:\n%s", name, path, got)
		}
	}
}

func TestJekyllCollections(t *testing.T) {
	post := yamlFile("title: T")
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	tests := []struct {
		name     string
		config   string
		files    []string
		want     []string
		warnings int
	}{
		{
			"map of collections", "collections:\n  recipes:\n    output: true\n  authors: {}\n",
			[]string{
				"_posts/2026-01-01-a.md",
				"_recipes/a.md",
				"_authors/a.md",
				"_drafts/a.md",
				"_other/a.md",
			},
			[]string{
				"_authors authors {slug}.md",
				"_posts posts {year}-{month}-{day}-{slug}.md",
				"_recipes recipes {slug}.md",
			},
			0,
		},
		{
			"list of collections", "collections:\n  - recipes\n",
			[]string{"_recipes/a.md"},
			[]string{"_recipes recipes {slug}.md"},
			0,
		},
		{
			"collections_dir", "collections_dir: my_collections\ncollections:\n  recipes: {}\n",
			[]string{
				"my_collections/_posts/2026-01-01-a.md",
				"my_collections/_recipes/a.md",
				"_recipes/b.md",
			},
			[]string{
				"my_collections/_posts posts {year}-{month}-{day}-{slug}.md",
				"my_collections/_recipes recipes {slug}.md",
			},
			0,
		},
		{
			"posts and drafts named as collections", "collections:\n  posts:\n    permalink: /x/\n  drafts: {}\n",
			[]string{"_posts/2026-01-01-a.md", "_drafts/a.md"},
			[]string{"_posts posts {year}-{month}-{day}-{slug}.md"},
			0,
		},
		{
			"a collection with no folder", "collections:\n  recipes: {}\n",
			[]string{"_posts/2026-01-01-a.md"},
			[]string{"_posts posts {year}-{month}-{day}-{slug}.md"},
			0,
		},
		{
			"config does not parse", "collections: [unclosed\n",
			[]string{"_posts/2026-01-01-a.md"},
			[]string{"_posts posts {year}-{month}-{day}-{slug}.md"},
			1,
		},
		{
			"collections has the wrong shape", "collections: 5\n",
			[]string{"_posts/2026-01-01-a.md"},
			[]string{"_posts posts {year}-{month}-{day}-{slug}.md"},
			1,
		},
		{
			"collections_dir leaves the site", "collections_dir: ../x\n",
			[]string{"_posts/2026-01-01-a.md"},
			[]string{"_posts posts {year}-{month}-{day}-{slug}.md"},
			1,
		},
	}
	for _, tt := range tests {
		site := fstest.MapFS{"_config.yml": file(tt.config)}
		for _, f := range tt.files {
			site[f] = post
		}
		s, err := Infer(site)
		if err != nil || s.Generator != "jekyll" {
			t.Errorf("%s: generator %q, err %v", tt.name, s.Generator, err)
			continue
		}
		if got := describe(s.Collections); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s:\ngot  %q\nwant %q", tt.name, got, tt.want)
		}
		if len(s.Warnings) != tt.warnings ||
			(tt.warnings > 0 && !strings.Contains(s.Warnings[0], "_config.yml")) {
			t.Errorf(
				"%s: warnings %q, want %d naming _config.yml",
				tt.name,
				s.Warnings,
				tt.warnings,
			)
		}
	}
}

func TestAdapterScans(t *testing.T) {
	post := yamlFile("title: T")
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }

	eleventy := fstest.MapFS{
		".eleventy.js": file(""), "README.md": post, "index.md": post,
		"src/posts/a.md": post, "notes/a.md": post, "_includes/x.md": post, "_data/x.md": post,
		"src/_layouts/x.md": post, "node_modules/p/README.md": post, "_site/posts/a.md": post,
	}
	s, err := Infer(eleventy)
	if got := describe(s.Collections); err != nil ||
		!reflect.DeepEqual(got, []string{"notes notes {slug}.md", "src/posts posts {slug}.md"}) {
		t.Errorf("eleventy: %q, %v", got, err)
	}

	sections := fstest.MapFS{
		"hugo.toml": file(
			"",
		), "content/_index.md": post, "content/posts/_index.md": yamlFile("cascade: {x: 1}"),
		"content/posts/a.md": post, "content/posts/b/index.md": post,
	}
	s, err = Infer(sections)
	if got := describe(s.Collections); err != nil ||
		!reflect.DeepEqual(got, []string{"content/posts posts {slug}.md"}) {
		t.Errorf("hugo sections: %q, %v", got, err)
	}
	if got := shapes(s.Collections[0].Fields); !reflect.DeepEqual(
		got,
		[]string{"title: string required", "body: markdown"},
	) {
		t.Errorf("hugo must not sample _index.md: %q", got)
	}
	sections["config.toml"] = file("base_url = \"x\"\n")
	delete(sections, "hugo.toml")
	if s, _ = Infer(sections); s.Generator != "zola" || len(s.Collections) != 1 ||
		len(s.Collections[0].Fields) != 2 {
		t.Errorf("zola sections: %+v", s)
	}

	for _, cfg := range []string{"src/content/config.ts", "src/content.config.mjs"} {
		astro := fstest.MapFS{
			"astro.config.mjs":       file(""),
			cfg:                      file(""),
			"src/content/blog/a.mdx": post,
		}
		s, err = Infer(astro)
		if err != nil || len(s.Warnings) != 1 || !strings.Contains(s.Warnings[0], cfg) ||
			s.Collections[0].Filename != "{slug}.mdx" {
			t.Errorf("astro with %s: %+v, %v", cfg, s, err)
		}
	}
	s, _ = Infer(fstest.MapFS{"astro.config.mjs": file(""), "src/content/blog/a.md": post})
	if len(s.Warnings) != 0 {
		t.Errorf("astro without a content config: warnings %q", s.Warnings)
	}
}
