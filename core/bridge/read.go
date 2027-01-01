package bridge

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/links"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
	"github.com/Omasiv/app/core/wire"
)

// The read operations (ADR 0043). Each opens the clone at dir, reads the publish branch and the drafts, and returns
// its result as JSON in Value. None of them writes to the clone or to the network, except that a clone that is
// missing blobs fetches the files it reads from origin.

// openRead opens the clone at dir as the site with the given publish branch and draft prefix. Credentials are needed
// because a blob-free clone fetches the files it reads from origin, and a private origin refuses without them.
func openRead(dir, branch, prefix, username, token string) (*site.Site, error) {
	r, err := repo.Open(dir, options(username, token, nil))
	if err != nil {
		return nil, err
	}
	return site.New(r, site.Config{Branch: branch, Prefix: prefix})
}

// readState is the snapshot of the site and its schema that a read works from.
type readState struct {
	s    *site.Site
	snap content.Snapshot
	sch  schema.Schema
}

func loadState(dir, branch, prefix, username, token string) (readState, error) {
	s, err := openRead(dir, branch, prefix, username, token)
	if err != nil {
		return readState{}, err
	}
	snap, err := content.Current(context.Background(), s)
	if err != nil {
		return readState{}, err
	}
	if err := snap.Ensure(schema.ConfigPaths()...); err != nil {
		return readState{}, err
	}
	sch, err := schema.Load(snap.Main)
	if err != nil {
		return readState{}, err
	}
	return readState{s, snap, sch}, nil
}

// Collections lists the collections the site's schema declares.
func Collections(dir, branch, prefix, username, token string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	out := []wire.Collection{}
	for _, c := range st.sch.Collections {
		out = append(out, wireCollection(c))
	}
	return &Reply{Value: encode(out)}
}

func wireCollection(c schema.Collection) wire.Collection {
	return wire.Collection{
		Name: c.Name, Label: c.Label, Path: c.Path, Format: string(c.Format), URL: c.PageURL(),
		Icon: c.SidebarIcon(), View: listView(c.View),
	}
}

// SiteEntries lists every collection with its entries, for the system's search (ADR 0284). It reads only what is on this
// device and never uses the network, so it takes no sign-in. An entry whose file is not here has its slug for a title.
// Value is a list of wire.CollectionEntries.
func SiteEntries(dir, branch, prefix string) *Reply {
	st, err := openRead(dir, branch, prefix, "", "")
	if err != nil {
		return failureReply(err)
	}
	snap, err := content.Local(st)
	if err != nil {
		return failureReply(err)
	}
	sch, err := schema.Load(snap.Main)
	if err != nil {
		return failureReply(err)
	}
	out := []wire.CollectionEntries{}
	for _, c := range sch.Collections {
		list, err := content.Entries(snap, c, 0)
		if err != nil {
			return failureReply(err)
		}
		tags := []string{}
		for _, f := range c.Fields {
			if f.Type == schema.List && (f.Of == "" || f.Of == schema.String) {
				tags = append(tags, f.Name)
			}
		}
		out = append(out, wire.CollectionEntries{Collection: wireCollection(c), TagFields: tags, Entries: entrySummaries(list, c)})
	}
	return &Reply{Value: encode(out)}
}

// Entries lists the entries of one collection, with their draft state. limit 0 means the default cap.
func Entries(dir, branch, prefix, username, token, collection string, limit int) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	c, err := content.CollectionNamed(st.sch.Collections, collection)
	if err != nil {
		return failureReply(err)
	}
	// Listing reads names and takes titles only from files already local (content.Entries). Fetch the listed
	// entries, then list again, so a fresh clone shows titles and dates rather than slugs.
	first, err := content.Entries(st.snap, c, limit)
	if err != nil {
		return failureReply(err)
	}
	paths := make([]string, 0, len(first.Entries))
	for _, e := range first.Entries {
		paths = append(paths, e.Ref.Path)
	}
	if err := st.snap.Ensure(paths...); err != nil {
		return failureReply(err)
	}
	list, err := content.Entries(st.snap, c, limit)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.EntryList{Entries: entrySummaries(list, c), Truncated: list.Truncated})}
}

func entrySummaries(list content.List, c schema.Collection) []wire.EntrySummary {
	out := []wire.EntrySummary{}
	for _, e := range list.Entries {
		out = append(out, wire.EntrySummary{
			Ref:       entryRef(e.Ref),
			Slug:      e.Slug,
			Title:     e.Title,
			Date:      e.Date,
			HasDraft:  e.HasDraft,
			DraftOnly: e.DraftOnly,
			Pending:   e.Pending,
			EditedAt:  e.EditedAt,
			Fields:    fieldValues(e.Fields, c.Fields),
		})
	}
	return out
}

// listView is the schema's view block as the wire carries it: empty lists and strings for what it does not set.
func listView(v *schema.ListView) wire.ListView {
	out := wire.ListView{Fields: []string{}, Sort: []string{}, Search: []string{}}
	if v == nil {
		return out
	}
	out.Fields = append(out.Fields, v.Fields...)
	out.Sort = append(out.Sort, v.Sort...)
	out.Search = append(out.Search, v.Search...)
	if v.Default != nil {
		out.DefaultSort, out.DefaultOrder = v.Default.Sort, v.Default.Order
	}
	return out
}

// fieldValues are a row's listed values as text, in the schema's field order (ADR 0182). A list gives one value per
// item; an empty list or value gives none and is left out.
func fieldValues(values map[string]any, fields []schema.Field) []wire.FieldValue {
	out := []wire.FieldValue{}
	for _, f := range fields {
		v, ok := values[f.Name]
		if !ok {
			continue
		}
		items, isList := v.([]any)
		if !isList {
			items = []any{v}
		}
		texts := []string{}
		for _, it := range items {
			if it == nil {
				continue
			}
			if t := fmt.Sprint(it); t != "" {
				texts = append(texts, t)
			}
		}
		if len(texts) > 0 {
			out = append(out, wire.FieldValue{Name: f.Name, Values: texts})
		}
	}
	return out
}

// Entry reads one entry: its draft version when a draft has one, else the publish branch's. An empty collection is the
// one whose folder holds path, for a post known by its path alone, as on a map (ADR 0172).
func Entry(dir, branch, prefix, username, token, collection, path string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	c, err := content.CollectionNamed(st.sch.Collections, collection)
	if collection == "" {
		c, err = content.CollectionOf(st.sch.Collections, path)
	}
	if err != nil {
		return failureReply(err)
	}
	e, err := content.Open(st.snap, c, path)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(entryValue(e))}
}

// entryValue is the wire shape of an entry, shared by the reads of the draft and of an earlier version.
func entryValue(e content.Entry) wire.Entry {
	fields := e.Fields
	if fields == nil {
		fields = map[string]any{}
	}
	locked := []wire.Locked{}
	for k, why := range e.Locked {
		locked = append(locked, wire.Locked{Key: k, Why: why})
	}
	sort.Slice(locked, func(i, j int) bool { return locked[i].Key < locked[j].Key })
	return wire.Entry{
		Ref:            entryRef(e.Ref),
		Slug:           e.Slug,
		FieldsJSON:     encode(fields),
		Keys:           e.Keys,
		Body:           e.Body,
		Format:         string(e.Format),
		Source:         e.Source,
		Base:           e.Base,
		ReadOnly:       e.ReadOnly,
		ReadOnlyReason: e.ReadOnlyReason,
		Pending:        e.Pending,
		Locked:         locked,
	}
}

// Drafts lists the site's unpublished drafts, oldest first as the site reports them.
func Drafts(dir, branch, prefix, username, token string) *Reply {
	s, err := openRead(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	views, err := s.Drafts()
	if err != nil {
		return failureReply(err)
	}
	out := []wire.Draft{}
	for _, v := range views {
		out = append(out, wire.Draft{
			Name:    v.Name,
			Tip:     v.Tip.String(),
			Base:    v.Base.String(),
			Touched: v.Touched,
			When:    v.When.UTC().Format(time.RFC3339),
		})
	}
	return &Reply{Value: encode(out)}
}

// EntryLinks lists the links in one entry and the links to it from other entries.
func EntryLinks(dir, branch, prefix, username, token, path string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	idx, err := links.Scan(st.snap)
	if err != nil {
		return failureReply(err)
	}
	if !idx.Known(path) {
		return failureReply(repo.ErrNotFound)
	}
	return &Reply{Value: encode(wire.EntryLinks{
		Outgoing: linkList(idx.Outgoing(path)),
		Incoming: linkList(idx.Incoming(path)),
	})}
}

// BrokenLinks lists the internal links across the site that do not resolve.
func BrokenLinks(dir, branch, prefix, username, token string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	idx, err := links.Scan(st.snap)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(linkList(idx.Broken()))}
}

func entryRef(r content.Ref) wire.EntryRef {
	return wire.EntryRef{Collection: r.Collection, Path: r.Path}
}

func linkList(ls []links.Link) []wire.Link {
	out := []wire.Link{}
	for _, l := range ls {
		w := wire.Link{
			Ref:      entryRef(l.Ref),
			Title:    l.Title,
			Line:     l.Line,
			BodyLine: l.BodyLine,
			Col:      l.Col,
			Text:     l.Text,
			URL:      l.URL,
			Kind:     l.Kind,
			Status:   l.Status,
			Detail:   l.Detail,
		}
		if l.Target != nil {
			w.Linked = true
			w.Target = entryRef(*l.Target)
		}
		out = append(out, w)
	}
	return out
}
