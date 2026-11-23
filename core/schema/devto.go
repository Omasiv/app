package schema

import (
	"fmt"
	"io/fs"
	"net/url"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// DevtoFile is a site's dev.to cross-posting settings (ADR 0059): the app's
// own file, like the other destinations'.
const DevtoFile = ".pressroom/devto.yml"

// DefaultDevtoKey is the frontmatter key the app owns for an article's link.
const DefaultDevtoKey = "devto"

// Per-collection posting modes (shared with the other destinations).
const (
	DevtoPostExplicit = FediversePostExplicit
	DevtoPostAuto     = FediversePostAuto
	DevtoPostOff      = FediversePostOff
)

// Devto is a site's dev.to cross-posting settings. Account names the dev.to
// user it posts as; each device signs in to that account with its own key.
type Devto struct {
	Account     string                     `json:"account"` // dev.to username; "" = the device's only account
	URL         string                     `json:"url"`     // the deployed site, https
	Key         string                     `json:"key"`     // frontmatter key
	Collections map[string]DevtoCollection `json:"collections"`
}

// DevtoCollection is how one collection posts. Nothing is sent that is not
// asked for: without Publish the article is a draft on dev.to.
type DevtoCollection struct {
	Post    string `json:"post"`    // explicit, auto or off
	URL     string `json:"url"`     // path pattern on the site: /blog/{slug}/
	Publish bool   `json:"publish"` // publish at once instead of saving a draft
	Tags    bool   `json:"tags"`    // send the entry's tags
	Cover   bool   `json:"cover"`   // send the entry's image as the cover
}

// ParseDevto reads .pressroom/devto.yml.
func ParseDevto(data []byte) (*Devto, error) {
	root, err := parseYAMLMap(data)
	if err != nil {
		return nil, err
	}
	d := &Devto{Collections: map[string]DevtoCollection{}}
	for key, dst := range map[string]*string{"account": &d.Account, "url": &d.URL, "key": &d.Key} {
		if *dst, err = str(root, key); err != nil {
			return nil, err
		}
	}
	if d.Key == "" {
		d.Key = DefaultDevtoKey
	}
	d.URL = strings.TrimSuffix(d.URL, "/")
	d.Account = strings.TrimPrefix(strings.TrimSpace(d.Account), "@")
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
					"collection %q must be a mapping with post, url, publish, tags and cover",
					name,
				)
			}
			var c DevtoCollection
			for key, dst := range map[string]*string{"post": &c.Post, "url": &c.URL} {
				if *dst, err = str(n, key); err != nil {
					return nil, err
				}
			}
			for key, dst := range map[string]*bool{
				"publish": &c.Publish, "tags": &c.Tags, "cover": &c.Cover,
			} {
				if v := get(n, key); v != nil {
					if err := resolve(v).Decode(dst); err != nil {
						return nil, at(v, "%s must be true or false", key)
					}
				}
			}
			if c.Post == "" {
				c.Post = DevtoPostOff
			}
			d.Collections[name] = c
		}
	}
	return d, nil
}

// CheckDevto checks settings against the site's collections.
func CheckDevto(d *Devto, collections []Collection) error { return d.validate(collections) }

func (d *Devto) validate(collections []Collection) error {
	bad := func(format string, args ...any) error {
		return fmt.Errorf("%w: %s: %s", ErrConfig, DevtoFile, fmt.Sprintf(format, args...))
	}
	if u, err := url.Parse(d.URL); err != nil || !httpsURL(d.URL) || u.RawQuery != "" {
		return bad("url must be the site's https address, got %q", d.URL)
	}
	if !keyPattern.MatchString(d.Key) {
		return bad("key %q is not a usable frontmatter key", d.Key)
	}
	if strings.ContainsAny(d.Account, " \t\n/@") {
		return bad("account must be a dev.to username, got %q", d.Account)
	}
	byName := map[string]Collection{}
	for _, c := range collections {
		byName[c.Name] = c
	}
	for name, c := range d.Collections {
		col, ok := byName[name]
		if !ok {
			return bad("collection %q does not exist", name)
		}
		if c.Post != DevtoPostExplicit && c.Post != DevtoPostAuto && c.Post != DevtoPostOff {
			return bad("collection %q: post must be explicit, auto or off", name)
		}
		// The canonical link needs the entry's address, so a posting collection needs a pattern.
		if c.URL != "" || c.Post != DevtoPostOff {
			if err := checkURLPattern(c.URL, col); err != nil {
				return bad("collection %q: %v", name, err)
			}
		}
	}
	return nil
}

// MarshalDevto writes the settings as the app's file.
func MarshalDevto(d Devto) ([]byte, error) {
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
	if d.Account != "" {
		add("account", scalar(d.Account))
	}
	add("url", scalar(d.URL))
	add("key", scalar(d.Key))
	cs := &yaml.Node{Kind: yaml.MappingNode}
	names := make([]string, 0, len(d.Collections))
	for n := range d.Collections {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		c := d.Collections[n]
		cm := &yaml.Node{Kind: yaml.MappingNode, Style: yaml.FlowStyle}
		post := scalar(c.Post)
		if c.Post == DevtoPostOff {
			post.Style = yaml.DoubleQuotedStyle // a bare off is a boolean in YAML 1.1
		}
		cm.Content = []*yaml.Node{scalar("post"), post}
		if c.URL != "" {
			cm.Content = append(cm.Content, scalar("url"), scalar(c.URL))
		}
		cm.Content = append(
			cm.Content,
			scalar("publish"), boolean(c.Publish),
			scalar("tags"), boolean(c.Tags),
			scalar("cover"), boolean(c.Cover),
		)
		cs.Content = append(cs.Content, scalar(n), cm)
	}
	add("collections", cs)
	out, err := yaml.Marshal(root)
	if err != nil {
		return nil, err
	}
	return append(
		[]byte("# dev.to cross-post settings for this site (written by the app; see ADR 0059)\n"),
		out...), nil
}

// loadDevto reads the settings file if the site has one.
func loadDevto(site fs.FS, s *Schema) error {
	if _, err := fs.Stat(site, DevtoFile); err != nil {
		return nil
	}
	data, err := readLimited(site, DevtoFile, MaxConfigBytes)
	if err != nil {
		return fmt.Errorf("%s: %w: %w", DevtoFile, ErrConfig, err)
	}
	d, err := ParseDevto(data)
	if err != nil {
		return fmt.Errorf("%s: %w", DevtoFile, err)
	}
	if err := d.validate(s.Collections); err != nil {
		return err
	}
	if d.Key == CrosspostKey {
		return fmt.Errorf(
			"%w: %s: key %q is reserved for cross-post skips",
			ErrConfig,
			DevtoFile,
			d.Key,
		)
	}
	if o := s.KeyOwner(d.Key, "devto"); o != "" {
		return fmt.Errorf("%w: %s: key %q is already the %s key", ErrConfig, DevtoFile, d.Key, o)
	}
	s.Devto = d
	return nil
}
