package schema

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// AtprotoFile is a site's atproto settings (ADR 0016). It is separate from
// the content config so it works with any config source.
const AtprotoFile = ".pressroom/atproto.yml"

// DefaultAtprotoKey is the frontmatter key the app owns for record references.
const DefaultAtprotoKey = "atproto"

// Publish modes for a collection.
const (
	PublishAll      = "all"      // every published entry
	PublishExplicit = "explicit" // entries whose atproto key opts in
)

// Atproto is a site's atproto settings.
type Atproto struct {
	DID         string                       `json:"did"`
	Publication string                       `json:"publication"` // at:// URI of the site.standard.publication record
	URL         string                       `json:"url"`         // the deployed site, https
	Key         string                       `json:"key"`         // frontmatter key
	WellKnown   string                       `json:"wellKnown"`   // repo path of .well-known/site.standard.publication
	Collections map[string]AtprotoCollection `json:"collections"`
}

// AtprotoCollection is how one collection publishes.
type AtprotoCollection struct {
	Publish string `json:"publish"` // all or explicit
	URL     string `json:"url"`     // path pattern on the site: /blog/{slug}/
}

var (
	didPattern   = regexp.MustCompile(`^did:(plc:[a-z2-7]{24}|web:[a-zA-Z0-9.%-]+)$`)
	atURIPattern = regexp.MustCompile(
		`^at://did:[a-z]+:[a-zA-Z0-9.%:_-]+/site\.standard\.publication/[a-zA-Z0-9._:~-]{1,512}$`,
	)
	keyPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]{0,63}$`)
	urlToken   = regexp.MustCompile(`\{([a-z]+)\}`)
)

// ParseAtproto reads .pressroom/atproto.yml.
func ParseAtproto(data []byte) (*Atproto, error) {
	root, err := parseYAMLMap(data)
	if err != nil {
		return nil, err
	}
	a := &Atproto{Collections: map[string]AtprotoCollection{}}
	for key, dst := range map[string]*string{"did": &a.DID, "publication": &a.Publication, "url": &a.URL, "key": &a.Key, "wellKnown": &a.WellKnown} {
		if *dst, err = str(root, key); err != nil {
			return nil, err
		}
	}
	if a.Key == "" {
		a.Key = DefaultAtprotoKey
	}
	a.URL = strings.TrimSuffix(a.URL, "/")
	if cs := get(root, "collections"); cs != nil {
		cs = resolve(cs)
		if !isMap(cs) {
			return nil, at(cs, "collections must be a mapping of collection names")
		}
		for i := 0; i+1 < len(cs.Content); i += 2 {
			name, n := cs.Content[i].Value, resolve(cs.Content[i+1])
			if !isMap(n) {
				return nil, at(n, "collection %q must be a mapping with publish and url", name)
			}
			var c AtprotoCollection
			if c.Publish, err = str(n, "publish"); err != nil {
				return nil, err
			}
			if c.URL, err = str(n, "url"); err != nil {
				return nil, err
			}
			if c.Publish == "" {
				c.Publish = PublishAll
			}
			a.Collections[name] = c
		}
	}
	return a, nil
}

// CheckAtproto checks settings against the site's collections.
func CheckAtproto(a *Atproto, collections []Collection) error { return a.validate(collections) }

// validate checks the settings against the site's collections.
func (a *Atproto) validate(collections []Collection) error {
	bad := func(format string, args ...any) error {
		return fmt.Errorf("%w: %s: %s", ErrConfig, AtprotoFile, fmt.Sprintf(format, args...))
	}
	if !didPattern.MatchString(a.DID) {
		return bad("did must be a did:plc or did:web, got %q", a.DID)
	}
	if a.Publication != "" &&
		(!atURIPattern.MatchString(a.Publication) || !strings.HasPrefix(a.Publication, "at://"+a.DID+"/")) {
		return bad("publication must be a site.standard.publication record of %s", a.DID)
	}
	if u, err := url.Parse(a.URL); err != nil || u.Scheme != "https" || u.Host == "" ||
		u.RawQuery != "" ||
		u.Fragment != "" {
		return bad("url must be the site's https address, got %q", a.URL)
	}
	if !keyPattern.MatchString(a.Key) {
		return bad("key %q is not a usable frontmatter key", a.Key)
	}
	if a.WellKnown != "" &&
		(!fs.ValidPath(a.WellKnown) || !strings.HasSuffix(a.WellKnown, ".well-known/site.standard.publication")) {
		return bad(
			"wellKnown must be a path ending in .well-known/site.standard.publication, got %q",
			a.WellKnown,
		)
	}
	byName := map[string]Collection{}
	for _, c := range collections {
		byName[c.Name] = c
	}
	for name, c := range a.Collections {
		col, ok := byName[name]
		if !ok {
			return bad("collection %q does not exist", name)
		}
		if c.Publish != PublishAll && c.Publish != PublishExplicit {
			return bad("collection %q: publish must be all or explicit", name)
		}
		if err := checkURLPattern(c.URL, col); err != nil {
			return bad("collection %q: %v", name, err)
		}
	}
	return nil
}

// checkURLPattern accepts a site path whose tokens the collection can fill.
func checkURLPattern(p string, c Collection) error {
	if !strings.HasPrefix(p, "/") || strings.ContainsAny(p, "?#\\ ") || strings.Contains(p, "..") {
		return fmt.Errorf("url must be a path on the site starting with /, got %q", p)
	}
	if !strings.Contains(p, "{slug}") {
		return errors.New("url must contain {slug}")
	}
	for _, m := range urlToken.FindAllStringSubmatch(p, -1) {
		switch m[1] {
		case "slug", "year", "month", "day":
		default:
			return fmt.Errorf("url token {%s} is not one of {slug} {year} {month} {day}", m[1])
		}
	}
	return nil
}

// EntryURLPath fills a collection's pattern for an entry.
func EntryURLPath(pattern, slug, year, month, day string) string {
	return strings.NewReplacer("{slug}", slug, "{year}", year, "{month}", month, "{day}", day).
		Replace(pattern)
}

// MarshalAtproto writes the settings file. The file is the app's own, so it
// is written whole, keys in a fixed order.
func MarshalAtproto(a Atproto) ([]byte, error) {
	m := &yaml.Node{Kind: yaml.MappingNode}
	add := func(k string, v *yaml.Node) {
		m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: k}, v)
	}
	scalar := func(v string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Value: v} }
	add("did", scalar(a.DID))
	add("publication", scalar(a.Publication))
	add("url", scalar(a.URL))
	add("key", scalar(a.Key))
	if a.WellKnown != "" {
		add("wellKnown", scalar(a.WellKnown))
	}
	cs := &yaml.Node{Kind: yaml.MappingNode}
	names := make([]string, 0, len(a.Collections))
	for n := range a.Collections {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		c := a.Collections[n]
		cm := &yaml.Node{Kind: yaml.MappingNode, Style: yaml.FlowStyle}
		cm.Content = []*yaml.Node{
			scalar("publish"),
			scalar(c.Publish),
			scalar("url"),
			scalar(c.URL),
		}
		cs.Content = append(cs.Content, scalar(n), cm)
	}
	add("collections", cs)
	b, err := yaml.Marshal(m)
	if err != nil {
		return nil, err
	}
	return append(
		[]byte("# atproto settings for this site (written by the app; see ADR 0016)\n"),
		b...), nil
}

// loadAtproto reads the settings file if the site has one.
func loadAtproto(site fs.FS, s *Schema) error {
	if _, err := fs.Stat(site, AtprotoFile); err != nil {
		return nil
	}
	data, err := readLimited(site, AtprotoFile, MaxConfigBytes)
	if err != nil {
		return fmt.Errorf("%s: %w: %w", AtprotoFile, ErrConfig, err)
	}
	a, err := ParseAtproto(data)
	if err != nil {
		return fmt.Errorf("%s: %w", AtprotoFile, err)
	}
	if err := a.validate(s.Collections); err != nil {
		return err
	}
	s.Atproto = a
	return nil
}

// SuggestAtproto proposes settings for a site: URL patterns from collection
// folders (content/posts -> /posts/{slug}/) and the static folder for the
// well-known file.
func SuggestAtproto(site fs.FS, s Schema) Atproto {
	a := Atproto{Key: DefaultAtprotoKey, Collections: map[string]AtprotoCollection{}}
	for _, c := range s.Collections {
		last := c.Path[strings.LastIndex(c.Path, "/")+1:]
		a.Collections[c.Name] = AtprotoCollection{Publish: PublishAll, URL: "/" + last + "/{slug}/"}
	}
	a.WellKnown = ".well-known/site.standard.publication"
	for _, root := range []string{"static", "public"} {
		if st, err := fs.Stat(site, root); err == nil && st.IsDir() {
			a.WellKnown = root + "/.well-known/site.standard.publication"
			break
		}
	}
	return a
}
