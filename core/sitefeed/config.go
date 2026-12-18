package sitefeed

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/Omasiv/app/core/datafile"
	"github.com/Omasiv/app/core/frontmatter"
	"github.com/pelletier/go-toml/v2"
	"gopkg.in/yaml.v3"
)

// Hugo, Zola and Jekyll keep their feed, sitemap and title settings in a config file (ADR 0084, ADR 0085). The app reads
// the values and changes only the keys it is asked to, so the rest of the file is byte-identical.

// Config is what the app shows of a Hugo, Zola or Jekyll config.
type Config struct {
	Generator           string
	File                string // the config file, at the site root
	Title               string
	Description         string
	DescriptionEditable bool
	FeedOn              bool
	FeedPath            string // where the generator writes the feed
	RobotsOn            bool   // Hugo: enableRobotsTXT. Jekyll and Zola: not from the config (see the bridge)
	RobotsEditable      bool   // Hugo: yes. Zola: no (always built). Jekyll: a file, handled by the bridge
	SitemapOn           bool
	SitemapEditable     bool
	Editable            bool // false for a JSON config: read, not changed (ADR 0086)
	// Limit is the item limit the feed uses, 0 when the config sets none. LimitEditable is true only where the app can
	// change it; LimitNote says why not (ADR 0092).
	Limit         int
	LimitEditable bool
	LimitNote     string
}

// Desired is the state a save asks for. Every value is set; only the ones that differ from the file are written.
type Desired struct {
	Title       string
	Description string
	FeedOn      bool
	RobotsOn    bool
	SitemapOn   bool
	Limit       int // 1 to 100; 0 leaves the limit as it is (ADR 0092)
}

// ErrNotOffered is a change to a setting the generator does not offer.
var ErrNotOffered = errors.New("the generator does not offer that setting")

// ErrReadOnly is a change to a config the app reads but does not change: JSON (ADR 0086).
var ErrReadOnly = errors.New("this config is JSON, which the app reads but does not change")

// ErrNoConfig is a site with no config file for the generator.
var ErrNoConfig = errors.New("the site has no config file the app can read")

// Jekyll plugin names for its feed and sitemap.
const (
	jekyllFeedPlugin    = "jekyll-feed"
	jekyllSitemapPlugin = "jekyll-sitemap"
)

// ConfigFile returns the config file for a generator, at the site root.
func ConfigFile(site fs.FS, generator string) (string, error) {
	var names []string
	switch generator {
	case "hugo":
		names = []string{"hugo.toml", "config.toml", "hugo.yaml", "hugo.yml", "config.yaml", "hugo.json", "config.json"}
	case "zola":
		names = []string{"config.toml"}
	case "jekyll":
		names = []string{"_config.yml", "_config.yaml"}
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

// ReadConfig decodes a Hugo, Zola or Jekyll config.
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

// isJSON and isYAML tell a config's format from its file name.
func isJSON(file string) bool { return strings.HasSuffix(file, ".json") }
func isYAML(file string) bool {
	return strings.HasSuffix(file, ".yml") || strings.HasSuffix(file, ".yaml")
}

// decodeConfig reads a config into a map, by its format: JSON, YAML, or TOML.
func decodeConfig(src []byte, file string) (map[string]any, error) {
	var m map[string]any
	var err error
	switch {
	case isJSON(file):
		err = json.Unmarshal(src, &m)
	case isYAML(file):
		err = yaml.Unmarshal(src, &m)
	default:
		err = toml.Unmarshal(src, &m)
	}
	if err != nil {
		return nil, err
	}
	if m == nil {
		m = map[string]any{}
	}
	return m, nil
}

func parseConfig(src []byte, generator, file string) (Config, error) {
	m, err := decodeConfig(src, file)
	if err != nil {
		return Config{}, fmt.Errorf("%s does not decode: %w", file, err)
	}
	c := Config{Generator: generator, File: file, Title: str(m["title"]), Editable: !isJSON(file)}
	switch generator {
	case "hugo":
		kinds := strs(m["disableKinds"])
		c.FeedOn = !contains(kinds, "RSS")
		c.FeedPath = "/index.xml"
		c.SitemapOn = !contains(kinds, "sitemap")
		c.SitemapEditable = true
		c.RobotsOn = boolean(m["enableRobotsTXT"])
		c.RobotsEditable = true
		c.Limit, c.LimitEditable, c.LimitNote = hugoLimit(m, c.Editable)
	case "zola":
		key := feedKey(m)
		c.FeedOn = boolean(m[key])
		c.FeedPath = "/atom.xml"
		c.Description = str(m["description"])
		c.DescriptionEditable = true
		c.RobotsOn, c.SitemapOn = true, true // always built by Zola
	case "jekyll":
		plugins := strs(m["plugins"])
		c.FeedOn = contains(plugins, jekyllFeedPlugin)
		c.FeedPath = "/feed.xml"
		c.SitemapOn = contains(plugins, jekyllSitemapPlugin)
		c.SitemapEditable = true
		c.Description = str(m["description"])
		c.DescriptionEditable = true
		c.Limit, c.LimitEditable, c.LimitNote = jekyllLimit(src, file)
	default:
		return Config{}, ErrNoConfig
	}
	return c, nil
}

// hugoLimit reads Hugo's item limit: the top-level rssLimit when the site has it (editable), else the nested
// services.rss.limit (read only, ADR 0092).
func hugoLimit(m map[string]any, editable bool) (int, bool, string) {
	if v, ok := m["rssLimit"]; ok {
		return intOf(v), editable, ""
	}
	if svc, ok := m["services"].(map[string]any); ok {
		if rss, ok := svc["rss"].(map[string]any); ok {
			if v, ok := rss["limit"]; ok {
				return intOf(v), false, "The limit is set under services.rss.limit. The app changes only a top-level rssLimit; change services.rss.limit by hand."
			}
		}
	}
	return 0, false, "The site sets no item limit. Add services.rss.limit by hand to set one."
}

// jekyllLimit reads feed.posts_limit. The feed section is edited through datafile, so a section it can't edit safely is
// read only with the reason.
func jekyllLimit(src []byte, file string) (int, bool, string) {
	f, err := datafile.Open(file, src, "feed")
	if err != nil {
		return 0, false, "The feed section could not be read: " + err.Error()
	}
	if reason := f.ReadOnly(); reason != "" {
		return 0, false, "The feed section can't be edited safely: " + reason
	}
	return intOf(f.Fields()["posts_limit"]), true, ""
}

// intOf reads a whole number from a decoded config value (TOML, YAML or JSON numbers).
func intOf(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	}
	return 0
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
// not offer, and a result that does not read back as the file's values plus the change. Jekyll's robots.txt is a file,
// not a config key, so it is not changed here.
func ApplyConfig(src []byte, generator, file string, want Desired) ([]byte, error) {
	cur, err := parseConfig(src, generator, file)
	if err != nil {
		return nil, err
	}
	if want.Description != cur.Description && !cur.DescriptionEditable {
		return nil, fmt.Errorf("description: %w", ErrNotOffered)
	}
	if generator != "jekyll" {
		if want.RobotsOn != cur.RobotsOn && !cur.RobotsEditable {
			return nil, fmt.Errorf("robots.txt: %w", ErrNotOffered)
		}
	}
	if want.SitemapOn != cur.SitemapOn && !cur.SitemapEditable {
		return nil, fmt.Errorf("sitemap: %w", ErrNotOffered)
	}
	if want.Limit != 0 && (want.Limit < 1 || want.Limit > 100) {
		return nil, errors.New("the item limit must be from 1 to 100")
	}
	limitChange := want.Limit != 0 && want.Limit != cur.Limit
	if limitChange && !cur.LimitEditable {
		return nil, fmt.Errorf("item limit: %w: %s", ErrNotOffered, cur.LimitNote)
	}

	m, err := decodeConfig(src, file)
	if err != nil {
		return nil, err
	}
	sets := map[string]any{}
	if want.Title != cur.Title {
		sets["title"] = want.Title
	}
	if cur.DescriptionEditable && want.Description != cur.Description {
		sets["description"] = want.Description
	}
	switch generator {
	case "hugo":
		kinds := strs(m["disableKinds"])
		next := withKind(kinds, "RSS", !want.FeedOn)
		next = withKind(next, "sitemap", !want.SitemapOn)
		if want.RobotsOn != cur.RobotsOn {
			sets["enableRobotsTXT"] = want.RobotsOn
		}
		if !sameList(next, kinds) {
			sets["disableKinds"] = next
		}
		if limitChange { // editable here only when rssLimit is the site's own key (hugoLimit)
			sets["rssLimit"] = want.Limit
		}
	case "zola":
		if want.FeedOn != cur.FeedOn {
			sets[feedKey(m)] = want.FeedOn
		}
	case "jekyll":
		plugins := strs(m["plugins"])
		next := withPlugin(plugins, jekyllFeedPlugin, want.FeedOn)
		next = withPlugin(next, jekyllSitemapPlugin, want.SitemapOn)
		if !sameList(next, plugins) {
			sets["plugins"] = next
		}
	}

	if len(sets) == 0 && !limitChange {
		return src, nil
	}
	if !cur.Editable {
		return nil, ErrReadOnly
	}
	out := src
	if len(sets) > 0 {
		out, err = setKeys(src, file, sets)
		if err != nil {
			return nil, err
		}
	}
	if limitChange && generator == "jekyll" {
		f, err := datafile.Open(file, out, "feed")
		if err != nil {
			return nil, err
		}
		if err := f.Set("posts_limit", want.Limit); err != nil {
			return nil, err
		}
		out = f.Bytes()
	}
	// Read back: the file must now say what was asked.
	got, err := parseConfig(out, generator, file)
	if err != nil {
		return nil, err
	}
	if got.Title != want.Title || got.FeedOn != want.FeedOn ||
		(cur.DescriptionEditable && got.Description != want.Description) ||
		(generator != "jekyll" && cur.RobotsEditable && got.RobotsOn != want.RobotsOn) ||
		(cur.SitemapEditable && got.SitemapOn != want.SitemapOn) ||
		(limitChange && got.Limit != want.Limit) {
		return nil, frontmatter.ErrUnsafeEdit
	}
	return out, nil
}

// setKeys sets top-level keys of a TOML or YAML config. The file is wrapped in front matter delimiters (+++ for TOML, ---
// for YAML) so the frontmatter editor can change it line by line; the wrapper is removed again.
func setKeys(src []byte, file string, sets map[string]any) ([]byte, error) {
	if len(sets) == 0 {
		return src, nil
	}
	delim := "+++\n"
	if isYAML(file) {
		delim = "---\n"
	}
	wrapped := []byte(delim)
	wrapped = append(wrapped, src...)
	if len(src) > 0 && src[len(src)-1] != '\n' {
		wrapped = append(wrapped, '\n')
	}
	wrapped = append(wrapped, delim...)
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
	out = bytes.TrimPrefix(out, []byte(delim))
	out = bytes.TrimSuffix(out, []byte(delim))
	return out, nil
}

// withKind adds (out true) or removes (out false) a kind from disableKinds.
func withKind(kinds []string, kind string, out bool) []string {
	return withList(kinds, kind, out)
}

// withPlugin adds (on true) or removes (on false) a Jekyll plugin.
func withPlugin(plugins []string, name string, on bool) []string {
	return withList(plugins, name, on)
}

func withList(list []string, item string, on bool) []string {
	has := contains(list, item)
	switch {
	case on && !has:
		return append(append([]string{}, list...), item)
	case !on && has:
		var keep []string
		for _, x := range list {
			if x != item {
				keep = append(keep, x)
			}
		}
		return keep
	}
	return list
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

// GemfileFeed adds (on true) or removes (on false) the jekyll-feed gem line in a Gemfile. A Gemfile that uses github-pages
// is left as it is, because that gem brings the feed plugin. It reports whether the Gemfile changed.
func GemfileFeed(src []byte, on bool) ([]byte, bool) {
	if bytes.Contains(src, []byte("github-pages")) {
		return src, false
	}
	const line = `gem "jekyll-feed"`
	var keep []string
	found := false
	for _, l := range strings.Split(string(src), "\n") {
		if strings.TrimSpace(l) == line {
			found = true
			continue
		}
		keep = append(keep, l)
	}
	if on == found {
		return src, false
	}
	if !on {
		return []byte(strings.Join(keep, "\n")), true
	}
	text := string(src)
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return []byte(text + line + "\n"), true
}

// HasGemFeed reports whether a Gemfile lists the jekyll-feed gem.
func HasGemFeed(src []byte) bool {
	for _, l := range strings.Split(string(src), "\n") {
		if strings.TrimSpace(l) == `gem "jekyll-feed"` {
			return true
		}
	}
	return false
}
