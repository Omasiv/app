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

// A site's fediverse settings (ADR 0054): one committed file,
// .pressroom/fediverse.yml. Writing it is a local commit on the publish
// branch; nothing here talks to the server.

// ErrFediverseOff: the site has no fediverse settings.
var ErrFediverseOff = errors.New("fediverse posting is not turned on for this site")

// FediverseSiteStatus is a site's fediverse state as committed, plus a
// suggestion for turning it on.
type FediverseSiteStatus struct {
	On         bool               `json:"on"`
	Settings   *schema.Fediverse  `json:"settings,omitempty"`
	Suggestion schema.Fediverse   `json:"suggestion"`
	Identity   *FediverseIdentity `json:"identity,omitempty"` // this device's identity for Settings.Acct; nil = sign in as it
	// Problem: the settings file exists but is invalid; posting is off until fixed or turned off.
	Problem string `json:"problem,omitempty"`
}

// FediverseSettingsInput turns fediverse posting on or changes it.
type FediverseSettingsInput struct {
	IdentityID  string                                `json:"identityId"`    // "" keeps the current account
	URL         string                                `json:"url"`           // the deployed site, https; "" keeps the current one
	Key         string                                `json:"key,omitempty"` // "" = the current key, or "fediverse"
	Collections map[string]schema.FediverseCollection `json:"collections"`
}

func (s *Service) fediverseStatus(siteID string) (FediverseSiteStatus, error) {
	var out FediverseSiteStatus
	err := s.withSiteFS(siteID, "fediverse settings", func(site fs.FS) error {
		sc, err := schema.Load(site)
		if err != nil {
			return err
		}
		out.Settings, out.Problem = sc.Fediverse, sc.FediverseError
		out.On = sc.Fediverse != nil
		out.Suggestion = suggestFediverse(site, sc)
		return nil
	})
	if err != nil {
		return FediverseSiteStatus{}, err
	}
	s.noteFediverseAcct(siteID, out.Settings)
	if out.Settings != nil {
		if x, ok := s.fediverseIdentityForAcct(out.Settings.Acct); ok {
			out.Identity = &x
		}
	}
	return out, nil
}

// GetFediverseSettings reads the site's fediverse settings.
func (s *Service) GetFediverseSettings(siteID string) (FediverseSiteStatus, error) {
	return s.fediverseStatus(siteID)
}

// suggestFediverse proposes settings: the address and URL patterns atproto
// already has, else patterns from the collection folders; every collection off.
func suggestFediverse(site fs.FS, sc schema.Schema) schema.Fediverse {
	sug := schema.SuggestAtproto(site, sc)
	f := schema.Fediverse{
		Key:         schema.DefaultFediverseKey,
		Collections: map[string]schema.FediverseCollection{},
	}
	if sc.Atproto != nil {
		f.URL = sc.Atproto.URL
	}
	for name, c := range sug.Collections {
		url := c.URL
		if sc.Atproto != nil {
			if ac, ok := sc.Atproto.Collections[name]; ok {
				url = ac.URL
			}
		}
		f.Collections[name] = schema.FediverseCollection{
			Post:       schema.FediversePostOff,
			URL:        url,
			Template:   schema.DefaultFediverseTemplate,
			Visibility: schema.VisibilityPublic,
		}
	}
	return f
}

// noteFediverseAcct records the account a site posts as, for removal checks.
func (s *Service) noteFediverseAcct(siteID string, f *schema.Fediverse) {
	acct := ""
	if f != nil {
		acct = f.Acct
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	site, ok := s.sites[siteID]
	if !ok || site.FediverseAcct == acct {
		return
	}
	site.FediverseAcct = acct
	s.sites[siteID] = site
	_ = saveSites(s.dataDir, s.sites) // a hint; read again from the config next time
}

// SaveFediverseSettings writes .pressroom/fediverse.yml as one commit on the
// publish branch. The frontmatter key is fixed once posting is on.
func (s *Service) SaveFediverseSettings(
	ctx context.Context,
	siteID string,
	in FediverseSettingsInput,
) (FediverseSiteStatus, error) {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return FediverseSiteStatus{}, ErrNotFound
	}
	var picked *FediverseIdentity
	if in.IdentityID != "" {
		s.mu.Lock()
		x, ok := s.fediverse[in.IdentityID]
		s.mu.Unlock()
		if !ok {
			return FediverseSiteStatus{}, fmt.Errorf(
				"api: save fediverse settings: account: %w",
				ErrNotFound,
			)
		}
		picked = &x
	}
	err := s.withSiteRepo(
		siteID,
		"save fediverse settings",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			sc, err := schema.Load(site)
			if err != nil {
				return err
			}
			f := schema.Fediverse{Collections: map[string]schema.FediverseCollection{}}
			if cur := sc.Fediverse; cur != nil {
				f.Acct, f.Instance, f.URL, f.Key = cur.Acct, cur.Instance, cur.URL, cur.Key
			}
			if picked != nil {
				f.Acct, f.Instance = picked.Acct, picked.Instance
			}
			if f.Acct == "" {
				return errors.New("choose the account to post as")
			}
			if u := strings.TrimSuffix(strings.TrimSpace(in.URL), "/"); u != "" {
				f.URL = u
			}
			if f.URL == "" && sc.Atproto != nil {
				f.URL = sc.Atproto.URL
			}
			if f.URL == "" {
				return errors.New(
					"enter the site's address (https://…), so posts can link to entries",
				)
			}
			switch {
			case f.Key == "" && in.Key == "":
				f.Key = schema.DefaultFediverseKey
			case f.Key == "":
				f.Key = in.Key
			case in.Key != "" && in.Key != f.Key:
				return fmt.Errorf(
					"the frontmatter key %q can't be changed once fediverse posting is on",
					f.Key,
				)
			}
			for name, c := range in.Collections {
				if c.Post == "" {
					c.Post = schema.FediversePostOff
				}
				if c.Template == "" {
					c.Template = schema.DefaultFediverseTemplate
				}
				if c.Visibility == "" {
					c.Visibility = schema.VisibilityPublic
				}
				f.Collections[name] = c
			}
			data, err := schema.MarshalFediverse(f)
			if err != nil {
				return err
			}
			// Validate exactly as Load will, against the site as it is.
			parsed, err := schema.ParseFediverse(data)
			if err != nil {
				return err
			}
			if err := schema.CheckFediverse(parsed, sc.Collections); err != nil {
				return err
			}
			if sc.Atproto != nil && sc.Atproto.Key == parsed.Key {
				return fmt.Errorf("the frontmatter key %q is already used by atproto", parsed.Key)
			}
			if old, err := fs.ReadFile(site, schema.FediverseFile); err == nil &&
				bytes.Equal(old, data) {
				return nil
			}
			_, err = repo.CommitToMain(
				ctx,
				gitsync.Change{
					Base:    mainRev,
					Files:   map[string][]byte{schema.FediverseFile: data},
					Message: "Post this site's entries to the fediverse",
					Author:  author,
				},
			)
			if errors.Is(err, gitsync.ErrConflict) {
				return conflictErr(err, schema.FediverseFile)
			}
			return authErr(err)
		},
	)
	if err != nil {
		return FediverseSiteStatus{}, err
	}
	return s.fediverseStatus(siteID)
}

// DisableFediverse removes the settings file. Entries keep their links to
// posts already made. It works on an invalid file too: that is how a user gets out of one.
func (s *Service) DisableFediverse(ctx context.Context, siteID string) error {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return ErrNotFound
	}
	err := s.withSiteRepo(
		siteID,
		"turn off fediverse posting",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			if _, err := fs.Stat(site, schema.FediverseFile); err != nil {
				return ErrFediverseOff
			}
			_, err := repo.CommitToMain(
				ctx,
				gitsync.Change{
					Base:    mainRev,
					Files:   map[string][]byte{schema.FediverseFile: nil},
					Message: "Stop posting this site's entries to the fediverse",
					Author:  author,
				},
			)
			if errors.Is(err, gitsync.ErrConflict) {
				return conflictErr(err, schema.FediverseFile)
			}
			return authErr(err)
		},
	)
	if err != nil {
		return err
	}
	s.noteFediverseAcct(siteID, nil)
	return nil
}
