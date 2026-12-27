package bridge

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"
	"time"

	"github.com/Omasiv/app/core/atproto"
	"github.com/Omasiv/app/core/atprotosite"
	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/publish"
	"github.com/Omasiv/app/core/standardsite"
	"github.com/Omasiv/app/core/wire"
)

// newStandardSiteHTTP fetches the deployed site's well-known file. Tests replace it.
var newStandardSiteHTTP = func() *http.Client { return &http.Client{Timeout: 15 * time.Second} }

// standardSiteTIDs makes the publication record's key.
var standardSiteTIDs atproto.TIDClock

// StandardSiteStatus is the site's Standard.site publishing (ADR 0206). The account is the signed-in Bluesky one, or
// an empty pair; with it, the publication's name and description are read from its server, best effort.
func StandardSiteStatus(dir, branch, prefix, username, token, metadataJSON, credentialsJSON string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	url := ""
	if st.sch.Bluesky != nil {
		url = st.sch.Bluesky.URL
	}
	out := wire.StandardSiteStatus{
		Suggestion: standardSiteWire(atprotosite.Suggest(st.snap.Main, st.sch, url)), Problem: st.sch.AtprotoError,
		Settings: wire.StandardSiteSettings{Collections: []wire.StandardSiteCollection{}},
	}
	s := st.sch.Atproto
	if s == nil {
		return &Reply{Value: encode(out)}
	}
	out.On, out.Settings = true, standardSiteWire(*s)
	sess, err := restoreAccount(metadataJSON, credentialsJSON)
	if err != nil || sess == nil {
		return &Reply{Value: encode(out)}
	}
	out.SameAccount = sess.Metadata().Identity.DID == s.DID
	if did, coll, rkey, err := atproto.ParseRecordURI(s.Publication); err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		r, now, err := newATProto().GetRecord(ctx, *sess, did, coll, rkey)
		*sess = now
		if err == nil {
			var v struct{ Name, Description string }
			if json.Unmarshal(r.Value, &v) == nil {
				out.Name, out.Description = v.Name, v.Description
			}
		}
	}
	out.Metadata, out.Credentials = accountStrings(sess)
	return &Reply{Value: encode(out)}
}

// StandardSiteSave turns Standard.site publishing on, or changes it (ADR 0206): the publication record on the signed-in
// account's server, and .omasiv/atproto.yml and the well-known file committed to the publish branch. inputJSON is
// {name, description, url, collections: [{name, publish, url}]}. Value is a wire.StandardSiteSaved, set even when it
// failed, for the account's tokens.
func StandardSiteSave(dir, branch, prefix, username, token, metadataJSON, credentialsJSON, inputJSON, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	sess, err := restoreAccount(metadataJSON, credentialsJSON)
	if err != nil {
		return failureReply(err)
	}
	var raw struct {
		Name, Description, URL string
		Collections            []wire.StandardSiteCollection
	}
	if err := json.Unmarshal([]byte(inputJSON), &raw); err != nil {
		return invalidReply(err.Error())
	}
	in := atprotosite.Input{
		Name: raw.Name, Description: raw.Description, URL: raw.URL,
		Collections: map[string]standardsite.Collection{},
	}
	for _, c := range raw.Collections {
		in.Collections[c.Name] = standardsite.Collection{Publish: c.Publish, URL: c.URL}
	}
	t := atprotosite.Target{Site: st.s, Client: newATProto(), Session: sess}
	var saved standardsite.Settings
	if st.sch.Atproto == nil {
		saved, err = atprotosite.Enable(context.Background(), t, st.snap, in, signature(name, email), time.Now(), &standardSiteTIDs)
	} else {
		saved, err = atprotosite.Update(context.Background(), t, st.snap, in, signature(name, email))
	}
	return standardSiteSaved(saved, sess, err)
}

// StandardSiteDisable stops publishing the site to Standard.site: the two files are removed, then the publication
// record is deleted, best effort. Documents already published stay. Value is a wire.StandardSiteSaved.
func StandardSiteDisable(dir, branch, prefix, username, token, metadataJSON, credentialsJSON, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	sess, err := restoreAccount(metadataJSON, credentialsJSON)
	if err != nil {
		return failureReply(err)
	}
	t := atprotosite.Target{Site: st.s, Client: newATProto(), Session: sess}
	err = atprotosite.Disable(context.Background(), t, st.snap, signature(name, email))
	return standardSiteSaved(standardsite.Settings{}, sess, err)
}

// StandardSiteCheckLive fetches the deployed site's well-known file and compares it with the publication. A site that
// can't be reached is said in Detail, not as a failure.
func StandardSiteCheckLive(dir, branch, prefix, username, token string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	if st.sch.Atproto == nil {
		return failureReply(atprotosite.ErrOff)
	}
	live, err := atprotosite.CheckLive(context.Background(), newStandardSiteHTTP(), *st.sch.Atproto)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.StandardSiteLive{URL: live.URL, OK: live.OK, Detail: live.Detail})}
}

func standardSiteSaved(s standardsite.Settings, sess *atproto.Session, err error) *Reply {
	meta, creds := accountStrings(sess)
	r := failureReply(err)
	r.Value = encode(wire.StandardSiteSaved{Settings: standardSiteWire(s), Metadata: meta, Credentials: creds})
	return r
}

func standardSiteWire(s standardsite.Settings) wire.StandardSiteSettings {
	out := wire.StandardSiteSettings{
		DID: s.DID, Publication: s.Publication, URL: s.URL, Key: s.Key, WellKnown: s.WellKnown,
		Collections: []wire.StandardSiteCollection{},
	}
	for name, c := range s.Collections {
		out.Collections = append(out.Collections, wire.StandardSiteCollection{Name: name, Publish: c.Publish, URL: c.URL})
	}
	sort.Slice(out.Collections, func(i, j int) bool { return out.Collections[i].Name < out.Collections[j].Name })
	return out
}

// StandardSiteEntry says how one published entry stands with the site's Standard.site publication (ADR 0207). An
// entry that is not on the publish branch is notFound.
func StandardSiteEntry(dir, branch, prefix, username, token, collection, path string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	out := wire.StandardSiteEntry{}
	s := st.sch.Atproto
	if s == nil || !s.Enabled(collection) {
		return &Reply{Value: encode(out)}
	}
	_, fields, err := entryFields(st.snap, st.sch, collection, path)
	if err != nil {
		return failureReply(err)
	}
	c := s.Collections[collection]
	l := standardsite.ReadLink(fields, s.Key)
	out.On, out.Mode, out.Included, out.URI = true, c.Publish, standardsite.Publishes(c, l), l.URI
	return &Reply{Value: encode(out)}
}

// StandardSiteChoose changes one published entry's place in the site's Standard.site publication (ADR 0207), straight
// on the publish branch, with the Bluesky sign-in. change is include (its link is written and its record put), exclude
// (the choice is recorded; a record already written stays), or retry (its record is put again, after a publish that
// left it pending or signed out). An entry with a draft is refused (draftPending). Value is a wire.StandardSiteChosen.
func StandardSiteChoose(dir, branch, prefix, username, token, metadataJSON, credentialsJSON, collection, path, change, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	sess, err := restoreAccount(metadataJSON, credentialsJSON)
	if err != nil {
		return failureReply(err)
	}
	t := publish.Target{Site: st.s, Client: newATProto(), Session: sess}
	ref := content.Ref{Collection: collection, Path: path}
	var out publish.Outcome
	switch change {
	case "include", "exclude":
		out, err = publish.Choose(context.Background(), t, st.snap, ref, change == "include", signature(name, email), time.Now(), &recordTIDs)
	case "retry":
		out, err = publish.Retry(context.Background(), t, st.snap, ref, time.Now(), &recordTIDs)
	default:
		return invalidReply("no change " + change + " (include, exclude or retry)")
	}
	meta, creds := accountStrings(sess)
	r := failureReply(err)
	r.Value = encode(wire.StandardSiteChosen{Outcome: recordOutcome(out), Metadata: meta, Credentials: creds})
	return r
}
