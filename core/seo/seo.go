// Package seo reports and sets up a site's sharing tags, its Astro sitemap and the collection fields the tags read
// (ADR 0089). It works on the publish branch's files; the caller fetches what it reads (the ensure function).
package seo

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"path"
	"regexp"
	"strings"

	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

// Sharing states.
const (
	On           = "on"           // the site already has the tags, written by it or by a theme
	Off          = "off"          // none yet
	Reported     = "reported"     // a generator the app does not write tags for: guidance only
	NotSupported = "notSupported" // a generator with no tags of its own
)

// Hugo's built-in tag templates, and the head close the lines go before.
const (
	hugoOpenGraph = `{{ template "_internal/opengraph.html" . }}`
	hugoTwitter   = `{{ template "_internal/twitter_cards.html" . }}`
	headClose     = "</head>"
	hugoMarker    = "_internal/opengraph"
)

// Sharing is what the site has for sharing tags.
type Sharing struct {
	State    string
	File     string   // the site's file with the tags, or the head template the lines go in
	Writable bool     // the app can add the lines to File
	Lines    []string // the lines to add, for Hugo
	Message  string
}

// Sitemap is the Astro sitemap, which the app reports and does not write.
type Sitemap struct {
	Supported bool
	On        bool
	Message   string
}

// Collection is a collection and the SEO fields it lacks.
type Collection struct {
	Name    string
	Missing []string
}

// Report is what the Settings screen shows.
type Report struct {
	Generator   string
	Sharing     Sharing
	Sitemap     Sitemap
	Collections []Collection
	// Editable is true when the schema comes from omasiv.yml, so the collection fields can be added.
	Editable bool
}

// Read reports the site's SEO setup. ensure makes files readable before they are read.
func Read(site fs.FS, ensure func(...string) error, sch schema.Schema, gen string) (Report, error) {
	r := Report{Generator: gen, Editable: sch.Source == schema.SourceOmasiv}
	var err error
	switch gen {
	case "hugo":
		r.Sharing, err = hugoSharing(site, ensure)
	case "astro":
		r.Sharing, err = astroSharing(site, ensure)
	case "jekyll", "zola", "eleventy":
		r.Sharing = reportedSharing(gen)
	default:
		r.Sharing = Sharing{State: NotSupported}
	}
	if err != nil {
		return Report{}, err
	}
	if gen == "astro" {
		if r.Sitemap, err = astroSitemap(site, ensure); err != nil {
			return Report{}, err
		}
	}
	for _, c := range sch.Collections {
		missing := Missing(c, gen)
		if r.ownTags() {
			missing = nil
		}
		r.Collections = append(r.Collections, Collection{Name: c.Name, Missing: missing})
	}
	return r, nil
}

func reportedSharing(gen string) Sharing {
	msg := map[string]string{
		"jekyll":   "Add the jekyll-seo-tag plugin and {% seo %} before </head> in your layout, or write the tags yourself.",
		"zola":     "Add the title, description and image tags to the <head> of your base template.",
		"eleventy": "Add the title, description and image tags to the <head> of your base layout.",
		"astro":    "Add the title, description and image tags to the <head> of your layout, from its props.",
	}[gen]
	return Sharing{State: Reported, Message: msg}
}

// hugoSharing finds the tags. A site template or a theme with the built-in tags means On. Otherwise, when exactly one of
// the site's own layouts closes <head>, the app can add the lines there.
func hugoSharing(site fs.FS, ensure func(...string) error) (Sharing, error) {
	files, err := htmlFiles(site, "layouts", "themes")
	if err != nil {
		return Sharing{}, err
	}
	if len(files) > 0 {
		if err := ensure(files...); err != nil {
			return Sharing{}, err
		}
	}
	var heads []string
	for _, f := range files {
		b, err := fs.ReadFile(site, f)
		if err != nil {
			return Sharing{}, err
		}
		if bytes.Contains(b, []byte(hugoMarker)) {
			return Sharing{State: On, File: f, Message: "The site's templates already include the tags."}, nil
		}
		if strings.HasPrefix(f, "layouts/") && bytes.Contains(b, []byte(headClose)) {
			heads = append(heads, f)
		}
	}
	s := Sharing{State: Off, Lines: []string{hugoOpenGraph, hugoTwitter}}
	if len(heads) == 1 {
		s.Writable, s.File = true, heads[0]
		s.Message = "Adds the tags to " + heads[0] + "."
		return s, nil
	}
	s.Message = "Add these two lines before </head> in your head template."
	return s, nil
}

// htmlFiles lists the .html files under the roots that exist.
func htmlFiles(site fs.FS, roots ...string) ([]string, error) {
	var out []string
	for _, root := range roots {
		err := fs.WalkDir(site, root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && strings.HasSuffix(p, ".html") {
				out = append(out, p)
			}
			return nil
		})
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// InsertHugo adds Hugo's two tag lines before the one </head> in src, on their own lines with the </head> line's indent.
// It reads the result back: removing the inserted lines must give src again, and the lines must be there once.
func InsertHugo(src []byte) ([]byte, error) {
	n := bytes.Count(src, []byte(headClose))
	if n != 1 {
		return nil, errors.New("seo: a head template needs exactly one </head>")
	}
	at := bytes.Index(src, []byte(headClose))
	start := bytes.LastIndexByte(src[:at], '\n') + 1
	indent := string(src[start:at])
	if strings.TrimLeft(indent, " \t") != "" {
		indent = "" // </head> is not the first thing on its line: insert before the line
	}
	var ins strings.Builder
	for _, l := range []string{hugoOpenGraph, hugoTwitter} {
		ins.WriteString(indent + l + "\n")
	}
	out := append(append(append([]byte(nil), src[:start]...), ins.String()...), src[start:]...)
	if !bytes.Equal(bytes.Replace(out, []byte(ins.String()), nil, 1), src) ||
		bytes.Count(out, []byte(hugoOpenGraph)) != 1 || bytes.Count(out, []byte(hugoTwitter)) != 1 {
		return nil, errors.New("seo: the head template did not read back as expected")
	}
	return out, nil
}

// Astro sitemap: the integration is in package.json and called from the config.
var astroConfigs = []string{"astro.config.mjs", "astro.config.ts", "astro.config.js", "astro.config.cjs", "astro.config.mts"}

func astroSitemap(site fs.FS, ensure func(...string) error) (Sitemap, error) {
	present := existing(site, append([]string{"package.json"}, astroConfigs...)...)
	if len(present) > 0 {
		if err := ensure(present...); err != nil {
			return Sitemap{}, err
		}
	}
	inPkg := false
	if b, err := fs.ReadFile(site, "package.json"); err == nil {
		var pkg struct {
			Dependencies    map[string]string `json:"dependencies"`
			DevDependencies map[string]string `json:"devDependencies"`
		}
		if err := json.Unmarshal(b, &pkg); err != nil {
			return Sitemap{Supported: true, Message: "package.json could not be read."}, nil
		}
		_, a := pkg.Dependencies["@astrojs/sitemap"]
		_, b := pkg.DevDependencies["@astrojs/sitemap"]
		inPkg = a || b
	}
	inConfig := false
	for _, c := range existing(site, astroConfigs...) {
		b, err := fs.ReadFile(site, c)
		if err != nil {
			return Sitemap{}, err
		}
		if bytes.Contains(b, []byte("@astrojs/sitemap")) && bytes.Contains(b, []byte("sitemap(")) {
			inConfig = true
		}
	}
	s := Sitemap{Supported: true, On: inPkg && inConfig}
	if s.On {
		return s, nil
	}
	// A sitemap the site makes itself, as a page: src/pages/sitemap.xml.ts, sitemap-index.xml.js.
	if own := ownSitemap(site); own != "" {
		s.On, s.Message = true, "The site makes its own sitemap, in "+own+"."
		return s, nil
	}
	if !s.On {
		s.Message = "Run npx astro add sitemap to add the sitemap."
	}
	return s, nil
}

// existing returns the names among paths that the site has.
func existing(site fs.FS, paths ...string) []string {
	var out []string
	for _, p := range paths {
		if _, err := fs.Stat(site, p); err == nil {
			out = append(out, p)
		}
	}
	return out
}

// needed is the fields the sharing tags read, per generator (ADR 0089).
func needed(gen string) []schema.Field {
	desc := schema.Field{Name: "description", Label: "Description", Type: schema.Text}
	switch gen {
	case "hugo":
		return []schema.Field{desc, {Name: "images", Label: "Images", Type: schema.List, Of: schema.Image}}
	case "zola":
		return []schema.Field{desc}
	case "jekyll", "astro", "eleventy":
		return []schema.Field{desc, {Name: "image", Label: "Image", Type: schema.Image}}
	}
	return nil
}

// Missing lists the fields of c that the generator's tags read and c lacks.
func Missing(c schema.Collection, gen string) []string {
	have := map[string]bool{}
	for _, f := range c.Fields {
		have[f.Name] = true
	}
	var out []string
	for _, f := range needed(gen) {
		if !have[f.Name] {
			out = append(out, f.Name)
		}
	}
	return out
}

// Add returns c with the fields it lacks added at the end. The input is not changed.
func Add(c schema.Collection, gen string) schema.Collection {
	miss := map[string]bool{}
	for _, n := range Missing(c, gen) {
		miss[n] = true
	}
	c.Fields = append([]schema.Field(nil), c.Fields...)
	for _, f := range needed(gen) {
		if miss[f.Name] {
			c.Fields = append(c.Fields, f)
		}
	}
	return c
}

// Plan returns the changes that set up sharing: the collection fields in omasiv.yml (omasiv.yml sites only) and the Hugo
// head lines. An empty result means nothing is left to do. The caller saves them as one draft.
func Plan(site fs.FS, ensure func(...string) error, sch schema.Schema, gen string) ([]repo.Change, error) {
	rep, err := Read(site, ensure, sch, gen)
	if err != nil {
		return nil, err
	}
	var changes []repo.Change
	if rep.Editable && !rep.ownTags() {
		var cs []schema.Collection
		changed := false
		for _, c := range sch.Collections {
			n := Add(c, gen)
			if len(n.Fields) != len(c.Fields) {
				changed = true
			}
			cs = append(cs, n)
		}
		if changed {
			if err := ensure("omasiv.yml"); err != nil {
				return nil, err
			}
			existingCfg, err := fs.ReadFile(site, "omasiv.yml")
			if err != nil {
				return nil, err
			}
			out, err := schema.WriteOmasiv(existingCfg, cs, sch.Media)
			if err != nil {
				return nil, err
			}
			changes = append(changes, repo.Change{Path: "omasiv.yml", Content: out})
		}
	}
	if rep.Sharing.State == Off && rep.Sharing.Writable {
		if err := ensure(rep.Sharing.File); err != nil {
			return nil, err
		}
		src, err := fs.ReadFile(site, rep.Sharing.File)
		if err != nil {
			return nil, err
		}
		out, err := InsertHugo(src)
		if err != nil {
			return nil, err
		}
		changes = append(changes, repo.Change{Path: rep.Sharing.File, Content: out})
	}
	return changes, nil
}

// ownSitemap is an Astro page that serves a sitemap: under src/pages, at most two folders down, a file named
// sitemap*.xml with a code or .astro extension, or an index file in a folder named so. "" when there is none.
func ownSitemap(site fs.FS) string {
	found := ""
	err := fs.WalkDir(site, "src/pages", func(p string, d fs.DirEntry, err error) error {
		if err != nil || found != "" {
			return fs.SkipAll
		}
		if d.IsDir() {
			if p != "src/pages" && (strings.HasPrefix(d.Name(), ".") || strings.Count(p, "/") > 3) {
				return fs.SkipDir
			}
			return nil
		}
		name := d.Name()
		if strings.HasPrefix(name, "index.") {
			name = path.Base(path.Dir(p)) + path.Ext(name)
		}
		if ownSitemapName.MatchString(name) {
			found = p
		}
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return ""
	}
	return found
}

var ownSitemapName = regexp.MustCompile(`^sitemap[\w-]*\.xml\.(js|ts|mjs|mts|astro)$`)

// astroSharing finds the tags in the site's own components and layouts: a file under src with an og:title meta tag
// means the site writes them itself. Otherwise the tags are added by hand.
func astroSharing(site fs.FS, ensure func(...string) error) (Sharing, error) {
	var files []string
	err := fs.WalkDir(site, "src", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != "src" && (strings.HasPrefix(d.Name(), ".") || d.Name() == "content") {
				return fs.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(p, ".astro") {
			files = append(files, p)
		}
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Sharing{}, err
	}
	if len(files) > 0 {
		if err := ensure(files...); err != nil {
			return Sharing{}, err
		}
	}
	for _, f := range files {
		b, err := fs.ReadFile(site, f)
		if err != nil {
			return Sharing{}, err
		}
		if ogTitle.Match(b) {
			return Sharing{State: On, File: f, Message: "The site's own " + f + " writes the tags."}, nil
		}
	}
	return reportedSharing("astro"), nil
}

var ogTitle = regexp.MustCompile(`property=["']og:title["']`)

// ownTags is true when the site's own code writes the sharing tags (an Astro component with them): which fields they
// read is the site's choice, so none are reported missing and none are added (ADR 0198).
func (r Report) ownTags() bool { return r.Generator == "astro" && r.Sharing.State == On }
