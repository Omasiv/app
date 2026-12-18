package sitefeed

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"

	"github.com/Omasiv/app/core/frontmatter"
	"github.com/pelletier/go-toml/v2"
)

// Hugo and Zola keep their feed, robots and sitemap settings in a TOML config (ADR 0084). The app reads the values and
// changes only the keys it is asked to, so the rest of the file is byte-identical.

// Config is what the app shows of a Hugo or Zola config.
type Config struct {
	Generator           string
	File                string // the config file, at the site root
	Title               string
	Description         string
	DescriptionEditable bool
	FeedOn              bool
	FeedPath            string // where the generator writes the feed
	RobotsOn            bool
	RobotsEditable      bool
	SitemapOn           bool
	SitemapEditable     bool
}

// Desired is the state a save asks for. Every value is set; only the ones that differ from the file are written.
type Desired struct {
	Title       string
	Description string
	FeedOn      bool
	RobotsOn    bool
	SitemapOn   bool
}

// ErrNotOffered is a change to a setting the generator does not offer.
var ErrNotOffered = errors.New("the generator does not offer that setting")

// ErrNoConfig is a site with no config file for the generator.
var ErrNoConfig = errors.New("the site has no config file the app can read")

// ConfigFile returns the config file for a generator: hugo.toml or config.toml for Hugo, config.toml for Zola.
func ConfigFile(site fs.FS, generator string) (string, error) {
	var names []string
	switch generator {
	case "hugo":
		names = []string{"hugo.toml", "config.toml"}
	case "zola":
		names = []string{"config.toml"}
	default:
		return "", ErrNoConfig
	}
	for _, n := range names {
		if _, err := fs.Stat(site, n); err == nil {
			return n, nil
		}
	}
	return "", ErrNoConfig
}

// ReadConfig decodes a Hugo or Zola config.
func ReadConfig(site fs.FS, generator string) (Config, error) {
	file, err := ConfigFile(site, generator)
	if err != nil {
		return Config{}, err
	}
	b, err := fs.ReadFile(site, file)
	if err != nil {
		return Config{}, err
	}
	return parseConfig(b, generator, file)
}

func parseConfig(src []byte, generator, file string) (Config, error) {
	var m map[string]any
	if err := toml.Unmarshal(src, &m); err != nil {
		return Config{}, fmt.Errorf("%s does not decode: %w", file, err)
	}
	c := Config{Generator: generator, File: file, Title: str(m["title"])}
	switch generator {
	case "hugo":
		kinds := strs(m["disableKinds"])
		c.FeedOn = !contains(kinds, "RSS")
		c.FeedPath = "/index.xml"
		c.SitemapOn = !contains(kinds, "sitemap")
		c.SitemapEditable = true
		c.RobotsOn = boolean(m["enableRobotsTXT"])
		c.RobotsEditable = true
	case "zola":
		key := feedKey(m)
		c.FeedOn = boolean(m[key])
		c.FeedPath = "/atom.xml"
		c.Description = str(m["description"])
		c.DescriptionEditable = true
		c.RobotsOn, c.SitemapOn = true, true // always built by Zola
	default:
		return Config{}, ErrNoConfig
	}
	return c, nil
}

// feedKey is the key Zola's feed setting uses in this site: generate_feeds, or generate_feed if the site uses that.
func feedKey(m map[string]any) string {
	if _, ok := m["generate_feeds"]; !ok {
		if _, ok := m["generate_feed"]; ok {
			return "generate_feed"
		}
	}
	return "generate_feeds"
}

// ApplyConfig returns the config with the desired settings written. It refuses a change to a setting the generator does
// not offer, and a result that does not read back as the file's values plus the change.
func ApplyConfig(src []byte, generator, file string, want Desired) ([]byte, error) {
	cur, err := parseConfig(src, generator, file)
	if err != nil {
		return nil, err
	}
	if want.Description != cur.Description && !cur.DescriptionEditable {
		return nil, fmt.Errorf("description: %w", ErrNotOffered)
	}
	if want.RobotsOn != cur.RobotsOn && !cur.RobotsEditable {
		return nil, fmt.Errorf("robots.txt: %w", ErrNotOffered)
	}
	if want.SitemapOn != cur.SitemapOn && !cur.SitemapEditable {
		return nil, fmt.Errorf("sitemap: %w", ErrNotOffered)
	}

	sets := map[string]any{}
	if want.Title != cur.Title {
		sets["title"] = want.Title
	}
	if cur.DescriptionEditable && want.Description != cur.Description {
		sets["description"] = want.Description
	}
	if generator == "hugo" {
		var m map[string]any
		if err := toml.Unmarshal(src, &m); err != nil {
			return nil, err
		}
		kinds := strs(m["disableKinds"])
		kinds = withKind(kinds, "RSS", !want.FeedOn)
		kinds = withKind(kinds, "sitemap", !want.SitemapOn)
		if want.RobotsOn != cur.RobotsOn {
			sets["enableRobotsTXT"] = want.RobotsOn
		}
		if !sameList(kinds, strs(m["disableKinds"])) {
			sets["disableKinds"] = kinds
		}
	} else if want.FeedOn != cur.FeedOn {
		var m map[string]any
		if err := toml.Unmarshal(src, &m); err != nil {
			return nil, err
		}
		sets[feedKey(m)] = want.FeedOn
	}

	out, err := setKeys(src, sets)
	if err != nil {
		return nil, err
	}
	// Read back: the file must now say what was asked.
	got, err := parseConfig(out, generator, file)
	if err != nil {
		return nil, err
	}
	if got.Title != want.Title || got.FeedOn != want.FeedOn ||
		(cur.DescriptionEditable && got.Description != want.Description) ||
		(cur.RobotsEditable && got.RobotsOn != want.RobotsOn) ||
		(cur.SitemapEditable && got.SitemapOn != want.SitemapOn) {
		return nil, frontmatter.ErrUnsafeEdit
	}
	return out, nil
}

// setKeys sets top-level keys of a TOML config. The file is wrapped in +++ delimiters so the frontmatter editor can
// change it line by line; the wrapper is removed again.
func setKeys(src []byte, sets map[string]any) ([]byte, error) {
	if len(sets) == 0 {
		return src, nil
	}
	wrapped := []byte("+++\n")
	wrapped = append(wrapped, src...)
	if len(src) > 0 && src[len(src)-1] != '\n' {
		wrapped = append(wrapped, '\n')
	}
	wrapped = append(wrapped, "+++\n"...)
	d, err := frontmatter.Parse(wrapped)
	if err != nil {
		return nil, err
	}
	for k, v := range sets {
		if err := d.Set(k, v); err != nil {
			return nil, err
		}
	}
	out := d.Bytes()
	out = bytes.TrimPrefix(out, []byte("+++\n"))
	out = bytes.TrimSuffix(out, []byte("+++\n"))
	return out, nil
}

// withKind adds (out true) or removes (out false) a kind from disableKinds.
func withKind(kinds []string, kind string, out bool) []string {
	has := contains(kinds, kind)
	switch {
	case out && !has:
		return append(append([]string{}, kinds...), kind)
	case !out && has:
		var keep []string
		for _, k := range kinds {
			if k != kind {
				keep = append(keep, k)
			}
		}
		return keep
	}
	return kinds
}

func sameList(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func boolean(v any) bool {
	b, _ := v.(bool)
	return b
}

func strs(v any) []string {
	items, _ := v.([]any)
	out := make([]string, 0, len(items))
	for _, it := range items {
		if s, ok := it.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
