// Package micropub holds a site's Micropub settings (ADR 0033) and posting to a Micropub endpoint (ADR 0034). The
// settings are one file on the publish branch, .omasiv/micropub.yml, written as a commit with the base check every
// publish-branch write has. A post is created through a Client the shell builds from the endpoint and token it holds;
// the core keeps neither.
package micropub

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
	"github.com/go-git/go-git/v5/plumbing"
)

// ErrSettings: the Micropub settings would not be valid for this site. The message says why; the error wraps this.
var ErrSettings = errors.New("micropub: the settings are not valid for this site")

// ErrOff: the site has no Micropub settings to turn off.
var ErrOff = errors.New("micropub: Micropub posting is not turned on for this site")

// Status is a site's Micropub state as committed, plus a suggestion for turning it on.
type Status struct {
	On         bool
	Settings   *schema.Micropub
	Suggestion schema.Micropub
	// Problem: the settings file exists but is invalid. Posting is off until it is fixed or turned off.
	Problem string
}

// Input turns Micropub posting on or changes it. Endpoint is the account the shell signed in to. Empty fields keep
// the current value once posting is on.
type Input struct {
	Endpoint    string
	URL         string // the deployed site, https
	Key         string // the frontmatter key; fixed once posting is on
	Collections map[string]schema.MicropubCollection
}

// Target is the site, and the client for the endpoint the settings name. The client is nil when the shell is signed
// out, which only posting needs.
type Target struct {
	Site   *site.Site
	Client *Client
}

// SiteStatus reads the site's Micropub settings and suggests some for a site that has none.
func SiteStatus(snap content.Snapshot) (Status, error) {
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return Status{}, err
	}
	return Status{
		On:         sc.Micropub != nil,
		Settings:   sc.Micropub,
		Suggestion: suggest(sc),
		Problem:    sc.MicropubError,
	}, nil
}

// suggest proposes settings: the address another destination already has, else each collection's folder; every
// collection off until the user turns it on.
func suggest(sc schema.Schema) schema.Micropub {
	m := schema.Micropub{
		Key:         schema.DefaultMicropubKey,
		Collections: map[string]schema.MicropubCollection{},
	}
	switch {
	case sc.Atproto != nil:
		m.URL = sc.Atproto.URL
	case sc.Bluesky != nil:
		m.URL = sc.Bluesky.URL
	case sc.Fediverse != nil:
		m.URL = sc.Fediverse.URL
	}
	for _, c := range sc.Collections {
		url := ""
		if sc.Atproto != nil {
			if ac, ok := sc.Atproto.Collections[c.Name]; ok {
				url = ac.URL
			}
		}
		if url == "" {
			last := c.Path[strings.LastIndex(c.Path, "/")+1:]
			url = "/" + last + "/{slug}/"
		}
		m.Collections[c.Name] = schema.MicropubCollection{
			Post:     schema.MicropubPostOff,
			URL:      url,
			Template: schema.DefaultMicropubTemplate,
		}
	}
	return m
}

// Save writes the site's Micropub settings file as one publish-branch commit. Nothing is written when the file
// would not change. The settings are checked against the site exactly as Load checks them.
func Save(ctx context.Context, t Target, snap content.Snapshot, in Input, author repo.Signature) (schema.Micropub, error) {
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return schema.Micropub{}, err
	}
	m := schema.Micropub{Collections: map[string]schema.MicropubCollection{}}
	if cur := sc.Micropub; cur != nil {
		m.Endpoint, m.URL, m.Key = cur.Endpoint, cur.URL, cur.Key
	}
	if in.Endpoint != "" {
		m.Endpoint = in.Endpoint
	}
	if m.Endpoint == "" {
		return schema.Micropub{}, fmt.Errorf("%w: choose the account to post as", ErrSettings)
	}
	if u := strings.TrimSuffix(strings.TrimSpace(in.URL), "/"); u != "" {
		m.URL = u
	}
	if m.URL == "" {
		m.URL = suggest(sc).URL
	}
	if m.URL == "" {
		return schema.Micropub{}, fmt.Errorf("%w: enter the site's address (https://…), so posts can link to entries", ErrSettings)
	}
	switch {
	case m.Key == "" && in.Key == "":
		m.Key = schema.DefaultMicropubKey
	case m.Key == "":
		m.Key = in.Key
	case in.Key != "" && in.Key != m.Key:
		return schema.Micropub{}, fmt.Errorf("%w: the frontmatter key %q can't be changed once Micropub posting is on", ErrSettings, m.Key)
	}
	for name, c := range in.Collections {
		if c.Post == "" {
			c.Post = schema.MicropubPostOff
		}
		if c.Template == "" {
			c.Template = schema.DefaultMicropubTemplate
		}
		m.Collections[name] = c
	}
	data, err := schema.MarshalMicropub(m)
	if err != nil {
		return schema.Micropub{}, err
	}
	// Check exactly as Load will, against the site as it is.
	parsed, err := schema.ParseMicropub(data)
	if err != nil {
		return schema.Micropub{}, fmt.Errorf("%w: %v", ErrSettings, err)
	}
	if err := schema.CheckMicropub(parsed, sc.Collections); err != nil {
		return schema.Micropub{}, fmt.Errorf("%w: %v", ErrSettings, err)
	}
	if owner := sc.KeyOwner(parsed.Key, "micropub"); owner != "" {
		return schema.Micropub{}, fmt.Errorf("%w: key %q is already the %s key", ErrSettings, parsed.Key, owner)
	}
	if old, err := fs.ReadFile(snap.Main, schema.MicropubFile); err == nil && bytes.Equal(old, data) {
		return *parsed, nil
	}
	if _, err := t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev),
		[]repo.Change{{Path: schema.MicropubFile, Content: data}},
		"Post this site's entries to Micropub", author); err != nil {
		return schema.Micropub{}, err
	}
	return *parsed, nil
}

// Disable removes the settings file. Entries keep their links to posts already made. An invalid file can be turned
// off too: that is how a user gets out of one.
func Disable(ctx context.Context, t Target, snap content.Snapshot, author repo.Signature) error {
	if _, err := fs.Stat(snap.Main, schema.MicropubFile); err != nil {
		return ErrOff
	}
	_, err := t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev),
		[]repo.Change{{Path: schema.MicropubFile, Delete: true}},
		"Stop posting this site's entries to Micropub", author)
	return err
}
