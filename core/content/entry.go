package content

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/Omasiv/app/core/frontmatter"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

// Ref names one entry: its collection and its path in the site.
type Ref struct {
	Collection string `json:"collection"`
	Path       string `json:"path"`
}

// Entry is one entry, opened for reading.
type Entry struct {
	Ref      Ref            `json:"ref"`
	Slug     string         `json:"slug"`
	Fields   map[string]any `json:"fields"`
	Keys     []string       `json:"keys"` // field names in file order
	Body     string         `json:"body"`
	Format   schema.Format  `json:"format"`
	ReadOnly bool           `json:"readOnly"`
	// ReadOnlyReason says why when ReadOnly: "JSON front matter" or "MDX file".
	ReadOnlyReason string `json:"readOnlyReason,omitempty"`
}

// Open reads entry p of collection c from site. p is checked with CheckPath first.
func Open(site fs.FS, c schema.Collection, p string) (Entry, error) {
	p, err := CheckPath(c, p)
	if err != nil {
		return Entry{}, err
	}
	data, err := fs.ReadFile(site, p)
	if errors.Is(err, fs.ErrNotExist) {
		return Entry{}, fmt.Errorf("content: entry %s: %w", p, repo.ErrNotFound)
	}
	if err != nil {
		return Entry{}, err
	}
	doc, err := frontmatter.Parse(data)
	if err != nil {
		return Entry{}, fmt.Errorf("content: entry %s: %w", p, err)
	}
	out := Entry{
		Ref:      Ref{Collection: c.Name, Path: p},
		Slug:     Slug(p),
		Fields:   doc.Fields(),
		Keys:     doc.Keys(),
		Body:     string(doc.Body()),
		Format:   entryFormat(doc.Format(), c.Format),
		ReadOnly: doc.Format() == frontmatter.JSON || strings.EqualFold(path.Ext(p), ".mdx"),
	}
	switch {
	case doc.Format() == frontmatter.JSON:
		out.ReadOnlyReason = "JSON front matter"
	case strings.EqualFold(path.Ext(p), ".mdx"):
		out.ReadOnlyReason = "MDX file"
	}
	if out.Keys == nil {
		out.Keys = []string{}
	}
	return out, nil
}

// entryFormat maps a file's frontmatter syntax to a schema format; a file with no frontmatter takes the
// collection's.
func entryFormat(f frontmatter.Format, fallback schema.Format) schema.Format {
	switch f {
	case frontmatter.YAML:
		return schema.YAMLFrontmatter
	case frontmatter.TOML:
		return schema.TOMLFrontmatter
	case frontmatter.JSON:
		return schema.JSONFrontmatter
	}
	if fallback == "" {
		return schema.YAMLFrontmatter
	}
	return fallback
}

// FindCollection loads the site's schema and returns the named collection, or notFound.
func FindCollection(site fs.FS, name string) (schema.Collection, error) {
	sch, err := schema.Load(site)
	if err != nil {
		return schema.Collection{}, err
	}
	for _, c := range sch.Collections {
		if c.Name == name {
			return c, nil
		}
	}
	return schema.Collection{}, fmt.Errorf("content: collection %q: %w", name, repo.ErrNotFound)
}
