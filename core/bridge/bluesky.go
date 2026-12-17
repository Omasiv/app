package bridge

import (
	"context"
	"encoding/json"
	"sort"
	"time"

	"github.com/Omasiv/app/core/atproto"
	"github.com/Omasiv/app/core/bluesky"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/wire"
)

// Bluesky settings and posting (ADR 0047). The account is passed as two JSON strings: the metadata and the
// credentials of a session (see wire/bluesky.go). An empty pair is no account. The shell signs in (ADR 0017) and
// keeps both strings; the core keeps neither.

// newATProto is the client for Bluesky calls. Tests replace it to reach a fake PDS; the shell uses the default.
var newATProto = func() *atproto.Client { return atproto.New(atproto.Options{}) }

// postTIDs makes record keys for posts. One clock per process keeps its keys from repeating.
var postTIDs atproto.TIDClock

// restoreAccount rebuilds the session from its two JSON strings. An empty pair is no session. A pair that the core
// will not accept is signed out: the shell must sign in again.
func restoreAccount(metadataJSON, credentialsJSON string) (*atproto.Session, error) {
	if metadataJSON == "" && credentialsJSON == "" {
		return nil, nil
	}
	var m atproto.Metadata
	var c atproto.Credentials
	if err := json.Unmarshal([]byte(metadataJSON), &m); err != nil {
		return nil, bluesky.ErrSignedOut
	}
	if err := json.Unmarshal([]byte(credentialsJSON), &c); err != nil {
		return nil, bluesky.ErrSignedOut
	}
	s, err := atproto.Restore(m, c)
	if err != nil {
		return nil, bluesky.ErrSignedOut
	}
	return &s, nil
}

// accountStrings returns the session's two JSON strings as they are now, which may differ from what was passed when
// a call refreshed its tokens. Both are "" with no session.
func accountStrings(s *atproto.Session) (metadataJSON, credentialsJSON string) {
	if s == nil {
		return "", ""
	}
	m, _ := json.Marshal(s.Metadata())
	c, err := s.Credentials()
	if err != nil {
		return string(m), ""
	}
	cj, _ := json.Marshal(c)
	return string(m), string(cj)
}

// settingsWire is the wire shape of a Bluesky settings value, its collections sorted by name.
func settingsWire(b schema.Bluesky) wire.BlueskySettings {
	out := wire.BlueskySettings{DID: b.DID, URL: b.URL, Key: b.Key, Collections: []wire.BlueskyCollection{}}
	for name, c := range b.Collections {
		out.Collections = append(out.Collections, wire.BlueskyCollection{
			Name: name, Post: c.Post, URL: c.URL, Template: c.Template, LinkCard: c.LinkCard,
		})
	}
	sort.Slice(out.Collections, func(i, j int) bool { return out.Collections[i].Name < out.Collections[j].Name })
	return out
}

// decodeCollections reads the collections a save names: a JSON array of wire.BlueskyCollection; "" is none.
func decodeCollections(s string) (map[string]schema.BlueskyCollection, error) {
	out := map[string]schema.BlueskyCollection{}
	if s == "" {
		return out, nil
	}
	var rows []wire.BlueskyCollection
	if err := json.Unmarshal([]byte(s), &rows); err != nil {
		return nil, repo.ErrInvalid
	}
	for _, r := range rows {
		out[r.Name] = schema.BlueskyCollection{Post: r.Post, URL: r.URL, Template: r.Template, LinkCard: r.LinkCard}
	}
	return out, nil
}

// BlueskyStatus reads the site's Bluesky settings and a suggestion for turning them on.
func BlueskyStatus(dir, branch, prefix, username, token string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	s, err := bluesky.SiteStatus(st.snap)
	if err != nil {
		return failureReply(err)
	}
	out := wire.BlueskyStatus{On: s.On, Suggestion: settingsWire(s.Suggestion), Problem: s.Problem}
	if s.Settings != nil {
		out.Settings = settingsWire(*s.Settings)
	}
	return &Reply{Value: encode(out)}
}

// BlueskySaveSettings turns cross-posting on, or changes it, as one commit on the publish branch. The account is the
// signed-in session; collectionsJSON is a JSON array of wire.BlueskyCollection. Value is the saved settings.
func BlueskySaveSettings(dir, branch, prefix, username, token, metadataJSON, credentialsJSON, url, key, collectionsJSON, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	sess, err := restoreAccount(metadataJSON, credentialsJSON)
	if err != nil {
		return failureReply(err)
	}
	cols, err := decodeCollections(collectionsJSON)
	if err != nil {
		return failureReply(err)
	}
	t := bluesky.Target{Site: st.s, Client: newATProto(), Session: sess}
	saved, err := bluesky.Save(context.Background(), t, st.snap, bluesky.SettingsInput{URL: url, Key: key, Collections: cols}, signature(name, email))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(settingsWire(saved))}
}

// BlueskyDisable turns cross-posting off: it removes the settings file. Entries keep their links to posts made.
func BlueskyDisable(dir, branch, prefix, username, token, metadataJSON, credentialsJSON, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	sess, err := restoreAccount(metadataJSON, credentialsJSON)
	if err != nil {
		return failureReply(err)
	}
	t := bluesky.Target{Site: st.s, Client: newATProto(), Session: sess}
	return failureReply(bluesky.Disable(context.Background(), t, st.snap, signature(name, email)))
}

// BlueskyPreview is the suggested post for an entry: its text from the site's template, its link and its images.
func BlueskyPreview(dir, branch, prefix, username, token, collection, path string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	p, err := bluesky.Suggest(st.snap, collection, path, time.Now())
	if err != nil {
		return failureReply(err)
	}
	out := wire.BlueskyPreview{
		Text: p.Text, Link: p.Link, Title: p.Title, Description: p.Description,
		Limit: p.Limit, Image: p.Image, Images: []wire.BlueskyPreviewImage{},
	}
	for _, im := range p.Images {
		out.Images = append(out.Images, wire.BlueskyPreviewImage{Src: im.Src, Alt: im.Alt, Problem: im.Problem})
	}
	return &Reply{Value: encode(out)}
}

// BlueskyPost posts an entry to Bluesky and links the entry to the post. linkCard attaches a card to the entry; images
// attaches the body's images instead. Value is a wire.BlueskyPosted, and it is set even when Code is not empty: it
// carries the post made so far and the account's current tokens, which the shell stores again.
func BlueskyPost(dir, branch, prefix, username, token, metadataJSON, credentialsJSON, collection, path, text string, linkCard, images bool, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	sess, err := restoreAccount(metadataJSON, credentialsJSON)
	if err != nil {
		return failureReply(err)
	}
	t := bluesky.Target{Site: st.s, Client: newATProto(), Session: sess}
	posted, err := bluesky.Post(context.Background(), t, st.snap, collection, path,
		bluesky.Input{Text: text, LinkCard: linkCard, Images: images}, signature(name, email), time.Now(), &postTIDs)
	meta, creds := accountStrings(sess)
	out := wire.BlueskyPosted{
		URI: posted.URI, CID: posted.CID, LeftOut: posted.LeftOut,
		Metadata: meta, Credentials: creds,
	}
	r := failureReply(err)
	r.Value = encode(out)
	return r
}
