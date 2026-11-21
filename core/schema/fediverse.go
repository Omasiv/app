package schema

import (
	"fmt"
	"io/fs"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// FediverseFile is a site's fediverse settings (ADR 0054). Like atproto's it
// is separate from the content config so it works with any config source.
const FediverseFile = ".pressroom/fediverse.yml"

// DefaultFediverseKey is the frontmatter key the app owns for a post's link.
const DefaultFediverseKey = "fediverse"

// DefaultFediverseTemplate is the post text when a collection sets none.
const DefaultFediverseTemplate = "{title}\n\n{url}"

// Per-collection posting modes and visibilities.
const (
	FediversePostExplicit = "explicit" // only entries the user posts from the editor
	FediversePostAuto     = "auto"     // every published entry that is not skipped (ADR 0056)
	FediversePostOff      = "off"
	VisibilityPublic      = "public"
	VisibilityUnlisted    = "unlisted"
)

// Fediverse is a site's fediverse settings.
type Fediverse struct {
	Acct        string                         `json:"acct"`     // the account, alice@example.social
	Instance    string                         `json:"instance"` // its server, https origin
	URL         string                         `json:"url"`      // the deployed site, https
	Key         string                         `json:"key"`      // frontmatter key
	Collections map[string]FediverseCollection `json:"collections"`
}

// FediverseCollection is how one collection posts.
type FediverseCollection struct {
	Post       string `json:"post"`       // explicit or off
	URL        string `json:"url"`        // path pattern on the site: /blog/{slug}/
	Template   string `json:"template"`   // {title} {url} {summary} {tags}
	Visibility string `json:"visibility"` // public or unlisted
}

var fediverseToken = regexp.MustCompile(`\{([A-Za-z_][A-Za-z0-9_]*)\}`)

// CheckTemplateTokens: a post template may use {title} {url} {summary} {body}
// {tags} {date}, or the name of one of the collection's fields.
func CheckTemplateTokens(template string, col Collection) error {
	for _, m := range fediverseToken.FindAllStringSubmatch(template, -1) {
		switch m[1] {
		case "title", "url", "summary", "body", "tags", "date":
			continue
		}
		known := false
		for _, f := range col.Fields {
			known = known || f.Name == m[1]
		}
		if !known {
			return fmt.Errorf(
				"template token {%s} is not {title} {url} {summary} {body} {tags} {date} or a field of the collection",
				m[1],
			)
		}
	}
	return nil
}

// ParseFediverse reads .pressroom/fediverse.yml.
func ParseFediverse(data []byte) (*Fediverse, error) {
	root, err := parseYAMLMap(data)
	if err != nil {
		return nil, err
	}
	f := &Fediverse{Collections: map[string]FediverseCollection{}}
	for key, dst := range map[string]*string{"acct": &f.Acct, "instance": &f.Instance, "url": &f.URL, "key": &f.Key} {
		if *dst, err = str(root, key); err != nil {
			return nil, err
		}
	}
	if f.Key == "" {
		f.Key = DefaultFediverseKey
	}
	f.Instance = strings.TrimSuffix(f.Instance, "/")
	f.URL = strings.TrimSuffix(f.URL, "/")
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
					"collection %q must be a mapping with post, template and visibility",
					name,
				)
			}
			var c FediverseCollection
			for key, dst := range map[string]*string{"post": &c.Post, "url": &c.URL, "template": &c.Template, "visibility": &c.Visibility} {
				if *dst, err = str(n, key); err != nil {
					return nil, err
				}
			}
			if c.Post == "" {
				c.Post = FediversePostOff
			}
			if c.Template == "" {
				c.Template = DefaultFediverseTemplate
			}
			if c.Visibility == "" {
				c.Visibility = VisibilityPublic
			}
			f.Collections[name] = c
		}
	}
	return f, nil
}

// CheckFediverse checks settings against the site's collections.
func CheckFediverse(f *Fediverse, collections []Collection) error { return f.validate(collections) }

func (f *Fediverse) validate(collections []Collection) error {
	bad := func(format string, args ...any) error {
		return fmt.Errorf("%w: %s: %s", ErrConfig, FediverseFile, fmt.Sprintf(format, args...))
	}
	if f.Acct == "" || strings.ContainsAny(f.Acct, " \t\n") {
		return bad("acct must be the account, like alice@example.social, got %q", f.Acct)
	}
	if u, err := url.Parse(f.Instance); err != nil || u.Scheme != "https" || u.Host == "" ||
		(u.Path != "" && u.Path != "/") ||
		u.RawQuery != "" ||
		u.Fragment != "" {
		return bad("instance must be the server's https address, got %q", f.Instance)
	}
	if u, err := url.Parse(f.URL); err != nil || u.Scheme != "https" || u.Host == "" ||
		u.RawQuery != "" ||
		u.Fragment != "" {
		return bad("url must be the site's https address, got %q", f.URL)
	}
	if !keyPattern.MatchString(f.Key) {
		return bad("key %q is not a usable frontmatter key", f.Key)
	}
	byName := map[string]Collection{}
	for _, c := range collections {
		byName[c.Name] = c
	}
	for name, c := range f.Collections {
		col, ok := byName[name]
		if !ok {
			return bad("collection %q does not exist", name)
		}
		if c.Post != FediversePostExplicit && c.Post != FediversePostAuto &&
			c.Post != FediversePostOff {
			return bad("collection %q: post must be explicit, auto or off", name)
		}
		if c.Visibility != VisibilityPublic && c.Visibility != VisibilityUnlisted {
			return bad("collection %q: visibility must be public or unlisted", name)
		}
		if c.URL != "" || c.Post != FediversePostOff {
			if err := checkURLPattern(c.URL, col); err != nil {
				return bad("collection %q: %v", name, err)
			}
		}
		if !strings.Contains(c.Template, "{url}") {
			return bad("collection %q: template must contain {url}", name)
		}
		if err := CheckTemplateTokens(c.Template, col); err != nil {
			return bad("collection %q: %v", name, err)
		}
	}
	return nil
}

// MarshalFediverse writes the settings file. The file is the app's own, so it
// is written whole, keys in a fixed order.
func MarshalFediverse(f Fediverse) ([]byte, error) {
	m := &yaml.Node{Kind: yaml.MappingNode}
	add := func(k string, v *yaml.Node) {
		m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: k}, v)
	}
	scalar := func(v string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Value: v} }
	add("acct", scalar(f.Acct))
	add("instance", scalar(f.Instance))
	add("url", scalar(f.URL))
	add("key", scalar(f.Key))
	cs := &yaml.Node{Kind: yaml.MappingNode}
	names := make([]string, 0, len(f.Collections))
	for n := range f.Collections {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		c := f.Collections[n]
		cm := &yaml.Node{Kind: yaml.MappingNode, Style: yaml.FlowStyle}
		post := scalar(c.Post)
		if c.Post == FediversePostOff {
			post.Style = yaml.DoubleQuotedStyle // a bare off is a boolean in YAML 1.1
		}
		cm.Content = []*yaml.Node{scalar("post"), post}
		if c.URL != "" {
			cm.Content = append(cm.Content, scalar("url"), scalar(c.URL))
		}
		cm.Content = append(
			cm.Content,
			scalar("template"),
			scalar(c.Template),
			scalar("visibility"),
			scalar(c.Visibility),
		)
		cs.Content = append(cs.Content, scalar(n), cm)
	}
	add("collections", cs)
	b, err := yaml.Marshal(m)
	if err != nil {
		return nil, err
	}
	return append(
		[]byte("# fediverse settings for this site (written by the app; see ADR 0054)\n"),
		b...), nil
}

// loadFediverse reads the settings file if the site has one.
func loadFediverse(site fs.FS, s *Schema) error {
	if _, err := fs.Stat(site, FediverseFile); err != nil {
		return nil
	}
	data, err := readLimited(site, FediverseFile, MaxConfigBytes)
	if err != nil {
		return fmt.Errorf("%s: %w: %w", FediverseFile, ErrConfig, err)
	}
	f, err := ParseFediverse(data)
	if err != nil {
		return fmt.Errorf("%s: %w", FediverseFile, err)
	}
	if err := f.validate(s.Collections); err != nil {
		return err
	}
	if f.Key == CrosspostKey {
		return fmt.Errorf(
			"%w: %s: key %q is reserved for cross-post skips",
			ErrConfig,
			FediverseFile,
			f.Key,
		)
	}
	if s.Atproto != nil && s.Atproto.Key == f.Key {
		return fmt.Errorf(
			"%w: %s: key %q is already the atproto key",
			ErrConfig,
			FediverseFile,
			f.Key,
		)
	}
	s.Fediverse = f
	return nil
}
