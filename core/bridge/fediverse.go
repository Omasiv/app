package bridge

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"
	"time"

	"github.com/Omasiv/app/core/fediverse"
	"github.com/Omasiv/app/core/fediversepost"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/wire"
)

// Fediverse settings and posting (ADR 0049). The shell signs in to its server and passes the instance and the token
// to each call; the core keeps neither. Saving settings requires a signed-in account, because the core checks that the
// account is the one the settings name.

// newFediverseHTTP is the HTTP client for the server. Nil uses the default. Tests set it to reach a test server.
var newFediverseHTTP = func() *http.Client { return nil }

// fediverseProvider is the signed-in server, or nil with no instance or token.
func fediverseProvider(instance, token string) fediverse.Provider {
	if instance == "" || token == "" {
		return nil
	}
	return fediverse.NewMastodon(instance, token, newFediverseHTTP())
}

// settingsWireFediverse is the wire shape of fediverse settings, its collections sorted by name.
func settingsWireFediverse(f schema.Fediverse) wire.FediverseSettings {
	out := wire.FediverseSettings{Acct: f.Acct, Instance: f.Instance, URL: f.URL, Key: f.Key, Collections: []wire.FediverseCollection{}}
	for name, c := range f.Collections {
		out.Collections = append(out.Collections, wire.FediverseCollection{
			Name: name, Post: c.Post, URL: c.URL, Template: c.Template, Visibility: c.Visibility,
		})
	}
	sort.Slice(out.Collections, func(i, j int) bool { return out.Collections[i].Name < out.Collections[j].Name })
	return out
}

// decodeFediverseCollections reads the collections a save names: a JSON array of wire.FediverseCollection; "" is none.
func decodeFediverseCollections(s string) (map[string]schema.FediverseCollection, error) {
	out := map[string]schema.FediverseCollection{}
	if s == "" {
		return out, nil
	}
	var rows []wire.FediverseCollection
	if err := json.Unmarshal([]byte(s), &rows); err != nil {
		return nil, repo.ErrInvalid
	}
	for _, r := range rows {
		out[r.Name] = schema.FediverseCollection{Post: r.Post, URL: r.URL, Template: r.Template, Visibility: r.Visibility}
	}
	return out, nil
}

// FediverseStatus reads the site's fediverse settings and a suggestion for turning them on.
func FediverseStatus(dir, branch, prefix, username, token string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	s, err := fediversepost.SiteStatus(st.snap)
	if err != nil {
		return failureReply(err)
	}
	out := wire.FediverseStatus{On: s.On, Suggestion: settingsWireFediverse(s.Suggestion), Problem: s.Problem}
	if s.Settings != nil {
		out.Settings = settingsWireFediverse(*s.Settings)
	}
	return &Reply{Value: encode(out)}
}

// FediverseSaveSettings turns fediverse posting on, or changes it, as one commit on the publish branch. The instance
// and token are the signed-in account: the core checks them against acct, so a save needs them. collectionsJSON is a
// JSON array of wire.FediverseCollection. Value is the saved settings.
func FediverseSaveSettings(dir, branch, prefix, username, token, instance, accountToken, acct, url, key, collectionsJSON, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	provider := fediverseProvider(instance, accountToken)
	if provider == nil {
		return failureReply(fediversepost.ErrSignedOut)
	}
	cols, err := decodeFediverseCollections(collectionsJSON)
	if err != nil {
		return failureReply(err)
	}
	saved, err := fediversepost.SaveSettings(context.Background(),
		fediversepost.SettingsTarget{Site: st.s, Provider: provider}, st.snap,
		fediversepost.SettingsInput{Acct: acct, Instance: instance, URL: url, Key: key, Collections: cols},
		signature(name, email))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(settingsWireFediverse(saved))}
}

// FediverseDisable turns fediverse posting off: it removes the settings file. Entries keep their links to posts made.
func FediverseDisable(dir, branch, prefix, username, token, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	return failureReply(fediversepost.DisableSettings(context.Background(),
		fediversepost.SettingsTarget{Site: st.s}, st.snap, signature(name, email)))
}

// FediversePreview is the suggested post for an entry: its text from the collection's template, and its link. The
// instance and token are optional: with them the text is cut to the server's limit.
func FediversePreview(dir, branch, prefix, username, token, instance, accountToken, collection, path string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	p, err := fediversepost.Suggest(context.Background(), fediverseProvider(instance, accountToken), st.snap, collection, path, time.Now())
	if err != nil {
		return failureReply(err)
	}
	out := wire.FediversePreview{
		Text: p.Text, Visibility: p.Visibility, Link: p.Link, Limit: p.Limit, Used: p.Used,
		Images: []wire.FediverseImage{}, Problems: append([]string{}, p.Problems...),
	}
	for _, im := range p.Images {
		out.Images = append(out.Images, wire.FediverseImage{Src: im.Src, Alt: im.Alt})
	}
	return &Reply{Value: encode(out)}
}

// FediversePost posts an entry to the signed-in server and links the entry to the post. visibility "" takes the
// collection's. Value is a wire.FediversePosted, set even when Code is not empty.
func FediversePost(dir, branch, prefix, username, token, instance, accountToken, collection, path, text, visibility string, noImages bool, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	posted, err := fediversepost.Post(context.Background(),
		fediversepost.Target{Site: st.s, Provider: fediverseProvider(instance, accountToken)}, st.snap,
		collection, path, fediversepost.Input{Text: text, Visibility: visibility, NoImages: noImages},
		signature(name, email), time.Now())
	r := failureReply(err)
	r.Value = encode(wire.FediversePosted{URL: posted.URL, ID: posted.ID, Instance: posted.Instance, LeftOut: posted.LeftOut})
	return r
}
