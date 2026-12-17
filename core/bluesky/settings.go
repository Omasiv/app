package bluesky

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
	"github.com/go-git/go-git/v6/plumbing"
)

// ErrSettings: the Bluesky settings would not be valid for this site. The message says why; the error wraps this.
var ErrSettings = errors.New("bluesky: the settings are not valid for this site")

// Status is a site's Bluesky settings as committed, plus a suggestion for turning cross-posting on.
type Status struct {
	On         bool
	Settings   *schema.Bluesky
	Suggestion schema.Bluesky
	// Problem: the settings file exists but is invalid. Posting is off until it is fixed or turned off.
	Problem string
}

// SettingsInput turns cross-posting on or changes it. The account is the session's, so it is not an input. Empty fields
// keep the current value once posting is on.
type SettingsInput struct {
	URL         string // the deployed site, https
	Key         string // the frontmatter key; fixed once posting is on
	Collections map[string]schema.BlueskyCollection
}

// SiteStatus reads the site's Bluesky settings and suggests some for a site that has none.
func SiteStatus(snap content.Snapshot) (Status, error) {
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return Status{}, err
	}
	return Status{
		On:         sc.Bluesky != nil,
		Settings:   sc.Bluesky,
		Suggestion: suggestion(sc),
		Problem:    sc.BlueskyError,
	}, nil
}

// suggestion proposes settings: the address another destination already has, else each collection's folder; every
// collection off until the user turns it on, with a link card.
func suggestion(sc schema.Schema) schema.Bluesky {
	b := schema.Bluesky{
		Key:         schema.DefaultBlueskyKey,
		Collections: map[string]schema.BlueskyCollection{},
	}
	switch {
	case sc.Atproto != nil:
		b.URL = sc.Atproto.URL
	case sc.Micropub != nil:
		b.URL = sc.Micropub.URL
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
		b.Collections[c.Name] = schema.BlueskyCollection{
			Post:     schema.PostOff,
			URL:      url,
			Template: schema.DefaultBlueskyTemplate,
			LinkCard: true,
		}
	}
	return b
}

// Save writes the site's Bluesky settings file as one publish-branch commit, naming the account the session is
// signed in to. Nothing is written when the file would not change. The settings are checked against the site
// exactly as Load checks them; a settings error wraps ErrSettings.
func Save(ctx context.Context, t Target, snap content.Snapshot, in SettingsInput, author repo.Signature) (schema.Bluesky, error) {
	if t.Session == nil {
		return schema.Bluesky{}, ErrSignedOut
	}
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return schema.Bluesky{}, err
	}
	sug := suggestion(sc)
	b := schema.Bluesky{DID: t.Session.Metadata().Identity.DID, Collections: map[string]schema.BlueskyCollection{}}
	if cur := sc.Bluesky; cur != nil {
		b.URL, b.Key = cur.URL, cur.Key
	}
	if u := strings.TrimSuffix(strings.TrimSpace(in.URL), "/"); u != "" {
		b.URL = u
	}
	if b.URL == "" {
		b.URL = sug.URL
	}
	if b.URL == "" {
		return schema.Bluesky{}, fmt.Errorf("%w: enter the site's address (https://…), so posts can link to entries", ErrSettings)
	}
	switch {
	case b.Key == "" && in.Key == "":
		b.Key = schema.DefaultBlueskyKey
	case b.Key == "":
		b.Key = in.Key
	case in.Key != "" && in.Key != b.Key:
		return schema.Bluesky{}, fmt.Errorf("%w: the frontmatter key %q can't be changed once Bluesky posting is on", ErrSettings, b.Key)
	}
	for name, c := range in.Collections {
		if c.Post == "" {
			c.Post = schema.PostOff
		}
		if c.Template == "" {
			c.Template = schema.DefaultBlueskyTemplate
		}
		b.Collections[name] = c
	}
	data, err := schema.MarshalBluesky(b)
	if err != nil {
		return schema.Bluesky{}, fmt.Errorf("%w: %v", ErrSettings, err)
	}
	parsed, err := schema.ParseBluesky(data)
	if err != nil {
		return schema.Bluesky{}, fmt.Errorf("%w: %v", ErrSettings, err)
	}
	if err := schema.CheckBluesky(parsed, sc.Collections); err != nil {
		return schema.Bluesky{}, fmt.Errorf("%w: %v", ErrSettings, err)
	}
	if owner := sc.KeyOwner(parsed.Key, "bluesky"); owner != "" {
		return schema.Bluesky{}, fmt.Errorf("%w: key %q is already the %s key", ErrSettings, parsed.Key, owner)
	}
	if old, err := fs.ReadFile(snap.Main, schema.BlueskyFile); err == nil && bytes.Equal(old, data) {
		return *parsed, nil
	}
	if _, err := t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev),
		[]repo.Change{{Path: schema.BlueskyFile, Content: data}},
		"Cross-post this site's entries to Bluesky", author); err != nil {
		return schema.Bluesky{}, err
	}
	return *parsed, nil
}

// Disable removes the settings file. Entries keep their links to posts already made. An invalid file can be turned
// off too.
func Disable(ctx context.Context, t Target, snap content.Snapshot, author repo.Signature) error {
	if _, err := fs.Stat(snap.Main, schema.BlueskyFile); err != nil {
		return ErrOff
	}
	_, err := t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev),
		[]repo.Change{{Path: schema.BlueskyFile, Delete: true}},
		"Stop cross-posting this site's entries to Bluesky", author)
	return err
}
