package api

import (
	"context"
	"errors"
	"io/fs"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/webxsid/pressroom/core/atproto"
	"github.com/webxsid/pressroom/core/fediverse"
	"github.com/webxsid/pressroom/core/frontmatter"
	"github.com/webxsid/pressroom/core/schema"
)

// postsOn: a collection's mode posts (explicit: when asked; auto: on publish).
func postsOn(mode string) bool {
	return mode == schema.FediversePostExplicit || mode == schema.FediversePostAuto
}

// Cross-post destinations, by the id the UI and the skip key use.
const (
	crossBluesky   = "bluesky"
	crossFediverse = "fediverse"
)

// CrossPost is where an entry's post is.
type CrossPost struct {
	URL string `json:"url"`
}

// CrossDest is one destination as it applies to one entry.
type CrossDest struct {
	ID   string `json:"id"` // "bluesky" or "fediverse"
	Name string `json:"name"`
	// Mode is the collection's: "off", "explicit" (when asked) or "auto".
	Mode string `json:"mode"`
	// State: "off", "ready" (not posted yet), "posted" or "signedout".
	State string `json:"state"`
	// Skipped: the entry opts out of automatic posting (`crosspost: {id: false}`).
	Skipped bool `json:"skipped"`
	// WillAuto: the next publish posts it.
	WillAuto bool       `json:"willAuto"`
	Post     *CrossPost `json:"post,omitempty"`
}

// EntryCrosspost lists the destinations that apply to an entry.
type EntryCrosspost struct {
	// Key is the frontmatter key the app owns for skips; hide it from the form.
	Key          string      `json:"key"`
	Destinations []CrossDest `json:"destinations"`
}

// CrossOutcome is what an automatic post did.
type CrossOutcome struct {
	Dest   string `json:"dest"`
	State  string `json:"state"` // "posted", "failed" or "signedout"
	URL    string `json:"url,omitempty"`
	Detail string `json:"detail,omitempty"`
}

type crossState struct {
	EntryCrosspost
	linkCard bool
	exists   bool // the entry is a file on the publish branch
}

// crossState reads an entry's destinations with no network call.
func (s *Service) crossState(siteID string, ref EntryRef) (crossState, error) {
	out := crossState{EntryCrosspost: EntryCrosspost{Key: schema.CrosspostKey}}
	err := s.withSiteFS(siteID, "cross-post state", func(site fs.FS) error {
		sc, _, p, err := entryContext(site, ref)
		if err != nil {
			return err
		}
		var doc *frontmatter.Doc
		var fields map[string]any
		if data, err := fs.ReadFile(site, p); err == nil {
			out.exists = true
			if d, err := frontmatter.Parse(data); err == nil {
				doc, fields = d, d.Fields()
			}
		}
		skips := schema.CrosspostSkips(fields)
		add := func(d CrossDest, key string, probe map[string]any, signedIn bool) {
			d.Skipped = skips[d.ID]
			readOnly := doc != nil && doc.Set(key, probe) != nil // in memory only
			switch {
			case d.Mode == schema.FediversePostOff:
				d.State = "off"
			case d.Post != nil:
				d.State = "posted"
			case readOnly: // JSON frontmatter can't take the link
				d.State = "off"
			case !signedIn:
				d.State = "signedout"
			default:
				d.State = "ready"
			}
			d.WillAuto = d.Mode == schema.FediversePostAuto && !d.Skipped && d.State == "ready"
			out.Destinations = append(out.Destinations, d)
		}
		if b := sc.Bluesky; b != nil {
			d := CrossDest{
				ID:   crossBluesky,
				Name: "Bluesky",
				Mode: modeOf(b.Collections[ref.Collection].Post),
			}
			if m, _ := fields[b.Key].(map[string]any); m != nil {
				if uri, _ := m["uri"].(string); uri != "" {
					d.Post = &CrossPost{URL: blueskyURL(uri)}
				}
			}
			_, ok := s.atprotoIdentityForDID(b.DID)
			out.linkCard = b.Collections[ref.Collection].LinkCard
			add(d, b.Key, map[string]any{"uri": "", "cid": ""}, ok)
		}
		if f := sc.Fediverse; f != nil {
			d := CrossDest{
				ID:   crossFediverse,
				Name: "Fediverse",
				Mode: modeOf(f.Collections[ref.Collection].Post),
			}
			if l := readFediverseLink(fields, f.Key); l.URL != "" {
				d.Post = &CrossPost{URL: l.URL}
			} else if pend, _ := s.pendingFor(siteID, p, false); pend.Post != nil {
				d.Post = &CrossPost{URL: pend.Post.URL}
			}
			x, _, err := s.fediverseProvider(f.Acct)
			add(
				d,
				f.Key,
				map[string]any{"url": "", "id": "", "instance": ""},
				err == nil && !x.SignedOut,
			)
		}
		return nil
	})
	return out, err
}

func modeOf(m string) string {
	if m == "" {
		return schema.FediversePostOff
	}
	return m
}

// GetEntryCrosspost reports where an entry goes and where it has gone. It makes no network call.
func (s *Service) GetEntryCrosspost(
	_ context.Context,
	siteID string,
	ref EntryRef,
) (EntryCrosspost, error) {
	st, err := s.crossState(siteID, ref)
	return st.EntryCrosspost, err
}

// publishAndCross publishes, then posts to the entry's automatic destinations.
// The posts come after the push and outside its lock; whatever they do, the
// publish stands.
func (s *Service) publishAndCross(
	ctx context.Context,
	siteID string,
	d DraftRef,
	opts PublishOptions,
) (PublishResult, error) {
	res, err := s.publishNow(ctx, siteID, d, opts)
	if err != nil {
		return res, err
	}
	res.Crosspost = s.autoCrosspost(ctx, siteID, d.Entry)
	return res, nil
}

// autoCrosspost posts to every destination set to auto that the entry has not
// skipped and is not already posted to.
func (s *Service) autoCrosspost(ctx context.Context, siteID string, ref EntryRef) []CrossOutcome {
	st, err := s.crossState(siteID, ref)
	if err != nil || !st.exists { // a deleted or moved entry has nothing to announce
		return nil
	}
	var out []CrossOutcome
	for _, d := range st.Destinations {
		if d.Mode != schema.FediversePostAuto || d.Skipped || d.Post != nil {
			continue
		}
		switch d.State {
		case "signedout":
			out = append(out, CrossOutcome{Dest: d.ID, State: "signedout"})
		case "ready":
			out = append(out, s.crossPost(ctx, siteID, ref, d.ID, st.linkCard))
		}
	}
	return out
}

func (s *Service) crossPost(
	ctx context.Context,
	siteID string,
	ref EntryRef,
	dest string,
	linkCard bool,
) CrossOutcome {
	fail := func(err error) CrossOutcome {
		if errors.Is(err, ErrFediverseNoSession) || errors.Is(err, ErrAtprotoNoSession) {
			return CrossOutcome{Dest: dest, State: "signedout"}
		}
		return CrossOutcome{Dest: dest, State: "failed", Detail: err.Error()}
	}
	switch dest {
	case crossBluesky:
		prev, err := s.PreviewBlueskyPost(siteID, ref)
		if err != nil {
			return fail(err)
		}
		p, err := s.PostToBluesky(
			ctx,
			siteID,
			ref,
			BlueskyPostInput{Text: prev.Text, LinkCard: linkCard},
		)
		if err != nil {
			return fail(err)
		}
		return CrossOutcome{Dest: dest, State: "posted", URL: p.URL}
	case crossFediverse:
		prev, err := s.PreviewFediversePost(ctx, siteID, ref)
		if err != nil {
			return fail(err)
		}
		p, err := s.PostEntryToFediverse(ctx, siteID, ref, FediversePostInput{Text: prev.Text})
		if err != nil {
			return fail(err)
		}
		return CrossOutcome{Dest: dest, State: "posted", URL: p.URL}
	}
	return CrossOutcome{Dest: dest, State: "failed", Detail: "unknown destination"}
}

// blueskyURL is a post's address on bsky.app, from its record URI ("" if it is not one).
func blueskyURL(uri string) string {
	d, _, k, err := atproto.ParseRecordURI(uri)
	if err != nil {
		return ""
	}
	return "https://bsky.app/profile/" + d + "/post/" + k
}

// postFields are the values a collection's post template can use for an entry:
// its title, link, summary and tags, its body as plain text, its date (when it
// has one) and every other field it holds, by name.
func postFields(
	f map[string]any,
	data []byte,
	title, link, summary string,
	when time.Time,
	dated bool,
) fediverse.TextFields {
	out := fediverse.TextFields{
		Title:   title,
		URL:     link,
		Summary: summary,
		Body:    markdownText(fmBody(data)),
		Tags:    stringList(f["tags"]),
		Fields:  map[string]string{},
	}
	if dated {
		out.Date = when.Format("2006-01-02")
	}
	for k, v := range f {
		if l, ok := v.([]any); ok {
			out.Fields[k] = strings.Join(stringList(l), ", ")
		} else {
			out.Fields[k] = firstText(f, k)
		}
	}
	return out
}

// PostTemplateInput is a template to try on a collection's latest entry, with
// the site address and page rule as the settings form has them (not saved yet).
type PostTemplateInput struct {
	Kind       string `json:"kind"` // "bluesky" or "fediverse"
	Collection string `json:"collection"`
	Template   string `json:"template"`
	SiteURL    string `json:"siteUrl"`
	URLPattern string `json:"urlPattern"`
}

// PostTemplatePreview is the post a template makes.
type PostTemplatePreview struct {
	Text  string `json:"text"`
	Count int    `json:"count"` // as the service counts it
	Limit int    `json:"limit"`
	// HasEntry is false when the collection has no published entry; the text
	// then uses a placeholder.
	HasEntry bool   `json:"hasEntry"`
	Entry    string `json:"entry"` // the title of the entry used
}

// PreviewPostTemplate builds the post a template makes for the collection's
// latest published entry. It makes no network call and changes nothing.
func (s *Service) PreviewPostTemplate(
	_ context.Context,
	siteID string,
	in PostTemplateInput,
) (PostTemplatePreview, error) {
	var out PostTemplatePreview
	limit, urlChars := maxPostGraphemes, 0
	if in.Kind == crossFediverse {
		limit, urlChars = 500, 23
	}
	out.Limit = limit
	list, err := s.ListEntries(siteID, in.Collection)
	if err != nil {
		return out, err
	}
	var ref *EntryRef
	for i := range list.Entries {
		if !list.Entries[i].DraftOnly {
			ref = &list.Entries[i].Ref
			break
		}
	}
	err = s.withSiteFS(siteID, "preview post text", func(site fs.FS) error {
		col, err := findCollection(site, in.Collection)
		if err != nil {
			return err
		}
		if err := schema.CheckTemplateTokens(in.Template, col); err != nil {
			return err
		}
		f := fediverse.TextFields{
			Title:   "Your entry's title",
			Summary: "A sentence that says what it is about.",
			Body:    "The text of your entry goes here, as plain text.",
			URL:     strings.TrimRight(in.SiteURL, "/") + "/your-entry/",
			Tags:    []string{"tag"},
		}
		if ref != nil {
			if data, err := fs.ReadFile(site, ref.Path); err == nil {
				if doc, err := frontmatter.Parse(data); err == nil {
					fields := doc.Fields()
					slug := entrySlug(ref.Path)
					when, dated := entryTime(fields)
					if !dated {
						when = s.now()
					}
					title := firstText(fields, "title", "name", "heading")
					if title == "" {
						title = slug
					}
					link := strings.TrimRight(in.SiteURL, "/") + schema.EntryURLPath(
						in.URLPattern, slug,
						when.Format("2006"), when.Format("01"), when.Format("02"),
					)
					f = postFields(
						fields, data, title, link,
						firstText(fields, "description", "summary", "excerpt", "subtitle"),
						when, dated,
					)
					out.HasEntry, out.Entry = true, title
				}
			}
		}
		if urlChars == 0 {
			urlChars = utf8.RuneCountInString(f.URL)
		}
		out.Text = fediverse.BuildText(in.Template, f, limit, urlChars)
		return nil
	})
	if err != nil {
		return out, err
	}
	if in.Kind == crossFediverse {
		out.Count = fediverse.CountChars(out.Text, 23)
	} else {
		out.Count = Graphemes(out.Text)
	}
	return out, nil
}
