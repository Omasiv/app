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

// A site's Bluesky cross-posting settings (ADR 0055): one committed file,
// .pressroom/bluesky.yml, independent of Standard.site. Writing it is a local
// commit on the publish branch; nothing here talks to the PDS.

var (
	// ErrBlueskyOff: the site has no Bluesky settings.
	ErrBlueskyOff = errors.New("Bluesky posting is not turned on for this site")
	// ErrBlueskyCollectionOff: the entry's collection does not post to Bluesky.
	ErrBlueskyCollectionOff = errors.New("this collection does not post to Bluesky")
)

// BlueskySiteStatus is a site's Bluesky state as committed, plus a suggestion
// for turning it on.
type BlueskySiteStatus struct {
	On         bool             `json:"on"`
	Settings   *schema.Bluesky  `json:"settings,omitempty"`
	Suggestion schema.Bluesky   `json:"suggestion"`
	Identity   *AtprotoIdentity `json:"identity,omitempty"` // this device's account for Settings.DID; nil = sign in as it
	// Problem: the settings file exists but is invalid; posting is off until fixed or turned off.
	Problem string `json:"problem,omitempty"`
}

// BlueskySettingsInput turns Bluesky posting on or changes it.
type BlueskySettingsInput struct {
	IdentityID  string                              `json:"identityId"`    // "" keeps the current account
	URL         string                              `json:"url"`           // the deployed site, https; "" keeps the current one
	Key         string                              `json:"key,omitempty"` // "" = the current key, or "bluesky"
	Collections map[string]schema.BlueskyCollection `json:"collections"`
}

func (s *Service) blueskyStatus(siteID string) (BlueskySiteStatus, error) {
	var out BlueskySiteStatus
	err := s.withSiteFS(siteID, "Bluesky settings", func(site fs.FS) error {
		sc, err := schema.Load(site)
		if err != nil {
			return err
		}
		out.Settings, out.Problem = sc.Bluesky, sc.BlueskyError
		out.On = sc.Bluesky != nil
		out.Suggestion = suggestBluesky(site, sc)
		return nil
	})
	if err != nil {
		return BlueskySiteStatus{}, err
	}
	s.noteBlueskyDID(siteID, out.Settings)
	if out.Settings != nil {
		if x, ok := s.atprotoIdentityForDID(out.Settings.DID); ok {
			out.Identity = &x
		}
	}
	return out, nil
}

// GetBlueskySettings reads the site's Bluesky settings.
func (s *Service) GetBlueskySettings(siteID string) (BlueskySiteStatus, error) {
	return s.blueskyStatus(siteID)
}

// suggestBluesky proposes settings: the address and URL patterns Standard.site
// or the fediverse already has, else patterns from the collection folders;
// every collection off.
func suggestBluesky(site fs.FS, sc schema.Schema) schema.Bluesky {
	sug := schema.SuggestAtproto(site, sc)
	b := schema.Bluesky{
		Key:         schema.DefaultBlueskyKey,
		Collections: map[string]schema.BlueskyCollection{},
	}
	switch {
	case sc.Atproto != nil:
		b.URL = sc.Atproto.URL
	case sc.Fediverse != nil:
		b.URL = sc.Fediverse.URL
	}
	for name, c := range sug.Collections {
		url := c.URL
		switch {
		case sc.Atproto != nil && sc.Atproto.Collections[name].URL != "":
			url = sc.Atproto.Collections[name].URL
		case sc.Fediverse != nil && sc.Fediverse.Collections[name].URL != "":
			url = sc.Fediverse.Collections[name].URL
		}
		b.Collections[name] = schema.BlueskyCollection{
			Post:     schema.BlueskyPostOff,
			URL:      url,
			Template: schema.DefaultBlueskyTemplate,
			LinkCard: true,
		}
	}
	return b
}

// noteBlueskyDID records the account a site posts as, for removal checks.
func (s *Service) noteBlueskyDID(siteID string, b *schema.Bluesky) {
	did := ""
	if b != nil {
		did = b.DID
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	site, ok := s.sites[siteID]
	if !ok || site.BlueskyDID == did {
		return
	}
	site.BlueskyDID = did
	s.sites[siteID] = site
	_ = saveSites(s.dataDir, s.sites) // a hint; read again from the config next time
}

// SaveBlueskySettings writes .pressroom/bluesky.yml as one commit on the
// publish branch. The frontmatter key is fixed once posting is on.
func (s *Service) SaveBlueskySettings(
	ctx context.Context,
	siteID string,
	in BlueskySettingsInput,
) (BlueskySiteStatus, error) {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return BlueskySiteStatus{}, ErrNotFound
	}
	var picked *AtprotoIdentity
	if in.IdentityID != "" {
		s.mu.Lock()
		x, ok := s.atproto[in.IdentityID]
		s.mu.Unlock()
		if !ok {
			return BlueskySiteStatus{}, fmt.Errorf(
				"api: save Bluesky settings: account: %w",
				ErrNotFound,
			)
		}
		picked = &x
	}
	err := s.withSiteRepo(
		siteID,
		"save Bluesky settings",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			sc, err := schema.Load(site)
			if err != nil {
				return err
			}
			b := schema.Bluesky{Collections: map[string]schema.BlueskyCollection{}}
			if cur := sc.Bluesky; cur != nil {
				b.DID, b.URL, b.Key = cur.DID, cur.URL, cur.Key
			}
			if picked != nil {
				b.DID = picked.DID
			}
			if b.DID == "" {
				return errors.New("choose the account to post as")
			}
			if u := strings.TrimSuffix(strings.TrimSpace(in.URL), "/"); u != "" {
				b.URL = u
			}
			switch {
			case b.URL == "" && sc.Atproto != nil:
				b.URL = sc.Atproto.URL
			case b.URL == "" && sc.Fediverse != nil:
				b.URL = sc.Fediverse.URL
			}
			if b.URL == "" {
				return errors.New(
					"enter the site's address (https://…), so posts can link to entries",
				)
			}
			switch {
			case b.Key == "" && in.Key == "":
				b.Key = schema.DefaultBlueskyKey
			case b.Key == "":
				b.Key = in.Key
			case in.Key != "" && in.Key != b.Key:
				return fmt.Errorf(
					"the frontmatter key %q can't be changed once Bluesky posting is on",
					b.Key,
				)
			}
			for name, c := range in.Collections {
				if c.Post == "" {
					c.Post = schema.BlueskyPostOff
				}
				if c.Template == "" {
					c.Template = schema.DefaultBlueskyTemplate
				}
				b.Collections[name] = c
			}
			data, err := schema.MarshalBluesky(b)
			if err != nil {
				return err
			}
			// Validate exactly as Load will, against the site as it is.
			parsed, err := schema.ParseBluesky(data)
			if err != nil {
				return err
			}
			if err := schema.CheckBluesky(parsed, sc.Collections); err != nil {
				return err
			}
			if sc.Atproto != nil && sc.Atproto.Key == parsed.Key {
				return fmt.Errorf(
					"the frontmatter key %q is already used by Standard.site",
					parsed.Key,
				)
			}
			if sc.Fediverse != nil && sc.Fediverse.Key == parsed.Key {
				return fmt.Errorf(
					"the frontmatter key %q is already used by the fediverse",
					parsed.Key,
				)
			}
			if old, err := fs.ReadFile(site, schema.BlueskyFile); err == nil &&
				bytes.Equal(old, data) {
				return nil
			}
			_, err = repo.CommitToMain(
				ctx,
				gitsync.Change{
					Base:    mainRev,
					Files:   map[string][]byte{schema.BlueskyFile: data},
					Message: "Post this site's entries to Bluesky",
					Author:  author,
				},
			)
			if errors.Is(err, gitsync.ErrConflict) {
				return conflictErr(err, schema.BlueskyFile)
			}
			return authErr(err)
		},
	)
	if err != nil {
		return BlueskySiteStatus{}, err
	}
	return s.blueskyStatus(siteID)
}

// DisableBluesky removes the settings file. Entries keep their links to
// posts already made. It works on an invalid file too: that is how a user gets out of one.
func (s *Service) DisableBluesky(ctx context.Context, siteID string) error {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return ErrNotFound
	}
	err := s.withSiteRepo(
		siteID,
		"turn off Bluesky posting",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			if _, err := fs.Stat(site, schema.BlueskyFile); err != nil {
				return ErrBlueskyOff
			}
			_, err := repo.CommitToMain(
				ctx,
				gitsync.Change{
					Base:    mainRev,
					Files:   map[string][]byte{schema.BlueskyFile: nil},
					Message: "Stop posting this site's entries to Bluesky",
					Author:  author,
				},
			)
			if errors.Is(err, gitsync.ErrConflict) {
				return conflictErr(err, schema.BlueskyFile)
			}
			return authErr(err)
		},
	)
	if err != nil {
		return err
	}
	s.noteBlueskyDID(siteID, nil)
	return nil
}
