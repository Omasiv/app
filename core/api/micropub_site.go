package api

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

// A site's Micropub settings (ADR 0058): one committed file,
// .pressroom/micropub.yml. Writing it is a local commit on the publish branch;
// nothing here talks to the server.

var (
	// ErrMicropubOff: the site has no Micropub settings.
	ErrMicropubOff = errors.New("Micropub posting is not turned on for this site")
	// ErrMicropubCollectionOff: the collection does not post to Micropub.
	ErrMicropubCollectionOff = errors.New("this collection does not post to Micropub")
)

// MicropubSiteStatus is a site's Micropub state as committed, plus a suggestion for turning it on.
type MicropubSiteStatus struct {
	On         bool              `json:"on"`
	Settings   *schema.Micropub  `json:"settings,omitempty"`
	Suggestion schema.Micropub   `json:"suggestion"`
	Identity   *MicropubIdentity `json:"identity,omitempty"` // this device's account for Settings.Endpoint; nil = add its token
	// Problem: the settings file exists but is invalid; posting is off until fixed or turned off.
	Problem string `json:"problem,omitempty"`
}

// MicropubSettingsInput turns Micropub posting on or changes it.
type MicropubSettingsInput struct {
	IdentityID  string                               `json:"identityId"`    // "" keeps the current account
	URL         string                               `json:"url"`           // the deployed site, https; "" keeps the current one
	Key         string                               `json:"key,omitempty"` // "" = the current key, or "micropub"
	Collections map[string]schema.MicropubCollection `json:"collections"`
}

func (s *Service) micropubStatus(siteID string) (MicropubSiteStatus, error) {
	var out MicropubSiteStatus
	err := s.withSiteFS(siteID, "Micropub settings", func(site fs.FS) error {
		sc, err := schema.Load(site)
		if err != nil {
			return err
		}
		out.Settings, out.Problem = sc.Micropub, sc.MicropubError
		out.On = sc.Micropub != nil
		out.Suggestion = suggestMicropub(site, sc)
		return nil
	})
	if err != nil {
		return MicropubSiteStatus{}, err
	}
	s.noteMicropubEndpoint(siteID, out.Settings)
	if out.Settings != nil {
		if x, ok := s.micropubIdentityForEndpoint(out.Settings.Endpoint); ok {
			out.Identity = &x
		}
	}
	return out, nil
}

// GetMicropubSettings reads the site's Micropub settings.
func (s *Service) GetMicropubSettings(siteID string) (MicropubSiteStatus, error) {
	return s.micropubStatus(siteID)
}

// suggestMicropub proposes settings: the address and URL patterns another
// destination already has, else patterns from the collection folders; every
// collection off.
func suggestMicropub(site fs.FS, sc schema.Schema) schema.Micropub {
	sug := schema.SuggestAtproto(site, sc)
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
	for name, c := range sug.Collections {
		url := c.URL
		if sc.Atproto != nil {
			if ac, ok := sc.Atproto.Collections[name]; ok {
				url = ac.URL
			}
		}
		m.Collections[name] = schema.MicropubCollection{
			Post:     schema.MicropubPostOff,
			URL:      url,
			Template: schema.DefaultMicropubTemplate,
		}
	}
	return m
}

// noteMicropubEndpoint records the endpoint a site posts to, for removal checks.
func (s *Service) noteMicropubEndpoint(siteID string, m *schema.Micropub) {
	endpoint := ""
	if m != nil {
		endpoint = m.Endpoint
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	site, ok := s.sites[siteID]
	if !ok || site.MicropubEndpoint == endpoint {
		return
	}
	site.MicropubEndpoint = endpoint
	s.sites[siteID] = site
	_ = saveSites(s.dataDir, s.sites) // a hint; read again from the config next time
}

// SaveMicropubSettings writes .pressroom/micropub.yml as one commit on the
// publish branch. The frontmatter key is fixed once posting is on.
func (s *Service) SaveMicropubSettings(
	ctx context.Context,
	siteID string,
	in MicropubSettingsInput,
) (MicropubSiteStatus, error) {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return MicropubSiteStatus{}, ErrNotFound
	}
	var picked *MicropubIdentity
	if in.IdentityID != "" {
		s.mu.Lock()
		x, ok := s.micropub[in.IdentityID]
		s.mu.Unlock()
		if !ok {
			return MicropubSiteStatus{}, fmt.Errorf(
				"api: save Micropub settings: account: %w",
				ErrNotFound,
			)
		}
		picked = &x
	}
	err := s.withSiteRepo(
		siteID,
		"save Micropub settings",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			sc, err := schema.Load(site)
			if err != nil {
				return err
			}
			m := schema.Micropub{Collections: map[string]schema.MicropubCollection{}}
			if cur := sc.Micropub; cur != nil {
				m.Endpoint, m.URL, m.Key = cur.Endpoint, cur.URL, cur.Key
			}
			if picked != nil {
				m.Endpoint = picked.Endpoint
			}
			if m.Endpoint == "" {
				return errors.New("choose the account to post as")
			}
			if u := strings.TrimSuffix(strings.TrimSpace(in.URL), "/"); u != "" {
				m.URL = u
			}
			if m.URL == "" {
				m.URL = suggestMicropub(site, sc).URL
			}
			if m.URL == "" {
				return errors.New(
					"enter the site's address (https://…), so posts can link to entries",
				)
			}
			switch {
			case m.Key == "" && in.Key == "":
				m.Key = schema.DefaultMicropubKey
			case m.Key == "":
				m.Key = in.Key
			case in.Key != "" && in.Key != m.Key:
				return fmt.Errorf(
					"the frontmatter key %q can't be changed once Micropub posting is on",
					m.Key,
				)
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
				return err
			}
			// Validate exactly as Load will, against the site as it is.
			parsed, err := schema.ParseMicropub(data)
			if err != nil {
				return err
			}
			if err := schema.CheckMicropub(parsed, sc.Collections); err != nil {
				return err
			}
			if err := keyClash(sc, "micropub", parsed.Key); err != nil {
				return err
			}
			if old, err := fs.ReadFile(site, schema.MicropubFile); err == nil &&
				bytes.Equal(old, data) {
				return nil
			}
			_, err = repo.CommitToMain(
				ctx,
				gitsync.Change{
					Base:    mainRev,
					Files:   map[string][]byte{schema.MicropubFile: data},
					Message: "Post this site's entries to Micropub",
					Author:  author,
				},
			)
			if errors.Is(err, gitsync.ErrConflict) {
				return conflictErr(err, schema.MicropubFile)
			}
			return authErr(err)
		},
	)
	if err != nil {
		return MicropubSiteStatus{}, err
	}
	return s.micropubStatus(siteID)
}

// DisableMicropub removes the settings file. Entries keep their links to posts
// already made. It works on an invalid file too: that is how a user gets out of one.
func (s *Service) DisableMicropub(ctx context.Context, siteID string) error {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return ErrNotFound
	}
	err := s.withSiteRepo(
		siteID,
		"turn off Micropub posting",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			if _, err := fs.Stat(site, schema.MicropubFile); err != nil {
				return ErrMicropubOff
			}
			_, err := repo.CommitToMain(
				ctx,
				gitsync.Change{
					Base:    mainRev,
					Files:   map[string][]byte{schema.MicropubFile: nil},
					Message: "Stop posting this site's entries to Micropub",
					Author:  author,
				},
			)
			if errors.Is(err, gitsync.ErrConflict) {
				return conflictErr(err, schema.MicropubFile)
			}
			return authErr(err)
		},
	)
	if err != nil {
		return err
	}
	s.noteMicropubEndpoint(siteID, nil)
	return nil
}
