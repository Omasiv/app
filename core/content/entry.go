package content

import (
	"errors"
	"fmt"
	"io/fs"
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

// Entry is one entry, opened for reading or editing.
type Entry struct {
	Ref    Ref            `json:"ref"`
	Slug   string         `json:"slug"`
	Fields map[string]any `json:"fields"`
	Keys   []string       `json:"keys"` // field names in file order
	Body   string         `json:"body"`
	Format schema.Format  `json:"format"`
	// Source is "draft" when the entry's draft is shown, else "main".
	Source string `json:"source"`
	// Base is the revision the entry was read at: the draft's tip, or the publish revision. Pass it back
	// with an edit so the save can tell whether the entry changed since.
	Base     string `json:"base"`
	ReadOnly bool   `json:"readOnly"`
	// ReadOnlyReason says why when ReadOnly: "JSON front matter" or "MDX file".
	ReadOnlyReason string `json:"readOnlyReason,omitempty"`
	// Pending is "delete" when a draft deletes the entry; it is then shown as on the publish branch, read-only.
	Pending string `json:"pending,omitempty"`
	// Locked are the lists and mappings that can't be changed safely, and why: frontmatter.LockedComments or LockedLayout.
	Locked map[string]string `json:"locked,omitempty"`
}

// Open reads entry p of collection c as the snapshot shows it.
func Open(snap Snapshot, c schema.Collection, p string) (Entry, error) {
	p, err := CheckPath(c, p)
	if err != nil {
		return Entry{}, err
	}
	src, source, base := snap.Main, "main", snap.Rev
	if err := snap.Ensure(p); err != nil {
		return Entry{}, err
	}
	pending := ""
	if d, has := snap.owner(p); has {
		switch {
		case deletedIn(d, p):
			pending = "delete" // read from main; the draft's deletion is shown, not edited
		default:
			src, source, base = d.FS, "draft", d.Tip.String()
		}
	}
	out, err := readEntry(c, p, src)
	if err != nil {
		return Entry{}, err
	}
	out.Source, out.Base = source, base
	if pending != "" {
		out.Pending, out.ReadOnly, out.ReadOnlyReason = pending, true, "a draft deletes this entry"
	}
	return out, nil
}

// readEntry parses entry p from src.
func readEntry(c schema.Collection, p string, src fs.FS) (Entry, error) {
	data, err := fs.ReadFile(src, p)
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
		ReadOnly: doc.Format() == frontmatter.JSON || mdxRefused(p),
		Locked:   doc.Locked(),
	}
	switch {
	case doc.Format() == frontmatter.JSON:
		out.ReadOnlyReason = "JSON front matter"
	case mdxRefused(p):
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

// CollectionNamed returns the collection called name from cs, or a notFound error. It is for a schema the caller has
// already loaded; FindCollection loads one itself.
func CollectionNamed(cs []schema.Collection, name string) (schema.Collection, error) {
	for _, c := range cs {
		if c.Name == name {
			return c, nil
		}
	}
	return schema.Collection{}, fmt.Errorf("content: no collection %q: %w", name, repo.ErrNotFound)
}

// CollectionOf returns the collection whose folder holds the file at p, the deepest when folders nest, or notFound. A map
// knows a post by its path alone (ADR 0172).
func CollectionOf(cs []schema.Collection, p string) (schema.Collection, error) {
	found, depth := -1, -1
	for i, c := range cs {
		if (c.Path == "" || strings.HasPrefix(p, c.Path+"/")) && len(c.Path) > depth {
			found, depth = i, len(c.Path)
		}
	}
	if found < 0 {
		return schema.Collection{}, fmt.Errorf("content: no collection holds %q: %w", p, repo.ErrNotFound)
	}
	return cs[found], nil
}

// LinkField reads one value of a link the app keeps in an entry's front matter: the map at key, its field name. ""
// when the entry has no such link or the field is not text.
func LinkField(fields map[string]any, key, name string) string {
	m, _ := fields[key].(map[string]any)
	s, _ := m[name].(string)
	return s
}
