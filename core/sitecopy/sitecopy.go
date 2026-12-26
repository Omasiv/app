// Package sitecopy copies one entry from a site into a collection of another site, as a draft (ADR 0065, 0230).
//
// Prepare reviews a copy and writes nothing. Create records the draft. Both work the copy out from the sites as they are,
// so what the review says is what is written, and Create refuses when a site has moved since the review.
package sitecopy

import (
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/links"
	"github.com/Omasiv/app/core/media"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

// Why a field is left out, or a copy is blocked. The shell has the words for them.
const (
	NoField    = "noField"    // the destination has no field of that name
	OtherType  = "otherType"  // the destination's field of that name holds another kind of value
	NoOption   = "noOption"   // the destination's field does not offer the value
	Relation   = "relation"   // it points at an entry or a data record of the source site
	Nested     = "nested"     // a group of fields, or one the app does not understand
	OwnAddress = "ownAddress" // it sets the entry's address, and the copy has its own

	BlockedFormat   = "format"   // the destination collection's files are not YAML front matter
	BlockedReadOnly = "readOnly" // the entry is one the app only reads, such as MDX
	BlockedMissing  = "missing"  // it names a file or entry that the source site does not have
	BlockedAddress  = "address"  // a link needs the source site's live address, which is not known
	BlockedPage     = "page"     // a link or picture whose full web address cannot be worked out
	BlockedDraft    = "draft"    // a picture that must stay on the source site is not published there
	BlockedSize     = "size"     // a file, or all of them, are too large
)

// maxTotal is the most the files of one copy may be together. One file may be media.MaxInput.
const maxTotal = 100 << 20

// Request names the entry to copy and where it goes.
type Request struct {
	Source           content.Snapshot
	SourceCollection string
	SourcePath       string
	// SourceURL is the source site's live address, for links back to it. "" when it is not known.
	SourceURL             string
	Destination           content.Snapshot
	DestinationCollection string
}

// Revs are the revisions a review was made against. A copy whose sites have moved on is refused.
type Revs struct {
	Source      string // the source site's publish revision
	Destination string // the destination site's publish revision
	Base        string // the source entry's Base as it was read
}

// Note is a field left out of the copy, or something that blocks it. Field is the field's name, "body" for the text.
// Detail is what in it, such as the link.
type Note struct {
	Field  string
	Label  string
	Code   string
	Detail string
}

// Plan is the review of a copy.
type Plan struct {
	Revs Revs
	Slug string // the slug the draft starts with; the shell may change it
	// Fields are the labels of the fields that come along, in the destination's order.
	Fields  []string
	HasText bool
	// Pictures and Files are how many are copied, into Folder and maybe others.
	Pictures int
	Files    int
	Folder   string
	// Linked is how many pictures and files stay on the source site, with their full web address.
	Linked int
	// Links is how many links became full web addresses.
	Links int
	// SiteMarkup says the text has template tags or the like, which go along as they are.
	SiteMarkup bool
	LeftOut    []Note
	Blockers   []Note
}

// Blocked reports whether the copy cannot be made.
func (p Plan) Blocked() bool { return len(p.Blockers) > 0 }

// Prepare reviews a copy. It writes nothing.
func Prepare(r Request) (Plan, error) {
	c, err := work(r)
	if err != nil {
		return Plan{}, err
	}
	return c.plan, nil
}

// Create records the copy as a draft of the destination, with its pictures, under slug ("" keeps the source's). It is
// refused, and nothing is written, when a site or the entry changed since the review, or when something blocks it.
func Create(store content.Store, r Request, revs Revs, slug string, author repo.Signature, now time.Time) (content.Saved, error) {
	c, err := work(r)
	if err != nil {
		return content.Saved{}, err
	}
	if c.plan.Revs != revs {
		return content.Saved{}, fmt.Errorf("sitecopy: %w: the source or destination changed since the review; review again", repo.ErrStale)
	}
	if c.plan.Blocked() {
		b := c.plan.Blockers[0]
		return content.Saved{}, fmt.Errorf("sitecopy: %w: %s in %s: %s", repo.ErrInvalid, b.Code, b.Field, b.Detail)
	}
	if slug == "" {
		slug = c.plan.Slug
	}
	return content.NewWith(store, r.Destination, c.dst, slug, c.fields, c.body, c.copies.Changes(), now, author)
}

// ownAddress are the front matter keys that set an entry's address.
var ownAddress = []string{"slug", "url", "permalink", "aliases"}

// work reads the entry and works out its copy.
func work(r Request) (*copier, error) {
	srcSch, err := schema.Load(r.Source.Main)
	if err != nil {
		return nil, err
	}
	dstSch, err := schema.Load(r.Destination.Main)
	if err != nil {
		return nil, err
	}
	src, err := content.CollectionNamed(srcSch.Collections, r.SourceCollection)
	if err != nil {
		return nil, err
	}
	dst, err := content.CollectionNamed(dstSch.Collections, r.DestinationCollection)
	if err != nil {
		return nil, err
	}
	e, err := content.Open(r.Source, src, r.SourcePath)
	if err != nil {
		return nil, err
	}
	c := &copier{
		snap: r.Source, sch: srcSch, src: src, dst: dst, entry: e,
		site:   newWebSite(r.SourceURL, links.EntryAddress(src, e.Ref.Path, e.Fields)),
		copies: media.NewCopies(r.Destination, dstSch.Media),
		fields: map[string]any{}, done: map[string]string{},
	}
	c.plan = Plan{
		Revs: Revs{Source: r.Source.Rev, Destination: r.Destination.Rev, Base: e.Base},
		Slug: content.Slug(e.Ref.Path),
	}
	if dst.Format != schema.YAMLFrontmatter {
		c.block(BlockedFormat, "")
	}
	if e.Pending != "" || strings.EqualFold(path.Ext(e.Ref.Path), ".mdx") {
		c.block(BlockedReadOnly, "")
	}
	if err := c.copyFields(); err != nil {
		return nil, err
	}
	c.field = schema.Field{Name: "body"}
	if f, ok := find(dst, "body"); ok {
		c.field = f
	}
	if c.body, err = c.text(e.Body); err != nil {
		return nil, err
	}
	c.plan.HasText = strings.TrimSpace(e.Body) != ""
	c.plan.Folder = c.copies.Folder()
	return c, nil
}

// copyFields takes along the values whose field the destination has too, and notes the others.
func (c *copier) copyFields() error {
	cross := map[string]bool{}
	for _, k := range c.sch.CrossKeys() {
		cross[k] = true // what was posted from the source stays the source's
	}
	for _, name := range c.entry.Keys {
		v := c.entry.Fields[name]
		if name == "body" || cross[name] || isEmpty(v) {
			continue
		}
		from, declared := find(c.src, name)
		if !declared {
			from = schema.Field{Name: name, Type: schema.Raw}
		}
		to, ok := find(c.dst, name)
		c.field = to
		code := leaveOut(from, to, ok, v)
		if code == "" {
			out, err := c.value(to, v)
			if err != nil {
				return err
			}
			c.fields[name] = out
			continue
		}
		c.plan.LeftOut = append(c.plan.LeftOut, Note{Field: name, Label: label(from), Code: code})
	}
	for _, f := range c.dst.Fields {
		if _, ok := c.fields[f.Name]; ok {
			c.plan.Fields = append(c.plan.Fields, label(f))
		}
	}
	return nil
}

// leaveOut is why the value v of field from does not go into the destination's field to, "" when it does.
func leaveOut(from, to schema.Field, exists bool, v any) string {
	kind := func(f schema.Field) schema.FieldType {
		if f.Type == schema.List {
			return f.Of
		}
		return f.Type
	}
	switch kind(from) {
	case schema.Relation, schema.Ref:
		return Relation
	}
	switch {
	case slices.Contains(ownAddress, from.Name):
		return OwnAddress
	case !exists:
		return NoField
	}
	for _, f := range []schema.Field{from, to} {
		if t := kind(f); t == schema.Object || t == schema.Raw {
			return Nested
		}
	}
	if (from.Type == schema.List) != (to.Type == schema.List) || !compatible(kind(from), kind(to)) {
		return OtherType
	}
	if kind(to) == schema.Select {
		items, isList := v.([]any)
		if !isList {
			items = []any{v}
		}
		for _, item := range items {
			if !slices.Contains(to.Options, fmt.Sprint(item)) {
				return NoOption
			}
		}
	}
	return ""
}

// compatible says whether a value of type from goes into a field of type to unchanged. A list with no item type holds
// text.
func compatible(from, to schema.FieldType) bool {
	text := func(t schema.FieldType) bool {
		return t == "" || t == schema.String || t == schema.Text || t == schema.Select
	}
	return from == to || text(from) && text(to)
}

func find(c schema.Collection, name string) (schema.Field, bool) {
	for _, f := range c.Fields {
		if f.Name == name {
			return f, true
		}
	}
	return schema.Field{}, false
}

func label(f schema.Field) string {
	if f.Label != "" {
		return f.Label
	}
	return f.Name
}

func isEmpty(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(x) == ""
	case []any:
		return len(x) == 0
	}
	return false
}
