package feed

import (
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/webxsid/pressroom/core/schema"
)

func site(files map[string]string) fstest.MapFS {
	m := fstest.MapFS{}
	for k, v := range files {
		m[k] = &fstest.MapFile{Data: []byte(v)}
	}
	return m
}

var posts = []schema.Collection{
	{
		Name: "posts",
		Path: "content/posts",
		Fields: []schema.Field{
			{Name: "title", Type: schema.String},
			{Name: "date", Type: schema.Date},
		},
	},
}

// apply runs Apply with edit made to the detected settings.
func apply(
	t *testing.T,
	s fstest.MapFS,
	cs []schema.Collection,
	edit func(*Settings),
) (Status, map[string][]byte) {
	t.Helper()
	st, err := Detect(s, cs)
	if err != nil {
		t.Fatal(err)
	}
	want := st.Settings
	want.Collections = append([]Source(nil), want.Collections...)
	edit(&want)
	files, err := Apply(s, cs, want)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	return st, files
}

func TestHugo(t *testing.T) {
	const cfg = "# site\nbaseURL = \"https://h.example/\"\ntitle = \"Mine\" # keep\n\n[params]\n  x = 1\n"
	s := site(map[string]string{"hugo.toml": cfg})
	st, files := apply(t, s, posts, func(w *Settings) { w.Enabled = false; w.Limit = 20 })
	if st.Kind != KindBuiltin || !st.Settings.Enabled || st.FeedPath != "/index.xml" ||
		!st.Can.Limit ||
		st.Settings.SiteURL != "https://h.example/" {
		t.Fatalf("status = %+v", st)
	}
	want := "# site\nbaseURL = \"https://h.example/\"\ntitle = \"Mine\" # keep\ndisableKinds = [\"rss\"]\nservices = { rss = { limit = 20 } }\n\n[params]\n  x = 1\n"
	if got := string(files["hugo.toml"]); got != want {
		t.Fatalf("hugo.toml:\n%s\nwant:\n%s", got, want)
	}
	// Back on: the key goes again and the file is as it was, apart from the limit.
	s["hugo.toml"].Data = files["hugo.toml"]
	_, files = apply(t, s, posts, func(w *Settings) { w.Enabled = true; w.Limit = 0 })
	if got := string(files["hugo.toml"]); got != cfg {
		t.Fatalf("round trip:\n%q\nwant\n%q", got, cfg)
	}
	// A custom template makes it the site's own, but on/off still works.
	s["layouts/_default/rss.xml"] = &fstest.MapFile{Data: []byte("x")}
	st, _ = Detect(s, posts)
	if st.Kind != KindCustom || !st.Can.Enabled {
		t.Fatalf("custom = %+v", st)
	}
}

func TestHugoUnchangedSaveWritesNothing(t *testing.T) {
	s := site(map[string]string{"hugo.yaml": "title: A\n"})
	if _, files := apply(t, s, posts, func(*Settings) {}); len(files) != 0 {
		t.Fatalf("files = %v", files)
	}
}

func TestZola(t *testing.T) {
	s := site(
		map[string]string{
			"config.toml": "base_url = \"https://z.example\"\ntitle = \"Z\"\ngenerate_feeds = false\n\n[markdown]\nhighlight_code = true\n",
		},
	)
	st, files := apply(
		t,
		s,
		nil,
		func(w *Settings) { w.Enabled = true; w.Limit = 5; w.Description = "About" },
	)
	if st.Generator != "zola" || st.FeedPath != "/atom.xml" || st.Settings.Enabled {
		t.Fatalf("status = %+v", st)
	}
	want := "base_url = \"https://z.example\"\ntitle = \"Z\"\ngenerate_feeds = true\ndescription = \"About\"\nfeed_limit = 5\n\n[markdown]\nhighlight_code = true\n"
	if got := string(files["config.toml"]); got != want {
		t.Fatalf("config.toml:\n%s\nwant:\n%s", got, want)
	}
}

func TestJekyll(t *testing.T) {
	s := site(map[string]string{
		"_config.yml":  "title: J\nurl: \"https://j.example\"\nplugins: []\n",
		"Gemfile":      "source \"https://rubygems.org\"\n\ngroup :jekyll_plugins do\n  gem \"jekyll-seo-tag\"\nend\n",
		"Gemfile.lock": "x",
	})
	st, files := apply(
		t,
		s,
		nil,
		func(w *Settings) { w.Enabled = true; w.FullContent = false; w.Limit = 15 },
	)
	if st.Settings.Enabled || st.Settings.Limit != 10 || !st.Settings.FullContent ||
		len(st.Notes) < 2 {
		t.Fatalf("status = %+v", st)
	}
	if got, want := string(files["_config.yml"]), "title: J\nurl: \"https://j.example\"\nplugins: [jekyll-feed]\nfeed:\n  excerpt_only: true\n  posts_limit: 15\n"; got != want {
		t.Fatalf("_config.yml:\n%s\nwant:\n%s", got, want)
	}
	if got, want := string(files["Gemfile"]), "source \"https://rubygems.org\"\n\ngroup :jekyll_plugins do\n  gem \"jekyll-feed\"\n  gem \"jekyll-seo-tag\"\nend\n"; got != want {
		t.Fatalf("Gemfile:\n%s", got)
	}
	// A feed.xml of its own without the plugin is the site's.
	own := site(map[string]string{"_config.yml": "title: J\n", "feed.xml": "x"})
	if st, _ := Detect(own, nil); st.Kind != KindCustom || st.FeedPath != "/feed.xml" {
		t.Fatalf("own = %+v", st)
	}
}

func TestAddFeedGemWithoutGroup(t *testing.T) {
	if got := addFeedGem("gem \"jekyll\""); got != "gem \"jekyll\"\ngem \"jekyll-feed\"\n" {
		t.Fatalf("%q", got)
	}
}

func TestAstro(t *testing.T) {
	cs := []schema.Collection{
		{
			Name:   "posts",
			Path:   "src/content/posts",
			Fields: []schema.Field{{Name: "pubDate", Type: schema.Date}},
		},
	}
	s := site(
		map[string]string{
			"astro.config.mjs": "export default { site: \"https://a.example\" };\n",
			"package.json":     "{}",
		},
	)
	st, files := apply(t, s, cs, func(w *Settings) { w.Enabled = true; w.Title = "A feed" })
	if st.Kind != KindNone || st.Settings.SiteURL != "https://a.example" ||
		st.Settings.Collections[0].URL != "/posts/{slug}/" {
		t.Fatalf("status = %+v", st)
	}
	file := string(files["src/pages/rss.xml.js"])
	if !strings.Contains(
		file,
		`const settings = {"enabled":false,"title":"A feed","description":"","limit":20,"fullContent":false,"collections":[{"name":"posts","path":"src/content/posts","url":"/posts/{slug}/","date":"pubDate"}],"siteUrl":"https://a.example"};`,
	) {
		t.Fatalf("file:\n%s", file)
	}
	if len(files) != 1 {
		t.Fatalf("package.json or others touched: %v", files)
	}
	// Now it is the app's, and its settings read back.
	s["src/pages/rss.xml.js"] = &fstest.MapFile{Data: files["src/pages/rss.xml.js"]}
	st, err := Detect(s, cs)
	if err != nil || st.Kind != KindApp || st.Settings.Title != "A feed" || !st.Settings.Enabled {
		t.Fatalf("after = %+v %v", st, err)
	}
	// Turning it off deletes the file.
	_, files = apply(t, s, cs, func(w *Settings) { w.Enabled = false })
	if b, ok := files["src/pages/rss.xml.js"]; !ok || b != nil {
		t.Fatalf("off = %v", files)
	}
	// Edited by hand: the site's own.
	s["src/pages/rss.xml.js"].Data = append(s["src/pages/rss.xml.js"].Data, "// mine\n"...)
	if st, _ := Detect(s, cs); st.Kind != KindCustom {
		t.Fatalf("hand-edited = %+v", st)
	}
	if _, err := Apply(s, cs, Settings{Enabled: true}); err == nil {
		t.Fatal("custom feed rewritten")
	}
}

func TestEleventyInputDirAndOwnFeed(t *testing.T) {
	cs := []schema.Collection{{Name: "posts", Path: "src/posts"}}
	s := site(
		map[string]string{
			"eleventy.config.cjs": "module.exports = () => ({ dir: { input: \"src\" } });\n",
		},
	)
	_, files := apply(
		t,
		s,
		cs,
		func(w *Settings) { w.Enabled = true; w.Title = "E"; w.SiteURL = "https://e.example" },
	)
	if _, ok := files["src/feed.11ty.cjs"]; !ok {
		t.Fatalf("files = %v", files)
	}
	s["src/posts/rss.md"] = &fstest.MapFile{Data: []byte("---\ntitle: Why I love RSS\n---\n")}
	if st, _ := Detect(s, cs); st.Kind != KindNone {
		t.Fatalf("a post named rss.md taken for a feed: %+v", st)
	}
	s["src/feed.njk"] = &fstest.MapFile{Data: []byte("---\npermalink: /feed.xml\n---\n")}
	if st, _ := Detect(s, cs); st.Kind != KindCustom || st.Files[0] != "src/feed.njk" {
		t.Fatalf("own = %+v", st)
	}
}

func TestRefusals(t *testing.T) {
	s := site(map[string]string{"hugo.toml": "title = \"A\"\n"})
	st, _ := Detect(s, posts)
	w := st.Settings
	w.FullContent = true
	if _, err := Apply(s, posts, w); err == nil {
		t.Error("Hugo full content accepted")
	}
	a := site(map[string]string{"astro.config.mjs": "export default {}\n"})
	cs := []schema.Collection{{Name: "posts", Path: "src/content/posts"}}
	for name, w := range map[string]Settings{
		"no title":      {Enabled: true, SiteURL: "https://x.example", Limit: 20, Collections: []Source{{Name: "posts", URL: "/p/{slug}/"}}},
		"relative site": {Enabled: true, Title: "T", SiteURL: "x.example", Limit: 20, Collections: []Source{{Name: "posts", URL: "/p/{slug}/"}}},
		"bad url":       {Enabled: true, Title: "T", SiteURL: "https://x.example", Limit: 20, Collections: []Source{{Name: "posts", URL: "/p/"}}},
		"unknown coll":  {Enabled: true, Title: "T", SiteURL: "https://x.example", Limit: 20, Collections: []Source{{Name: "nope", URL: "/p/{slug}/"}}},
		"none":          {Enabled: true, Title: "T", SiteURL: "https://x.example", Limit: 20, Collections: []Source{}},
	} {
		if _, err := Apply(a, cs, w); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	// A YAML config with a second document is shown, not edited.
	y := site(map[string]string{"_config.yml": "title: J\n---\nother: 1\n"})
	if st, _ := Detect(y, nil); st.Can.Enabled || len(st.Notes) == 0 {
		t.Errorf("multi-doc = %+v", st)
	}
}

func TestUnknown(t *testing.T) {
	if st, _ := Detect(site(map[string]string{"index.html": "x"}), nil); st.Kind != KindUnknown {
		t.Fatalf("%+v", st)
	}
}

func TestOwnFeedReadOnly(t *testing.T) {
	astroRSS := `import rss from "@astrojs/rss";
import { getCollection } from "astro:content";
export async function GET(context) {
  const posts = (await getCollection("blog")).sort((a, b) => b.data.pubDate - a.data.pubDate).slice(0, 15);
  return rss({
    title: "Sid's blog",
    description: "Notes and things",
    site: context.site,
    items: posts.map((post) => ({ title: post.data.title, link: "/blog/" + post.id + "/" })),
  });
}
`
	s := site(
		map[string]string{
			"astro.config.mjs":     "export default { site: 'https://a.example' }\n",
			"src/pages/rss.xml.ts": astroRSS,
		},
	)
	st, err := Detect(s, nil)
	if err != nil || st.Kind != KindCustom || st.How != "src/pages/rss.xml.ts" ||
		st.FeedPath != "/rss.xml" {
		t.Fatalf("astro = %+v, %v", st, err)
	}
	want := Settings{
		Enabled:     true,
		Title:       "Sid's blog",
		Description: "Notes and things",
		Limit:       15,
		Collections: []Source{{Name: "blog"}},
		SiteURL:     "https://a.example",
	}
	if !reflect.DeepEqual(st.Settings, want) || !st.Read.Title || !st.Read.Limit ||
		!st.Read.Collections ||
		!st.Read.SiteURL ||
		st.Read.FullContent ||
		st.Can.Enabled {
		t.Fatalf("astro read = %+v / %+v", st.Settings, st.Read)
	}
	if st.PreviewFile != "src/pages/rss.xml.ts" || !strings.Contains(st.Preview, "@astrojs/rss") {
		t.Fatalf("preview = %q", st.PreviewFile)
	}

	plugin := `const { feedPlugin } = require("@11ty/eleventy-plugin-rss");
module.exports = (c) => {
  c.addPlugin(feedPlugin, {
    type: "atom",
    outputPath: "/feed.xml",
    collection: { name: "posts", limit: 10 },
    metadata: { title: "Eleventy blog", subtitle: "Words", base: "https://e.example/" },
  });
};
`
	e := site(
		map[string]string{
			"eleventy.config.cjs": plugin,
			"package.json":        `{"dependencies":{"@11ty/eleventy-plugin-rss":"2.0.2"}}`,
		},
	)
	st, _ = Detect(e, nil)
	want = Settings{
		Enabled:     true,
		Title:       "Eleventy blog",
		Description: "Words",
		Limit:       10,
		Collections: []Source{{Name: "posts"}},
		SiteURL:     "https://e.example/",
	}
	if st.Kind != KindCustom || st.How != "the Eleventy RSS plugin" || st.FeedPath != "/feed.xml" ||
		!reflect.DeepEqual(st.Settings, want) {
		t.Fatalf("eleventy = %+v", st)
	}

	j := site(map[string]string{
		"_config.yml": "title: J\nurl: https://j.example\nbaseurl: /blog\n",
		"feed.xml":    "---\nlayout: null\n---\n<rss><channel><title>{{ site.title }}</title>{% for post in site.posts limit:5 %}<item>{{ post.content | xml_escape }}</item>{% endfor %}</channel></rss>\n",
	})
	st, _ = Detect(j, nil)
	if st.Kind != KindCustom || st.FeedPath != "/blog/feed.xml" || st.Settings.Title != "J" ||
		st.Settings.Limit != 5 ||
		!st.Read.Title ||
		st.Read.Description {
		t.Fatalf("jekyll = %+v / %+v", st.Settings, st.Read)
	}
}

func TestReviewFixes(t *testing.T) {
	// A feed file an earlier version wrote is still the app's, and a save updates it.
	cs := []schema.Collection{{Name: "posts", Path: "src/content/posts"}}
	set := Settings{
		Title:       "T",
		SiteURL:     "https://a.example",
		Limit:       20,
		Collections: []Source{{Name: "posts", Path: "src/content/posts", URL: "/posts/{slug}/"}},
	}
	old, err := renderWith(astroV1, set)
	if err != nil {
		t.Fatal(err)
	}
	s := site(
		map[string]string{
			"astro.config.mjs":     "export default {}\n",
			"src/pages/rss.xml.js": string(old),
		},
	)
	st, files := apply(t, s, cs, func(*Settings) {})
	if st.Kind != KindApp || !strings.Contains(string(files["src/pages/rss.xml.js"]), "v2.") {
		t.Fatalf("v1 file: %+v %v", st.Kind, len(files))
	}

	// Astro's base joins the site address.
	b := site(
		map[string]string{
			"astro.config.mjs": "export default { site: 'https://u.github.io', base: '/repo' }\n",
		},
	)
	if st, _ := Detect(b, cs); st.Settings.SiteURL != "https://u.github.io/repo/" {
		t.Fatalf("base: %q", st.Settings.SiteURL)
	}

	// Eleventy 3's setInputDirectory, and --input in package.json.
	e := site(
		map[string]string{
			"eleventy.config.js": "export default (c) => { c.setInputDirectory(\"content\"); }\n",
		},
	)
	if a := appFeedFor(e, "eleventy"); a.file != "content/feed.11ty.cjs" || len(a.notes) != 0 {
		t.Fatalf("setInputDirectory: %+v", a)
	}
	e = site(
		map[string]string{
			".eleventy.js": "module.exports = () => ({ pathPrefix: '/repo/' })\n",
			"package.json": `{"scripts":{"build":"eleventy --input=site"}}`,
		},
	)
	if a := appFeedFor(e, "eleventy"); a.file != "site/feed.11ty.cjs" || len(a.notes) != 1 ||
		!strings.Contains(a.notes[0], "/repo/") {
		t.Fatalf("--input: %+v", a)
	}
	if a := appFeedFor(site(map[string]string{".eleventy.js": "module.exports = {}\n"}), "eleventy"); a.file != "feed.11ty.cjs" ||
		len(a.notes) != 1 {
		t.Fatalf("unknown input: %+v", a)
	}

	// jekyll-feed loaded through the Gemfile's group: on, and turning it off removes that line.
	j := site(map[string]string{
		"_config.yml": "title: J\n",
		"Gemfile":     "source \"https://rubygems.org\"\ngroup :jekyll_plugins do\n  gem \"jekyll-feed\", \"~> 0.12\"\n  gem \"jekyll-seo-tag\"\nend\n",
	})
	st, files = apply(t, j, nil, func(w *Settings) { w.Enabled = false })
	if !st.Settings.Enabled {
		t.Fatal("gem group feed reported off")
	}
	if got := string(files["Gemfile"]); got != "source \"https://rubygems.org\"\ngroup :jekyll_plugins do\n  gem \"jekyll-seo-tag\"\nend\n" {
		t.Fatalf("Gemfile:\n%s", got)
	}

	// A theme's RSS template.
	h := site(
		map[string]string{
			"hugo.toml": "theme = \"PaperMod\"\n",
			"themes/PaperMod/layouts/_default/rss.xml": "x",
		},
	)
	if st, _ := Detect(h, nil); st.Kind != KindCustom ||
		!strings.Contains(st.How, "themes/PaperMod") {
		t.Fatalf("theme: %+v", st)
	}

	// A read-only TOML config still shows its values.
	z := site(
		map[string]string{
			"config.toml": "title = \"Z\"\nbase_url = \"https://z.example\"\ngenerate_feeds = true\n# +++\n+++\n",
		},
	)
	if st, _ := Detect(z, nil); st.Can.Enabled || st.Settings.Title != "Z" || !st.Settings.Enabled {
		t.Fatalf("read-only toml: %+v", st)
	}
}
