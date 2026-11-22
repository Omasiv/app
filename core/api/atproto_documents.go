package api

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/webxsid/pressroom/core/atproto"
	"github.com/webxsid/pressroom/core/frontmatter"
	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

// Entries as site.standard.document records (ADR 0016). The record key is
// chosen by the app and written to the entry's frontmatter (under the
// site's key, "atproto" by default) before the publish commit, so the
// record and the file always name each other: a failed record write after
// the push leaves a URI with no record, which is "pending" and retried.

// Outcome states.
const (
	AtprotoPublished = "published"  // the record matches the entry
	AtprotoPending   = "pending"    // the entry names a record the PDS does not have yet; retry
	AtprotoSignedOut = "signed-out" // no session on this device for the site's DID
	AtprotoDeleted   = "deleted"    // the entry was deleted, and so was its record
)

// maxTextContent bounds a document's plain-text copy of the body.
const maxTextContent = 100_000

// PublishOptions changes how an entry publishes.
type PublishOptions struct {
	// Atproto opts an entry of an "explicit" collection in (true) or any
	// entry out (false); nil keeps what the entry says.
	Atproto *bool `json:"atproto,omitempty"`
	// Message is the commit message. Empty (or only white space) uses the
	// default, which GetDraftChanges suggests.
	Message string `json:"message,omitempty"`
	// CrosspostText is the text to post for this publish, by destination ID,
	// in place of the collection's. Empty or absent means the collection's.
	CrosspostText map[string]string `json:"crosspostText,omitempty"`
	// CrosspostAsk lists the Ask me destinations to post to with this publish; an Always
	// destination posts without being listed. Skips still win.
	CrosspostAsk []string `json:"crosspostAsk,omitempty"`
	// heldUpto limits which waiting changes the publish carries (ADR 0062):
	// "" all of them; set by a publish request run after an offline Publish.
	heldUpto string
}

// AtprotoOutcome is what happened to an entry's document record.
type AtprotoOutcome struct {
	State  string `json:"state"`
	URI    string `json:"uri,omitempty"`
	Detail string `json:"detail,omitempty"`
}

// EntryAtproto is an entry's atproto state for the editor.
type EntryAtproto struct {
	Enabled bool   `json:"enabled"`         // the site publishes this collection
	Key     string `json:"key,omitempty"`   // the frontmatter key the app owns; hide it from the form
	Mode    string `json:"mode,omitempty"`  // all or explicit
	OptedIn bool   `json:"optedIn"`         // the entry publishes (mode and its own setting)
	URI     string `json:"uri,omitempty"`   // its document record
	State   string `json:"state,omitempty"` // published, pending or signed-out; "" = not yet
	Handle  string `json:"handle,omitempty"`
}

// entryLink is the entry's own value under the site's key.
type entryLink struct {
	URI     string
	Publish *bool
	raw     map[string]any
}

func readLink(f map[string]any, key string) entryLink {
	m, _ := f[key].(map[string]any)
	l := entryLink{raw: map[string]any{}}
	for k, v := range m {
		l.raw[k] = v
	}
	l.URI, _ = m["uri"].(string)
	if b, ok := m["publish"].(bool); ok {
		l.Publish = &b
	}
	return l
}

// publishes says whether an entry with link l goes to atproto.
func publishes(c schema.AtprotoCollection, l entryLink) bool {
	if l.Publish != nil {
		return *l.Publish
	}
	return c.Publish == schema.PublishAll
}

// docPlan is one entry's document, worked out from its file.
type docPlan struct {
	settings *schema.Atproto
	coll     schema.AtprotoCollection
	path     string
	data     []byte // the file with its link written in
	rkey     string
	changed  bool   // data differs from the file as read
	bskyKey  string // the Bluesky frontmatter key, when Bluesky posting is on: its post goes in the record
}

// planDocument decides what publishing p does on atproto. nil: nothing.
func planDocument(
	sc schema.Schema,
	collection, p string,
	data []byte,
	opt *bool,
	now time.Time,
	tids *atproto.TIDClock,
) (*docPlan, error) {
	a := sc.Atproto
	if a == nil {
		return nil, nil
	}
	c, ok := a.Collections[collection]
	if !ok {
		return nil, nil
	}
	doc, err := frontmatter.Parse(data)
	if err != nil || doc.Format() == frontmatter.JSON {
		return nil, nil // read-only or unreadable: the editor already says so
	}
	l := readLink(doc.Fields(), a.Key)
	if opt != nil {
		l.Publish = opt
	}
	if !publishes(c, l) {
		if opt != nil && l.raw["publish"] != *opt &&
			(l.URI != "" || *opt != (c.Publish == schema.PublishAll)) {
			// An explicit opt-out is recorded so the next publish keeps it.
			l.raw["publish"] = *opt
			if err := doc.Set(a.Key, l.raw); err != nil {
				return nil, fmt.Errorf("frontmatter %s: %w", a.Key, err)
			}
			return &docPlan{settings: a, coll: c, path: p, data: doc.Bytes(), changed: true}, nil
		}
		return nil, nil
	}
	plan := &docPlan{settings: a, coll: c, path: p}
	if sc.Bluesky != nil {
		plan.bskyKey = sc.Bluesky.Key
	}
	if l.URI != "" {
		did, coll, rkey, err := atproto.ParseRecordURI(l.URI)
		if err == nil && did == a.DID && coll == collDocument {
			plan.rkey = rkey
		}
	}
	if plan.rkey == "" {
		plan.rkey = tids.Next(now)
		l.raw["uri"] = atproto.RecordURI(a.DID, collDocument, plan.rkey)
		plan.changed = true
	}
	if opt != nil && *opt && c.Publish == schema.PublishExplicit && l.raw["publish"] != true {
		l.raw["publish"] = true
		plan.changed = true
	}
	if plan.changed {
		if err := doc.Set(a.Key, l.raw); err != nil {
			return nil, fmt.Errorf("frontmatter %s: %w", a.Key, err)
		}
	}
	plan.data = doc.Bytes()
	return plan, nil
}

// willPut says whether the plan writes a record (an opt-out only edits the file).
func (p *docPlan) willPut() bool { return p != nil && p.rkey != "" }

// documentRecord builds the site.standard.document record for an entry.
// bskyKey is the frontmatter key of the entry's Bluesky post ("" = none); its post is added to the record.
func documentRecord(
	a *schema.Atproto,
	c schema.AtprotoCollection,
	p string,
	data []byte,
	now time.Time,
	bskyKey string,
) (map[string]any, error) {
	doc, err := frontmatter.Parse(data)
	if err != nil {
		return nil, err
	}
	f := doc.Fields()
	slug := entrySlug(p)
	title := firstText(f, "title", "name", "heading")
	if title == "" {
		title = slug
	}
	published := now.UTC()
	if t, ok := entryTime(f); ok {
		published = t
	}
	r := map[string]any{
		"$type": collDocument,
		"site":  a.Publication,
		"title": truncateRunes(title, 500),
		"path": schema.EntryURLPath(
			c.URL,
			slug,
			published.Format("2006"),
			published.Format("01"),
			published.Format("02"),
		),
		"publishedAt": published.Format(time.RFC3339),
		"updatedAt":   now.UTC().Format(time.RFC3339),
	}
	if d := firstText(f, "description", "summary", "excerpt", "subtitle"); d != "" {
		r["description"] = truncateRunes(d, 3000)
	}
	if text := markdownText(doc.Body()); text != "" {
		r["textContent"] = truncateRunes(text, maxTextContent)
	}
	if tags := stringList(f["tags"]); len(tags) > 0 {
		r["tags"] = tags
	}
	if b, _ := f[bskyKey].(map[string]any); bskyKey != "" && b != nil {
		if uri, _ := b["uri"].(string); uri != "" {
			if cid, _ := b["cid"].(string); cid != "" {
				r["bskyPostRef"] = map[string]any{"uri": uri, "cid": cid}
			}
		}
	}
	return r, nil
}

func entryTime(f map[string]any) (time.Time, bool) {
	for _, k := range []string{"date", "pubDate", "published", "publishDate"} {
		switch v := f[k].(type) {
		case time.Time:
			return v.UTC(), true
		case string:
			for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02"} {
				if t, err := time.Parse(layout, strings.TrimSpace(v)); err == nil {
					return t.UTC(), true
				}
			}
		}
	}
	return time.Time{}, false
}

func stringList(v any) []string {
	var out []string
	switch xs := v.(type) {
	case []any:
		for _, x := range xs {
			if s, ok := x.(string); ok && strings.TrimSpace(s) != "" && len(out) < 50 {
				out = append(out, truncateRunes(strings.TrimSpace(s), 100))
			}
		}
	case []string:
		return stringList(func() []any {
			a := make([]any, len(xs))
			for i, x := range xs {
				a[i] = x
			}
			return a
		}())
	}
	return out
}

var (
	mdFence    = regexp.MustCompile("(?m)^\\s*(```|~~~).*$")
	mdImage    = regexp.MustCompile(`!\[([^\]]*)\]\([^)]*\)`)
	mdLink     = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	mdHTML     = regexp.MustCompile(`<[^>]+>`)
	mdHeading  = regexp.MustCompile(`(?m)^\s{0,3}#{1,6}\s+`)
	mdQuote    = regexp.MustCompile(`(?m)^\s{0,3}>\s?`)
	mdList     = regexp.MustCompile(`(?m)^\s*([-*+]|\d+[.)])\s+`)
	mdEmphasis = regexp.MustCompile(`(\*\*|__|\*|_|~~|` + "`" + `)`)
	mdBlank    = regexp.MustCompile(`\n{3,}`)
	mdShortcut = regexp.MustCompile(`(?m)^\{\{.*\}\}\s*$|\{\{[<%].*?[>%]\}\}`)
)

// markdownText is a plain-text copy of a Markdown body, for search: markup
// and shortcodes dropped, words kept.
func markdownText(body []byte) string {
	s := strings.ReplaceAll(string(body), "\r\n", "\n")
	for _, re := range []*regexp.Regexp{mdFence, mdShortcut, mdHTML, mdHeading, mdQuote, mdList} {
		s = re.ReplaceAllString(s, "")
	}
	s = mdImage.ReplaceAllString(s, "$1")
	s = mdLink.ReplaceAllString(s, "$1")
	s = mdEmphasis.ReplaceAllString(s, "")
	s = mdBlank.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}

func truncateRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n])
}

// putDocument writes the entry's record. Errors become a pending outcome:
// the publish itself already succeeded.
func (s *Service) putDocument(ctx context.Context, plan *docPlan) *AtprotoOutcome {
	a := plan.settings
	out := &AtprotoOutcome{URI: atproto.RecordURI(a.DID, collDocument, plan.rkey)}
	rec, err := documentRecord(a, plan.coll, plan.path, plan.data, s.now(), plan.bskyKey)
	if err != nil {
		out.State, out.Detail = AtprotoPending, err.Error()
		return out
	}
	sess, xc, err := s.atprotoSession(ctx, a.DID)
	if err != nil {
		out.State, out.Detail = AtprotoSignedOut, err.Error()
		return out
	}
	if _, err := xc.PutRecord(ctx, sess, collDocument, plan.rkey, rec); err != nil {
		out.State, out.Detail = AtprotoPending, err.Error()
		return out
	}
	out.State = AtprotoPublished
	return out
}

// planForDraft plans the document for the entry a draft publishes.
func planForDraft(
	repo *gitsync.Repo,
	site fs.FS,
	d DraftRef,
	opt *bool,
	now time.Time,
	tids *atproto.TIDClock,
) (*docPlan, error) {
	if strings.HasPrefix(d.Name, taxonomyDraftPrefix) {
		return nil, nil
	}
	sc, err := schema.Load(site)
	if err != nil || sc.Atproto == nil {
		return nil, nil // a broken config does not block publishing
	}
	c, err := findCollection(site, d.Entry.Collection)
	if err != nil {
		return nil, nil
	}
	p, err := checkEntryPath(c, d.Entry.Path)
	if err != nil {
		return nil, nil
	}
	data := draftFile(repo, d.Rev, p)
	if data == nil {
		return nil, nil
	}
	return planDocument(sc, d.Entry.Collection, p, data, opt, now, tids)
}

// draftFile reads the entry file a draft publishes; nil if the draft deletes it.
func draftFile(repo *gitsync.Repo, rev, p string) []byte {
	b, err := repo.ReadFile(rev, p)
	if err != nil {
		return nil
	}
	return b
}

// RetryAtproto writes the record for a published entry again: after a
// pending outcome, or to publish an entry that was published while signed
// out. An entry without a record URI gets one, committed to the publish branch.
func (s *Service) RetryAtproto(
	ctx context.Context,
	siteID string,
	ref EntryRef,
) (AtprotoOutcome, error) {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return AtprotoOutcome{}, ErrNotFound
	}
	var out AtprotoOutcome
	err := s.withSiteRepo(
		siteID,
		"publish to atproto",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			sc, _, p, err := entryContext(site, ref)
			if err != nil {
				return err
			}
			if sc.Atproto == nil {
				return ErrAtprotoOff
			}
			data, err := fs.ReadFile(site, p)
			if err != nil {
				return fmt.Errorf("entry %s: %w", p, ErrNotFound)
			}
			plan, err := planDocument(sc, ref.Collection, p, data, nil, s.now(), &s.tids)
			if err != nil {
				return err
			}
			if !plan.willPut() {
				return errors.New("this entry does not publish to atproto")
			}
			if _, _, err := s.atprotoSession(ctx, sc.Atproto.DID); err != nil {
				return err // don't commit a URI we cannot fill
			}
			if plan.changed {
				if _, err := repo.CommitToMain(ctx, gitsync.Change{Quiet: true, Base: mainRev, Files: map[string][]byte{p: plan.data}, Message: "Link " + p + " to atproto", Author: author}); err != nil {
					if errors.Is(err, gitsync.ErrConflict) {
						return conflictErr(err, p)
					}
					return authErr(err)
				}
			}
			out = *s.putDocument(ctx, plan)
			return nil
		},
	)
	return out, err
}

// entryContext loads the schema and checks ref names an entry path.
func entryContext(site fs.FS, ref EntryRef) (schema.Schema, schema.Collection, string, error) {
	sc, err := schema.Load(site)
	if err != nil {
		return schema.Schema{}, schema.Collection{}, "", err
	}
	c, err := findCollection(site, ref.Collection)
	if err != nil {
		return sc, c, "", err
	}
	p, err := checkEntryPath(c, ref.Path)
	return sc, c, p, err
}

// GetEntryAtproto reports an entry's atproto state, asking the PDS whether
// its record exists. source is "main" or "draft" (the draft's tip in rev).
func (s *Service) GetEntryAtproto(
	ctx context.Context,
	siteID string,
	ref EntryRef,
	rev string,
) (EntryAtproto, error) {
	var out EntryAtproto
	var did, rkey string
	err := s.withSiteRepo(
		siteID,
		"atproto state",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			sc, _, p, err := entryContext(site, ref)
			if err != nil {
				return err
			}
			a := sc.Atproto
			if a == nil {
				return nil
			}
			c, ok := a.Collections[ref.Collection]
			if !ok {
				return nil
			}
			out.Enabled, out.Mode, out.Key = true, c.Publish, a.Key
			data := draftFile(repo, rev, p)
			if rev == "" || data == nil {
				data = draftFile(repo, mainRev, p)
			}
			if data == nil {
				out.OptedIn = c.Publish == schema.PublishAll
				return nil
			}
			doc, err := frontmatter.Parse(data)
			if err != nil {
				return nil
			}
			l := readLink(doc.Fields(), a.Key)
			out.OptedIn = publishes(c, l)
			if d, coll, k, err := atproto.ParseRecordURI(l.URI); err == nil && d == a.DID &&
				coll == collDocument {
				out.URI, did, rkey = l.URI, d, k
			}
			return nil
		},
	)
	if err != nil || out.URI == "" {
		return out, err
	}
	if x, ok := s.atprotoIdentityForDID(did); ok {
		out.Handle = x.Handle
	}
	sess, xc, err := s.atprotoSession(ctx, did)
	if err != nil {
		out.State = AtprotoSignedOut
		return out, nil
	}
	if _, err := xc.GetRecord(ctx, sess, did, collDocument, rkey); errors.Is(
		err,
		atproto.ErrRecordNotFound,
	) {
		out.State = AtprotoPending
	} else if err != nil {
		return out, fmt.Errorf("api: atproto state: %w", err)
	} else {
		out.State = AtprotoPublished
	}
	return out, nil
}
