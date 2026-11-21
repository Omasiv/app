package schema

import (
	"fmt"
	"io/fs"
	"net/url"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// MicropubFile is a site's Micropub cross-posting settings (ADR 0058): the
// app's own file, like the Bluesky and fediverse ones, working with any config
// source.
const MicropubFile = ".pressroom/micropub.yml"

// DefaultMicropubKey is the frontmatter key the app owns for a post's link.
const DefaultMicropubKey = "micropub"

// DefaultMicropubTemplate is the post text when a collection sets none.
const DefaultMicropubTemplate = "{title} {url}"

// Per-collection posting modes (shared with the other destinations).
const (
	MicropubPostExplicit = FediversePostExplicit
	MicropubPostAuto     = FediversePostAuto
	MicropubPostOff      = FediversePostOff
)

// Micropub is a site's Micropub cross-posting settings.
type Micropub struct {
	Endpoint    string                        `json:"endpoint"` // the Micropub endpoint, https
	URL         string                        `json:"url"`      // the deployed site, https
	Key         string                        `json:"key"`      // frontmatter key
	Collections map[string]MicropubCollection `json:"collections"`
}

// MicropubCollection is how one collection posts.
type MicropubCollection struct {
	Post     string `json:"post"`     // explicit, auto or off
	URL      string `json:"url"`      // path pattern on the site: /blog/{slug}/
	Template string `json:"template"` // the post's content
	Title    bool   `json:"title"`    // also send the entry's title as the post's name
	Tags     bool   `json:"tags"`     // also send the entry's tags as categories
}

// ParseMicropub reads .pressroom/micropub.yml.
func ParseMicropub(data []byte) (*Micropub, error) {
	root, err := parseYAMLMap(data)
	if err != nil {
		return nil, err
	}
	m := &Micropub{Collections: map[string]MicropubCollection{}}
	for key, dst := range map[string]*string{"endpoint": &m.Endpoint, "url": &m.URL, "key": &m.Key} {
		if *dst, err = str(root, key); err != nil {
			return nil, err
		}
	}
	if m.Key == "" {
		m.Key = DefaultMicropubKey
	}
	m.URL = strings.TrimSuffix(m.URL, "/")
	if cs := get(root, "collections"); cs != nil {
		cs = resolve(cs)
		if !isMap(cs) {
			return nil, at(cs, "collections must be a mapping of collection names")
		}
		for i := 0; i+1 < len(cs.Content); i += 2 {
			name, n := cs.Content[i].Value, resolve(cs.Content[i+1])
			if !isMap(n) {
				return nil, at(
					n,
					"collection %q must be a mapping with post, url, template, title and tags",
					name,
				)
			}
			var c MicropubCollection
			for key, dst := range map[string]*string{"post": &c.Post, "url": &c.URL, "template": &c.Template} {
				if *dst, err = str(n, key); err != nil {
					return nil, err
				}
			}
			for key, dst := range map[string]*bool{"title": &c.Title, "tags": &c.Tags} {
				if v := get(n, key); v != nil {
					if err := resolve(v).Decode(dst); err != nil {
						return nil, at(v, "%s must be true or false", key)
					}
				}
			}
			if c.Post == "" {
				c.Post = MicropubPostOff
			}
			if c.Template == "" {
				c.Template = DefaultMicropubTemplate
			}
			m.Collections[name] = c
		}
	}
	return m, nil
}

// CheckMicropub checks settings against the site's collections.
func CheckMicropub(m *Micropub, collections []Collection) error { return m.validate(collections) }

func httpsURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Host != "" && u.Fragment == ""
}

func (m *Micropub) validate(collections []Collection) error {
	bad := func(format string, args ...any) error {
		return fmt.Errorf("%w: %s: %s", ErrConfig, MicropubFile, fmt.Sprintf(format, args...))
	}
	if !httpsURL(m.Endpoint) {
		return bad("endpoint must be the Micropub endpoint's https address, got %q", m.Endpoint)
	}
	if u, err := url.Parse(m.URL); err != nil || !httpsURL(m.URL) || u.RawQuery != "" {
		return bad("url must be the site's https address, got %q", m.URL)
	}
	if !keyPattern.MatchString(m.Key) {
		return bad("key %q is not a usable frontmatter key", m.Key)
	}
	byName := map[string]Collection{}
	for _, c := range collections {
		byName[c.Name] = c
	}
	for name, c := range m.Collections {
		col, ok := byName[name]
		if !ok {
			return bad("collection %q does not exist", name)
		}
		if c.Post != MicropubPostExplicit && c.Post != MicropubPostAuto &&
			c.Post != MicropubPostOff {
			return bad("collection %q: post must be explicit, auto or off", name)
		}
		if c.URL != "" || c.Post != MicropubPostOff {
			if err := checkURLPattern(c.URL, col); err != nil {
				return bad("collection %q: %v", name, err)
			}
		}
		if err := CheckTemplateTokens(c.Template, col); err != nil {
			return bad("collection %q: %v", name, err)
		}
	}
	return nil
}

// MarshalMicropub writes the settings as the app's file.
func MarshalMicropub(m Micropub) ([]byte, error) {
	root := &yaml.Node{Kind: yaml.MappingNode}
	add := func(k string, v *yaml.Node) {
		root.Content = append(root.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: k}, v)
	}
	scalar := func(v string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Value: v} }
	boolean := func(b bool) *yaml.Node {
		v := "false"
		if b {
			v = "true"
		}
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: v}
	}
	add("endpoint", scalar(m.Endpoint))
	add("url", scalar(m.URL))
	add("key", scalar(m.Key))
	cs := &yaml.Node{Kind: yaml.MappingNode}
	names := make([]string, 0, len(m.Collections))
	for n := range m.Collections {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		c := m.Collections[n]
		cm := &yaml.Node{Kind: yaml.MappingNode, Style: yaml.FlowStyle}
		post := scalar(c.Post)
		if c.Post == MicropubPostOff {
			post.Style = yaml.DoubleQuotedStyle // a bare off is a boolean in YAML 1.1
		}
		cm.Content = []*yaml.Node{scalar("post"), post}
		if c.URL != "" {
			cm.Content = append(cm.Content, scalar("url"), scalar(c.URL))
		}
		cm.Content = append(
			cm.Content,
			scalar("template"), scalar(c.Template),
			scalar("title"), boolean(c.Title),
			scalar("tags"), boolean(c.Tags),
		)
		cs.Content = append(cs.Content, scalar(n), cm)
	}
	add("collections", cs)
	out, err := yaml.Marshal(root)
	if err != nil {
		return nil, err
	}
	return append(
		[]byte("# Micropub cross-post settings for this site (written by the app; see ADR 0058)\n"),
		out...), nil
}

// loadMicropub reads the settings file if the site has one.
func loadMicropub(site fs.FS, s *Schema) error {
	if _, err := fs.Stat(site, MicropubFile); err != nil {
		return nil
	}
	data, err := readLimited(site, MicropubFile, MaxConfigBytes)
	if err != nil {
		return fmt.Errorf("%s: %w: %w", MicropubFile, ErrConfig, err)
	}
	m, err := ParseMicropub(data)
	if err != nil {
		return fmt.Errorf("%s: %w", MicropubFile, err)
	}
	if err := m.validate(s.Collections); err != nil {
		return err
	}
	if m.Key == CrosspostKey {
		return fmt.Errorf(
			"%w: %s: key %q is reserved for cross-post skips",
			ErrConfig,
			MicropubFile,
			m.Key,
		)
	}
	if o := s.KeyOwner(m.Key, "micropub"); o != "" {
		return fmt.Errorf("%w: %s: key %q is already the %s key", ErrConfig, MicropubFile, m.Key, o)
	}
	s.Micropub = m
	return nil
}
