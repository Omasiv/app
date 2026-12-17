package standardsite

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/Omasiv/app/core/repo"
)

// SettingsFile is the site's atproto settings, committed in the repo. It is separate from the
// content config, so it works with any config source.
const SettingsFile = ".omasiv/atproto.yml"

// DefaultKey is the frontmatter key the app owns for an entry's record references.
const DefaultKey = "atproto"

// Publish modes for a collection.
const (
	// PublishAll: every published entry is a document, unless it opts out.
	PublishAll = "all"
	// PublishExplicit: an entry is a document only once it opts in.
	PublishExplicit = "explicit"
)

// Settings is a site's atproto settings.
type Settings struct {
	DID         string                `yaml:"did"`
	Publication string                `yaml:"publication"` // at:// URI of the site.standard.publication record
	URL         string                `yaml:"url"`         // the deployed site, https
	Key         string                `yaml:"key"`         // the frontmatter key
	WellKnown   string                `yaml:"wellKnown"`   // repo path of the publication's well-known file
	Collections map[string]Collection `yaml:"collections"`
}

// Collection is how one collection publishes.
type Collection struct {
	Publish string `yaml:"publish"` // all or explicit
	URL     string `yaml:"url"`     // path pattern on the site, e.g. /blog/{slug}/
}

var (
	didPattern = regexp.MustCompile(`^did:(plc:[a-z2-7]{24}|web:[a-zA-Z0-9.%-]+)$`)
	atURI      = regexp.MustCompile(`^at://did:[a-z]+:[a-zA-Z0-9.%:_-]+/site\.standard\.publication/[a-zA-Z0-9._:~-]{1,512}$`)
	keyPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]{0,63}$`)
)

// ParseSettings reads the settings file. Missing fields take their defaults; Validate checks them
// against the site's collections.
func ParseSettings(data []byte) (Settings, error) {
	var s Settings
	if err := yaml.Unmarshal(data, &s); err != nil {
		return Settings{}, invalid("the settings file is not valid YAML: " + err.Error())
	}
	if s.Key == "" {
		s.Key = DefaultKey
	}
	s.URL = strings.TrimSuffix(s.URL, "/")
	for name, c := range s.Collections {
		if c.Publish == "" {
			c.Publish = PublishAll
			s.Collections[name] = c
		}
	}
	return s, nil
}

// MarshalSettings writes the settings file, collections in name order.
func MarshalSettings(s Settings) ([]byte, error) {
	body, err := yaml.Marshal(s)
	if err != nil {
		return nil, err
	}
	return append([]byte("# atproto settings for this site (written by the app; see ADR 0016)\n"), body...), nil
}

// Validate checks the settings against the site's collection names. A failure names the field.
func (s Settings) Validate(collections []string) error {
	known := map[string]bool{}
	for _, c := range collections {
		known[c] = true
	}
	switch {
	case !didPattern.MatchString(s.DID):
		return invalid(fmt.Sprintf("did must be a did:plc or did:web, got %q", s.DID))
	case s.Publication != "" && (!atURI.MatchString(s.Publication) || !strings.HasPrefix(s.Publication, "at://"+s.DID+"/")):
		return invalid("publication must be a site.standard.publication record of " + s.DID)
	case !secureOrigin(s.URL):
		return invalid(fmt.Sprintf("url must be the site's https address, got %q", s.URL))
	case !keyPattern.MatchString(s.Key):
		return invalid(fmt.Sprintf("key %q is not a usable frontmatter key", s.Key))
	case s.WellKnown != "" && (!strings.HasSuffix(s.WellKnown, ".well-known/site.standard.publication") ||
		strings.Contains(s.WellKnown, "..") || strings.HasPrefix(s.WellKnown, "/")):
		return invalid("wellKnown must be a path ending in .well-known/site.standard.publication")
	}
	names := make([]string, 0, len(s.Collections))
	for name := range s.Collections {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		c := s.Collections[name]
		switch {
		case !known[name]:
			return invalid(fmt.Sprintf("collection %q does not exist", name))
		case c.Publish != PublishAll && c.Publish != PublishExplicit:
			return invalid(fmt.Sprintf("collection %q: publish must be all or explicit", name))
		}
		if err := CheckURLPattern(c.URL); err != nil {
			return invalid(fmt.Sprintf("collection %q: %v", name, err))
		}
	}
	return nil
}

// CheckURLPattern accepts a site path that holds {slug} and no query, fragment or traversal.
func CheckURLPattern(p string) error {
	switch {
	case !strings.HasPrefix(p, "/"), strings.ContainsAny(p, "?#\\ "), strings.Contains(p, ".."):
		return errors.New("url must be a path on the site starting with /")
	case !strings.Contains(p, "{slug}"):
		return errors.New("url must contain {slug}")
	}
	return nil
}

// ExpandPath fills a collection's pattern for an entry: {slug}, and {year}, {month}, {day} from when
// the entry was published, in UTC.
func ExpandPath(pattern, slug string, when time.Time) string {
	when = when.UTC()
	return strings.NewReplacer(
		"{slug}", slug,
		"{year}", when.Format("2006"),
		"{month}", when.Format("01"),
		"{day}", when.Format("02"),
	).Replace(pattern)
}

// Enabled reports whether a collection publishes at all.
func (s Settings) Enabled(collection string) bool {
	_, ok := s.Collections[collection]
	return ok
}

// WellKnownBody is the text of the well-known file: the publication's URI, which the site serves at
// /.well-known/site.standard.publication so readers can find the publication from its domain.
func (s Settings) WellKnownBody() string { return s.Publication }

func secureOrigin(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Host != "" && u.RawQuery == "" && u.Fragment == "" && u.User == nil
}

// invalid is a settings or input error, with the core's code.
func invalid(msg string) error {
	return &repo.Error{Code: repo.CodeInvalid, Err: errString(msg)}
}

type errString string

func (e errString) Error() string { return string(e) }
