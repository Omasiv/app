// Package feed finds a site's RSS feed and edits it the way the site's
// generator makes feeds (ADR 0019): config keys for Hugo, Zola and Jekyll,
// a dependency-free feed file the app owns for Astro and Eleventy.
package feed

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"reflect"
	"strings"

	"github.com/webxsid/pressroom/core/schema"
)

// Kinds of feed.
const (
	KindBuiltin = "builtin" // the generator's own feed, turned on or off in its config
	KindApp     = "app"     // a feed file the app wrote and may rewrite
	KindCustom  = "custom"  // the site's own feed; the app doesn't edit it
	KindNone    = "none"    // no feed; Apply with Enabled sets one up
	KindUnknown = "unknown" // no feed found and no way to set one up
)

// Source is one collection in an app-written feed.
type Source struct {
	Name string `json:"name"`
	Path string `json:"path,omitempty"` // the collection's folder (from the schema)
	URL  string `json:"url,omitempty"`  // Astro: entry address pattern, /posts/{slug}/
	Date string `json:"date,omitempty"` // the date field items are sorted by (from the schema)
}

// Settings are the feed's essentials. Limit 0 means every entry.
type Settings struct {
	Enabled     bool     `json:"enabled"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Limit       int      `json:"limit"`
	FullContent bool     `json:"fullContent"`
	Collections []Source `json:"collections"`
	SiteURL     string   `json:"siteUrl"`
}

// Can says which settings this site's feed lets the app change.
type Can struct {
	Enabled     bool `json:"enabled"`
	Title       bool `json:"title"`
	Description bool `json:"description"`
	Limit       bool `json:"limit"`
	FullContent bool `json:"fullContent"`
	Collections bool `json:"collections"`
	SiteURL     bool `json:"siteUrl"`
}

// Status is what the site's feed is and how it can be changed.
type Status struct {
	Generator string   `json:"generator"` // hugo, zola, jekyll, astro, eleventy, or ""
	Kind      string   `json:"kind"`
	How       string   `json:"how"`      // one line on how the feed is made
	FeedPath  string   `json:"feedPath"` // path of the feed on the site, /index.xml
	Files     []string `json:"files"`    // files that define the feed
	Settings  Settings `json:"settings"`
	Can       Can      `json:"can"`
	Fixed     []string `json:"fixed,omitempty"` // what the feed always does, that can't be set
	Notes     []string `json:"notes,omitempty"` // things to know or do
	// Read says which settings were read from a feed the site made its own
	// way (kind custom): shown read-only. Others are unknown.
	Read        Can    `json:"read"`
	Preview     string `json:"preview,omitempty"`     // the start of that feed's file
	PreviewFile string `json:"previewFile,omitempty"` // which file Preview is
}

// ErrInvalid is a setting the feed can't take.
var ErrInvalid = errors.New("feed: invalid settings")

// Generator names the site's generator, as schema inference detects it.
func Generator(site fs.FS) string {
	for _, a := range schema.Adapters() {
		if a.Detect(site) {
			return a.Name()
		}
	}
	return ""
}

// Detect reports the site's feed. cs are the site's collections.
func Detect(site fs.FS, cs []schema.Collection) (Status, error) {
	switch g := Generator(site); g {
	case "hugo":
		st, _, err := hugoStatus(site)
		return st, err
	case "zola":
		st, _, err := zolaStatus(site)
		return st, err
	case "jekyll":
		st, _, err := jekyllStatus(site)
		return st, err
	case "astro", "eleventy":
		return appStatus(site, g, cs)
	default:
		return Status{
			Generator: g,
			Kind:      KindUnknown,
			How:       "The app doesn't know how this site builds a feed.",
			Files:     []string{},
		}, nil
	}
}

// Apply returns the files to commit (nil deletes) so the feed has want.
// Settings the site can't change must keep their current values.
func Apply(site fs.FS, cs []schema.Collection, want Settings) (map[string][]byte, error) {
	st, err := Detect(site, cs)
	if err != nil {
		return nil, err
	}
	if err := check(st, want); err != nil {
		return nil, err
	}
	switch st.Generator {
	case "hugo":
		return applyHugo(site, st, want)
	case "zola":
		return applyZola(site, st, want)
	case "jekyll":
		return applyJekyll(site, st, want)
	case "astro", "eleventy":
		return applyApp(site, st, cs, want)
	}
	return nil, fmt.Errorf("%w: the app can't set up a feed for this site", ErrInvalid)
}

func check(st Status, want Settings) error {
	cur := st.Settings
	fixed := []struct {
		can  bool
		same bool
		name string
	}{
		{st.Can.Enabled, want.Enabled == cur.Enabled, "turning the feed on or off"},
		{st.Can.Title, want.Title == cur.Title, "the title"},
		{st.Can.Description, want.Description == cur.Description, "the description"},
		{st.Can.Limit, want.Limit == cur.Limit, "the number of items"},
		{st.Can.FullContent, want.FullContent == cur.FullContent, "full content"},
		{st.Can.Collections, sameNames(want.Collections, cur.Collections), "the collections"},
		{st.Can.SiteURL, want.SiteURL == cur.SiteURL, "the site address"},
	}
	for _, f := range fixed {
		if !f.can && !f.same {
			return fmt.Errorf(
				"%w: this site's feed doesn't let the app change %s",
				ErrInvalid,
				f.name,
			)
		}
	}
	if want.Limit < 0 || want.Limit > 10000 {
		return fmt.Errorf("%w: the number of items must be between 0 (all) and 10000", ErrInvalid)
	}
	if strings.ContainsAny(want.Title+want.Description, "\r\n") {
		return fmt.Errorf("%w: the title and description must be one line", ErrInvalid)
	}
	return nil
}

func sameNames(a, b []Source) bool {
	n := func(xs []Source) []string {
		out := []string{}
		for _, x := range xs {
			out = append(out, x.Name+"\x00"+x.URL)
		}
		return out
	}
	return reflect.DeepEqual(n(a), n(b))
}

func checkSiteURL(u string) error {
	p, err := url.Parse(u)
	if err != nil || (p.Scheme != "https" && p.Scheme != "http") || p.Host == "" {
		return fmt.Errorf(
			"%w: the site address must be a full URL, like https://example.com",
			ErrInvalid,
		)
	}
	return nil
}

func names(cs []schema.Collection) []Source {
	out := []Source{}
	for _, c := range cs {
		out = append(out, Source{Name: c.Name})
	}
	return out
}
