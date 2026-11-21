package feed

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"

	"github.com/webxsid/pressroom/core/schema"
)

var (
	//go:embed templates/astro.js
	astroTemplate string
	//go:embed templates/eleventy.cjs
	eleventyTemplate string
	//go:embed templates/astro.v1.js
	astroV1 string
	//go:embed templates/eleventy.v1.cjs
	eleventyV1 string
)

const settingsLine = "const settings = {};"

// appFeed is where an app-written feed lives for one generator.
type appFeed struct {
	file, feedPath, template string
	// older are templates earlier versions of the app wrote: a file that
	// matches one is still the app's, and the next save updates it.
	older []string
	notes []string
}

var (
	eleventyInput = regexp.MustCompile(
		`(?:\binput\s*:\s*["']([^"']+)["']|setInputDirectory\(\s*["']([^"']+)["'])`,
	)
	eleventyInputFlag = regexp.MustCompile(`--input[= ]["']?([^"'\s]+)`)
	eleventyPrefix    = regexp.MustCompile(`\bpathPrefix\s*:\s*["']([^"']+)["']`)
)

func appFeedFor(site fs.FS, gen string) appFeed {
	if gen == "astro" {
		return appFeed{
			file:     "src/pages/rss.xml.js",
			feedPath: "/rss.xml",
			template: astroTemplate,
			older:    []string{astroV1},
		}
	}
	a := appFeed{feedPath: "/feed.xml", template: eleventyTemplate, older: []string{eleventyV1}}
	input, found := "", false
	if n := eleventyConfig(site); n != "" {
		if b, err := fs.ReadFile(site, n); err == nil {
			if m := eleventyInput.FindSubmatch(b); m != nil {
				input, found = string(m[1])+string(m[2]), true
			}
			if m := eleventyPrefix.FindSubmatch(b); m != nil &&
				strings.Trim(string(m[1]), "/") != "" {
				a.notes = append(
					a.notes,
					"The site is built with pathPrefix "+string(
						m[1],
					)+": include it at the end of the site address, like https://example.com"+"/"+strings.Trim(
						string(m[1]),
						"/",
					)+"/.",
				)
			}
		}
	}
	if !found {
		if b, err := fs.ReadFile(site, "package.json"); err == nil {
			if m := eleventyInputFlag.FindSubmatch(b); m != nil {
				input, found = string(m[1]), true
			}
		}
	}
	if !found {
		input = "."
		a.notes = append(
			a.notes,
			"The app couldn't find Eleventy's input folder, so it assumes the site's root. If the site reads another folder, the feed file won't be built.",
		)
	}
	a.file = path.Join(path.Clean(strings.TrimPrefix(input, "./")), "feed.11ty.cjs")
	return a
}

// render writes the feed file for s. Only the settings line changes between sites.
func (a appFeed) render(s Settings) ([]byte, error) {
	return renderWith(a.template, s)
}

func renderWith(template string, s Settings) ([]byte, error) {
	s.Enabled = false // not part of the file
	j, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	if !strings.Contains(template, settingsLine) {
		return nil, fmt.Errorf("feed: template has no settings line")
	}
	return []byte(
		strings.Replace(template, settingsLine, "const settings = "+string(j)+";", 1),
	), nil
}

// parse reads the settings back from a file the app wrote; ok is false if
// the file isn't exactly what the app would write from them.
func (a appFeed) parse(b []byte) (Settings, bool) {
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimRight(l, "\r")
		if !strings.HasPrefix(l, "const settings = ") || !strings.HasSuffix(l, ";") {
			continue
		}
		var s Settings
		if json.Unmarshal(
			[]byte(strings.TrimSuffix(strings.TrimPrefix(l, "const settings = "), ";")),
			&s,
		) != nil {
			return Settings{}, false
		}
		ours := false
		for _, t := range append([]string{a.template}, a.older...) {
			if again, err := renderWith(t, s); err == nil && bytes.Equal(again, b) {
				ours = true
				break
			}
		}
		if !ours {
			return Settings{}, false
		}
		s.Enabled = true
		if s.Collections == nil {
			s.Collections = []Source{}
		}
		return s, true
	}
	return Settings{}, false
}

var (
	feedName = regexp.MustCompile(
		`^(rss|feed|atom)(\.xml)?\.(js|ts|mjs|mts|cjs|njk|liquid|11ty\.js|11ty\.cjs|11ty\.mjs)$`,
	)
	// A template named like a feed is one only if it writes an .xml file.
	xmlPermalink = regexp.MustCompile(`(?m)^permalink\s*:\s*["']?[^"'\n]*\.xml`)
)

// ownFeed finds a feed the site made its own way.
func ownFeed(site fs.FS, gen string, a appFeed) string {
	if gen == "eleventy" {
		if b, err := fs.ReadFile(site, "package.json"); err == nil &&
			bytes.Contains(b, []byte("@11ty/eleventy-plugin-rss")) {
			return "package.json (the Eleventy RSS plugin)"
		}
	}
	dir := path.Dir(a.file)
	found := ""
	_ = fs.WalkDir(site, dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || found != "" {
			return fs.SkipDir
		}
		if d.IsDir() {
			if b := d.Name(); p != dir &&
				(strings.HasPrefix(b, ".") || b == "node_modules" || b == "_site" || b == "dist" || strings.Count(p, "/")-strings.Count(dir, "/") > 2) {
				return fs.SkipDir
			}
			return nil
		}
		if p != a.file && feedName.MatchString(d.Name()) {
			if ext := path.Ext(p); ext == ".njk" || ext == ".liquid" {
				if b, err := fs.ReadFile(site, p); err != nil || !xmlPermalink.Match(b) {
					return nil
				}
			}
			found = p
		}
		return nil
	})
	return found
}

var astroBase = regexp.MustCompile(`\bbase\s*:\s*["']([^"']+)["']`)

var astroSite = regexp.MustCompile(`\bsite\s*:\s*["'](https?://[^"']+)["']`)

func appStatus(site fs.FS, gen string, cs []schema.Collection) (Status, error) {
	a := appFeedFor(site, gen)
	label := map[string]string{"astro": "Astro", "eleventy": "Eleventy"}[gen]
	st := Status{Generator: gen, FeedPath: a.feedPath, Files: []string{a.file}}
	if b, err := fs.ReadFile(site, a.file); err == nil {
		if s, ok := a.parse(b); ok {
			st.Kind, st.How, st.Settings = KindApp, "a feed file the app wrote for "+label+" ("+a.file+")", s
			st.Can = Can{
				Enabled:     true,
				Title:       true,
				Description: true,
				Limit:       true,
				FullContent: true,
				Collections: true,
				SiteURL:     true,
			}
			st.Notes = append(appNotes(gen), a.notes...)
			return st, nil
		}
		st.Kind, st.How = KindCustom, a.file+", once written by the app and since edited by hand"
		st.Settings = Settings{Enabled: true, Collections: []Source{}}
		readOwn(site, &st, a.file)
		siteFromConfig(site, gen, &st)
		return st, nil
	}
	if own := ownFeed(site, gen, a); own != "" {
		st.Kind, st.Files, st.FeedPath = KindCustom, []string{own}, ""
		st.Settings = Settings{Enabled: true, Collections: []Source{}}
		file := own
		if strings.HasPrefix(own, "package.json") {
			// The Eleventy RSS plugin: its options are in the Eleventy config.
			st.How = "the Eleventy RSS plugin"
			file = eleventyConfig(site)
			if file != "" {
				st.Files = append(st.Files, file)
			}
		} else {
			st.How = own
			if gen == "astro" {
				st.FeedPath = astroRoute(own)
			}
		}
		if file != "" {
			readOwn(site, &st, file)
		}
		siteFromConfig(site, gen, &st)
		return st, nil
	}
	st.Kind, st.How = KindNone, label+" has no built-in feed; the app can add one as "+a.file+", with no new dependencies"
	st.Settings = Settings{Limit: 20, Collections: defaultSources(gen, cs)}
	siteFromConfig(site, gen, &st)
	st.Can = Can{
		Enabled:     true,
		Title:       true,
		Description: true,
		Limit:       true,
		FullContent: true,
		Collections: true,
		SiteURL:     true,
	}
	st.Notes = append(appNotes(gen), a.notes...)
	return st, nil
}

// siteFromConfig fills a missing site address from astro.config's site.
func siteFromConfig(site fs.FS, gen string, st *Status) {
	if gen != "astro" || st.Settings.SiteURL != "" {
		return
	}
	for _, n := range []string{"astro.config.mjs", "astro.config.js", "astro.config.ts", "astro.config.mts"} {
		if b, err := fs.ReadFile(site, n); err == nil {
			if m := astroSite.FindSubmatch(b); m != nil {
				st.Settings.SiteURL = string(m[1])
				if base := astroBase.FindSubmatch(b); base != nil &&
					strings.Trim(string(base[1]), "/") != "" {
					st.Settings.SiteURL = strings.TrimSuffix(
						st.Settings.SiteURL,
						"/",
					) + "/" + strings.Trim(
						string(base[1]),
						"/",
					) + "/"
				}
				st.Read.SiteURL = st.Kind == KindCustom
			}
			return
		}
	}
}

func eleventyConfig(site fs.FS) string {
	return firstFile(
		site,
		".eleventy.js",
		".eleventy.cjs",
		"eleventy.config.js",
		"eleventy.config.cjs",
		"eleventy.config.mjs",
		"eleventy.config.mts",
		"eleventy.config.ts",
	)
}

func appNotes(gen string) []string {
	notes := []string{
		"The site address is the site's root, including any folder it is served from (like https://user.github.io/repo/). Feed and entry addresses are relative to it.",
	}
	if gen == "astro" {
		notes = append(
			notes,
			"Full content needs Astro 5 content collections; with older ones items show their description.",
		)
	}
	return notes
}

func defaultSources(gen string, cs []schema.Collection) []Source {
	out := []Source{}
	for _, c := range cs {
		out = append(out, source(gen, c, ""))
	}
	return out
}

// source fills a collection's folder and date field from the schema.
func source(gen string, c schema.Collection, url string) Source {
	s := Source{Name: c.Name, Path: c.Path}
	for _, f := range c.Fields {
		if f.Type == schema.Date || f.Type == schema.DateTime {
			s.Date = f.Name
			break
		}
	}
	if gen == "astro" {
		if url == "" {
			url = "/" + c.Name + "/{slug}/"
		}
		s.URL = url
	}
	return s
}

func applyApp(
	site fs.FS,
	st Status,
	cs []schema.Collection,
	want Settings,
) (map[string][]byte, error) {
	a := appFeedFor(site, st.Generator)
	if st.Kind == KindCustom {
		return nil, fmt.Errorf(
			"%w: the site has its own feed, which the app doesn't change",
			ErrInvalid,
		)
	}
	if !want.Enabled {
		if st.Kind == KindApp {
			return map[string][]byte{a.file: nil}, nil
		}
		return map[string][]byte{}, nil
	}
	if strings.TrimSpace(want.Title) == "" {
		return nil, fmt.Errorf("%w: the feed needs a title", ErrInvalid)
	}
	if err := checkSiteURL(want.SiteURL); err != nil {
		return nil, err
	}
	byName := map[string]schema.Collection{}
	for _, c := range cs {
		byName[c.Name] = c
	}
	if len(want.Collections) == 0 {
		return nil, fmt.Errorf("%w: pick at least one collection for the feed", ErrInvalid)
	}
	srcs := []Source{}
	seen := map[string]bool{}
	for _, w := range want.Collections {
		c, ok := byName[w.Name]
		if !ok || seen[w.Name] {
			return nil, fmt.Errorf("%w: no collection %q", ErrInvalid, w.Name)
		}
		seen[w.Name] = true
		s := source(st.Generator, c, w.URL)
		if st.Generator == "astro" &&
			(!strings.HasPrefix(s.URL, "/") || !strings.Contains(s.URL, "{slug}")) {
			return nil, fmt.Errorf(
				"%w: %s: the entry address must start with / and contain {slug}",
				ErrInvalid,
				c.Name,
			)
		}
		srcs = append(srcs, s)
	}
	want.Collections = srcs
	want.Title, want.Description = strings.TrimSpace(
		want.Title,
	), strings.TrimSpace(
		want.Description,
	)
	b, err := a.render(want)
	if err != nil {
		return nil, err
	}
	if old, err := fs.ReadFile(site, a.file); err == nil && bytes.Equal(old, b) {
		return map[string][]byte{}, nil
	}
	return map[string][]byte{a.file: b}, nil
}
