// Package devto holds a site's dev.to settings: turning article posting on, changing it, and turning it off (ADR
// 0034). The settings are one file on the publish branch, .omasiv/devto.yml, written as a commit with the base check
// every publish-branch write has. An article is created through a Client the shell builds from the key it holds; the core keeps none.
package devto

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

// ErrOff: the site has no dev.to settings to turn off.
var ErrOff = errors.New("devto: dev.to posting is not turned on for this site")

// ErrSettings: the dev.to settings would not be valid for this site. The message says why; the error wraps this.
var ErrSettings = errors.New("devto: the settings are not valid for this site")

// Status is a site's dev.to state as committed, plus a suggestion for turning it on.
type Status struct {
	On         bool
	Settings   *schema.Devto
	Suggestion schema.Devto
	// Problem: the settings file exists but is invalid. Posting is off until it is fixed or turned off.
	Problem string
}

// Input turns dev.to posting on or changes it. Account is the dev.to username the shell signed in to. Empty fields
// keep the current value once posting is on.
type Input struct {
	Account     string
	URL         string // the deployed site, https
	Key         string // the frontmatter key; fixed once posting is on
	Collections map[string]schema.DevtoCollection
}

// Target is the site, and the client for the account the settings name. The client is nil when the shell is signed
// out, which only posting needs.
type Target struct {
	Site   *site.Site
	Client *Client
}

// SiteStatus reads the site's dev.to settings and suggests some for a site that has none.
func SiteStatus(snap content.Snapshot) (Status, error) {
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return Status{}, err
	}
	return Status{
		On:         sc.Devto != nil,
		Settings:   sc.Devto,
		Suggestion: suggest(sc),
		Problem:    sc.DevtoError,
	}, nil
}

// suggest proposes settings: the address another destination already has, else each collection's folder; every
// collection off until the user turns it on.
func suggest(sc schema.Schema) schema.Devto {
	d := schema.Devto{
		Key:         schema.DefaultDevtoKey,
		Collections: map[string]schema.DevtoCollection{},
	}
	switch {
	case sc.Atproto != nil:
		d.URL = sc.Atproto.URL
	case sc.Bluesky != nil:
		d.URL = sc.Bluesky.URL
	case sc.Fediverse != nil:
		d.URL = sc.Fediverse.URL
	case sc.Micropub != nil:
		d.URL = sc.Micropub.URL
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
		d.Collections[c.Name] = schema.DevtoCollection{Post: schema.DevtoPostOff, URL: url}
	}
	return d
}

// Save writes the site's dev.to settings file as one publish-branch commit. Nothing is written when the file would
// not change. The settings are checked against the site exactly as Load checks them.
func Save(ctx context.Context, t Target, snap content.Snapshot, in Input, author repo.Signature) (schema.Devto, error) {
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return schema.Devto{}, err
	}
	d := schema.Devto{Collections: map[string]schema.DevtoCollection{}}
	if cur := sc.Devto; cur != nil {
		d.Account, d.URL, d.Key = cur.Account, cur.URL, cur.Key
	}
	if a := strings.TrimPrefix(strings.TrimSpace(in.Account), "@"); a != "" {
		d.Account = a
	}
	if d.Account == "" {
		return schema.Devto{}, fmt.Errorf("%w: choose the dev.to account to post as", ErrSettings)
	}
	if u := strings.TrimSuffix(strings.TrimSpace(in.URL), "/"); u != "" {
		d.URL = u
	}
	if d.URL == "" {
		d.URL = suggest(sc).URL
	}
	if d.URL == "" {
		return schema.Devto{}, fmt.Errorf("%w: enter the site's address (https://…), so articles can link back to entries", ErrSettings)
	}
	switch {
	case d.Key == "" && in.Key == "":
		d.Key = schema.DefaultDevtoKey
	case d.Key == "":
		d.Key = in.Key
	case in.Key != "" && in.Key != d.Key:
		return schema.Devto{}, fmt.Errorf("%w: the frontmatter key %q can't be changed once dev.to posting is on", ErrSettings, d.Key)
	}
	for name, c := range in.Collections {
		if c.Post == "" {
			c.Post = schema.DevtoPostOff
		}
		d.Collections[name] = c
	}
	data, err := schema.MarshalDevto(d)
	if err != nil {
		return schema.Devto{}, err
	}
	// Check exactly as Load will, against the site as it is.
	parsed, err := schema.ParseDevto(data)
	if err != nil {
		return schema.Devto{}, fmt.Errorf("%w: %w", ErrSettings, err)
	}
	if err := schema.CheckDevto(parsed, sc.Collections); err != nil {
		return schema.Devto{}, fmt.Errorf("%w: %w", ErrSettings, err)
	}
	if owner := sc.KeyOwner(parsed.Key, "devto"); owner != "" {
		return schema.Devto{}, fmt.Errorf("%w: key %q is already the %s key", ErrSettings, parsed.Key, owner)
	}
	if old, err := fs.ReadFile(snap.Main, schema.DevtoFile); err == nil && bytes.Equal(old, data) {
		return *parsed, nil
	}
	if _, err := t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev),
		[]repo.Change{{Path: schema.DevtoFile, Content: data}},
		"Post this site's entries to dev.to", author); err != nil {
		return schema.Devto{}, err
	}
	return *parsed, nil
}

// Disable removes the settings file. Entries keep their links to articles already made. An invalid file can be
// turned off too: that is how a user gets out of one.
func Disable(ctx context.Context, t Target, snap content.Snapshot, author repo.Signature) error {
	if _, err := fs.Stat(snap.Main, schema.DevtoFile); err != nil {
		return ErrOff
	}
	_, err := t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev),
		[]repo.Change{{Path: schema.DevtoFile, Delete: true}},
		"Stop posting this site's entries to dev.to", author)
	return err
}
