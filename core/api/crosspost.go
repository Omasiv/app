package api

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/webxsid/pressroom/core/atproto"
	"github.com/webxsid/pressroom/core/fediverse"
	"github.com/webxsid/pressroom/core/frontmatter"
	"github.com/webxsid/pressroom/core/gitsync"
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
	// LiveOnPush: the rule says auto, but the site is a local folder whose pushes the app
	// doesn't see, so it posts only when asked (Mode reads "explicit").
	LiveOnPush bool `json:"liveOnPush,omitempty"`
	// State: "off", "ready" (not posted yet), "posted" or "signedout".
	State string `json:"state"`
	// Skipped: the entry opts out of automatic posting (`crosspost: {id: false}`).
	Skipped bool `json:"skipped"`
	// WillAuto: the next publish posts it.
	WillAuto bool       `json:"willAuto"`
	Post     *CrossPost `json:"post,omitempty"`
	// LinkUnsaved: the post exists on the service (this device kept its address)
	// but the entry has no link to it yet. Posting again only saves the link.
	LinkUnsaved bool `json:"linkUnsaved,omitempty"`
	// Queued is the Outbox's word on this post when it has one that is not done: "waiting",
	// "sending", "ratelimited", "stopped", "failed" or "signedout"; QueuedReason says why.
	Queued       string `json:"queued,omitempty"`
	QueuedReason string `json:"queuedReason,omitempty"`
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
	// offline: the post failed because of the network, not the service (the Outbox waits).
	offline bool
}

// crossDest is one cross-post destination (ADR 0058). Bluesky, the fediverse
// and Micropub implement it; the code that lists, posts and previews loops
// over the registry, so a new destination adds no case here.
type crossDest interface {
	id() string
	// describe reads what the site and the entry say about the destination, with
	// no network call. ok is false when the site has no settings for it.
	describe(s *Service, c crossCtx) (info crossInfo, ok bool)
	// post posts the entry with text, or with the collection's text when text is empty.
	post(
		ctx context.Context,
		s *Service,
		siteID string,
		ref EntryRef,
		info crossInfo,
		text string,
	) CrossOutcome
	// preview builds what would be posted for the entry as it is in site (a draft's tree),
	// with no network call.
	preview(s *Service, repo *gitsync.Repo, site fs.FS, ref EntryRef) (CrossPreview, error)
	// rules are how the service counts and limits a post's text.
	rules() textRules
}

// crossDests is the registry, in the order the screens list them.
var crossDests = []crossDest{blueskyDest{}, fediverseDest{}, micropubDest{}, devtoDest{}}

func destByID(id string) (crossDest, bool) {
	for _, d := range crossDests {
		if d.id() == id {
			return d, true
		}
	}
	return nil, false
}

// crossCtx is what describe may read.
type crossCtx struct {
	ref    EntryRef
	siteID string
	sc     schema.Schema
	path   string
	fields map[string]any // the published entry's frontmatter; nil if it is not published
}

// crossInfo is a destination as it applies to one entry.
type crossInfo struct {
	CrossDest // ID, Name, Mode and Post are set by describe; the rest by crossState
	// key and probe are the entry's link key and the shape of its value, to tell
	// whether the frontmatter can take the link (JSON can't).
	key      string
	probe    map[string]any
	signedIn bool
	linkCard bool // Bluesky: attach a link card
}

// textRules are how a service counts and limits a post's text.
type textRules struct {
	limit     int // 0 = no limit
	linkChars int // what a link counts as; 0 = its full length
	count     func(text string) int
}

type crossState struct {
	EntryCrosspost
	infos  map[string]crossInfo
	exists bool // the entry is a file on the publish branch
}

// crossState reads an entry's destinations with no network call.
func (s *Service) crossState(siteID string, ref EntryRef) (crossState, error) {
	var out crossState
	err := s.withSiteFS(siteID, "cross-post state", func(site fs.FS) error {
		var err error
		out, err = s.crossStateIn(site, siteID, ref, s.outboxJobsByKey(siteID))
		return err
	})
	return out, err
}

// crossStateIn is crossState for an open tree, so a list of entries reads it once. jobs are
// the Outbox's jobs by outboxKey: a queued, failed or signed-out post shows on the destination.
func (s *Service) crossStateIn(
	site fs.FS,
	siteID string,
	ref EntryRef,
	jobs map[string]OutboxJob,
) (crossState, error) {
	out := crossState{
		EntryCrosspost: EntryCrosspost{Key: schema.CrosspostKey},
		infos:          map[string]crossInfo{},
	}
	sc, _, p, err := entryContext(site, ref)
	if err != nil {
		return out, err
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
	_, local := s.localSiteOf(siteID)
	c := crossCtx{ref: ref, siteID: siteID, sc: sc, path: p, fields: fields}
	for _, dest := range crossDests {
		d, ok := dest.describe(s, c)
		if !ok {
			continue
		}
		d.Skipped = skips[d.ID]
		if local && d.Mode == schema.FediversePostAuto {
			d.Mode, d.LiveOnPush = schema.FediversePostExplicit, true
		}
		readOnly := doc != nil && doc.Set(d.key, d.probe) != nil // in memory only
		switch {
		case d.Mode == schema.FediversePostOff:
			d.State = "off"
		case d.Post != nil:
			d.State = "posted"
		case readOnly: // JSON frontmatter can't take the link
			d.State = "off"
		case !d.signedIn:
			d.State = "signedout"
		default:
			d.State = "ready"
		}
		d.WillAuto = d.Mode == schema.FediversePostAuto && !d.Skipped && d.State == "ready"
		if j, ok := jobs[outboxKey(ref.Collection, ref.Path, d.ID)]; ok && d.Post == nil {
			d.Queued, d.QueuedReason = j.State, j.Reason
		}
		out.Destinations = append(out.Destinations, d.CrossDest)
		out.infos[d.ID] = d
	}
	return out, nil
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
	res.Crosspost = s.autoCrosspost(ctx, siteID, d.Entry, opts.CrosspostText, opts.CrosspostAsk)
	return res, nil
}

// autoCrosspost posts to every destination set to auto that the entry has not
// skipped and is not already posted to.
func (s *Service) autoCrosspost(
	ctx context.Context,
	siteID string,
	ref EntryRef,
	texts map[string]string,
	ask []string,
) []CrossOutcome {
	st, err := s.crossState(siteID, ref)
	if err != nil || !st.exists { // a deleted or moved entry has nothing to announce
		return nil
	}
	var out []CrossOutcome
	for _, d := range st.Destinations {
		asked := d.Mode == schema.FediversePostExplicit && slices.Contains(ask, d.ID)
		if (d.Mode != schema.FediversePostAuto && !asked) || (d.Skipped && !asked) ||
			d.Post != nil {
			continue
		}
		switch d.State {
		case "signedout":
			out = append(out, CrossOutcome{Dest: d.ID, State: "signedout"})
		case "ready":
			release, ok := s.claimPost(siteID, ref, d.ID)
			if !ok { // the Outbox is sending this one
				continue
			}
			dest, _ := destByID(d.ID)
			out = append(
				out,
				dest.post(withClaim(ctx), s, siteID, ref, st.infos[d.ID], texts[d.ID]),
			)
			release()
		}
	}
	return out
}

// crossFail is the outcome of a post that did not happen: signed out when the
// account has no working sign-in, else failed with the reason.
func crossFail(dest string, err error) CrossOutcome {
	if errors.Is(err, ErrFediverseNoSession) || errors.Is(err, ErrAtprotoNoSession) ||
		errors.Is(err, ErrMicropubNoSession) || errors.Is(err, ErrDevtoNoSession) {
		return CrossOutcome{Dest: dest, State: "signedout"}
	}
	return CrossOutcome{
		Dest:    dest,
		State:   "failed",
		Detail:  err.Error(),
		offline: isNetworkError(err),
	}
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
		Body:    postBodyText(fmBody(data)),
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
	dest, ok := destByID(in.Kind)
	if !ok {
		return out, errors.New("unknown destination: " + in.Kind)
	}
	rules := dest.rules()
	limit, urlChars := rules.limit, rules.linkChars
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
	out.Count = rules.count(out.Text)
	return out, nil
}

// keyClash refuses a frontmatter key another feature already uses for its links.
func keyClash(sc schema.Schema, owner, key string) error {
	other := sc.KeyOwner(key, owner)
	if other == "" {
		return nil
	}
	names := map[string]string{
		"atproto": "Standard.site", "bluesky": "Bluesky", "fediverse": "the fediverse",
		"micropub": "Micropub",
	}
	return fmt.Errorf("the frontmatter key %q is already used by %s", key, names[other])
}
