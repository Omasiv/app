// Package sitecopy copies one entry from a site into a collection of another site, as a draft (ADR 0065). It is the first
// slice of pressroom's site copy: entries whose values are plain text, numbers, dates, lists of those and a body. An
// entry with media, a relation or a reference is blocked, and the review says why.
//
// Prepare reviews a copy and writes nothing. Create records the draft. Both read the sites as snapshots and refuse when a
// snapshot has moved since the review.
package sitecopy

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

// Severity of a diagnostic. A blocker stops the copy.
const (
	SeverityBlocker = "blocker"
	SeverityWarning = "warning"
)

// Diagnostic codes.
const (
	CodeAsset        = "asset"        // an image or file in a field or the body, which is not copied yet
	CodeRelation     = "relation"     // a relation or reference to another entry, which would dangle in the destination
	CodeRelativeLink = "relativeLink" // a link to a path on the source site, which would dangle in the destination
	CodeNested       = "nested"       // an object field, which is not copied yet
	CodeFormat       = "destinationFormat"
)

// Diagnostic is a reason the copy needs attention. Field is the field it is about, "" for the body or the whole entry.
type Diagnostic struct {
	Severity string
	Code     string
	Message  string
	Field    string
}

// Mapping copies the source field Source into the destination field Destination. Both are top-level field names. The
// body is mapped as the field named body on each side.
type Mapping struct {
	Source      string
	Destination string
}

// Revs are the revisions a review was made against. A copy whose sites have moved on is refused.
type Revs struct {
	Source      string // the source site's publish revision
	Destination string // the destination site's publish revision
	Base        string // the source entry's Base as it was read
}

// SourceField is one field of the source entry, with its value.
type SourceField struct {
	Field schema.Field
	Value any
}

// Plan is the review of a copy: what the source holds, what the destination takes, the mappings suggested, and the
// blockers.
type Plan struct {
	Collection  string // the source collection
	Path        string // the source entry's path
	Revs        Revs
	Destination string // the destination collection
	Slug        string // the slug the draft starts with; the shell may change it
	Source      []SourceField
	Target      []schema.Field
	Suggested   []Mapping
	Initial     map[string]any // the destination values the suggested mappings give
	Diagnostics []Diagnostic
}

// Blocked reports whether the review has a blocker.
func (p Plan) Blocked() bool {
	for _, d := range p.Diagnostics {
		if d.Severity == SeverityBlocker {
			return true
		}
	}
	return false
}

// Prepare reviews copying entry srcPath of collection src (in the source snapshot) into collection dst (in the destination
// snapshot). It reads both snapshots and writes nothing.
func Prepare(ctx context.Context, srcSnap content.Snapshot, src schema.Collection, srcPath string, dstSnap content.Snapshot, dst schema.Collection) (Plan, error) {
	if err := ctx.Err(); err != nil {
		return Plan{}, err
	}
	e, err := content.Open(srcSnap, src, srcPath)
	if err != nil {
		return Plan{}, err
	}
	p := Plan{
		Collection: src.Name, Path: e.Ref.Path,
		Revs:        Revs{Source: srcSnap.Rev, Destination: dstSnap.Rev, Base: e.Base},
		Destination: dst.Name,
		Slug:        content.Slug(e.Ref.Path),
		Target:      dst.Fields,
		Initial:     map[string]any{},
	}
	if dst.Format != schema.YAMLFrontmatter {
		p.Diagnostics = append(p.Diagnostics, Diagnostic{
			Severity: SeverityBlocker, Code: CodeFormat,
			Message: fmt.Sprintf("collection %s is %s; entries are written as YAML front matter", dst.Name, dst.Format),
		})
	}
	p.Diagnostics = append(p.Diagnostics, blockers(src, e)...)
	for _, f := range src.Fields {
		v, ok := e.Fields[f.Name]
		if !ok && (!isBody(f) || e.Body == "") {
			continue
		}
		if isBody(f) {
			v = e.Body
		}
		p.Source = append(p.Source, SourceField{Field: f, Value: v})
	}
	p.Suggested = suggest(src, dst)
	for _, m := range p.Suggested {
		if isBodyName(m.Source) {
			p.Initial[m.Destination] = e.Body
			continue
		}
		if v, ok := e.Fields[m.Source]; ok && !isEmpty(v) {
			p.Initial[m.Destination] = v
		}
	}
	return p, nil
}

// Create records a draft that adds the source entry, as collection dst of the destination site, with the given slug, the
// destination values in fields and the mappings' body. The source is read again and must match the revisions the review
// was made against, and the review must have no blocker. Nothing is written when any of that fails.
func Create(
	store content.Store,
	srcSnap content.Snapshot,
	src schema.Collection,
	srcPath string,
	dstSnap content.Snapshot,
	dst schema.Collection,
	revs Revs,
	slug string,
	mappings []Mapping,
	fields map[string]any,
	author repo.Signature,
	now time.Time,
) (content.Saved, error) {
	e, err := content.Open(srcSnap, src, srcPath)
	if err != nil {
		return content.Saved{}, err
	}
	if srcSnap.Rev != revs.Source || dstSnap.Rev != revs.Destination || e.Base != revs.Base {
		return content.Saved{}, fmt.Errorf("sitecopy: %w: the source or destination changed since the review; review again", repo.ErrStale)
	}
	if dst.Format != schema.YAMLFrontmatter {
		return content.Saved{}, fmt.Errorf("sitecopy: %w: collection %s is %s", repo.ErrInvalid, dst.Name, dst.Format)
	}
	if blocked := blockers(src, e); hasBlocker(blocked) {
		return content.Saved{}, fmt.Errorf("sitecopy: %w: %s", repo.ErrInvalid, blocked[0].Message)
	}
	out := map[string]any{}
	body := ""
	for _, m := range mappings {
		if !hasField(src, m.Source) || !hasField(dst, m.Destination) {
			return content.Saved{}, fmt.Errorf("sitecopy: %w: mapping %s -> %s names no field", repo.ErrInvalid, m.Source, m.Destination)
		}
		if isBodyName(m.Source) != isBodyName(m.Destination) {
			return content.Saved{}, fmt.Errorf("sitecopy: %w: the body maps only to the body", repo.ErrInvalid)
		}
		if isBodyName(m.Source) {
			body = e.Body
			continue
		}
		v, ok := e.Fields[m.Source]
		if !ok || isEmpty(v) {
			continue
		}
		out[m.Destination] = v
	}
	for k, v := range fields {
		if isBodyName(k) {
			return content.Saved{}, fmt.Errorf("sitecopy: %w: body is set by a mapping, not a value", repo.ErrInvalid)
		}
		if !hasField(dst, k) {
			return content.Saved{}, fmt.Errorf("sitecopy: %w: destination has no field %q", repo.ErrInvalid, k)
		}
		out[k] = v
	}
	if slug == "" {
		slug = content.Slug(e.Ref.Path)
	}
	return content.New(store, dstSnap, dst, slug, out, body, now, author)
}

var (
	imagePattern = regexp.MustCompile(`!\[`)
	linkPattern  = regexp.MustCompile(`\]\(\s*([^)\s]*)`)
)

// blockers finds what stops an entry from being copied as it is.
func blockers(c schema.Collection, e content.Entry) []Diagnostic {
	var out []Diagnostic
	for _, f := range c.Fields {
		v, ok := e.Fields[f.Name]
		if !ok || isEmpty(v) {
			continue
		}
		switch kindOf(f) {
		case CodeAsset:
			out = append(out, Diagnostic{Severity: SeverityBlocker, Code: CodeAsset, Field: f.Name,
				Message: f.Name + " holds images or files, which are not copied yet"})
		case CodeRelation:
			out = append(out, Diagnostic{Severity: SeverityBlocker, Code: CodeRelation, Field: f.Name,
				Message: f.Name + " refers to another entry, which would be broken in the destination"})
		case CodeNested:
			out = append(out, Diagnostic{Severity: SeverityBlocker, Code: CodeNested, Field: f.Name,
				Message: f.Name + " is an object, which is not copied yet"})
		}
		if s, ok := v.(string); ok && (f.Type == schema.Markdown || f.Type == schema.Text) {
			out = append(out, markdownBlockers(s, f.Name)...)
		}
	}
	return append(out, markdownBlockers(e.Body, "")...)
}

// kindOf is the blocker a field's kind causes, "" for a plain field.
func kindOf(f schema.Field) string {
	t := f.Type
	if t == schema.List {
		t = f.Of
	}
	switch t {
	case schema.Image:
		return CodeAsset
	case schema.Relation, schema.Ref:
		return CodeRelation
	case schema.Object, schema.Raw:
		return CodeNested
	}
	return ""
}

// markdownBlockers finds images and relative links in Markdown text. Image syntax inside a code block is reported too: the
// check does not read the Markdown, so it errs toward blocking.
func markdownBlockers(s, field string) []Diagnostic {
	var out []Diagnostic
	if imagePattern.MatchString(s) {
		out = append(out, Diagnostic{Severity: SeverityBlocker, Code: CodeAsset, Field: field,
			Message: where(field) + " has an image, which is not copied yet"})
	}
	for _, m := range linkPattern.FindAllStringSubmatch(s, -1) {
		if !isExternal(m[1]) {
			out = append(out, Diagnostic{Severity: SeverityBlocker, Code: CodeRelativeLink, Field: field,
				Message: where(field) + " links to " + m[1] + " on the source site, which would be broken in the destination"})
			break
		}
	}
	return out
}

func where(field string) string {
	if field == "" {
		return "the body"
	}
	return field
}

// isExternal is a link that works on any site: an absolute web or mail address, or a fragment on this page.
func isExternal(target string) bool {
	return strings.HasPrefix(target, "https://") || strings.HasPrefix(target, "http://") ||
		strings.HasPrefix(target, "mailto:") || strings.HasPrefix(target, "#")
}

// suggest pairs each destination field with the source field of the same name and a compatible type, and the bodies with
// each other. Fields that would be blocked are not suggested.
func suggest(src, dst schema.Collection) []Mapping {
	var out []Mapping
	for _, df := range dst.Fields {
		if isBody(df) {
			if sf, ok := find(src, "body"); ok && isBody(sf) {
				out = append(out, Mapping{Source: sf.Name, Destination: df.Name})
			}
			continue
		}
		sf, ok := find(src, df.Name)
		if !ok || kindOf(sf) != "" || !compatible(sf.Type, df.Type) {
			continue
		}
		out = append(out, Mapping{Source: sf.Name, Destination: df.Name})
	}
	return out
}

// compatible says whether values of type from can be copied into a field of type to unchanged.
func compatible(from, to schema.FieldType) bool {
	if from == to {
		return true
	}
	text := func(t schema.FieldType) bool { return t == schema.String || t == schema.Text }
	return text(from) && text(to)
}

func find(c schema.Collection, name string) (schema.Field, bool) {
	for _, f := range c.Fields {
		if f.Name == name {
			return f, true
		}
	}
	return schema.Field{}, false
}

func hasField(c schema.Collection, name string) bool {
	_, ok := find(c, name)
	return ok
}

// isBody is the field that is the file's body: a markdown field named body.
func isBody(f schema.Field) bool { return f.Type == schema.Markdown && f.Name == "body" }

func isBodyName(name string) bool { return name == "body" }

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

func hasBlocker(ds []Diagnostic) bool {
	for _, d := range ds {
		if d.Severity == SeverityBlocker {
			return true
		}
	}
	return false
}
