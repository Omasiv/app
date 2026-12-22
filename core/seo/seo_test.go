package seo

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/schema"
)

func noFetch(...string) error { return nil }

func TestHugoOneHeadGetsTheLines(t *testing.T) {
	site := fstest.MapFS{
		"layouts/_default/baseof.html": {Data: []byte("<html>\n<head>\n  <title>x</title>\n</head>\n<body></body>\n</html>\n")},
	}
	r, err := Read(site, noFetch, schema.Schema{}, "hugo")
	if err != nil {
		t.Fatal(err)
	}
	if r.Sharing.State != Off || !r.Sharing.Writable || r.Sharing.File != "layouts/_default/baseof.html" {
		t.Fatalf("sharing = %+v", r.Sharing)
	}
	if len(r.Sharing.Lines) != 2 {
		t.Fatalf("lines = %v", r.Sharing.Lines)
	}
}

func TestHugoSeveralHeadsOnlyGetGuidance(t *testing.T) {
	head := []byte("<head></head>\n")
	site := fstest.MapFS{
		"layouts/a.html": {Data: head},
		"layouts/b.html": {Data: head},
	}
	r, _ := Read(site, noFetch, schema.Schema{}, "hugo")
	if r.Sharing.State != Off || r.Sharing.Writable || len(r.Sharing.Lines) != 2 {
		t.Fatalf("sharing = %+v", r.Sharing)
	}
}

func TestHugoSiteWithTheTagsIsOn(t *testing.T) {
	site := fstest.MapFS{
		"layouts/partials/head.html": {Data: []byte(`{{ template "_internal/opengraph.html" . }}` + "</head>")},
		"layouts/other.html":         {Data: []byte("</head>")},
	}
	r, _ := Read(site, noFetch, schema.Schema{}, "hugo")
	if r.Sharing.State != On {
		t.Fatalf("sharing = %+v", r.Sharing)
	}
}

func TestInsertHugoKeepsEveryOtherByte(t *testing.T) {
	src := []byte("<html>\n<head>\n    <title>x</title>\n    </head>\n</html>\n")
	out, err := InsertHugo(src)
	if err != nil {
		t.Fatal(err)
	}
	want := "<html>\n<head>\n    <title>x</title>\n    " + hugoOpenGraph + "\n    " + hugoTwitter + "\n    </head>\n</html>\n"
	if string(out) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out, want)
	}
}

func TestInsertHugoRefusesOddHeads(t *testing.T) {
	for _, src := range []string{"no head here", "</head></head>"} {
		if _, err := InsertHugo([]byte(src)); err == nil {
			t.Errorf("%q: no error", src)
		}
	}
}

func TestAstroSitemapNeedsPackageAndConfig(t *testing.T) {
	pkgWith := `{"dependencies":{"@astrojs/sitemap":"^3.0.0"}}`
	cfgWith := "import sitemap from '@astrojs/sitemap';\nexport default { integrations: [sitemap()] };\n"
	cases := map[string]struct {
		files fstest.MapFS
		on    bool
	}{
		"both":         {fstest.MapFS{"package.json": {Data: []byte(pkgWith)}, "astro.config.mjs": {Data: []byte(cfgWith)}}, true},
		"package only": {fstest.MapFS{"package.json": {Data: []byte(pkgWith)}, "astro.config.mjs": {Data: []byte("export default {};")}}, false},
		"config only":  {fstest.MapFS{"package.json": {Data: []byte("{}")}, "astro.config.mjs": {Data: []byte(cfgWith)}}, false},
	}
	for name, c := range cases {
		r, err := Read(c.files, noFetch, schema.Schema{}, "astro")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if r.Sitemap.On != c.on || !r.Sitemap.Supported {
			t.Errorf("%s: sitemap = %+v", name, r.Sitemap)
		}
		if !c.on && !strings.Contains(r.Sitemap.Message, "npx astro add sitemap") {
			t.Errorf("%s: message %q", name, r.Sitemap.Message)
		}
	}
}

func TestMissingFieldsPerGenerator(t *testing.T) {
	c := schema.Collection{Name: "posts", Fields: []schema.Field{{Name: "title"}}}
	cases := map[string][]string{
		"hugo":     {"description", "images"},
		"zola":     {"description"},
		"jekyll":   {"description", "image"},
		"astro":    {"description", "image"},
		"eleventy": {"description", "image"},
		"generic":  nil,
	}
	for gen, want := range cases {
		got := Missing(c, gen)
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("%s: missing %v, want %v", gen, got, want)
		}
	}
}

func TestAddKeepsExistingFieldsAndDoesNotMutate(t *testing.T) {
	c := schema.Collection{Name: "posts", Fields: []schema.Field{{Name: "description", Type: schema.Text}}}
	out := Add(c, "jekyll")
	if len(c.Fields) != 1 {
		t.Fatal("Add changed its input")
	}
	if len(out.Fields) != 2 || out.Fields[0].Name != "description" || out.Fields[1].Name != "image" {
		t.Fatalf("fields = %+v", out.Fields)
	}
	if again := Add(out, "jekyll"); len(again.Fields) != 2 {
		t.Fatalf("second Add added fields again: %+v", again.Fields)
	}
}

func TestReadReportsInferredSitesAsNotEditable(t *testing.T) {
	sch := schema.Schema{Source: schema.SourceInferred, Collections: []schema.Collection{{Name: "posts"}}}
	r, _ := Read(fstest.MapFS{}, noFetch, sch, "jekyll")
	if r.Editable || len(r.Collections) != 1 || len(r.Collections[0].Missing) != 2 {
		t.Fatalf("report = %+v", r)
	}
}

func TestAstroSitesOwnSitemapAndTagsAreOn(t *testing.T) {
	ensure := func(...string) error { return nil }
	site := fstest.MapFS{
		"astro.config.mjs":                   {Data: []byte("export default {};\n")},
		"package.json":                       {Data: []byte(`{"dependencies":{"@astrojs/sitemap":"3"}}`)},
		"src/pages/sitemap.xml.ts":           {Data: []byte("export const GET = () => {};\n")},
		"src/components/shell/SeoHead.astro": {Data: []byte(`<meta property="og:title" content={title} />`)},
	}
	r, err := Read(site, ensure, schema.Schema{}, "astro")
	if err != nil {
		t.Fatal(err)
	}
	if !r.Sitemap.On || r.Sharing.State != On || r.Sharing.File != "src/components/shell/SeoHead.astro" {
		t.Fatalf("report = %+v", r)
	}
	// The site's own tags read its own fields: none are missing and Set Up adds none.
	sch := schema.Schema{Source: schema.SourceOmasiv, Collections: []schema.Collection{{Name: "writing",
		Fields: []schema.Field{{Name: "summary", Type: schema.Text}}}}}
	if r, _ = Read(site, ensure, sch, "astro"); len(r.Collections) != 1 || len(r.Collections[0].Missing) != 0 {
		t.Fatalf("collections = %+v", r.Collections)
	}
	if changes, err := Plan(site, ensure, sch, "astro"); err != nil || len(changes) != 0 {
		t.Fatalf("Plan = %v, %v; want nothing", changes, err)
	}
	bare := fstest.MapFS{"astro.config.mjs": {Data: []byte("export default {};\n")}, "src/layouts/Base.astro": {Data: []byte("<head></head>")}}
	r, err = Read(bare, ensure, schema.Schema{}, "astro")
	if err != nil {
		t.Fatal(err)
	}
	if r.Sitemap.On || r.Sharing.State != Reported {
		t.Fatalf("a site with neither: %+v", r)
	}
}
