package feed

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/webxsid/pressroom/core/schema"
)

func seoSite(files map[string]string) fstest.MapFS {
	m := fstest.MapFS{}
	for k, v := range files {
		m[k] = &fstest.MapFile{Data: []byte(v)}
	}
	return m
}

var on, off = true, false

func TestSEOHugo(t *testing.T) {
	s := site(map[string]string{
		"hugo.toml":                    "baseURL = 'https://blog.example.com/'\ntitle = 'Blog'\n",
		"layouts/_default/baseof.html": "<html>\n  <head>\n    <title>{{ .Title }}</title>\n  </head>\n</html>\n",
		"content/posts/a.md":           "---\ntitle: A\n---\n",
	})
	cs := []schema.Collection{
		{
			Name: "posts",
			Fields: []schema.Field{
				{Name: "title", Type: schema.String},
				{Name: "description", Type: schema.Text},
			},
		},
	}
	st, err := DetectSEO(s, cs)
	if err != nil {
		t.Fatal(err)
	}
	if st.Sitemap.State != PartOn || st.Robots.State != PartNone || !st.Robots.Can ||
		st.Social.State != PartNone ||
		!st.Social.Can ||
		st.SiteURL != "https://blog.example.com/" {
		t.Fatalf("status = %+v", st)
	}
	if len(st.Fields) != 1 || len(st.Fields[0].Missing) != 1 ||
		st.Fields[0].Missing[0].Name != "images" {
		t.Fatalf("fields = %+v", st.Fields)
	}
	out, err := ApplySEO(s, cs, SEOChange{Sitemap: &off, Robots: true, Social: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := string(out["hugo.toml"]); got != "baseURL = 'https://blog.example.com/'\ntitle = 'Blog'\ndisableKinds = [\"sitemap\"]\nenableRobotsTXT = true\n" {
		t.Fatalf("hugo.toml = %q", got)
	}
	if got := string(out["layouts/_default/baseof.html"]); got != "<html>\n  <head>\n    <title>{{ .Title }}</title>\n    {{ template \"_internal/opengraph.html\" . }}\n    {{ template \"_internal/twitter_cards.html\" . }}\n  </head>\n</html>\n" {
		t.Fatalf("baseof = %q", got)
	}
}

func TestSEOJekyll(t *testing.T) {
	s := site(map[string]string{
		"_config.yml":            "title: Blog\nurl: https://j.example.com\ntheme: minima\nplugins:\n  - jekyll-feed\n",
		"Gemfile":                "source \"https://rubygems.org\"\ngem \"jekyll\"\ngroup :jekyll_plugins do\n  gem \"jekyll-feed\"\nend\n",
		"_posts/2026-01-01-a.md": "---\ntitle: A\n---\n",
	})
	st, err := DetectSEO(s, nil)
	if err != nil {
		t.Fatal(err)
	}
	if st.Sitemap.State != PartOff || !st.Sitemap.Can || st.Social.State != PartNone ||
		!st.Social.Can ||
		!strings.Contains(st.Social.How, "minima") {
		t.Fatalf("status = %+v", st)
	}
	out, err := ApplySEO(s, nil, SEOChange{Sitemap: &on, Robots: true, Social: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := string(out["_config.yml"]); got != "title: Blog\nurl: https://j.example.com\ntheme: minima\nplugins:\n  - jekyll-feed\n  - jekyll-sitemap\n  - jekyll-seo-tag\n" {
		t.Fatalf("_config.yml = %q", got)
	}
	if got := string(out["Gemfile"]); got != "source \"https://rubygems.org\"\ngem \"jekyll\"\ngroup :jekyll_plugins do\n  gem \"jekyll-seo-tag\"\n  gem \"jekyll-sitemap\"\n  gem \"jekyll-feed\"\nend\n" {
		t.Fatalf("Gemfile = %q", got)
	}
	if got := string(out["robots.txt"]); got != "User-agent: *\nAllow: /\n\nSitemap: https://j.example.com/sitemap.xml\n" {
		t.Fatalf("robots = %q", got)
	}
}

func TestSEOJekyllOwnHead(t *testing.T) {
	s := site(map[string]string{
		"_config.yml":            "title: Blog\n",
		"_includes/head.html":    "<head>\n  <meta charset=\"utf-8\">\n</head>\n",
		"_posts/2026-01-01-a.md": "---\ntitle: A\n---\n",
	})
	out, err := ApplySEO(s, nil, SEOChange{Social: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := string(out["_includes/head.html"]); got != "<head>\n  <meta charset=\"utf-8\">\n  {% seo %}\n</head>\n" {
		t.Fatalf("head = %q", got)
	}
	if got := string(out["_config.yml"]); got != "title: Blog\nplugins:\n  - jekyll-seo-tag\n" {
		t.Fatalf("config = %q", got)
	}
	st, _ := DetectSEO(fstest.MapFS{
		"_config.yml":         {Data: out["_config.yml"]},
		"_includes/head.html": {Data: out["_includes/head.html"]},
	}, nil)
	if st.Social.State != PartOn {
		t.Fatalf("after = %+v", st.Social)
	}
}

func TestSEOEleventySitemap(t *testing.T) {
	s := site(map[string]string{
		"eleventy.config.js": "export default function (c) { return { dir: { input: \"src\" } }; }\n",
		"src/posts/a.md":     "---\ntitle: A\n---\n",
	})
	if _, err := ApplySEO(s, nil, SEOChange{Sitemap: &on}); err == nil {
		t.Fatal("a sitemap without a site address")
	}
	out, err := ApplySEO(s, nil, SEOChange{Sitemap: &on, SiteURL: "https://e.example.com/"})
	if err != nil {
		t.Fatal(err)
	}
	b := out["src/sitemap.11ty.cjs"]
	if !strings.Contains(string(b), `"siteUrl":"https://e.example.com/"`) {
		t.Fatalf("sitemap = %s", b)
	}
	s["src/sitemap.11ty.cjs"] = &fstest.MapFile{Data: b}
	st, _ := DetectSEO(s, nil)
	if st.Sitemap.State != PartApp || st.SiteURL != "https://e.example.com/" {
		t.Fatalf("after = %+v", st.Sitemap)
	}
	out, _ = ApplySEO(s, nil, SEOChange{Sitemap: &off})
	if v, ok := out["src/sitemap.11ty.cjs"]; !ok || v != nil {
		t.Fatal("turning the sitemap off doesn't remove the app's file")
	}
	// A file edited by hand is the site's own.
	s["src/sitemap.11ty.cjs"] = &fstest.MapFile{Data: append(b, '\n')}
	st, _ = DetectSEO(s, nil)
	if st.Sitemap.State != PartOwn {
		t.Fatalf("edited = %+v", st.Sitemap)
	}
}

func TestSEOZolaAstroReportOnly(t *testing.T) {
	z := site(
		map[string]string{
			"config.toml":       "base_url = \"https://z.example\"\ncompile_sass = true\n",
			"content/_index.md": "+++\n+++\n",
		},
	)
	st, err := DetectSEO(z, nil)
	if err != nil || st.Generator != "zola" || st.Sitemap.State != PartOn || st.Social.Can {
		t.Fatalf("zola = %+v, %v", st, err)
	}
	a := site(map[string]string{
		"astro.config.mjs":       "import sitemap from '@astrojs/sitemap';\nexport default { site: 'https://a.example', integrations: [sitemap()] };\n",
		"package.json":           "{\"dependencies\":{\"astro\":\"5.0.0\",\"@astrojs/sitemap\":\"3.0.0\"}}",
		"src/layouts/Base.astro": "<head><meta property=\"og:title\" content={title} /></head>",
		"src/content/blog/a.md":  "---\ntitle: A\n---\n",
	})
	st, err = DetectSEO(a, nil)
	if err != nil || st.Sitemap.State != PartOwn || st.Social.State != PartOwn ||
		st.Robots.State != PartNone ||
		st.SiteURL != "https://a.example" {
		t.Fatalf("astro = %+v, %v", st, err)
	}
	out, err := ApplySEO(a, nil, SEOChange{Robots: true})
	if err != nil ||
		string(
			out["public/robots.txt"],
		) != "User-agent: *\nAllow: /\n\nSitemap: https://a.example/sitemap-index.xml\n" {
		t.Fatalf("robots = %q, %v", out["public/robots.txt"], err)
	}
}
