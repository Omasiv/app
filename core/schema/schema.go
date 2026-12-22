// Package schema loads omasiv.yml, .pages.yml and Decap/Sveltia config.yml into one Schema, and infers a schema for unconfigured sites.
package schema

import (
	"errors"
	"fmt"
	"github.com/Omasiv/app/core/standardsite"
	"io/fs"
	"regexp"
	"strings"
	"unicode"
)

// FieldType says how a field is edited and stored.
type FieldType string

const (
	String   FieldType = "string"
	Text     FieldType = "text"     // multi-line plain text
	Markdown FieldType = "markdown" // a field named "body" of this type is the file body
	Number   FieldType = "number"
	Boolean  FieldType = "boolean"
	Date     FieldType = "date"
	DateTime FieldType = "datetime"
	Select   FieldType = "select" // one of Options
	List     FieldType = "list"   // items of type Of
	Image    FieldType = "image"
	Object   FieldType = "object"   // nested Fields
	Raw      FieldType = "raw"      // not understood: edited as raw YAML
	Relation FieldType = "relation" // another entry, by its repository path; To names its collection
	Ref      FieldType = "ref"      // a key in a data file: File, and Key for the top-level key that holds the records
)

var fieldTypes = map[FieldType]bool{
	String: true, Text: true, Markdown: true, Number: true, Boolean: true, Date: true,
	DateTime: true, Select: true, List: true, Image: true, Object: true, Raw: true, Relation: true, Ref: true,
}

// Field is one editable value of an entry.
type Field struct {
	Name     string    `json:"name"`
	Label    string    `json:"label,omitempty"`
	Type     FieldType `json:"type"`
	Required bool      `json:"required,omitempty"`
	// Rules (ADR 0033). An empty or missing value passes all of them but Required.
	Min     *float64 `json:"min,omitempty"`     // string, text: at least this many characters; number: at least this; list: at least this many items
	Max     *float64 `json:"max,omitempty"`     // as Min, at most
	Pattern string   `json:"pattern,omitempty"` // string, text: a Go (RE2) expression the value must match (whole, unless Partial)
	// Partial: the pattern may match anywhere in the value. Decap and Pages CMS read their patterns that way (ADR 0081).
	Partial bool      `json:"partial,omitempty"`
	Unique  bool      `json:"unique,omitempty"`  // string, number: no other entry of the collection has the same value
	Message string    `json:"message,omitempty"` // replaces the default wording of this field's rules
	Options []string  `json:"options,omitempty"` // select
	Of      FieldType `json:"of,omitempty"`      // list: the item type
	Fields  []Field   `json:"fields,omitempty"`  // object, or a list of objects
	Media   string    `json:"media,omitempty"`   // image or markdown: the media target new images go to; "" = the default
	To      string    `json:"to,omitempty"`      // relation (or a list of them): the collection the entries are in
	File    string    `json:"file,omitempty"`    // ref (or a list of them): the data file, a path in the site
	Key     string    `json:"key,omitempty"`     // ref: the top-level key of the file that holds the records; "" = the file itself
}

// Format is how a collection's files store their fields.
type Format string

const (
	YAMLFrontmatter Format = "yaml-frontmatter"
	TOMLFrontmatter Format = "toml-frontmatter"
	JSONFrontmatter Format = "json-frontmatter"
)

// Collection is a folder of entries that share fields.
type Collection struct {
	Name     string  `json:"name"`
	Label    string  `json:"label,omitempty"`
	Icon     string  `json:"icon,omitempty"`     // sidebar icon name; "" = chosen from the name. Unknown names are ignored by the interface
	Path     string  `json:"path"`               // folder, slash-separated, no leading or trailing slash
	Filename string  `json:"filename"`           // pattern for new files; tokens {slug} {year} {month} {day}
	URL      string  `json:"url,omitempty"`      // page address rule, e.g. "/posts/{slug}/"; "" = none set
	URLGuess string  `json:"urlGuess,omitempty"` // set by Load when URL is "" and a rule can be inferred; never written
	Format   Format  `json:"format"`
	Fields   []Field `json:"fields"`
	// View sets up the entry list (nil = the default list: the tags as columns).
	View *ListView `json:"view,omitempty"`
}

// Source says where a schema came from.
type Source string

const (
	SourceOmasiv   Source = "omasiv.yml"
	SourcePagesCMS Source = ".pages.yml"
	SourceDecap    Source = "decap"
	SourceInferred Source = "inferred"
)

// Schema describes a site's content.
type Schema struct {
	Source      Source       `json:"source"`
	SourcePath  string       `json:"sourcePath,omitempty"` // the config file read
	Generator   string       `json:"generator,omitempty"`  // adapter name, when inferred
	Collections []Collection `json:"collections"`
	Files       []File       `json:"files"`           // single files: pages and data files
	Media       []Media      `json:"media,omitempty"` // the first is the default; none: the site has no media folder known
	// Public is the folder the site serves from its root, "." for the root itself (ADR 0211). omasiv.yml's public
	// key sets it; otherwise it is guessed, and PublicInferred is true.
	Public         string   `json:"public,omitempty"`
	PublicInferred bool     `json:"publicInferred,omitempty"`
	Warnings       []string `json:"warnings,omitempty"` // things skipped or not understood
	// Atproto is the site's atproto publishing settings, read by standardsite; nil when atproto is off.
	Atproto *standardsite.Settings `json:"atproto,omitempty"`
	// Cross-posting settings per destination, nil when the site does not post there (ADR 0055-0058).
	Bluesky   *Bluesky   `json:"bluesky,omitempty"`
	Fediverse *Fediverse `json:"fediverse,omitempty"`
	Micropub  *Micropub  `json:"micropub,omitempty"`
	Devto     *Devto     `json:"devto,omitempty"`
	// Each section's *Error is set when its file exists but is invalid, and the section is nil. An invalid
	// file never stops the schema from loading, so the editor still opens.
	AtprotoError   string `json:"atprotoError,omitempty"`
	FediverseError string `json:"fediverseError,omitempty"`
	BlueskyError   string `json:"blueskyError,omitempty"`
	MicropubError  string `json:"micropubError,omitempty"`
	DevtoError     string `json:"devtoError,omitempty"`
}

// ErrConfig: a config file is not valid.
var ErrConfig = errors.New("schema: invalid config")

// ErrInfer: an adapter proposed a schema that cannot be used.
var ErrInfer = errors.New("schema: inference failed")

const maxFieldDepth = 5

// Validate checks that the schema is usable: names present and unique, paths
// inside the site, field types known.
func (s Schema) Validate() error {
	if err := validateMedia(s.Media); err != nil {
		return err
	}
	targets := map[string]bool{}
	for _, m := range s.Media {
		targets[m.Name] = true
	}
	var checkMedia func(c string, fs []Field) error
	checkMedia = func(c string, fs []Field) error {
		for _, f := range fs {
			if f.Media != "" && !targets[f.Media] {
				return fmt.Errorf(
					"%w: collection %q: field %q: no media target named %q",
					ErrConfig,
					c,
					f.Name,
					f.Media,
				)
			}
			if err := checkMedia(c, f.Fields); err != nil {
				return err
			}
		}
		return nil
	}
	for _, c := range s.Collections {
		if err := checkMedia(c.Name, c.Fields); err != nil {
			return err
		}
	}
	if err := validateFiles(s.Files); err != nil {
		return err
	}
	names := map[string]bool{}
	for _, c := range s.Collections {
		if c.Name == "" {
			return fmt.Errorf("%w: a collection has no name", ErrConfig)
		}
		if strings.HasPrefix(c.Name, "_") {
			return fmt.Errorf(
				"%w: collection %q: names starting with \"_\" are reserved",
				ErrConfig,
				c.Name,
			)
		}
		if names[c.Name] {
			return fmt.Errorf("%w: two collections are named %q", ErrConfig, c.Name)
		}
		names[c.Name] = true
		if c.Path == "" || strings.HasPrefix(c.Path, "/") {
			return fmt.Errorf(
				"%w: collection %q: path must be a folder inside the site, got %q",
				ErrConfig,
				c.Name,
				c.Path,
			)
		}
		for _, part := range strings.Split(c.Path, "/") {
			if part == ".." {
				return fmt.Errorf(
					"%w: collection %q: path %q leaves the site",
					ErrConfig,
					c.Name,
					c.Path,
				)
			}
		}
		// The path is handed to an fs.FS and to git trees as it is, so it is
		// refused rather than cleaned: no "." or empty parts, no backslashes.
		if c.Path == "." || !fs.ValidPath(c.Path) || strings.Contains(c.Path, `\`) {
			return fmt.Errorf(
				"%w: collection %q: path must be a folder inside the site, written with single forward slashes, got %q",
				ErrConfig,
				c.Name,
				c.Path,
			)
		}
		if c.Filename != "" && (!fs.ValidPath(c.Filename) || strings.Contains(c.Filename, `\`)) {
			return fmt.Errorf(
				"%w: collection %q: filename %q must name a file inside the collection's folder",
				ErrConfig,
				c.Name,
				c.Filename,
			)
		}
		switch c.Format {
		case "", YAMLFrontmatter, TOMLFrontmatter, JSONFrontmatter:
		default:
			return fmt.Errorf("%w: collection %q: unknown format %q", ErrConfig, c.Name, c.Format)
		}
		if err := validateFields(c.Fields, 1); err != nil {
			return fmt.Errorf("%w: collection %q: %v", ErrConfig, c.Name, err)
		}
	}
	var checkTargets func(c string, fs []Field) error
	checkTargets = func(c string, fs []Field) error {
		for _, f := range fs {
			if f.To != "" && !names[f.To] {
				return fmt.Errorf(
					"%w: collection %q: field %q: no collection named %q",
					ErrConfig,
					c,
					f.Name,
					f.To,
				)
			}
			if err := checkTargets(c, f.Fields); err != nil {
				return err
			}
		}
		return nil
	}
	for _, c := range s.Collections {
		if err := checkTargets(c.Name, c.Fields); err != nil {
			return err
		}
	}
	return nil
}

func validateFields(fields []Field, depth int) error {
	if depth > maxFieldDepth {
		return fmt.Errorf("fields are nested too deep (more than %d levels)", maxFieldDepth)
	}
	names := map[string]bool{}
	for _, f := range fields {
		if f.Name == "" {
			return errors.New("a field has no name")
		}
		if names[f.Name] {
			return fmt.Errorf("two fields are named %q", f.Name)
		}
		names[f.Name] = true
		if !fieldTypes[f.Type] {
			return fmt.Errorf("field %q: unknown type %q", f.Name, f.Type)
		}
		if (f.Type == Select || f.Of == Select) && len(f.Options) == 0 {
			return fmt.Errorf("field %q: a select needs options", f.Name)
		}
		if f.Of != "" && (f.Type != List || !fieldTypes[f.Of]) {
			return fmt.Errorf(
				"field %q: \"of\" must be a known type and only on a list, got %q",
				f.Name,
				f.Of,
			)
		}
		if err := validateRules(f); err != nil {
			return err
		}
		base := f.Type
		if f.Type == List && f.Of != "" {
			base = f.Of
		}
		switch {
		case base == Relation && f.To == "":
			return fmt.Errorf(
				"field %q: a relation needs \"to\", the collection its entries are in",
				f.Name,
			)
		case base != Relation && f.To != "":
			return fmt.Errorf("field %q: \"to\" is only for relations", f.Name)
		case base == Ref && f.File == "":
			return fmt.Errorf(
				"field %q: a ref needs \"file\", the data file it points into",
				f.Name,
			)
		case base == Ref && (!fs.ValidPath(f.File) || strings.Contains(f.File, `\`)):
			return fmt.Errorf(
				"field %q: file %q must be a path inside the site, written with forward slashes",
				f.Name,
				f.File,
			)
		case base != Ref && (f.File != "" || f.Key != ""):
			return fmt.Errorf("field %q: \"file\" and \"key\" are only for refs", f.Name)
		}
		if err := validateFields(f.Fields, depth+1); err != nil {
			return fmt.Errorf("field %q: %v", f.Name, err)
		}
	}
	return nil
}

// finishCollection fills in what a config may leave out.
func finishCollection(c *Collection) {
	c.Path = strings.Trim(c.Path, "/")
	if c.Filename == "" {
		c.Filename = "{slug}.md"
	}
	if c.Format == "" {
		c.Format = YAMLFrontmatter
	}
	if c.Label == "" {
		c.Label = labelFor(c.Name)
	}
	if c.Fields == nil {
		c.Fields = []Field{}
	}
	finishFields(c.Fields)
}

func finishFields(fields []Field) {
	for i := range fields {
		f := &fields[i]
		if f.Label == "" {
			f.Label = labelFor(f.Name)
		}
		if f.Type == List && f.Of == "" {
			f.Of = String
			if len(f.Fields) > 0 {
				f.Of = Object
			}
		}
		finishFields(f.Fields)
	}
}

// labelFor turns a key into words: "pubDate" -> "Pub Date", "x_legacy_id" -> "X Legacy Id".
func labelFor(name string) string {
	var words []string
	var word []rune
	flush := func() {
		if len(word) > 0 {
			word[0] = unicode.ToUpper(word[0])
			words = append(words, string(word))
			word = nil
		}
	}
	var prev rune
	for _, r := range name {
		switch {
		case r == '_' || r == '-' || r == ' ' || r == '.':
			flush()
		case unicode.IsUpper(r) && unicode.IsLower(prev):
			flush()
			word = append(word, r)
		default:
			word = append(word, r)
		}
		prev = r
	}
	flush()
	return strings.Join(words, " ")
}

// guessURL infers a page address rule from where the generators put content:
//
//	content/<section>      Hugo, Zola, Hextra…     /<section>/{slug}/
//	src/content/<section>  Astro                   /<section>/{slug}/
//	src/pages/<dir>        Astro, Eleventy         /<dir>/{slug}/
//	pages/<dir>            Next, Nuxt              /<dir>/{slug}/
//	src/<dir>              Eleventy                /<dir>/{slug}/
//	_posts                 Jekyll                  /{year}/{month}/{day}/{slug}/
//	_<name>                Jekyll collections      /<name>/{slug}/
//	content (the root)     Hugo, Zola              /{slug}/
//
// Anything else has no rule.
func guessURL(c Collection) string {
	p := strings.Trim(c.Path, "/")
	if p == "" || strings.Contains(p, "..") {
		return ""
	}
	if p == "content" {
		return "/{slug}/"
	}
	if p == "_posts" || strings.HasSuffix(p, "/_posts") {
		return "/{year}/{month}/{day}/{slug}/"
	}
	for _, prefix := range []string{"src/content/", "content/", "src/pages/", "pages/", "app/content/"} {
		if rest, ok := strings.CutPrefix(p, prefix); ok && rest != "" {
			return "/" + strings.Trim(rest, "/") + "/{slug}/"
		}
	}
	if rest, ok := strings.CutPrefix(p, "_"); ok && rest != "" && !strings.Contains(rest, "/") {
		return "/" + rest + "/{slug}/"
	}
	if rest, ok := strings.CutPrefix(p, "src/"); ok && rest != "" && !strings.HasPrefix(rest, "_") {
		return "/" + strings.Trim(rest, "/") + "/{slug}/"
	}
	return ""
}

// PageURL is the collection's page address rule: the one set, else the guess.
func (c Collection) PageURL() string {
	if c.URL != "" {
		return c.URL
	}
	return c.URLGuess
}

// finishURLs fills URLGuess for every collection without a rule.
func (s *Schema) finishURLs() {
	for i := range s.Collections {
		c := &s.Collections[i]
		c.URLGuess = ""
		if c.URL == "" {
			c.URLGuess = guessURL(*c)
		}
	}
}

// validateRules checks a field's rules make sense for its type (ADR 0033).
func validateRules(f Field) error {
	whole := func(v float64) bool { return v >= 0 && v == float64(int64(v)) }
	switch f.Type {
	case String, Text, List:
		for _, v := range []*float64{f.Min, f.Max} {
			if v != nil && !whole(*v) {
				return fmt.Errorf(
					"field %q: min and max count characters or items, so they must be whole numbers, 0 or more",
					f.Name,
				)
			}
		}
	case Number:
	default:
		if f.Min != nil || f.Max != nil {
			return fmt.Errorf(
				"field %q: min and max are for strings, numbers and lists, not %s",
				f.Name,
				f.Type,
			)
		}
	}
	if f.Min != nil && f.Max != nil && *f.Min > *f.Max {
		return fmt.Errorf("field %q: min is above max", f.Name)
	}
	if f.Pattern != "" {
		if f.Type != String && f.Type != Text {
			return fmt.Errorf("field %q: a pattern is for strings and text, not %s", f.Name, f.Type)
		}
		if _, err := regexp.Compile(f.Pattern); err != nil {
			return fmt.Errorf("field %q: the pattern is not valid: %v", f.Name, err)
		}
	}
	if f.Unique && f.Type != String && f.Type != Number {
		return fmt.Errorf("field %q: unique is for strings and numbers, not %s", f.Name, f.Type)
	}
	if f.Message != "" && !f.Required && f.Min == nil && f.Max == nil && f.Pattern == "" &&
		!f.Unique {
		return fmt.Errorf("field %q: a message needs a rule to explain", f.Name)
	}
	return nil
}
