package bridge

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"
	"time"

	"github.com/Omasiv/app/core/micropub"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/wire"
)

// Micropub settings and posting (ADR 0048). The shell signs in to the endpoint and passes the endpoint and token to
// each call; the core keeps neither. A post that is made but not linked returns its address with notLinked, and the
// shell passes that address back as remembered on the retry.

// newMicropubHTTP is the HTTP client for posts. Nil uses the default. Tests set it to reach a test endpoint.
var newMicropubHTTP = func() *http.Client { return nil }

// settingsWireMicropub is the wire shape of a Micropub settings value, its collections sorted by name.
func settingsWireMicropub(m schema.Micropub) wire.MicropubSettings {
	out := wire.MicropubSettings{Endpoint: m.Endpoint, URL: m.URL, Key: m.Key, Collections: []wire.MicropubCollection{}}
	for name, c := range m.Collections {
		out.Collections = append(out.Collections, wire.MicropubCollection{
			Name: name, Post: c.Post, URL: c.URL, Template: c.Template, Title: c.Title, Tags: c.Tags,
		})
	}
	sort.Slice(out.Collections, func(i, j int) bool { return out.Collections[i].Name < out.Collections[j].Name })
	return out
}

// decodeMicropubCollections reads the collections a save names: a JSON array of wire.MicropubCollection; "" is none.
func decodeMicropubCollections(s string) (map[string]schema.MicropubCollection, error) {
	out := map[string]schema.MicropubCollection{}
	if s == "" {
		return out, nil
	}
	var rows []wire.MicropubCollection
	if err := json.Unmarshal([]byte(s), &rows); err != nil {
		return nil, repo.ErrInvalid
	}
	for _, r := range rows {
		out[r.Name] = schema.MicropubCollection{Post: r.Post, URL: r.URL, Template: r.Template, Title: r.Title, Tags: r.Tags}
	}
	return out, nil
}

// MicropubStatus reads the site's Micropub settings and a suggestion for turning them on.
func MicropubStatus(dir, branch, prefix, username, token string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	s, err := micropub.SiteStatus(st.snap)
	if err != nil {
		return failureReply(err)
	}
	out := wire.MicropubStatus{On: s.On, Suggestion: settingsWireMicropub(s.Suggestion), Problem: s.Problem}
	if s.Settings != nil {
		out.Settings = settingsWireMicropub(*s.Settings)
	}
	return &Reply{Value: encode(out)}
}

// MicropubSaveSettings turns Micropub posting on, or changes it, as one commit on the publish branch. endpoint is the
// account the shell signed in to; collectionsJSON is a JSON array of wire.MicropubCollection. Value is the saved settings.
func MicropubSaveSettings(dir, branch, prefix, username, token, endpoint, url, key, collectionsJSON, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	cols, err := decodeMicropubCollections(collectionsJSON)
	if err != nil {
		return failureReply(err)
	}
	saved, err := micropub.Save(context.Background(), micropub.Target{Site: st.s}, st.snap,
		micropub.Input{Endpoint: endpoint, URL: url, Key: key, Collections: cols}, signature(name, email))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(settingsWireMicropub(saved))}
}

// MicropubDisable turns Micropub posting off: it removes the settings file. Entries keep their links to posts made.
func MicropubDisable(dir, branch, prefix, username, token, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	return failureReply(micropub.Disable(context.Background(), micropub.Target{Site: st.s}, st.snap, signature(name, email)))
}

// MicropubPreview is the suggested post for an entry: its text from the collection's template, its link and images.
func MicropubPreview(dir, branch, prefix, username, token, collection, path string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	p, err := micropub.Suggest(st.snap, collection, path, time.Now())
	if err != nil {
		return failureReply(err)
	}
	out := wire.MicropubPreview{
		Text: p.Text, Link: p.Link, Title: p.Title, Name: p.Name,
		Tags: append([]string{}, p.Tags...), Images: []wire.MicropubImage{}, Problems: append([]string{}, p.Problems...),
	}
	for _, im := range p.Images {
		out.Images = append(out.Images, wire.MicropubImage{Src: im.Src, Alt: im.Alt})
	}
	return &Reply{Value: encode(out)}
}

// MicropubPost creates the post on the endpoint and links the entry to it. remembered is the address of a post made
// earlier whose link did not save (notLinked): then only the link is written and no second post is made. noImages
// posts the text alone. Value is a wire.MicropubPosted, set even when Code is not empty.
func MicropubPost(dir, branch, prefix, username, token, endpoint, endpointToken, collection, path, text string, noImages bool, remembered, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	client := micropub.NewClient(endpoint, endpointToken, newMicropubHTTP())
	t := micropub.Target{Site: st.s, Client: client}
	posted, err := micropub.Post(context.Background(), t, st.snap, collection, path,
		micropub.PostInput{Text: text, NoImages: noImages, Remembered: remembered}, signature(name, email), time.Now())
	out := wire.MicropubPosted{URL: posted.URL, LeftOut: posted.LeftOut}
	r := failureReply(err)
	r.Value = encode(out)
	return r
}
