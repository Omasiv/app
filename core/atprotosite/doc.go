// Package atprotosite turns a site's atproto publishing on, changes its settings, and turns it off (ADR 0026).
// Turning on creates the publication record on the PDS and commits the settings file and the well-known file to
// the publish branch. The record is deleted again if the commit fails. Turning off removes the two files and then
// deletes the record, best effort: document records stay, as entries keep their references.
package atprotosite

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/Omasiv/app/core/atproto"
	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
	"github.com/Omasiv/app/core/standardsite"
	"github.com/go-git/go-git/v5/plumbing"
)

// WellKnownName is the well-known file's path below the site's root folder (static or public, when the site has one).
const WellKnownName = ".well-known/site.standard.publication"

var (
	// ErrOff: the site does not publish to atproto.
	ErrOff = errors.New("atprotosite: atproto is not on for this site")
	// ErrOn: the site already publishes to atproto.
	ErrOn = errors.New("atprotosite: atproto is already on for this site")
	// ErrSignedOut: the user is not signed in to an atproto account, so there is no PDS to write the record to.
	ErrSignedOut = errors.New("atprotosite: sign in to atproto first")
)

// Input is the user's choices for a site's atproto publishing. Empty fields take the suggested values.
type Input struct {
	Name        string // the publication's name, on the record
	Description string
	URL         string // the site's https address
	Key         string // the frontmatter key; fixed once entries use it
	WellKnown   string // repo path of the well-known file; "" = suggested
	Collections map[string]standardsite.Collection
}

// Target is where the flow writes: the site, and the atproto account the record goes to. A nil Session is signed out.
type Target struct {
	Site    *site.Site
	Client  *atproto.Client
	Session *atproto.Session
}

// Enable turns atproto on for the site. The input is checked against the site before anything is written, so a
// bad input leaves the PDS and the repository as they were.
func Enable(ctx context.Context, t Target, snap content.Snapshot, in Input, author repo.Signature, now time.Time, tids *atproto.TIDClock) (standardsite.Settings, error) {
	if _, found, err := standardsite.LoadSettings(snap.Main); err != nil {
		return standardsite.Settings{}, err
	} else if found {
		return standardsite.Settings{}, ErrOn
	}
	if t.Session == nil || t.Client == nil {
		return standardsite.Settings{}, ErrSignedOut
	}
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return standardsite.Settings{}, err
	}
	did := t.Session.Metadata().Identity.DID
	rkey := tids.Next(now)
	s := standardsite.Settings{
		DID:         did,
		Publication: atproto.RecordURI(did, standardsite.CollectionPublication, rkey),
		URL:         strings.TrimSuffix(strings.TrimSpace(in.URL), "/"),
		Key:         in.Key,
		WellKnown:   in.WellKnown,
		Collections: collections(sc.Collections, in.Collections),
	}
	if s.Key == "" {
		s.Key = standardsite.DefaultKey
	}
	if s.WellKnown == "" {
		s.WellKnown = suggestWellKnown(snap.Main)
	}
	names := collectionNames(sc.Collections)
	if err := checkRecordFields(in); err != nil {
		return standardsite.Settings{}, err
	}
	if err := s.Validate(names); err != nil {
		return standardsite.Settings{}, err
	}
	_, fresh, err := standardsite.PutPublication(ctx, t.Client, *t.Session, rkey, standardsite.PublicationRecord(s.URL, in.Name, in.Description))
	if err != nil {
		return standardsite.Settings{}, fmt.Errorf("atprotosite: create the publication record: %w", err)
	}
	// The call may have refreshed the tokens: the caller keeps the session as it is now.
	*t.Session = fresh
	// The record is written; the settings are the next step. If that step fails, the record is taken back.
	if err := commit(ctx, t, snap, s, nil, author, "Publish this site to atproto"); err != nil {
		dctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		if again, err := standardsite.DeletePublication(dctx, t.Client, *t.Session, rkey); err == nil {
			*t.Session = again
		}
		return standardsite.Settings{}, err
	}
	return s, nil
}

// Update changes the settings and rewrites the publication record. The DID, the record and the key stay: a key
// change would orphan every entry's reference.
func Update(ctx context.Context, t Target, snap content.Snapshot, in Input, author repo.Signature) (standardsite.Settings, error) {
	old, found, err := standardsite.LoadSettings(snap.Main)
	if err != nil {
		return standardsite.Settings{}, err
	}
	if !found {
		return standardsite.Settings{}, ErrOff
	}
	if in.Key != "" && in.Key != old.Key {
		return standardsite.Settings{}, errors.New("atprotosite: the frontmatter key can't be changed once atproto is on")
	}
	if t.Session == nil || t.Client == nil {
		return standardsite.Settings{}, ErrSignedOut
	}
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return standardsite.Settings{}, err
	}
	s := old
	s.URL = strings.TrimSuffix(strings.TrimSpace(in.URL), "/")
	if in.WellKnown != "" {
		s.WellKnown = in.WellKnown
	}
	if in.Collections != nil {
		s.Collections = collections(sc.Collections, in.Collections)
	}
	if err := checkRecordFields(in); err != nil {
		return standardsite.Settings{}, err
	}
	if err := s.Validate(collectionNames(sc.Collections)); err != nil {
		return standardsite.Settings{}, err
	}
	_, _, rkey, err := atproto.ParseRecordURI(old.Publication)
	if err != nil {
		return standardsite.Settings{}, fmt.Errorf("atprotosite: the publication URI: %w", err)
	}
	_, fresh, err := standardsite.PutPublication(ctx, t.Client, *t.Session, rkey, standardsite.PublicationRecord(s.URL, in.Name, in.Description))
	if err != nil {
		return standardsite.Settings{}, fmt.Errorf("atprotosite: update the publication record: %w", err)
	}
	*t.Session = fresh
	if err := commit(ctx, t, snap, s, &old, author, "Update atproto settings"); err != nil {
		return standardsite.Settings{}, err
	}
	return s, nil
}

// Disable turns atproto off: the settings and the well-known file are removed, then the publication record is
// deleted, best effort. Document records stay. An unreadable settings file can still be turned off.
func Disable(ctx context.Context, t Target, snap content.Snapshot, author repo.Signature) error {
	raw, err := fs.ReadFile(snap.Main, standardsite.SettingsFile)
	if errors.Is(err, fs.ErrNotExist) {
		return ErrOff
	}
	if err != nil {
		return err
	}
	s, perr := standardsite.ParseSettings(raw)
	files := []repo.Change{{Path: standardsite.SettingsFile, Delete: true}}
	if perr == nil && wellKnownOK(s.WellKnown) {
		if _, err := fs.Stat(snap.Main, s.WellKnown); err == nil {
			files = append(files, repo.Change{Path: s.WellKnown, Delete: true})
		}
	}
	if _, err := t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev), files, "Stop publishing this site to atproto", author); err != nil {
		return err
	}
	if perr != nil || t.Session == nil || t.Client == nil {
		return nil
	}
	_, _, rkey, err := atproto.ParseRecordURI(s.Publication)
	if err != nil {
		return nil
	}
	dctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	// Best effort: the files are gone.
	if fresh, err := standardsite.DeletePublication(dctx, t.Client, *t.Session, rkey); err == nil {
		*t.Session = fresh
	}
	return nil
}

// commit writes the settings file and the well-known file to the publish branch, on the revision the snapshot
// shows. A previous well-known file that the new settings move is removed.
func commit(ctx context.Context, t Target, snap content.Snapshot, s standardsite.Settings, old *standardsite.Settings, author repo.Signature, msg string) error {
	data, err := standardsite.MarshalSettings(s)
	if err != nil {
		return err
	}
	changes := []repo.Change{{Path: standardsite.SettingsFile, Content: data}}
	if old != nil && old.WellKnown != "" && old.WellKnown != s.WellKnown && wellKnownOK(old.WellKnown) {
		if _, err := fs.Stat(snap.Main, old.WellKnown); err == nil {
			changes = append(changes, repo.Change{Path: old.WellKnown, Delete: true})
		}
	}
	changes = append(changes, repo.Change{Path: s.WellKnown, Content: []byte(s.WellKnownBody())})
	_, err = t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev), changes, msg, author)
	return err
}

// Live is what the deployed site serves at its well-known address.
type Live struct {
	URL    string
	OK     bool
	Detail string
}

// CheckLive fetches the deployed site's well-known file and compares it with the publication URI. A site that
// cannot be reached is reported in Detail, not as an error.
func CheckLive(ctx context.Context, httpc *http.Client, s standardsite.Settings) (Live, error) {
	u, err := url.Parse(s.URL)
	if err != nil {
		return Live{}, err
	}
	u.Path = "/.well-known/site.standard.publication"
	out := Live{URL: u.String()}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, out.URL, nil)
	if err != nil {
		return Live{}, err
	}
	resp, err := httpc.Do(req)
	if err != nil {
		out.Detail = "could not reach the site: " + err.Error()
		return out, nil
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	got := strings.TrimSpace(string(body))
	switch {
	case resp.StatusCode != http.StatusOK:
		out.Detail = fmt.Sprintf("the site answered %d; deploy it after turning atproto on", resp.StatusCode)
	case got != s.Publication:
		out.Detail = "the site serves a different publication: " + truncate(got, 200)
	default:
		out.OK, out.Detail = true, "the site serves this publication"
	}
	return out, nil
}

// suggestWellKnown puts the well-known file under the site's static or public folder when it has one.
func suggestWellKnown(site fs.FS) string {
	for _, root := range []string{"static", "public"} {
		if st, err := fs.Stat(site, root); err == nil && st.IsDir() {
			return root + "/" + WellKnownName
		}
	}
	return WellKnownName
}

// collections is the input's collections, or for each collection of the site a suggestion: every entry, at
// the collection's folder name with the slug, as pressroom suggests.
func collections(cs []schema.Collection, in map[string]standardsite.Collection) map[string]standardsite.Collection {
	out := map[string]standardsite.Collection{}
	for _, c := range cs {
		if v, ok := in[c.Name]; ok {
			out[c.Name] = v
			continue
		}
		last := c.Path[strings.LastIndex(c.Path, "/")+1:]
		out[c.Name] = standardsite.Collection{Publish: standardsite.PublishAll, URL: "/" + last + "/{slug}/"}
	}
	return out
}

func collectionNames(cs []schema.Collection) []string {
	names := make([]string, len(cs))
	for i, c := range cs {
		names[i] = c.Name
	}
	sort.Strings(names)
	return names
}

// checkRecordFields bounds the publication record's text, as the lexicon does.
func checkRecordFields(in Input) error {
	switch {
	case strings.TrimSpace(in.Name) == "" || len([]rune(in.Name)) > 300:
		return errors.New("atprotosite: the site needs a name (up to 300 characters)")
	case len([]rune(in.Description)) > 3000:
		return errors.New("atprotosite: the description is too long (up to 3000 characters)")
	}
	return nil
}

// wellKnownOK says whether a settings path is a file path inside the site: no traversal, no absolute paths.
func wellKnownOK(p string) bool {
	return p != "" && fs.ValidPath(p) && path.Clean(p) == p && !strings.HasPrefix(p, "/")
}

func truncate(v string, n int) string {
	if r := []rune(v); len(r) > n {
		return string(r[:n]) + "…"
	}
	return v
}

// Suggest is what turning atproto on would write when the user changes nothing: every collection publishes all its
// entries at its page address (its folder's name when it has none), the default key, and the well-known file under
// the site's root folder. url is the site's address, when the caller knows it.
func Suggest(site fs.FS, sc schema.Schema, url string) standardsite.Settings {
	cols := collections(sc.Collections, nil)
	for _, c := range sc.Collections {
		if u := c.PageURL(); u != "" {
			cols[c.Name] = standardsite.Collection{Publish: standardsite.PublishAll, URL: u}
		}
	}
	return standardsite.Settings{
		URL: strings.TrimSuffix(strings.TrimSpace(url), "/"), Key: standardsite.DefaultKey,
		WellKnown: suggestWellKnown(site), Collections: cols,
	}
}
