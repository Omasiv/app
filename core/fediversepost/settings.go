package fediversepost

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/fediverse"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
)

// ErrSettings: the fediverse settings would not be valid for this site. The message says why; the error wraps this.
var ErrSettings = errors.New("fediversepost: the settings are not valid for this site")

// ErrSettingsOff: the site has no fediverse settings to turn off.
var ErrSettingsOff = errors.New("fediversepost: fediverse posting is not turned on for this site")

// SettingsStatus is a site's fediverse state as committed, plus a suggestion for turning it on.
type SettingsStatus struct {
	On         bool
	Settings   *schema.Fediverse
	Suggestion schema.Fediverse
	// Problem: the settings file exists but is invalid. Posting is off until it is fixed or turned off.
	Problem string
}

// SettingsInput turns fediverse posting on, or changes it. Acct and Instance name the account the shell signed in
// to; the core keeps no account list. Empty fields keep the current value once posting is on.
type SettingsInput struct {
	Acct, Instance string
	URL            string // the deployed site, https
	Key            string // the frontmatter key; fixed once posting is on
	Collections    map[string]schema.FediverseCollection
}

// SettingsTarget is the site, and the signed-in provider for the account the settings name. A nil Provider skips
// the check that the account is the one signed in.
type SettingsTarget struct {
	Site     *site.Site
	Provider fediverse.Provider
}

// SiteStatus reads the site's fediverse settings and suggests some for a site that has none.
func SiteStatus(snap content.Snapshot) (SettingsStatus, error) {
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return SettingsStatus{}, err
	}
	return SettingsStatus{
		On:         sc.Fediverse != nil,
		Settings:   sc.Fediverse,
		Suggestion: suggest(sc),
		Problem:    sc.FediverseError,
	}, nil
}

// suggest proposes settings: the address and the URL patterns atproto already has, else each collection's folder;
// every collection off until the user turns it on.
func suggest(sc schema.Schema) schema.Fediverse {
	f := schema.Fediverse{
		Key:         schema.DefaultFediverseKey,
		Collections: map[string]schema.FediverseCollection{},
	}
	if sc.Atproto != nil {
		f.URL = sc.Atproto.URL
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
		f.Collections[c.Name] = schema.FediverseCollection{
			Post:       schema.PostOff,
			URL:        url,
			Template:   schema.DefaultFediverseTemplate,
			Visibility: schema.VisibilityPublic,
		}
	}
	return f
}

// SaveSettings writes the site's fediverse settings file as one commit on the publish branch. Nothing is written
// when the file would not change. The settings are checked against the site exactly as Load checks them.
func SaveSettings(ctx context.Context, t SettingsTarget, snap content.Snapshot, in SettingsInput, author repo.Signature) (schema.Fediverse, error) {
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return schema.Fediverse{}, err
	}
	f := schema.Fediverse{Collections: map[string]schema.FediverseCollection{}}
	if cur := sc.Fediverse; cur != nil {
		f.Acct, f.Instance, f.URL, f.Key = cur.Acct, cur.Instance, cur.URL, cur.Key
	}
	if in.Acct != "" {
		f.Acct = in.Acct
	}
	if in.Instance != "" {
		f.Instance = in.Instance
	}
	if f.Acct == "" {
		return schema.Fediverse{}, fmt.Errorf("%w: choose the account to post as", ErrSettings)
	}
	if u := strings.TrimSuffix(strings.TrimSpace(in.URL), "/"); u != "" {
		f.URL = u
	}
	if f.URL == "" && sc.Atproto != nil {
		f.URL = sc.Atproto.URL
	}
	if f.URL == "" {
		return schema.Fediverse{}, fmt.Errorf("%w: enter the site's address (https://…), so posts can link to entries", ErrSettings)
	}
	switch {
	case f.Key == "" && in.Key == "":
		f.Key = schema.DefaultFediverseKey
	case f.Key == "":
		f.Key = in.Key
	case in.Key != "" && in.Key != f.Key:
		return schema.Fediverse{}, fmt.Errorf("%w: the frontmatter key %q can't be changed once fediverse posting is on", ErrSettings, f.Key)
	}
	for name, c := range in.Collections {
		if c.Post == "" {
			c.Post = schema.PostOff
		}
		if c.Template == "" {
			c.Template = schema.DefaultFediverseTemplate
		}
		if c.Visibility == "" {
			c.Visibility = schema.VisibilityPublic
		}
		f.Collections[name] = c
	}
	if t.Provider != nil {
		acct, err := t.Provider.Verify(ctx)
		if err != nil {
			return schema.Fediverse{}, fmt.Errorf("fediversepost: check the account: %w", err)
		}
		if !fediverse.SameAcct(acct.Acct, f.Acct, f.Instance) {
			return schema.Fediverse{}, ErrWrongAccount
		}
	}
	data, err := schema.MarshalFediverse(f)
	if err != nil {
		return schema.Fediverse{}, err
	}
	// Check exactly as Load will, against the site as it is.
	parsed, err := schema.ParseFediverse(data)
	if err != nil {
		return schema.Fediverse{}, fmt.Errorf("%w: %v", ErrSettings, err)
	}
	if err := schema.CheckFediverse(parsed, sc.Collections); err != nil {
		return schema.Fediverse{}, fmt.Errorf("%w: %v", ErrSettings, err)
	}
	if owner := sc.KeyOwner(parsed.Key, "fediverse"); owner != "" {
		return schema.Fediverse{}, fmt.Errorf("%w: key %q is already the %s key", ErrSettings, parsed.Key, owner)
	}
	if old, err := fs.ReadFile(snap.Main, schema.FediverseFile); err == nil && bytes.Equal(old, data) {
		return *parsed, nil
	}
	if _, err := t.Site.CommitPublished(ctx, snapHash(snap), []repo.Change{{Path: schema.FediverseFile, Content: data}},
		"Post this site's entries to the fediverse", author); err != nil {
		return schema.Fediverse{}, err
	}
	return *parsed, nil
}

// DisableSettings removes the settings file. Entries keep their links to posts already made. An invalid file can
// be turned off too: that is how a user gets out of one.
func DisableSettings(ctx context.Context, t SettingsTarget, snap content.Snapshot, author repo.Signature) error {
	if _, err := fs.Stat(snap.Main, schema.FediverseFile); err != nil {
		return ErrSettingsOff
	}
	_, err := t.Site.CommitPublished(ctx, snapHash(snap), []repo.Change{{Path: schema.FediverseFile, Delete: true}},
		"Stop posting this site's entries to the fediverse", author)
	return err
}
