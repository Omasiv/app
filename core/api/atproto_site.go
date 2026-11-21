package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/webxsid/pressroom/core/atproto"
	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

// Turning atproto on for a site (ADR 0016): a site.standard.publication
// record in the user's repo, and two committed files: the settings in
// .pressroom/atproto.yml and the well-known file the deployed site serves.

const (
	collPublication = "site.standard.publication"
	collDocument    = "site.standard.document"
)

// ErrAtprotoOff: the site has not turned atproto on.
var ErrAtprotoOff = errors.New("atproto is not turned on for this site")

// AtprotoSiteStatus is a site's atproto state as committed, plus a
// suggestion for turning it on.
type AtprotoSiteStatus struct {
	Settings   *schema.Atproto `json:"settings,omitempty"`   // nil = off
	Suggestion schema.Atproto  `json:"suggestion"`           // defaults for EnableAtproto
	IdentityID string          `json:"identityId,omitempty"` // this device's identity for Settings.DID; "" = sign in as it
	Handle     string          `json:"handle,omitempty"`
	// Name and Description are the publication record's, when it could be read.
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	// Error: the settings file exists but is invalid; atproto is off until fixed or turned off.
	Error string `json:"error,omitempty"`
}

// AtprotoSettingsInput turns atproto on or changes it.
type AtprotoSettingsInput struct {
	IdentityID  string                              `json:"identityId"` // Enable only
	URL         string                              `json:"url"`
	Name        string                              `json:"name"`
	Description string                              `json:"description,omitempty"`
	Key         string                              `json:"key,omitempty"`       // "" = atproto
	WellKnown   string                              `json:"wellKnown,omitempty"` // "" = suggested
	Collections map[string]schema.AtprotoCollection `json:"collections"`
}

// LiveCheck says whether the deployed site serves the well-known file.
type LiveCheck struct {
	OK     bool   `json:"ok"`
	URL    string `json:"url"`
	Detail string `json:"detail"`
}

func (s *Service) atprotoIdentityForDID(did string) (AtprotoIdentity, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, x := range s.atproto {
		if x.DID == did {
			return x, true
		}
	}
	return AtprotoIdentity{}, false
}

// noteAtprotoDID records the DID a site publishes as, for removal checks.
func (s *Service) noteAtprotoDID(siteID string, a *schema.Atproto) {
	did := ""
	if a != nil {
		did = a.DID
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	site, ok := s.sites[siteID]
	if !ok || site.AtprotoDID == did {
		return
	}
	site.AtprotoDID = did
	s.sites[siteID] = site
	_ = saveSites(s.dataDir, s.sites) // a hint; read again from the config next time
}

// atprotoStatus reads the site's atproto settings.
func (s *Service) atprotoStatus(siteID string) (AtprotoSiteStatus, error) {
	var out AtprotoSiteStatus
	err := s.withSiteFS(siteID, "atproto status", func(site fs.FS) error {
		sc, err := schema.Load(site)
		if err != nil {
			return err
		}
		out.Settings, out.Suggestion, out.Error = sc.Atproto, schema.SuggestAtproto(
			site,
			sc,
		), sc.AtprotoError
		return nil
	})
	if err != nil {
		return AtprotoSiteStatus{}, err
	}
	s.noteAtprotoDID(siteID, out.Settings)
	if out.Settings != nil {
		if x, ok := s.atprotoIdentityForDID(out.Settings.DID); ok {
			out.IdentityID, out.Handle = x.ID, x.Handle
		}
	}
	return out, nil
}

// AtprotoStatus reads the site's atproto settings, with the publication's
// name and description from the PDS (best effort) for the settings form.
func (s *Service) AtprotoStatus(ctx context.Context, siteID string) (AtprotoSiteStatus, error) {
	st, err := s.atprotoStatus(siteID)
	if err != nil || st.Settings == nil {
		return st, err
	}
	did, coll, rkey, err := atproto.ParseRecordURI(st.Settings.Publication)
	if err != nil {
		return st, nil
	}
	if sess, xc, err := s.atprotoSession(ctx, did); err == nil {
		if r, err := xc.GetRecord(ctx, sess, did, coll, rkey); err == nil {
			var v struct{ Name, Description string }
			if json.Unmarshal(r.Value, &v) == nil {
				st.Name, st.Description = v.Name, v.Description
			}
		}
	}
	return st, nil
}

func publicationRecord(in AtprotoSettingsInput) map[string]any {
	r := map[string]any{"$type": collPublication, "url": in.URL, "name": in.Name}
	if in.Description != "" {
		r["description"] = in.Description
	}
	return r
}

func checkSettingsInput(in *AtprotoSettingsInput) error {
	in.URL = strings.TrimSuffix(strings.TrimSpace(in.URL), "/")
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len(in.Name) > 300 {
		return errors.New("the site needs a name (up to 300 characters)")
	}
	if len(in.Description) > 3000 {
		return errors.New("the description is too long (up to 3000 characters)")
	}
	return nil
}

// commitAtproto writes the settings and well-known files on the publish
// branch; a validation error keeps the site unchanged.
func (s *Service) commitAtproto(
	ctx context.Context,
	repo *gitsync.Repo,
	mainRev string,
	site fs.FS,
	a schema.Atproto,
	msg string,
	author gitsync.Author,
	oldWellKnown string,
) error {
	data, err := schema.MarshalAtproto(a)
	if err != nil {
		return err
	}
	// Validate exactly as Load will, against the site as it is.
	sc, err := schema.Load(site)
	if err != nil {
		return err
	}
	parsed, err := schema.ParseAtproto(data)
	if err != nil {
		return err
	}
	if err := schema.CheckAtproto(parsed, sc.Collections); err != nil {
		return err
	}
	files := map[string][]byte{schema.AtprotoFile: data}
	if oldWellKnown != "" && oldWellKnown != a.WellKnown {
		files[oldWellKnown] = nil
	}
	if a.WellKnown != "" {
		files[a.WellKnown] = []byte(a.Publication)
	}
	_, err = repo.CommitToMain(
		ctx,
		gitsync.Change{Base: mainRev, Files: files, Message: msg, Author: author},
	)
	if errors.Is(err, gitsync.ErrConflict) {
		return conflictErr(err, schema.AtprotoFile)
	}
	return authErr(err)
}

// EnableAtproto creates the publication record as the chosen identity and
// commits the settings. If the commit fails the record is deleted again.
func (s *Service) EnableAtproto(
	ctx context.Context,
	siteID string,
	in AtprotoSettingsInput,
) (AtprotoSiteStatus, error) {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return AtprotoSiteStatus{}, ErrNotFound
	}
	if err := checkSettingsInput(&in); err != nil {
		return AtprotoSiteStatus{}, err
	}
	s.mu.Lock()
	x, ok := s.atproto[in.IdentityID]
	s.mu.Unlock()
	if !ok {
		return AtprotoSiteStatus{}, fmt.Errorf("api: enable atproto: identity: %w", ErrNotFound)
	}
	sess, xc, err := s.atprotoSession(ctx, x.DID)
	if err != nil {
		return AtprotoSiteStatus{}, err
	}
	err = s.withSiteRepo(
		siteID,
		"enable atproto",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			sc, err := schema.Load(site)
			if err != nil {
				return err
			}
			if sc.Atproto != nil {
				return errors.New("atproto is already on for this site")
			}
			wk := in.WellKnown
			if wk == "" {
				wk = schema.SuggestAtproto(site, sc).WellKnown
			}
			rkey := s.tids.Next(s.now())
			if in.Key == "" {
				in.Key = schema.DefaultAtprotoKey
			}
			// Both features keep a record under their own frontmatter key; sharing one would overwrite the fediverse post links.
			if sc.Fediverse != nil && in.Key == sc.Fediverse.Key {
				return fmt.Errorf(
					"the frontmatter key %q is used for fediverse posts; choose another",
					in.Key,
				)
			}
			a := schema.Atproto{
				DID: x.DID, Publication: atproto.RecordURI(x.DID, collPublication, rkey),
				URL: in.URL, Key: in.Key, WellKnown: wk, Collections: in.Collections,
			}
			if a.Collections == nil {
				a.Collections = map[string]schema.AtprotoCollection{}
			}
			// Check before touching the PDS, so a bad input leaves nothing behind.
			if err := schema.CheckAtproto(&a, sc.Collections); err != nil {
				return err
			}
			if _, err := xc.PutRecord(ctx, sess, collPublication, rkey, publicationRecord(in)); err != nil {
				return fmt.Errorf("create the publication record: %w", err)
			}
			if err := s.commitAtproto(ctx, repo, mainRev, site, a, "Publish this site to atproto", author, ""); err != nil {
				dctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
				defer cancel()
				_ = xc.DeleteRecord(dctx, sess, collPublication, rkey)
				return err
			}
			return nil
		},
	)
	if err != nil {
		return AtprotoSiteStatus{}, err
	}
	return s.AtprotoStatus(ctx, siteID)
}

// UpdateAtproto changes the settings and rewrites the publication record.
func (s *Service) UpdateAtproto(
	ctx context.Context,
	siteID string,
	in AtprotoSettingsInput,
) (AtprotoSiteStatus, error) {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return AtprotoSiteStatus{}, ErrNotFound
	}
	if err := checkSettingsInput(&in); err != nil {
		return AtprotoSiteStatus{}, err
	}
	err := s.withSiteRepo(
		siteID,
		"update atproto",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			sc, err := schema.Load(site)
			if err != nil {
				return err
			}
			if sc.Atproto == nil {
				return ErrAtprotoOff
			}
			old := *sc.Atproto
			a := old
			// The key is fixed once entries use it: changing it would orphan
			// every entry's record.
			if in.Key != "" && in.Key != old.Key {
				return errors.New("the frontmatter key can't be changed once atproto is on")
			}
			a.URL, a.Collections = in.URL, in.Collections
			if a.Collections == nil {
				a.Collections = map[string]schema.AtprotoCollection{}
			}
			if in.WellKnown != "" {
				a.WellKnown = in.WellKnown
			}
			if err := schema.CheckAtproto(&a, sc.Collections); err != nil {
				return err
			}
			sess, xc, err := s.atprotoSession(ctx, a.DID)
			if err != nil {
				return err
			}
			_, _, rkey, err := atproto.ParseRecordURI(a.Publication)
			if err != nil {
				return err
			}
			if _, err := xc.PutRecord(ctx, sess, collPublication, rkey, publicationRecord(in)); err != nil {
				return fmt.Errorf("update the publication record: %w", err)
			}
			return s.commitAtproto(
				ctx,
				repo,
				mainRev,
				site,
				a,
				"Update atproto settings",
				author,
				old.WellKnown,
			)
		},
	)
	if err != nil {
		return AtprotoSiteStatus{}, err
	}
	return s.AtprotoStatus(ctx, siteID)
}

// DisableAtproto removes the settings and well-known files and deletes the
// publication record. Document records stay; entries keep their references.
func (s *Service) DisableAtproto(ctx context.Context, siteID string) error {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return ErrNotFound
	}
	err := s.withSiteRepo(
		siteID,
		"turn off atproto",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			raw, err := fs.ReadFile(site, schema.AtprotoFile)
			if err != nil {
				return ErrAtprotoOff
			}
			// Works on an invalid file too: that is how a user gets out of one.
			a, perr := schema.ParseAtproto(raw)
			if perr != nil {
				a = &schema.Atproto{}
			}
			files := map[string][]byte{schema.AtprotoFile: nil}
			if a.WellKnown != "" && fs.ValidPath(a.WellKnown) {
				if _, err := fs.Stat(site, a.WellKnown); err == nil {
					files[a.WellKnown] = nil
				}
			}
			if _, err := repo.CommitToMain(ctx, gitsync.Change{Base: mainRev, Files: files, Message: "Stop publishing this site to atproto", Author: author}); err != nil {
				if errors.Is(err, gitsync.ErrConflict) {
					return conflictErr(err, schema.AtprotoFile)
				}
				return authErr(err)
			}
			// The files are gone; deleting the record is best effort.
			if a.DID == "" {
				return nil
			}
			if sess, xc, err := s.atprotoSession(ctx, a.DID); err == nil {
				if _, _, rkey, err := atproto.ParseRecordURI(a.Publication); err == nil {
					_ = xc.DeleteRecord(ctx, sess, collPublication, rkey)
				}
			}
			return nil
		},
	)
	if err != nil {
		return err
	}
	s.noteAtprotoDID(siteID, nil)
	return nil
}

// CheckAtprotoLive fetches the deployed site's well-known file and compares
// it with the publication URI.
func (s *Service) CheckAtprotoLive(ctx context.Context, siteID string) (LiveCheck, error) {
	st, err := s.atprotoStatus(siteID)
	if err != nil {
		return LiveCheck{}, err
	}
	if st.Settings == nil {
		return LiveCheck{}, ErrAtprotoOff
	}
	u, err := url.Parse(st.Settings.URL)
	if err != nil {
		return LiveCheck{}, err
	}
	u.Path = "/.well-known/site.standard.publication"
	out := LiveCheck{URL: u.String()}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, out.URL, nil)
	if err != nil {
		return LiveCheck{}, err
	}
	resp, err := s.httpc.Do(req)
	if err != nil {
		out.Detail = "could not reach the site: " + err.Error()
		return out, nil
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	switch got := string(bytes.TrimSpace(body)); {
	case resp.StatusCode != http.StatusOK:
		out.Detail = fmt.Sprintf(
			"the site answered %d; deploy it after turning atproto on",
			resp.StatusCode,
		)
	case got != st.Settings.Publication:
		out.Detail = "the site serves a different publication: " + truncate(got, 200)
	default:
		out.OK, out.Detail = true, "the site serves this publication"
	}
	return out, nil
}

func truncate(v string, n int) string {
	if len(v) <= n {
		return v
	}
	return v[:n] + "…"
}
