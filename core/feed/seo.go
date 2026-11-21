package feed

import (
	_ "embed"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"
	"testing/fstest"

	"github.com/webxsid/pressroom/core/schema"
)

// SEO (ADR 0021): a sitemap, robots.txt and social sharing tags (Open
// Graph, Twitter cards), found and set up the way the site's generator does
// them, like the feed. Each part reports its state and whether the app can
// set it up; nothing the site wrote itself is changed.

//go:embed templates/eleventy-sitemap.cjs
var eleventySitemap string

// Part states.
const (
	PartOn      = "on"      // the generator makes it, turned on in its config
	PartApp     = "app"     // a file the app wrote and may rewrite or remove
	PartOwn     = "own"     // the site's own (a file, template or theme); not edited
	PartOff     = "off"     // the generator can make it; turned off
	PartNone    = "none"    // missing; Can says whether the app can add it
	PartUnknown = "unknown" // the app can't tell
)

// Part is one of sitemap, robots.txt and social tags.
type Part struct {
	State string   `json:"state"`
	How   string   `json:"how"`             // one line on how it's made, or how to add it
	Path  string   `json:"path,omitempty"`  // where it is on the site (/sitemap.xml)
	Files []string `json:"files,omitempty"` // files that make it
	Can   bool     `json:"can"`             // the app can turn it on (and, if on, off)
	Notes []string `json:"notes,omitempty"`
}

// SEOFields are the entry fields a collection lacks for social sharing.
type SEOFields struct {
	Collection string         `json:"collection"`
	Missing    []schema.Field `json:"missing"`
}

// SEOStatus is the site's sitemap, robots.txt and social tags.
type SEOStatus struct {
	Generator string      `json:"generator"`
	Sitemap   Part        `json:"sitemap"`
	Robots    Part        `json:"robots"`
	Social    Part        `json:"social"`
	SiteURL   string      `json:"siteUrl"` // as the site's config says; "" if unknown
	Fields    []SEOFields `json:"fields"`  // collections missing the fields the social tags read
	// Recommended are the fields the social tags read, for this generator.
	Recommended []schema.Field `json:"recommended"`
	// Key sums up the state: pass it back in a change so a stale form is refused.
	Key string `json:"key"`
}

// SEOChange is what to change. Nil leaves a part as it is.
type SEOChange struct {
	Sitemap *bool  `json:"sitemap,omitempty"`
	Robots  bool   `json:"robots,omitempty"` // add a robots.txt (none to remove)
	Social  bool   `json:"social,omitempty"` // set up social tags
	SiteURL string `json:"siteUrl,omitempty"`
}

// maxTemplates bounds how many template files are searched for tags.
const maxTemplates = 400

// socialMarker is what a template that writes sharing tags contains.
var socialMarker = regexp.MustCompile(
	`(?i)og:title|og:image|twitter:card|_internal/opengraph|"opengraph\.html"|_internal/twitter_cards|\{%-?\s*seo\b|<SEO\b|astro-seo|@astrolib/seo`,
)

var headClose = regexp.MustCompile(`(?i)</head>`)

const (
	hugoSocial   = `{{ template "_internal/opengraph.html" . }}` + "\n" + `{{ template "_internal/twitter_cards.html" . }}`
	jekyllSocial = `{% seo %}`
)

// DetectSEO reports the site's sitemap, robots.txt and social tags.
func DetectSEO(site fs.FS, cs []schema.Collection) (SEOStatus, error) {
	st := SEOStatus{Generator: Generator(site), Fields: []SEOFields{}}
	unknown := Part{
		State: PartUnknown,
		How:   "the app doesn't know how this site's generator does it",
	}
	st.Sitemap, st.Robots, st.Social = unknown, unknown, unknown
	var err error
	switch st.Generator {
	case "hugo":
		err = hugoSEO(site, &st)
	case "zola":
		err = zolaSEO(site, &st)
	case "jekyll":
		err = jekyllSEO(site, &st)
	case "astro":
		astroSEO(site, &st)
	case "eleventy":
		eleventySEO(site, &st)
	}
	if err != nil {
		return SEOStatus{}, err
	}
	st.Recommended = recommended(st.Generator)
	st.Key = strings.Join(
		[]string{st.Sitemap.State, st.Robots.State, st.Social.State, st.SiteURL},
		"|",
	)
	for _, c := range cs {
		var missing []schema.Field
		for _, r := range st.Recommended {
			if !hasField(c.Fields, r.Name) {
				missing = append(missing, r)
			}
		}
		if len(missing) > 0 {
			st.Fields = append(st.Fields, SEOFields{Collection: c.Name, Missing: missing})
		}
	}
	return st, nil
}

// recommended are the front matter fields the generator's sharing tags read.
func recommended(gen string) []schema.Field {
	desc := schema.Field{Name: "description", Label: "Description", Type: schema.Text}
	switch gen {
	case "hugo":
		return []schema.Field{
			desc,
			{Name: "images", Label: "Images", Type: schema.List, Of: schema.Image},
		}
	case "jekyll", "astro", "eleventy":
		return []schema.Field{desc, {Name: "image", Label: "Image", Type: schema.Image}}
	case "zola":
		return []schema.Field{desc}
	}
	return nil
}

func hasField(fs []schema.Field, name string) bool {
	for _, f := range fs {
		if strings.EqualFold(f.Name, name) {
			return true
		}
	}
	return false
}

// templates lists files under dirs with one of exts, up to maxTemplates.
func templates(site fs.FS, exts []string, dirs ...string) []string {
	var out []string
	for _, d := range dirs {
		_ = fs.WalkDir(site, d, func(p string, e fs.DirEntry, err error) error {
			if err != nil || len(out) >= maxTemplates {
				return fs.SkipDir
			}
			if e.IsDir() {
				if n := e.Name(); p != d && (n == "node_modules" || strings.HasPrefix(n, ".")) {
					return fs.SkipDir
				}
				return nil
			}
			for _, x := range exts {
				if strings.HasSuffix(strings.ToLower(p), x) {
					out = append(out, p)
					break
				}
			}
			return nil
		})
	}
	return out
}

// findSocial is the first template with sharing tags, and the site's own
// templates (not a theme's) that close <head>.
func findSocial(site fs.FS, own []string, theirs []string) (tagged string, heads []string) {
	for _, p := range append(append([]string{}, own...), theirs...) {
		b, err := fs.ReadFile(site, p)
		if err != nil {
			continue
		}
		if tagged == "" && socialMarker.Match(b) {
			tagged = p
		}
	}
	for _, p := range own {
		if b, err := fs.ReadFile(site, p); err == nil && len(headClose.FindAllIndex(b, -1)) == 1 {
			heads = append(heads, p)
		}
	}
	return tagged, heads
}

// socialPart is the social tags' state from the templates found.
func socialPart(tagged string, heads []string, can bool, snippet string) Part {
	if tagged != "" {
		return Part{State: PartOwn, How: "sharing tags in " + tagged, Files: []string{tagged}}
	}
	p := Part{State: PartNone, How: "no sharing tags were found in the site's templates"}
	switch {
	case !can:
	case len(heads) == 1:
		p.Can, p.Files = true, heads
		p.How += "; the app can add them to " + heads[0]
	case len(heads) > 1:
		p.Notes = []string{
			"More than one of the site's templates closes <head> (" + strings.Join(
				heads,
				", ",
			) + "), so the app doesn't pick one. Add this before </head> in the base one: " + snippet,
		}
	default:
		p.Notes = []string{
			"The site's <head> comes from its theme. Copy the theme's head template into the site and add this before </head>: " + snippet,
		}
	}
	return p
}

// insertBeforeHead adds snippet on its own line before </head>, indented
// like that line.
func insertBeforeHead(b []byte, snippet string) ([]byte, error) {
	locs := headClose.FindAllIndex(b, -1)
	if len(locs) != 1 {
		return nil, fmt.Errorf("%w: expected one </head>", ErrInvalid)
	}
	at := locs[0][0]
	lineStart := strings.LastIndexByte(string(b[:at]), '\n') + 1
	indent := string(b[lineStart:at])
	eol := "\n"
	if strings.Contains(string(b), "\r\n") {
		eol = "\r\n"
	}
	if strings.TrimSpace(indent) != "" {
		// </head> shares its line with other markup: put the tags right before it.
		return []byte(string(b[:at]) + strings.ReplaceAll(snippet, "\n", "") + string(b[at:])), nil
	}
	var add strings.Builder
	for _, l := range strings.Split(snippet, "\n") {
		add.WriteString(indent + "  " + l + eol)
	}
	return []byte(string(b[:lineStart]) + add.String() + string(b[lineStart:])), nil
}

func robotsText(siteURL, sitemap string) string {
	t := "User-agent: *\nAllow: /\n"
	if siteURL != "" && sitemap != "" {
		t += "\nSitemap: " + strings.TrimSuffix(siteURL, "/") + sitemap + "\n"
	}
	return t
}

// ---- Hugo ----

func hugoSEO(site fs.FS, st *SEOStatus) error {
	name := firstFile(site, hugoConfigs...)
	if name == "" {
		return nil
	}
	c, err := readConfig(site, name)
	if err != nil {
		return err
	}
	_, b, _ := lookup(c.fields, "baseURL")
	st.SiteURL = str(b)
	editable := c.readOnly == ""
	_, dk, _ := lookup(c.fields, "disableKinds")
	st.Sitemap = Part{
		State: PartOn,
		How:   "Hugo's built-in sitemap",
		Path:  "/sitemap.xml",
		Files: []string{name},
		Can:   editable,
	}
	if hasFold(list(dk), "sitemap") {
		st.Sitemap.State = PartOff
	}
	if t := firstFile(site, "layouts/sitemap.xml", "layouts/_default/sitemap.xml"); t != "" {
		st.Sitemap.How, st.Sitemap.Files = "Hugo's sitemap, with the site's template "+t, []string{
			name,
			t,
		}
	}
	_, rb, _ := lookup(c.fields, "enableRobotsTXT")
	switch on, _ := rb.(bool); {
	case exists(site, "static/robots.txt"):
		st.Robots = Part{
			State: PartOwn,
			How:   "static/robots.txt",
			Path:  "/robots.txt",
			Files: []string{"static/robots.txt"},
		}
	case on:
		st.Robots = Part{
			State: PartOn,
			How:   "made by Hugo (enableRobotsTXT)",
			Path:  "/robots.txt",
			Files: []string{name},
		}
	default:
		st.Robots = Part{
			State: PartNone,
			How:   "Hugo can make one (enableRobotsTXT)",
			Path:  "/robots.txt",
			Files: []string{name},
			Can:   editable,
		}
	}
	_, th, _ := lookup(c.fields, "theme")
	var theirs []string
	for _, t := range list(th) {
		theirs = append(theirs, templates(site, []string{".html"}, "themes/"+t+"/layouts")...)
	}
	tagged, heads := findSocial(site, templates(site, []string{".html"}, "layouts"), theirs)
	st.Social = socialPart(tagged, heads, true, hugoSocial)
	if st.Social.State == PartOwn {
		st.Social.How = "Hugo's sharing tags, in " + tagged
	}
	if c.readOnly != "" {
		st.Sitemap.Notes = append(st.Sitemap.Notes, c.readOnly)
	}
	return nil
}

// ---- Zola ----

func zolaSEO(site fs.FS, st *SEOStatus) error {
	if c, err := readConfig(site, "config.toml"); err == nil {
		_, b, _ := lookup(c.fields, "base_url")
		st.SiteURL = str(b)
	}
	st.Sitemap = Part{State: PartOn, How: "Zola always builds a sitemap", Path: "/sitemap.xml"}
	st.Robots = Part{State: PartOn, How: "Zola always builds robots.txt", Path: "/robots.txt"}
	if t := firstFile(site, "templates/robots.txt"); t != "" {
		st.Robots.State, st.Robots.How, st.Robots.Files = PartOwn, "Zola, with the site's template "+t, []string{
			t,
		}
	}
	tagged, _ := findSocial(
		site,
		templates(site, []string{".html"}, "templates"),
		templates(site, []string{".html"}, "themes"),
	)
	st.Social = socialPart(tagged, nil, false, "")
	if tagged == "" {
		st.Social.Notes = []string{
			"Zola has no built-in sharing tags: add <meta property=\"og:title\"> and friends to the site's base template.",
		}
	}
	return nil
}

// ---- Jekyll ----

func jekyllSEO(site fs.FS, st *SEOStatus) error {
	name := firstFile(site, "_config.yml", "_config.yaml")
	if name == "" {
		return nil
	}
	c, err := readConfig(site, name)
	if err != nil {
		return err
	}
	_, u, _ := lookup(c.fields, "url")
	_, bu, _ := lookup(c.fields, "baseurl")
	st.SiteURL = strings.TrimSuffix(str(u), "/") + strings.TrimSuffix(str(bu), "/")
	if str(u) == "" {
		st.SiteURL = ""
	}
	editable := c.readOnly == ""
	_, plugins, _ := lookup(c.fields, jekyllPluginsKey(c))
	gemB, _ := fs.ReadFile(site, "Gemfile")
	gem := string(gemB)
	on := func(p string) bool { return hasFold(list(plugins), p) || gemInGroup(gem, p) }
	files := []string{name}
	if gemB != nil {
		files = append(files, "Gemfile")
	}
	st.Sitemap = Part{
		State: PartOff,
		How:   "the jekyll-sitemap plugin",
		Path:  "/sitemap.xml",
		Files: files,
		Can:   editable,
	}
	if on("jekyll-sitemap") {
		st.Sitemap.State = PartOn
	} else if own := firstFile(site, "sitemap.xml"); own != "" {
		st.Sitemap = Part{State: PartOwn, How: own, Path: "/sitemap.xml", Files: []string{own}}
	}
	if gemB != nil && exists(site, "Gemfile.lock") {
		st.Sitemap.Notes = []string{
			"Turning plugins on or off changes the Gemfile: run bundle install and commit Gemfile.lock.",
		}
	}
	if exists(site, "robots.txt") {
		st.Robots = Part{
			State: PartOwn,
			How:   "robots.txt",
			Path:  "/robots.txt",
			Files: []string{"robots.txt"},
		}
	} else {
		st.Robots = Part{State: PartNone, How: "the app can add a robots.txt", Path: "/robots.txt", Files: []string{"robots.txt"}, Can: true}
	}
	_, theme, _ := lookup(c.fields, "theme")
	own := templates(site, []string{".html"}, "_layouts", "_includes")
	tagged, heads := findSocial(site, own, nil)
	minima := strings.EqualFold(str(theme), "minima") && tagged == "" && len(heads) == 0
	switch {
	case on("jekyll-seo-tag") && (tagged != "" || minima):
		where := tagged
		if minima {
			where = "the minima theme"
		}
		st.Social = Part{State: PartOn, How: "the jekyll-seo-tag plugin, in " + where, Files: files}
	case tagged != "":
		st.Social = Part{State: PartOwn, How: "sharing tags in " + tagged, Files: []string{tagged}}
		if strings.Contains(mustRead(site, tagged), "seo") && !on("jekyll-seo-tag") {
			st.Social.Notes = []string{
				tagged + " uses {% seo %}, but the jekyll-seo-tag plugin isn't turned on.",
			}
		}
	case minima:
		st.Social = Part{
			State: PartNone,
			How:   "the jekyll-seo-tag plugin (the minima theme already places it)",
			Files: files,
			Can:   editable,
		}
	default:
		st.Social = socialPart("", heads, editable, jekyllSocial)
		st.Social.How = "the jekyll-seo-tag plugin; " + st.Social.How
		if st.Social.Can {
			st.Social.Files = append(append([]string{}, files...), heads...)
		}
	}
	return nil
}

func mustRead(site fs.FS, p string) string {
	b, _ := fs.ReadFile(site, p)
	return string(b)
}

// ---- Astro ----

func astroSEO(site fs.FS, st *SEOStatus) {
	var cfg string
	for _, n := range []string{"astro.config.mjs", "astro.config.js", "astro.config.ts", "astro.config.mts"} {
		if b, err := fs.ReadFile(site, n); err == nil {
			cfg = string(b)
			if m := astroSite.FindStringSubmatch(cfg); m != nil {
				st.SiteURL = m[1]
			}
			break
		}
	}
	pkg := mustRead(site, "package.json")
	st.Sitemap = Part{
		State: PartNone,
		How:   "Astro's sitemap integration: run npx astro add sitemap (it needs the site address set as site in astro.config)",
		Path:  "/sitemap-index.xml",
	}
	if strings.Contains(pkg, "@astrojs/sitemap") || strings.Contains(cfg, "@astrojs/sitemap") {
		st.Sitemap = Part{
			State: PartOwn,
			How:   "Astro's sitemap integration",
			Path:  "/sitemap-index.xml",
			Files: []string{"package.json"},
		}
	} else if own := firstFile(site, "src/pages/sitemap.xml.js", "src/pages/sitemap.xml.ts", "public/sitemap.xml"); own != "" {
		st.Sitemap = Part{State: PartOwn, How: own, Path: "/sitemap.xml", Files: []string{own}}
	}
	if own := firstFile(site, "public/robots.txt", "src/pages/robots.txt.js", "src/pages/robots.txt.ts"); own != "" {
		st.Robots = Part{State: PartOwn, How: own, Path: "/robots.txt", Files: []string{own}}
	} else {
		st.Robots = Part{State: PartNone, How: "the app can add public/robots.txt", Path: "/robots.txt", Files: []string{"public/robots.txt"}, Can: true}
	}
	tagged, _ := findSocial(
		site,
		templates(site, []string{".astro"}, "src/layouts", "src/components", "src/pages"),
		nil,
	)
	st.Social = socialPart(tagged, nil, false, "")
	if tagged == "" {
		st.Social.Notes = []string{
			"Add <meta property=\"og:title\"> and friends to the layout that writes <head>, from the page's title, description and image.",
		}
	}
}

// ---- Eleventy ----

func eleventySitemapFile(site fs.FS) string {
	a := appFeedFor(site, "eleventy")
	return path.Join(path.Dir(a.file), "sitemap.11ty.cjs")
}

func eleventySEO(site fs.FS, st *SEOStatus) {
	file := eleventySitemapFile(site)
	dir := path.Dir(file)
	st.Sitemap = Part{
		State: PartNone,
		How:   "Eleventy has no built-in sitemap; the app can add " + file + ", with no new dependencies",
		Path:  "/sitemap.xml",
		Files: []string{file},
		Can:   true,
	}
	if b, err := fs.ReadFile(site, file); err == nil {
		if s, ok := (appFeed{template: eleventySitemap}).parse(b); ok {
			st.Sitemap.State, st.Sitemap.How, st.SiteURL = PartApp, "a sitemap file the app wrote ("+file+")", s.SiteURL
		} else {
			st.Sitemap = Part{State: PartOwn, How: file + ", edited by hand", Path: "/sitemap.xml", Files: []string{file}}
		}
	} else {
		for _, n := range templates(site, []string{".njk", ".liquid", ".11ty.js", ".11ty.cjs", ".11ty.mjs", ".md", ".html"}, dir) {
			if strings.Contains(path.Base(n), "sitemap") {
				st.Sitemap = Part{State: PartOwn, How: n, Path: "/sitemap.xml", Files: []string{n}}
				break
			}
		}
	}
	if st.SiteURL == "" {
		if f, err := Detect(site, nil); err == nil {
			st.SiteURL = f.Settings.SiteURL
		}
	}
	robots := path.Join(dir, "robots.txt")
	if own := firstFile(site, robots, path.Join(dir, "robots.njk"), path.Join(dir, "robots.txt.njk"), path.Join(dir, "robots.11ty.cjs")); own != "" {
		st.Robots = Part{State: PartOwn, How: own, Path: "/robots.txt", Files: []string{own}}
	} else {
		st.Robots = Part{State: PartNone, How: "the app can add " + path.Join(dir, "robots.11ty.cjs"), Path: "/robots.txt", Files: []string{path.Join(dir, "robots.11ty.cjs")}, Can: true}
	}
	tagged, _ := findSocial(
		site,
		templates(
			site,
			[]string{".njk", ".liquid", ".html", ".11ty.js", ".11ty.cjs"},
			path.Join(dir, "_includes"),
			path.Join(dir, "_layouts"),
		),
		nil,
	)
	st.Social = socialPart(tagged, nil, false, "")
	if tagged == "" {
		st.Social.Notes = []string{
			"Add <meta property=\"og:title\"> and friends to the layout that writes <head>, from the page's title, description and image.",
		}
	}
}

// ApplySEO returns the files to commit for the change. Parts the change
// doesn't name are left as they are.
func ApplySEO(site fs.FS, cs []schema.Collection, want SEOChange) (map[string][]byte, error) {
	st, err := DetectSEO(site, cs)
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	siteURL := want.SiteURL
	if siteURL == "" {
		siteURL = st.SiteURL
	}
	if want.Sitemap != nil {
		on := st.Sitemap.State == PartOn || st.Sitemap.State == PartApp
		if *want.Sitemap != on {
			if !st.Sitemap.Can {
				return nil, fmt.Errorf(
					"%w: the app can't change this site's sitemap: %s",
					ErrInvalid,
					st.Sitemap.How,
				)
			}
			if err := applySitemap(site, st, *want.Sitemap, siteURL, out); err != nil {
				return nil, err
			}
		}
	}
	if want.Robots && st.Robots.State == PartNone {
		if !st.Robots.Can {
			return nil, fmt.Errorf("%w: the app can't add a robots.txt here", ErrInvalid)
		}
		if err := applyRobots(site, st, siteURL, out); err != nil {
			return nil, err
		}
	}
	if want.Social && st.Social.State != PartOn && st.Social.State != PartOwn {
		if !st.Social.Can {
			return nil, fmt.Errorf(
				"%w: the app can't set up sharing tags here: %s",
				ErrInvalid,
				strings.Join(st.Social.Notes, " "),
			)
		}
		if err := applySocial(site, st, out); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func applySitemap(site fs.FS, st SEOStatus, on bool, siteURL string, out map[string][]byte) error {
	switch st.Generator {
	case "hugo":
		c, err := readConfig(site, st.Sitemap.Files[0])
		if err != nil {
			return err
		}
		k, v, had := lookup(c.fields, "disableKinds")
		if !had {
			k = "disableKinds"
		}
		var kinds []string
		for _, x := range list(v) {
			if !strings.EqualFold(x, "sitemap") {
				kinds = append(kinds, x)
			}
		}
		if !on {
			kinds = append(kinds, "sitemap")
		}
		if len(kinds) == 0 {
			err = c.del(k)
		} else {
			err = c.set(k, anyList(kinds))
		}
		if err != nil {
			return err
		}
		return merge(site, c, out)
	case "jekyll":
		return jekyllPlugin(site, "jekyll-sitemap", on, out)
	case "eleventy":
		file := st.Sitemap.Files[0]
		if !on {
			out[file] = nil
			return nil
		}
		if err := checkSiteURL(siteURL); err != nil || siteURL == "" {
			return fmt.Errorf(
				"%w: a sitemap needs the site's full URL, like https://example.com/",
				ErrInvalid,
			)
		}
		b, err := renderWith(eleventySitemap, Settings{SiteURL: siteURL, Collections: []Source{}})
		if err != nil {
			return err
		}
		out[file] = b
		return nil
	}
	return fmt.Errorf("%w: no sitemap setup for %s", ErrInvalid, st.Generator)
}

func applyRobots(site fs.FS, st SEOStatus, siteURL string, out map[string][]byte) error {
	sitemap := ""
	if st.Sitemap.State == PartOn || st.Sitemap.State == PartApp || st.Sitemap.State == PartOwn ||
		out[st.Sitemap.Files0()] != nil {
		sitemap = st.Sitemap.Path
	}
	switch st.Generator {
	case "hugo":
		c, err := readConfig(site, st.Robots.Files[0])
		if err != nil {
			return err
		}
		if prev, ok := out[c.path]; ok {
			// The sitemap change already edited this config: continue from it.
			if c, err = configFrom(c.path, prev); err != nil {
				return err
			}
		}
		if err := c.set("enableRobotsTXT", true); err != nil {
			return err
		}
		return merge(site, c, out)
	case "jekyll", "astro":
		out[st.Robots.Files[0]] = []byte(robotsText(siteURL, sitemap))
		return nil
	case "eleventy":
		text := robotsText(siteURL, sitemap)
		out[st.Robots.Files[0]] = []byte(
			"// robots.txt written by the app (Settings > SEO).\nmodule.exports = class Robots {\n  data() {\n    return { permalink: \"/robots.txt\", eleventyExcludeFromCollections: true };\n  }\n\n  render() {\n    return " + jsString(
				text,
			) + ";\n  }\n};\n",
		)
		return nil
	}
	return fmt.Errorf("%w: no robots.txt setup for %s", ErrInvalid, st.Generator)
}

func applySocial(site fs.FS, st SEOStatus, out map[string][]byte) error {
	switch st.Generator {
	case "hugo":
		head := st.Social.Files[0]
		b, err := fs.ReadFile(site, head)
		if err != nil {
			return err
		}
		nb, err := insertBeforeHead(b, hugoSocial)
		if err != nil {
			return err
		}
		out[head] = nb
		return nil
	case "jekyll":
		if err := jekyllPlugin(site, "jekyll-seo-tag", true, out); err != nil {
			return err
		}
		for _, f := range st.Social.Files {
			if !strings.HasPrefix(f, "_layouts/") && !strings.HasPrefix(f, "_includes/") {
				continue
			}
			b, err := fs.ReadFile(site, f)
			if err != nil {
				return err
			}
			nb, err := insertBeforeHead(b, jekyllSocial)
			if err != nil {
				return err
			}
			out[f] = nb
		}
		return nil
	}
	return fmt.Errorf("%w: no sharing tags setup for %s", ErrInvalid, st.Generator)
}

// jekyllPlugin turns a plugin on or off in _config.yml and the Gemfile,
// continuing from edits already in out.
func jekyllPlugin(site fs.FS, plugin string, on bool, out map[string][]byte) error {
	name := firstFile(site, "_config.yml", "_config.yaml")
	c, err := readConfig(site, name)
	if err != nil {
		return err
	}
	if prev, ok := out[name]; ok {
		if c, err = configFrom(name, prev); err != nil {
			return err
		}
	}
	k := jekyllPluginsKey(c)
	_, v, _ := lookup(c.fields, k)
	var ps []string
	for _, p := range list(v) {
		if !strings.EqualFold(p, plugin) {
			ps = append(ps, p)
		}
	}
	if on {
		ps = append(ps, plugin)
	}
	if len(ps) == 0 {
		err = c.del(k)
	} else {
		err = c.set(k, anyList(ps))
	}
	if err != nil {
		return err
	}
	if err := merge(site, c, out); err != nil {
		return err
	}
	gem, err := fs.ReadFile(site, "Gemfile")
	if prev, ok := out["Gemfile"]; ok {
		gem, err = prev, nil
	}
	if err != nil {
		return nil // no Gemfile: GitHub Pages or a plain install
	}
	switch g := string(gem); {
	case on && !gemRe(plugin).MatchString(g) && !strings.Contains(g, plugin) && !strings.Contains(g, "github-pages"):
		out["Gemfile"] = []byte(addGem(g, plugin))
	case !on && gemInGroup(g, plugin):
		out["Gemfile"] = []byte(removeGem(g, plugin))
	}
	return nil
}

// configFrom opens a config from bytes already edited in this change.
func configFrom(name string, b []byte) (*config, error) {
	return readConfig(fstest.MapFS{name: {Data: b}}, name)
}

// merge adds c to out when it changed.
func merge(site fs.FS, c *config, out map[string][]byte) error {
	m, err := changed(site, c)
	if err != nil {
		return err
	}
	for k, v := range m {
		out[k] = v
	}
	return nil
}

func (p Part) Files0() string {
	if len(p.Files) == 0 {
		return ""
	}
	return p.Files[0]
}

func jsString(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`)
	return `"` + r.Replace(s) + `"`
}
