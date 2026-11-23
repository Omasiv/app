package api

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"strings"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

// A site's dev.to settings (ADR 0059): one committed file,
// .pressroom/devto.yml. Writing it is a local commit on the publish branch;
// nothing here talks to dev.to.

var (
	// ErrDevtoOff: the site has no dev.to settings.
	ErrDevtoOff = errors.New("dev.to posting is not turned on for this site")
	// ErrDevtoCollectionOff: the collection does not post to dev.to.
	ErrDevtoCollectionOff = errors.New("this collection does not post to dev.to")
)

// DevtoSiteStatus is a site's dev.to state as committed, plus a suggestion for turning it on.
type DevtoSiteStatus struct {
	On         bool           `json:"on"`
	Settings   *schema.Devto  `json:"settings,omitempty"`
	Suggestion schema.Devto   `json:"suggestion"`
	Identity   *DevtoIdentity `json:"identity,omitempty"` // the account it posts as, on this device; nil = add its key
	// Identities are the device's accounts, to pick from.
	Identities []DevtoIdentity `json:"identities"`
	// Problem: the settings file exists but is invalid; posting is off until fixed or turned off.
	Problem string `json:"problem,omitempty"`
}

// DevtoSettingsInput turns dev.to posting on or changes it.
type DevtoSettingsInput struct {
	// Account is the dev.to username to post as; "" keeps the current one, or the device's only account.
	Account     string                            `json:"account,omitempty"`
	URL         string                            `json:"url"`           // the deployed site, https; "" keeps the current one
	Key         string                            `json:"key,omitempty"` // "" = the current key, or "devto"
	Collections map[string]schema.DevtoCollection `json:"collections"`
}

func (s *Service) devtoStatus(siteID string) (DevtoSiteStatus, error) {
	var out DevtoSiteStatus
	err := s.withSiteFS(siteID, "dev.to settings", func(site fs.FS) error {
		sc, err := schema.Load(site)
		if err != nil {
			return err
		}
		out.Settings, out.Problem = sc.Devto, sc.DevtoError
		out.On = sc.Devto != nil
		out.Suggestion = suggestDevto(site, sc)
		return nil
	})
	if err != nil {
		return DevtoSiteStatus{}, err
	}
	acct := ""
	if out.Settings != nil {
		acct = out.Settings.Account
	}
	s.noteDevtoOn(siteID, out.Settings != nil, acct)
	out.Identities, _ = s.ListDevto()
	if x, ok := s.devtoIdentityFor(acct); ok {
		for _, l := range out.Identities {
			if l.ID == x.ID {
				out.Identity = &l
			}
		}
	}
	return out, nil
}

// GetDevtoSettings reads the site's dev.to settings.
func (s *Service) GetDevtoSettings(siteID string) (DevtoSiteStatus, error) {
	return s.devtoStatus(siteID)
}

// suggestDevto proposes settings: the address and URL patterns another
// destination already has, else patterns from the collection folders; every
// collection off, as a draft with nothing extra sent.
func suggestDevto(site fs.FS, sc schema.Schema) schema.Devto {
	sug := schema.SuggestAtproto(site, sc)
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
	for name, c := range sug.Collections {
		url := c.URL
		if sc.Atproto != nil {
			if ac, ok := sc.Atproto.Collections[name]; ok {
				url = ac.URL
			}
		}
		d.Collections[name] = schema.DevtoCollection{Post: schema.DevtoPostOff, URL: url}
	}
	return d
}

// noteDevtoOn records whether a site posts to dev.to and as whom, for removal checks.
func (s *Service) noteDevtoOn(siteID string, on bool, account string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	site, ok := s.sites[siteID]
	if !ok || (site.DevtoOn == on && site.DevtoAccount == account) {
		return
	}
	site.DevtoOn, site.DevtoAccount = on, account
	s.sites[siteID] = site
	_ = saveSites(s.dataDir, s.sites) // a hint; read again from the config next time
}

// SaveDevtoSettings writes .pressroom/devto.yml as one commit on the publish
// branch. The frontmatter key is fixed once posting is on.
func (s *Service) SaveDevtoSettings(
	ctx context.Context,
	siteID string,
	in DevtoSettingsInput,
) (DevtoSiteStatus, error) {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return DevtoSiteStatus{}, ErrNotFound
	}
	err := s.withSiteRepo(
		siteID,
		"save dev.to settings",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			sc, err := schema.Load(site)
			if err != nil {
				return err
			}
			d := schema.Devto{Collections: map[string]schema.DevtoCollection{}}
			if cur := sc.Devto; cur != nil {
				d.URL, d.Key, d.Account = cur.URL, cur.Key, cur.Account
			}
			if a := strings.TrimPrefix(strings.TrimSpace(in.Account), "@"); a != "" {
				d.Account = a
			}
			if d.Account == "" {
				// Name the account, so every device posts as the same one.
				if x, ok := s.devtoIdentityFor(""); ok {
					d.Account = x.Username
				}
			}
			if u := strings.TrimSuffix(strings.TrimSpace(in.URL), "/"); u != "" {
				d.URL = u
			}
			if d.URL == "" {
				d.URL = suggestDevto(site, sc).URL
			}
			if d.URL == "" {
				return errors.New(
					"enter the site's address (https://…), so articles can link back to entries",
				)
			}
			switch {
			case d.Key == "" && in.Key == "":
				d.Key = schema.DefaultDevtoKey
			case d.Key == "":
				d.Key = in.Key
			case in.Key != "" && in.Key != d.Key:
				return errors.New(
					"the frontmatter key \"" + d.Key + "\" can't be changed once dev.to posting is on",
				)
			}
			for name, c := range in.Collections {
				if c.Post == "" {
					c.Post = schema.DevtoPostOff
				}
				d.Collections[name] = c
			}
			data, err := schema.MarshalDevto(d)
			if err != nil {
				return err
			}
			// Validate exactly as Load will, against the site as it is.
			parsed, err := schema.ParseDevto(data)
			if err != nil {
				return err
			}
			if err := schema.CheckDevto(parsed, sc.Collections); err != nil {
				return err
			}
			if err := keyClash(sc, "devto", parsed.Key); err != nil {
				return err
			}
			if old, err := fs.ReadFile(site, schema.DevtoFile); err == nil &&
				bytes.Equal(old, data) {
				return nil
			}
			_, err = repo.CommitToMain(
				ctx,
				gitsync.Change{
					Base:    mainRev,
					Files:   map[string][]byte{schema.DevtoFile: data},
					Message: "Post this site's entries to dev.to",
					Author:  author,
				},
			)
			if errors.Is(err, gitsync.ErrConflict) {
				return conflictErr(err, schema.DevtoFile)
			}
			return authErr(err)
		},
	)
	if err != nil {
		return DevtoSiteStatus{}, err
	}
	return s.devtoStatus(siteID)
}

// DisableDevto removes the settings file. Entries keep their links to articles
// already made. It works on an invalid file too: that is how a user gets out of one.
func (s *Service) DisableDevto(ctx context.Context, siteID string) error {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return ErrNotFound
	}
	err := s.withSiteRepo(
		siteID,
		"turn off dev.to posting",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			if _, err := fs.Stat(site, schema.DevtoFile); err != nil {
				return ErrDevtoOff
			}
			_, err := repo.CommitToMain(
				ctx,
				gitsync.Change{
					Base:    mainRev,
					Files:   map[string][]byte{schema.DevtoFile: nil},
					Message: "Stop posting this site's entries to dev.to",
					Author:  author,
				},
			)
			if errors.Is(err, gitsync.ErrConflict) {
				return conflictErr(err, schema.DevtoFile)
			}
			return authErr(err)
		},
	)
	if err != nil {
		return err
	}
	s.noteDevtoOn(siteID, false, "")
	return nil
}
