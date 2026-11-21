package schema

import (
	"fmt"
	"io/fs"
	"net/url"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// BlueskyFile is a site's Bluesky cross-posting settings (ADR 0055). Like the
// fediverse file it is the app's own and works with any config source. It is
// independent of Standard.site: a site can cross-post with no documents.
const BlueskyFile = ".pressroom/bluesky.yml"

// DefaultBlueskyKey is the frontmatter key the app owns for a post's link.
const DefaultBlueskyKey = "bluesky"

// DefaultBlueskyTemplate is the post text when a collection sets none.
const DefaultBlueskyTemplate = "{title} {url}"

// Per-collection posting modes (the fediverse's, so a screen treats them alike).
const (
	BlueskyPostExplicit = FediversePostExplicit
	BlueskyPostAuto     = FediversePostAuto
	BlueskyPostOff      = FediversePostOff
)

// Bluesky is a site's Bluesky cross-posting settings.
type Bluesky struct {
	DID         string                       `json:"did"` // the account's DID
	URL         string                       `json:"url"` // the deployed site, https
	Key         string                       `json:"key"` // frontmatter key
	Collections map[string]BlueskyCollection `json:"collections"`
}

// BlueskyCollection is how one collection posts.
type BlueskyCollection struct {
	Post     string `json:"post"`     // explicit or off
	URL      string `json:"url"`      // path pattern on the site: /blog/{slug}/
	Template string `json:"template"` // {title} {url} {summary} {tags}
	LinkCard bool   `json:"linkCard"` // attach a card linking the entry
}

// ParseBluesky reads .pressroom/bluesky.yml.
func ParseBluesky(data []byte) (*Bluesky, error) {
	root, err := parseYAMLMap(data)
	if err != nil {
		return nil, err
	}
	b := &Bluesky{Collections: map[string]BlueskyCollection{}}
	for key, dst := range map[string]*string{"did": &b.DID, "url": &b.URL, "key": &b.Key} {
		if *dst, err = str(root, key); err != nil {
			return nil, err
		}
	}
	if b.Key == "" {
		b.Key = DefaultBlueskyKey
	}
	b.URL = strings.TrimSuffix(b.URL, "/")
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
					"collection %q must be a mapping with post, url, template and linkCard",
					name,
				)
			}
			var c BlueskyCollection
			for key, dst := range map[string]*string{"post": &c.Post, "url": &c.URL, "template": &c.Template} {
				if *dst, err = str(n, key); err != nil {
					return nil, err
				}
			}
			if v := get(n, "linkCard"); v != nil {
				if err := resolve(v).Decode(&c.LinkCard); err != nil {
					return nil, at(v, "linkCard must be true or false")
				}
			}
			if c.Post == "" {
				c.Post = BlueskyPostOff
			}
			if c.Template == "" {
				c.Template = DefaultBlueskyTemplate
			}
			b.Collections[name] = c
		}
	}
	return b, nil
}

// CheckBluesky checks settings against the site's collections.
func CheckBluesky(b *Bluesky, collections []Collection) error { return b.validate(collections) }

func (b *Bluesky) validate(collections []Collection) error {
	bad := func(format string, args ...any) error {
		return fmt.Errorf("%w: %s: %s", ErrConfig, BlueskyFile, fmt.Sprintf(format, args...))
	}
	if !didPattern.MatchString(b.DID) {
		return bad("did must be a did:plc or did:web, got %q", b.DID)
	}
	if u, err := url.Parse(b.URL); err != nil || u.Scheme != "https" || u.Host == "" ||
		u.RawQuery != "" ||
		u.Fragment != "" {
		return bad("url must be the site's https address, got %q", b.URL)
	}
	if !keyPattern.MatchString(b.Key) {
		return bad("key %q is not a usable frontmatter key", b.Key)
	}
	byName := map[string]Collection{}
	for _, c := range collections {
		byName[c.Name] = c
	}
	for name, c := range b.Collections {
		col, ok := byName[name]
		if !ok {
			return bad("collection %q does not exist", name)
		}
		if c.Post != BlueskyPostExplicit && c.Post != BlueskyPostAuto &&
			c.Post != BlueskyPostOff {
			return bad("collection %q: post must be explicit, auto or off", name)
		}
		if c.URL != "" || c.Post != BlueskyPostOff {
			if err := checkURLPattern(c.URL, col); err != nil {
				return bad("collection %q: %v", name, err)
			}
		}
		for _, m := range fediverseToken.FindAllStringSubmatch(c.Template, -1) {
			switch m[1] {
			case "title", "url", "summary", "tags":
			default:
				return bad(
					"collection %q: template token {%s} is not one of {title} {url} {summary} {tags}",
					name,
					m[1],
				)
			}
		}
	}
	return nil
}

// MarshalBluesky writes the settings file whole, keys in a fixed order.
func MarshalBluesky(b Bluesky) ([]byte, error) {
	m := &yaml.Node{Kind: yaml.MappingNode}
	add := func(k string, v *yaml.Node) {
		m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: k}, v)
	}
	scalar := func(v string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Value: v} }
	add("did", scalar(b.DID))
	add("url", scalar(b.URL))
	add("key", scalar(b.Key))
	cs := &yaml.Node{Kind: yaml.MappingNode}
	names := make([]string, 0, len(b.Collections))
	for n := range b.Collections {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		c := b.Collections[n]
		cm := &yaml.Node{Kind: yaml.MappingNode, Style: yaml.FlowStyle}
		post := scalar(c.Post)
		if c.Post == BlueskyPostOff {
			post.Style = yaml.DoubleQuotedStyle // a bare off is a boolean in YAML 1.1
		}
		cm.Content = []*yaml.Node{scalar("post"), post}
		if c.URL != "" {
			cm.Content = append(cm.Content, scalar("url"), scalar(c.URL))
		}
		cm.Content = append(cm.Content, scalar("template"), scalar(c.Template))
		card := "false"
		if c.LinkCard {
			card = "true"
		}
		cm.Content = append(
			cm.Content,
			scalar("linkCard"),
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: card},
		)
		cs.Content = append(cs.Content, scalar(n), cm)
	}
	add("collections", cs)
	out, err := yaml.Marshal(m)
	if err != nil {
		return nil, err
	}
	return append(
		[]byte("# Bluesky cross-post settings for this site (written by the app; see ADR 0055)\n"),
		out...), nil
}

// loadBluesky reads the settings file if the site has one.
func loadBluesky(site fs.FS, s *Schema) error {
	if _, err := fs.Stat(site, BlueskyFile); err != nil {
		return nil
	}
	data, err := readLimited(site, BlueskyFile, MaxConfigBytes)
	if err != nil {
		return fmt.Errorf("%s: %w: %w", BlueskyFile, ErrConfig, err)
	}
	b, err := ParseBluesky(data)
	if err != nil {
		return fmt.Errorf("%s: %w", BlueskyFile, err)
	}
	if err := b.validate(s.Collections); err != nil {
		return err
	}
	if b.Key == CrosspostKey {
		return fmt.Errorf(
			"%w: %s: key %q is reserved for cross-post skips",
			ErrConfig,
			BlueskyFile,
			b.Key,
		)
	}
	if s.Atproto != nil && s.Atproto.Key == b.Key {
		return fmt.Errorf(
			"%w: %s: key %q is already the atproto key",
			ErrConfig,
			BlueskyFile,
			b.Key,
		)
	}
	if s.Fediverse != nil && s.Fediverse.Key == b.Key {
		return fmt.Errorf(
			"%w: %s: key %q is already the fediverse key",
			ErrConfig,
			BlueskyFile,
			b.Key,
		)
	}
	s.Bluesky = b
	return nil
}
