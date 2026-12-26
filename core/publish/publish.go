package publish

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"sort"
	"time"

	"github.com/Omasiv/app/core/atproto"
	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/frontmatter"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
	"github.com/Omasiv/app/core/standardsite"
	"github.com/go-git/go-git/v5/plumbing"
)

var (
	// ErrOff: the site does not publish to atproto.
	ErrOff = errors.New("publish: this site does not publish to atproto")
	// ErrDraft: the entry has a draft, which would carry its old link back when it is published.
	ErrDraft = errors.New("publish: the entry has unpublished changes; publish or discard them first")
)

// Outcome states, for what happened to an entry's record.
const (
	Published = "published"
	Pending   = "pending"   // the record could not be written; Retry writes it again
	SignedOut = "signedOut" // no atproto session; Retry writes it once signed in
	Deleted   = "deleted"
)

// Plan is a draft's publish, worked out before anything is written.
type Plan struct {
	Draft     string
	Tip       plumbing.Hash
	Overrides map[string][]byte // entry files as the publish commit must have them (links written in)
	Puts      []Put
	Deletes   []Delete
}

// Put is one document record to write. Err is set when the record cannot be built (for example, the site
// has no publication record yet); the entry still publishes, and its record is pending.
type Put struct {
	Entry  content.Ref
	RKey   string
	Record map[string]any
	Err    error
}

// Delete is a document record to remove, because the draft removes its entry.
type Delete struct {
	Entry content.Ref
	URI   string
}

// Outcome is what happened to an entry's record.
type Outcome struct {
	Entry  content.Ref `json:"entry"`
	URI    string      `json:"uri,omitempty"`
	State  string      `json:"state"`
	Detail string      `json:"detail,omitempty"`
}

// Result is a completed publish: the publish branch's new revision, and the record outcomes.
type Result struct {
	Rev      plumbing.Hash
	Outcomes []Outcome
}

// Target is where a publish goes: the site, and the atproto account its records go to. A nil Session means
// the user is signed out: entries publish, and their records wait.
type Target struct {
	Site    *site.Site
	Client  *atproto.Client
	Session *atproto.Session
}

// Prepare plans the publish of draft from snap. Nothing is written. A site with no settings file has no
// records: the plan only publishes the draft.
func Prepare(snap content.Snapshot, draft string, now time.Time, tids *atproto.TIDClock) (Plan, error) {
	var d *site.View
	for i := range snap.Drafts {
		if snap.Drafts[i].Name == draft {
			d = &snap.Drafts[i]
		}
	}
	if d == nil {
		return Plan{}, fmt.Errorf("publish: draft %s: %w", draft, repo.ErrNotFound)
	}
	plan := Plan{Draft: draft, Tip: d.Tip}
	settings, found, err := standardsite.LoadSettings(snap.Main)
	if err != nil {
		return Plan{}, err
	}
	if !found {
		return plan, nil
	}
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return Plan{}, err
	}
	if err := settings.Validate(collectionNames(sc.Collections)); err != nil {
		return Plan{}, fmt.Errorf("%s: %w", standardsite.SettingsFile, err)
	}
	touched := append([]string(nil), d.Touched...)
	sort.Strings(touched)
	for _, p := range touched {
		c, ok := collectionFor(sc.Collections, settings, p)
		if !ok {
			continue
		}
		ref := content.Ref{Collection: c.Name, Path: p}
		if deletedIn(d.FS, p) {
			if err := snap.Ensure(p); err != nil {
				return Plan{}, err
			}
			if uri, ok := linkOnMain(snap.Main, settings, p); ok {
				plan.Deletes = append(plan.Deletes, Delete{Entry: ref, URI: uri})
			}
			continue
		}
		data, err := fs.ReadFile(d.FS, p)
		if err != nil {
			return Plan{}, fmt.Errorf("publish: %s: %w", p, err)
		}
		lp, err := standardsite.PlanEntry(settings, c.Name, p, data, nil, now, tids)
		if err != nil {
			return Plan{}, err
		}
		if lp == nil {
			continue // this entry does not publish to atproto
		}
		if lp.Changed {
			if plan.Overrides == nil {
				plan.Overrides = map[string][]byte{}
			}
			plan.Overrides[p] = lp.Data
		}
		if !lp.WillPut() {
			continue
		}
		record, err := documentFor(settings, bskyKey(sc), c.Name, p, lp.Data, now)
		plan.Puts = append(plan.Puts, Put{Entry: ref, RKey: lp.RKey, Record: record, Err: err})
	}
	return plan, nil
}

// LeavePublished takes the files that keep the publish branch's version out of the plan (ADR 0220): they get no link, and
// their records stay as they are.
func (p *Plan) LeavePublished(resolve map[string]site.Choice) {
	kept := func(path string) bool { return resolve[path].Side == site.Theirs }
	for path := range p.Overrides {
		if kept(path) {
			delete(p.Overrides, path)
		}
	}
	p.Puts = slices.DeleteFunc(p.Puts, func(x Put) bool { return kept(x.Entry.Path) })
	p.Deletes = slices.DeleteFunc(p.Deletes, func(x Delete) bool { return kept(x.Entry.Path) })
}

// Publish publishes the plan: the draft on the publish branch (with the links in its entries), then the
// records. A conflict or a moved draft is returned as the site returns it, and nothing is written.
func Publish(ctx context.Context, t Target, plan Plan, author repo.Signature, message string) (Result, error) {
	if t.Site == nil {
		return Result{}, errors.New("publish: no site")
	}
	rev, err := t.Site.Publish(ctx, plan.Draft, site.PublishOptions{
		Author: author, Message: message, Override: plan.Overrides, ExpectTip: plan.Tip,
	})
	if err != nil {
		return Result{}, err
	}
	return Result{Rev: rev, Outcomes: Records(ctx, t, plan)}, nil
}

// Records writes a plan's records once its draft is on the publish branch, with the plan's overrides: each record
// to put, then each to remove. It is for a caller that published the draft itself (the bridge publishes through
// content.Publish, which checks the draft's field rules first). Outcomes are in the plan's order.
func Records(ctx context.Context, t Target, plan Plan) []Outcome {
	var out []Outcome
	for _, p := range plan.Puts {
		out = append(out, put(ctx, t, p))
	}
	for _, d := range plan.Deletes {
		out = append(out, remove(ctx, t, d))
	}
	return out
}

// Choose includes a published entry in the site's Standard.site publication, or leaves it out (ADR 0207): the
// entry's link, with its choice, is committed straight to the publish branch, then its record is put. Leaving it out
// records the choice, then deletes the record (ADR 0210); the link keeps its URI, so including the entry again
// writes the same record. The entry must not have a draft, which would carry its
// old link back. Nothing is written when the entry already stands as asked; its outcome is then empty.
func Choose(ctx context.Context, t Target, snap content.Snapshot, ref content.Ref, include bool, author repo.Signature, now time.Time, tids *atproto.TIDClock) (Outcome, error) {
	settings, found, err := standardsite.LoadSettings(snap.Main)
	if err != nil {
		return Outcome{}, err
	}
	if !found {
		return Outcome{}, ErrOff
	}
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return Outcome{}, err
	}
	c, err := content.CollectionNamed(sc.Collections, ref.Collection)
	if err != nil {
		return Outcome{}, err
	}
	p, err := content.CheckPath(c, ref.Path)
	if err != nil {
		return Outcome{}, err
	}
	if !settings.Enabled(c.Name) {
		return Outcome{}, fmt.Errorf("publish: collection %q does not publish to atproto", c.Name)
	}
	if snap.Touched(p) {
		return Outcome{}, ErrDraft
	}
	if err := snap.Ensure(p); err != nil {
		return Outcome{}, err
	}
	data, err := fs.ReadFile(snap.Main, p)
	if err != nil {
		return Outcome{}, fmt.Errorf("publish: %s: %w", p, repo.ErrNotFound)
	}
	lp, err := standardsite.PlanEntry(settings, c.Name, p, data, &include, now, tids)
	if err != nil {
		return Outcome{}, err
	}
	if lp != nil && lp.Changed {
		msg := "Leave the entry out of the Standard.site publication"
		if include {
			msg = "Include the entry in the Standard.site publication"
		}
		if _, err := t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev), []repo.Change{{Path: p, Content: lp.Data}}, msg, author); err != nil {
			return Outcome{}, err
		}
	}
	// Leaving out deletes even when the choice was already made, so a delete that failed can be tried again.
	if !include {
		if uri, ok := linkIn(data, settings); ok {
			return remove(ctx, t, Delete{Entry: ref, URI: uri}), nil
		}
		return Outcome{Entry: ref}, nil
	}
	if !lp.WillPut() {
		return Outcome{Entry: ref}, nil
	}
	record, err := documentFor(settings, bskyKey(sc), c.Name, p, lp.Data, now)
	return put(ctx, t, Put{Entry: ref, RKey: lp.RKey, Record: record, Err: err}), nil
}

// Retry writes the document record of an entry that is already linked: after a pending or signed-out
// outcome. An entry with no link needs a publish first, since its link has to reach the publish branch.
func Retry(ctx context.Context, t Target, snap content.Snapshot, ref content.Ref, now time.Time, tids *atproto.TIDClock) (Outcome, error) {
	settings, found, err := standardsite.LoadSettings(snap.Main)
	if err != nil {
		return Outcome{}, err
	}
	if !found {
		return Outcome{}, ErrOff
	}
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return Outcome{}, err
	}
	c, err := content.CollectionNamed(sc.Collections, ref.Collection)
	if err != nil {
		return Outcome{}, err
	}
	p, err := content.CheckPath(c, ref.Path)
	if err != nil {
		return Outcome{}, err
	}
	if !settings.Enabled(c.Name) {
		return Outcome{}, fmt.Errorf("publish: collection %q does not publish to atproto", c.Name)
	}
	if err := snap.Ensure(p); err != nil {
		return Outcome{}, err
	}
	data, err := fs.ReadFile(snap.Main, p)
	if err != nil {
		return Outcome{}, fmt.Errorf("publish: %s: %w", p, repo.ErrNotFound)
	}
	lp, err := standardsite.PlanEntry(settings, c.Name, p, data, nil, now, tids)
	if err != nil {
		return Outcome{}, err
	}
	if lp == nil || !lp.WillPut() {
		return Outcome{}, fmt.Errorf("publish: %s does not publish to atproto", p)
	}
	if lp.Changed {
		return Outcome{}, fmt.Errorf("publish: %s has no atproto link yet; publish the entry first", p)
	}
	record, err := documentFor(settings, bskyKey(sc), c.Name, p, data, now)
	return put(ctx, t, Put{Entry: ref, RKey: lp.RKey, Record: record, Err: err}), nil
}

// put writes one record and says how it went. A missing session or a failed write is not an error of the
// publish: the outcome says the record is waiting.
func put(ctx context.Context, t Target, p Put) Outcome {
	out := Outcome{Entry: p.Entry}
	if p.Err != nil {
		out.State, out.Detail = Pending, p.Err.Error()
		return out
	}
	if t.Session == nil || t.Client == nil {
		out.State, out.Detail = SignedOut, "not signed in to atproto"
		return out
	}
	// A put replaces the whole record, so a Bluesky post reference that the record already has is carried
	// forward. The reference comes from the record rather than the entry's file: the Bluesky settings that
	// name the file's key are not read yet. A reference that the record gets from the entry wins.
	if _, ok := p.Record["bskyPostRef"]; !ok {
		ref, err := carriedRef(ctx, t, p.RKey)
		if err != nil {
			out.State, out.Detail = Pending, "read the record's Bluesky reference: "+err.Error()
			return out
		}
		if ref != nil {
			p.Record["bskyPostRef"] = ref
		}
	}
	res, sess, err := standardsite.PutDocument(ctx, t.Client, *t.Session, p.RKey, p.Record)
	keepSession(t.Session, sess)
	if err != nil {
		out.State, out.Detail = Pending, err.Error()
		return out
	}
	out.State, out.URI = Published, res.URI
	return out
}

// carriedRef is the Bluesky post reference the document record at rkey has now, or nil when there is no record
// or it has no reference.
func carriedRef(ctx context.Context, t Target, rkey string) (map[string]any, error) {
	did := t.Session.Metadata().Identity.DID
	rec, sess, err := t.Client.GetRecord(ctx, *t.Session, did, standardsite.CollectionDocument, rkey)
	keepSession(t.Session, sess)
	if errors.Is(err, atproto.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var v struct {
		Ref map[string]any `json:"bskyPostRef"`
	}
	if err := json.Unmarshal(rec.Value, &v); err != nil {
		return nil, err
	}
	return v.Ref, nil
}

// remove deletes one record. A missing record is not an error (standardsite's DeleteDocument).
func remove(ctx context.Context, t Target, d Delete) Outcome {
	out := Outcome{Entry: d.Entry, URI: d.URI}
	if t.Session == nil || t.Client == nil {
		out.State, out.Detail = Pending, "not signed in: the record stays until it is deleted"
		return out
	}
	_, rkey, err := rkeyOf(d.URI)
	if err != nil {
		out.State, out.Detail = Pending, err.Error()
		return out
	}
	sess, err := standardsite.DeleteDocument(ctx, t.Client, *t.Session, rkey)
	keepSession(t.Session, sess)
	if err != nil {
		out.State, out.Detail = Pending, err.Error()
		return out
	}
	out.State = Deleted
	return out
}

// keepSession stores a refreshed session, so the next call uses it. A zero session (from an error that
// returned none) is not stored.
func keepSession(dst *atproto.Session, s atproto.Session) {
	if s.Metadata().Identity.DID != "" {
		*dst = s
	}
}

// documentFor builds the record for an entry from its file as the publish commit will have it.
// bskyKey is the frontmatter key the entry's Bluesky post reference is read from, "" when the site does not
// post to Bluesky.
func bskyKey(sc schema.Schema) string {
	if sc.Bluesky == nil {
		return ""
	}
	return sc.Bluesky.Key
}

func documentFor(s standardsite.Settings, bsky, collection, p string, data []byte, now time.Time) (map[string]any, error) {
	doc, err := frontmatter.Parse(data)
	if err != nil {
		return nil, err
	}
	d := standardsite.DocumentFromEntry(content.Slug(p), doc.Fields(), string(doc.Body()), now, bsky)
	return standardsite.DocumentRecord(s, collection, d)
}

// linkOnMain is the document record URI the entry's file on the publish branch links to, when it links to
// this site's document record.
func linkOnMain(main fs.FS, s standardsite.Settings, p string) (string, bool) {
	data, err := fs.ReadFile(main, p)
	if err != nil {
		return "", false
	}
	return linkIn(data, s)
}

// linkIn is the URI of the site's document record that an entry's file links to.
func linkIn(data []byte, s standardsite.Settings) (string, bool) {
	doc, err := frontmatter.Parse(data)
	if err != nil {
		return "", false
	}
	l := standardsite.ReadLink(doc.Fields(), s.Key)
	did, coll, _, err := atproto.ParseRecordURI(l.URI)
	if err != nil || did != s.DID || coll != standardsite.CollectionDocument {
		return "", false
	}
	return l.URI, true
}

// rkeyOf splits a record URI into its DID and record key.
func rkeyOf(uri string) (string, string, error) {
	did, _, rkey, err := atproto.ParseRecordURI(uri)
	return did, rkey, err
}

// collectionFor is the enabled collection that holds p, if one does.
func collectionFor(cs []schema.Collection, s standardsite.Settings, p string) (schema.Collection, bool) {
	for _, c := range cs {
		if !s.Enabled(c.Name) {
			continue
		}
		if _, err := content.CheckPath(c, p); err == nil {
			return c, true
		}
	}
	return schema.Collection{}, false
}

// deletedIn reports whether the draft's files lack p.
func deletedIn(files fs.FS, p string) bool {
	_, err := fs.Stat(files, path.Clean(p))
	return err != nil
}

func collectionNames(cs []schema.Collection) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.Name
	}
	return out
}
