package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/Omasiv/app/core/devto"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/wire"
)

// dev.to settings and posting (ADR 0053). The shell signs in with its API key and passes the key to each post; the core
// keeps none. A post that is made but not linked returns its URL and ID with notLinked, and the shell passes both back
// as remembered on the retry, so dev.to is not asked for a second article.

// newDevtoHTTP is the HTTP client for dev.to. Nil uses the default. Tests set it to reach a test server.
var newDevtoHTTP = func() *http.Client { return nil }

// settingsWireDevto is the wire shape of a dev.to settings value, its collections sorted by name.
func settingsWireDevto(d schema.Devto) wire.DevtoSettings {
	out := wire.DevtoSettings{Account: d.Account, URL: d.URL, Key: d.Key, Collections: []wire.DevtoCollection{}}
	for name, c := range d.Collections {
		out.Collections = append(out.Collections, wire.DevtoCollection{
			Name: name, Post: c.Post, URL: c.URL, Publish: c.Publish, Tags: c.Tags, Cover: c.Cover,
		})
	}
	sort.Slice(out.Collections, func(i, j int) bool { return out.Collections[i].Name < out.Collections[j].Name })
	return out
}

// decodeDevtoCollections reads the collections a save names: a JSON array of wire.DevtoCollection; "" is none.
func decodeDevtoCollections(s string) (map[string]schema.DevtoCollection, error) {
	out := map[string]schema.DevtoCollection{}
	if s == "" {
		return out, nil
	}
	var rows []wire.DevtoCollection
	if err := json.Unmarshal([]byte(s), &rows); err != nil {
		return nil, repo.ErrInvalid
	}
	for _, r := range rows {
		out[r.Name] = schema.DevtoCollection{Post: r.Post, URL: r.URL, Publish: r.Publish, Tags: r.Tags, Cover: r.Cover}
	}
	return out, nil
}

// errDevtoKeyEmpty is the refusal for an empty API key.
var errDevtoKeyEmpty = errors.New("paste the dev.to API key")

// DevtoSignIn checks a pasted dev.to API key and returns the account it belongs to. A refused key is signedOut.
func DevtoSignIn(key string) *Reply {
	key = strings.TrimSpace(key)
	if key == "" {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errDevtoKeyEmpty})
	}
	account, err := devto.NewClient(key, newDevtoHTTP()).Me(context.Background())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.DevtoSignedIn{Account: account})}
}

// DevtoStatus reads the site's dev.to settings and a suggestion for turning them on.
func DevtoStatus(dir, branch, prefix, username, token string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	s, err := devto.SiteStatus(st.snap)
	if err != nil {
		return failureReply(err)
	}
	out := wire.DevtoStatus{On: s.On, Suggestion: settingsWireDevto(s.Suggestion), Problem: s.Problem}
	if s.Settings != nil {
		out.Settings = settingsWireDevto(*s.Settings)
	}
	return &Reply{Value: encode(out)}
}

// DevtoSaveSettings turns dev.to posting on, or changes it, as one commit on the publish branch. account is the dev.to
// username the shell signed in to; collectionsJSON is a JSON array of wire.DevtoCollection. Value is the saved settings.
func DevtoSaveSettings(dir, branch, prefix, username, token, account, url, key, collectionsJSON, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	cols, err := decodeDevtoCollections(collectionsJSON)
	if err != nil {
		return failureReply(err)
	}
	saved, err := devto.Save(context.Background(), devto.Target{Site: st.s}, st.snap,
		devto.Input{Account: account, URL: url, Key: key, Collections: cols}, signature(name, email))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(settingsWireDevto(saved))}
}

// DevtoDisable turns dev.to posting off: it removes the settings file. Entries keep their links to articles made.
func DevtoDisable(dir, branch, prefix, username, token, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	return failureReply(devto.Disable(context.Background(), devto.Target{Site: st.s}, st.snap, signature(name, email)))
}

// DevtoPreview is the article a post would send for an entry.
func DevtoPreview(dir, branch, prefix, username, token, collection, path string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	p, err := devto.Suggest(st.snap, collection, path, time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.DevtoPreview{
		Title: p.Title, Markdown: p.Markdown, CanonicalURL: p.CanonicalURL, Tags: append([]string{}, p.Tags...),
		Cover: p.Cover, Publish: p.Publish, Warnings: append([]string{}, p.Warnings...),
	})}
}

// DevtoPost creates the article on dev.to and links the entry to it. key is the shell's dev.to API key. remembered and
// rememberedID are the URL and ID of an article an earlier attempt made whose link did not save: then only the link is
// written and no second article is made. Value is a wire.DevtoPosted, set even when Code is not empty.
func DevtoPost(dir, branch, prefix, username, token, key, collection, path, remembered string, rememberedID int64, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	t := devto.Target{Site: st.s, Client: devto.NewClient(key, newDevtoHTTP())}
	posted, err := devto.Post(context.Background(), t, st.snap, collection, path,
		devto.PostInput{Remembered: devto.Posted{URL: remembered, ID: rememberedID}}, signature(name, email), time.Now())
	r := failureReply(err)
	r.Value = encode(wire.DevtoPosted{URL: posted.URL, ID: posted.ID})
	return r
}
