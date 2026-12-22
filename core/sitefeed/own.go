package sitefeed

import (
	"bytes"
	"errors"
	"io/fs"
	"path"
	"regexp"
	"strings"
)

// A feed the site made its own way (ADR 0198): a page or template named like a feed beside where the app would write
// its own, or, for Eleventy, its RSS plugin. The app shows it and never adds a second feed beside it.

var (
	ownFeedName = regexp.MustCompile(
		`^(rss|feed|atom)(\.xml)?\.(js|ts|mjs|mts|cjs|njk|liquid|11ty\.js|11ty\.cjs|11ty\.mjs|astro)$`)
	// A template named like a feed is one only if it writes an .xml file.
	xmlPermalink = regexp.MustCompile(`(?m)^permalink\s*:\s*["']?[^"'\n]*\.xml`)
)

// EleventyPlugin names the Eleventy RSS plugin, as OwnFeed reports it.
const EleventyPlugin = "package.json (the Eleventy RSS plugin)"

// OwnFeed returns the site's own feed: a file under dir (the folder of appFile, the app's feed) named like a feed, other
// than appFile, at most two folders down; or for Eleventy the RSS plugin in package.json. "" when there is none. ensure
// fetches the files it reads, for a partial clone.
func OwnFeed(site fs.FS, ensure func(...string) error, eleventy bool, appFile string) (string, error) {
	if eleventy {
		if err := ensure("package.json"); err != nil {
			return "", err
		}
		if b, err := fs.ReadFile(site, "package.json"); err == nil && bytes.Contains(b, []byte("@11ty/eleventy-plugin-rss")) {
			return EleventyPlugin, nil
		}
	}
	dir := path.Dir(appFile)
	var found []string
	err := fs.WalkDir(site, dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == dir && errors.Is(err, fs.ErrNotExist) {
				return fs.SkipAll
			}
			return err
		}
		if d.IsDir() {
			b := d.Name()
			if p != dir && (strings.HasPrefix(b, ".") || b == "node_modules" || b == "_site" || b == "dist" ||
				strings.Count(p, "/")-strings.Count(dir, "/") > 2) {
				return fs.SkipDir
			}
			return nil
		}
		if p != appFile && (ownFeedName.MatchString(d.Name()) || isFeedIndex(p)) {
			found = append(found, p)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	for _, p := range found {
		if ext := path.Ext(p); ext == ".njk" || ext == ".liquid" {
			if err := ensure(p); err != nil {
				return "", err
			}
			if b, err := fs.ReadFile(site, p); err != nil || !xmlPermalink.Match(b) {
				continue
			}
		}
		return p, nil
	}
	return "", nil
}

// isFeedIndex is a page that serves /rss.xml, /feed.xml or /atom.xml from a folder: src/pages/rss.xml/index.ts.
func isFeedIndex(p string) bool {
	parent := path.Base(path.Dir(p))
	return strings.HasPrefix(path.Base(p), "index.") && (parent == "rss.xml" || parent == "feed.xml" || parent == "atom.xml")
}

// AstroRoute is the address an Astro page serves: src/pages/rss.xml.ts is /rss.xml. "" for a file outside src/pages.
func AstroRoute(file string) string {
	rest, ok := strings.CutPrefix(file, "src/pages/")
	if !ok {
		return ""
	}
	rest = strings.TrimSuffix(rest, path.Ext(rest))
	rest = strings.TrimSuffix(rest, "/index")
	return "/" + rest
}
