package fediversepost

import (
	"errors"
	"io/fs"
	"strings"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/fediverse"
	"github.com/Omasiv/app/core/frontmatter"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/standardsite"
)

// TemplateInput is a post template to try before it is saved (ADR 0197): the service it is for ("bluesky",
// "fediverse" or "micropub"), the collection, and the site's address and link pattern as the settings form has them.
type TemplateInput struct {
	Kind, Collection, Template, SiteURL, URLPattern string
}

// TemplatePreview is the post a template makes. Count is as the service counts it, against Limit (0: none).
// HasEntry is false when the collection has no published entry, and the text then uses example values. Fields are the
// collection's own fields, beyond the values every template has, which it can also use.
type TemplatePreview struct {
	Text     string
	Count    int
	Limit    int
	HasEntry bool
	Entry    string
	Fields   []string
}

// PreviewTemplate fills a template with the collection's newest published entry, as the service would post it. It
// reads the publish branch only, makes no network call and changes nothing. A token that is not a value or one of the
// collection's fields is an error.
func PreviewTemplate(snap content.Snapshot, in TemplateInput, now time.Time) (TemplatePreview, error) {
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return TemplatePreview{}, err
	}
	col, err := content.CollectionNamed(sc.Collections, in.Collection)
	if err != nil {
		return TemplatePreview{}, err
	}
	if err := schema.CheckTemplateTokens(in.Template, col); err != nil {
		return TemplatePreview{}, err
	}
	out := TemplatePreview{Fields: []string{}}
	for _, f := range col.Fields {
		switch f.Name {
		case "title", "url", "summary", "body", "tags", "date":
			continue
		}
		if f.Type == "markdown" {
			continue
		}
		out.Fields = append(out.Fields, f.Name)
	}
	site := strings.TrimRight(in.SiteURL, "/")
	f := fediverse.TextFields{
		Title:   "Your entry's title",
		Summary: "A sentence that says what it is about.",
		Body:    "The text of your entry goes here, as plain text.",
		URL:     site + "/your-entry/",
		Date:    now.Format("2006-01-02"),
		Tags:    []string{"tag"},
	}
	list, err := content.Entries(snap, col, 0)
	if err != nil {
		return TemplatePreview{}, err
	}
	for _, e := range list.Entries {
		if e.DraftOnly {
			continue
		}
		if err := snap.Ensure(e.Ref.Path); err != nil {
			return TemplatePreview{}, err
		}
		data, err := fs.ReadFile(snap.Main, e.Ref.Path)
		if err != nil {
			break
		}
		doc, err := frontmatter.Parse(data)
		if err != nil {
			break
		}
		fields := doc.Fields()
		d := standardsite.DocumentFromEntry(content.Slug(e.Ref.Path), fields, string(doc.Body()), now, "")
		f = textFields(col, fields, d, site+standardsite.ExpandPath(in.URLPattern, content.Slug(e.Ref.Path), d.Published))
		out.HasEntry, out.Entry = true, d.Title
		if out.Entry == "" {
			out.Entry = content.Slug(e.Ref.Path)
		}
		break
	}
	var urlChars int
	switch in.Kind {
	case "bluesky":
		out.Limit, urlChars = standardsite.MaxPostGraphemes, len([]rune(f.URL))
	case "fediverse":
		out.Limit, urlChars = DefaultLimit, DefaultURLChars
	case "micropub":
	default:
		return TemplatePreview{}, errors.New("fediversepost: unknown service " + in.Kind)
	}
	out.Text = fediverse.BuildText(in.Template, f, out.Limit, urlChars)
	if urlChars == 0 {
		urlChars = len([]rune(f.URL))
	}
	out.Count = fediverse.CountChars(out.Text, urlChars)
	return out, nil
}
