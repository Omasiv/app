package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path"
	"strings"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/media"
	"github.com/webxsid/pressroom/core/schema"
)

var (
	// ErrNoMedia: the site has no media folder or storage configured.
	ErrNoMedia = errors.New(
		"this site has no media folder; add one to its config (media in .pages.yml or pressroom.yml, media_folder for Decap)",
	)
	// ErrNoMediaTarget: a field names a media target the config does not have.
	ErrNoMediaTarget = errors.New("no such media target")
	// ErrLFS: the media folder is tracked by Git LFS, which this app cannot write yet.
	ErrLFS = errors.New("this folder is stored with Git LFS, which this app cannot upload to yet")
)

// maxPreview bounds the bytes GetMedia returns.
const maxPreview = 10 << 20

// MediaUpload is an image or downloadable file to add to an entry.
type MediaUpload struct {
	Attachment bool     `json:"attachment,omitempty"`
	Entry      EntryRef `json:"entry"`
	Base       string   `json:"base"` // Entry.Base as open
	Name       string   `json:"name"` // the original file name
	Data       []byte   `json:"data"` // base64 over JSON
	// Media names the target (a field's media option); "" = the default.
	Media string `json:"media,omitempty"`
}

// MediaRef is an uploaded asset.
type MediaRef struct {
	URL  string `json:"url"`  // what to put in the page: public path or S3 URL
	Path string `json:"path"` // repository path; "" for S3
	// Draft is the entry's draft after the asset was committed to it (repo
	// storage only): the entry's new base.
	Draft    *DraftRef `json:"draft,omitempty"`
	Width    int       `json:"width"`
	Height   int       `json:"height"`
	Warnings []string  `json:"warnings,omitempty"`
	// BoundTo is set when this upload bound the target to a storage identity.
	BoundTo string `json:"boundTo,omitempty"`
}

// MediaData is an image's bytes, for previews.
type MediaData struct {
	MIME string `json:"mime"`
	Data []byte `json:"data"` // base64 over JSON
}

// MediaTarget describes one of a site's media targets on this device.
type MediaTarget struct {
	Name     string `json:"name"`
	Default  bool   `json:"default"`
	Storage  string `json:"storage"` // "repo" or "s3"
	Input    string `json:"input"`   // repo folder
	Output   string `json:"output"`  // public prefix
	Bucket   string `json:"bucket,omitempty"`
	Endpoint string `json:"endpoint,omitempty"` // as the config names it
	Inferred bool   `json:"inferred"`           // guessed, not configured
	// BoundTo is the storage identity used for an s3 target on this device; "" = none yet.
	BoundTo string `json:"boundTo,omitempty"`
}

type s3Keys struct {
	AccessKey string `json:"accessKey"`
	Secret    string `json:"secret"`
}

// MediaStatus lists the site's media targets, the default first.
func (s *Service) MediaStatus(siteID string) ([]MediaTarget, error) {
	out := []MediaTarget{}
	err := s.withSiteRepo(
		siteID,
		"media status",
		func(_ *gitsync.Repo, _ string, site fs.FS) error {
			sch, err := schema.Load(site)
			if err != nil {
				return err
			}
			s.settleBindings(siteID, sch)
			for i, m := range sch.Media {
				t := MediaTarget{
					Name:     m.Name,
					Default:  i == 0,
					Storage:  string(m.Storage),
					Input:    m.Input,
					Output:   m.Output,
					Inferred: m.Inferred,
				}
				if m.Storage == schema.StorageS3 && m.S3 != nil {
					t.Bucket, t.Endpoint = m.S3.Bucket, m.S3.Endpoint
					t.BoundTo, _ = s.boundStorage(siteID, m.Name)
				}
				out = append(out, t)
			}
			return nil
		},
	)
	return out, err
}

// boundStorage is the storage identity a site's target uses.
func (s *Service) boundStorage(siteID, target string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id, ok := s.sites[siteID].StorageBindings[target]
	if !ok {
		return "", false
	}
	_, exists := s.storage[id]
	return id, exists
}

// settleBindings drops bindings to targets that are gone from the config or
// no longer S3, and to removed identities, so they cannot block removing an
// identity.
func (s *Service) settleBindings(siteID string, sch schema.Schema) {
	s.mu.Lock()
	defer s.mu.Unlock()
	site, ok := s.sites[siteID]
	if !ok || len(site.StorageBindings) == 0 {
		return
	}
	s3 := map[string]bool{}
	for _, m := range sch.Media {
		if m.Storage == schema.StorageS3 && m.S3 != nil {
			s3[m.Name] = true
		}
	}
	next := map[string]string{}
	for k, id := range site.StorageBindings {
		if _, live := s.storage[id]; live && s3[k] {
			next[k] = id
		}
	}
	if len(next) == len(site.StorageBindings) {
		return
	}
	updated := site
	updated.StorageBindings = next
	if len(next) == 0 {
		updated.StorageBindings = nil
	}
	s.sites[siteID] = updated
	if err := saveSites(s.dataDir, s.sites); err != nil {
		s.sites[siteID] = site
	}
}

// BindStorage chooses the storage identity for a site's S3 media target on
// this device; "" unbinds it. An identity whose endpoint differs from the
// one the config names is refused.
func (s *Service) BindStorage(siteID, target, storageID string) error {
	if target == "" {
		return fmt.Errorf("media %q: %w", target, ErrNoMediaTarget)
	}
	var cfg schema.Media
	err := s.withSiteRepo(
		siteID,
		"bind storage",
		func(_ *gitsync.Repo, _ string, site fs.FS) error {
			sch, err := schema.Load(site)
			if err != nil {
				return err
			}
			s.settleBindings(siteID, sch)
			m, err := mediaTarget(sch, target)
			if errors.Is(err, ErrNoMediaTarget) && storageID == "" {
				cfg = schema.Media{Name: target} // gone from the config: unbinding is fine
				return nil
			}
			if err != nil {
				return err
			}
			if m.Storage != schema.StorageS3 {
				return fmt.Errorf(
					"media %q is a folder in the repository; it needs no storage",
					m.Name,
				)
			}
			cfg = m
			return nil
		},
	)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.bindLocked(siteID, cfg, storageID)
}

func (s *Service) bindLocked(siteID string, cfg schema.Media, storageID string) error {
	site, ok := s.sites[siteID]
	if !ok {
		return ErrNotFound
	}
	if storageID != "" {
		x, ok := s.storage[storageID]
		if !ok {
			return fmt.Errorf("storage identity %s: %w", storageID, ErrNotFound)
		}
		if err := endpointsAgree(cfg, x); err != nil {
			return err
		}
	}
	next := site
	next.StorageBindings = map[string]string{}
	for k, v := range site.StorageBindings {
		next.StorageBindings[k] = v
	}
	if storageID == "" {
		delete(next.StorageBindings, cfg.Name)
	} else {
		next.StorageBindings[cfg.Name] = storageID
	}
	if len(next.StorageBindings) == 0 {
		next.StorageBindings = nil
	}
	s.sites[siteID] = next
	if err := saveSites(s.dataDir, s.sites); err != nil {
		s.sites[siteID] = site
		return err
	}
	return nil
}

func sameEndpoint(a, b string) bool {
	if strings.EqualFold(strings.TrimSuffix(a, "/"), strings.TrimSuffix(b, "/")) {
		return true
	}
	// An endpoint written path-style ("https://host/bucket") is the same storage as "https://host".
	ua, errA := url.Parse(a)
	ub, errB := url.Parse(b)
	return errA == nil && errB == nil && ua.Host != "" && strings.EqualFold(ua.Scheme, ub.Scheme) &&
		strings.EqualFold(ua.Host, ub.Host)
}

func endpointsAgree(cfg schema.Media, x StorageIdentity) error {
	if cfg.S3 != nil && cfg.S3.Endpoint != "" && !sameEndpoint(cfg.S3.Endpoint, x.Endpoint) {
		return fmt.Errorf(
			"media %q is on %s, but storage %q is for %s",
			cfg.Name,
			cfg.S3.Endpoint,
			x.Label,
			x.Endpoint,
		)
	}
	return nil
}

// mediaTarget finds a target by name; "" is the default.
func mediaTarget(sch schema.Schema, name string) (schema.Media, error) {
	if len(sch.Media) == 0 {
		return schema.Media{}, ErrNoMedia
	}
	if name == "" {
		return sch.Media[0], nil
	}
	for _, m := range sch.Media {
		if m.Name == name {
			return m, nil
		}
	}
	return schema.Media{}, fmt.Errorf("media %q: %w", name, ErrNoMediaTarget)
}

// AddMedia adds an image or attachment to an entry. Repository uploads are
// committed to the entry's draft, which also claims the entry. Publishing ships both, discarding
// removes both. m.Base follows SaveDraft's rules (stale or path conflicts).
// With S3 storage it is uploaded at once and the draft is not touched.
func (s *Service) AddMedia(ctx context.Context, siteID string, m MediaUpload) (MediaRef, error) {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return MediaRef{}, ErrNotFound
	}
	var out MediaRef
	err := s.withSiteRepo(
		siteID,
		"add media",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			sch, err := schema.Load(site)
			if err != nil {
				return err
			}
			cfg, err := mediaTarget(sch, m.Media)
			if err != nil {
				return err
			}
			s.settleBindings(siteID, sch)
			maxWidth := cfg.MaxWidth
			if maxWidth == 0 {
				maxWidth = schema.DefaultMaxWidth
			}
			img, err := processUpload(m.Name, m.Data, maxWidth, m.Attachment)
			if err != nil {
				return err
			}
			out.Width, out.Height = img.Width, img.Height
			if cfg.Inferred {
				out.Warnings = append(
					out.Warnings,
					fmt.Sprintf(
						"no media folder is configured; the file went to %s, guessed from the site's folders",
						cfg.Input,
					),
				)
			}
			if cfg.Storage == schema.StorageS3 {
				return s.uploadS3(ctx, siteID, cfg, m.Name, img, &out)
			}

			var c schema.Collection
			for _, x := range sch.Collections {
				if x.Name == m.Entry.Collection {
					c = x
				}
			}
			if c.Name == "" {
				return fmt.Errorf("collection %q: %w", m.Entry.Collection, ErrNotFound)
			}
			p, err := checkEntryPath(c, m.Entry.Path)
			if err != nil {
				return err
			}
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			if _, name, base, err := openForSave(repo, c, p, m.Base, mainRev, site, drafts); err != nil {
				return err
			} else {
				file := media.FileName(m.Name, img.Ext, func(n string) bool {
					target := path.Join(cfg.Input, n)
					if _, err := fs.Stat(site, target); err == nil {
						return true
					}
					for _, d := range drafts {
						if _, err := fs.Stat(d.fs, target); err == nil {
							return true
						}
					}
					return false
				})
				imgPath := path.Join(cfg.Input, file)
				if lfsTracked(repo, mainRev, site, s.siteRoot(siteID), imgPath) {
					return ErrLFS
				}
				from := ""
				if base == "" {
					from = m.Base
				}
				rev, err := repo.SaveDraft(ctx, name, gitsync.Change{
					Base: base, From: from, Files: map[string][]byte{imgPath: img.Data}, Touch: []string{p},
					Message: "Add media " + imgPath, Author: author,
				})
				if err != nil {
					if errors.Is(err, gitsync.ErrConflict) {
						return conflictErr(err, p)
					}
					return authErr(err)
				}
				out.URL = strings.TrimSuffix(cfg.Output, "/") + "/" + file
				out.Path = imgPath
				out.Draft = &DraftRef{Name: name, Rev: rev, Entry: EntryRef{Collection: c.Name, Path: p}}
			}
			return nil
		},
	)
	s.noteMediaTime(siteID, out.Path, err)
	return out, err
}

func (s *Service) uploadS3(
	ctx context.Context,
	siteID string,
	cfg schema.Media,
	name string,
	img media.Result,
	out *MediaRef,
) error {
	x, keys, err := s.storageFor(siteID, cfg, out)
	if err != nil {
		return err
	}
	up := media.S3{
		Endpoint: x.Endpoint, Bucket: cfg.S3.Bucket, Region: x.Region, PublicURL: cfg.S3.PublicURL,
		AccessKey: keys.AccessKey, Secret: keys.Secret, Client: s.httpc,
	}
	// Objects are never checked for existence, so the name must be unique on
	// its own: a full UTC time stamp and random bytes ("image.png" is what
	// every pasted screenshot is called).
	var rnd [4]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return err
	}
	file := media.FileName(name, img.Ext, func(string) bool { return false })
	file = strings.TrimSuffix(
		file,
		img.Ext,
	) + "-" + s.now().
		UTC().
		Format("20060102T150405") +
		"-" + hex.EncodeToString(
		rnd[:],
	) + img.Ext
	key := media.Key(cfg.S3.Prefix, file, s.now())
	u, err := up.Put(ctx, key, img.Data, img.MIME)
	if err != nil {
		return offlineErr(err) // an unreachable storage is "no connection", not a bug
	}
	out.URL = u
	return nil
}

// storageFor is the identity and keys for an S3 target, binding one when
// exactly one fits: one whose endpoint matches the config's, or the only one
// when the config names no endpoint. Otherwise ErrStorageNotBound, tagged
// [media-unbound:<name>] for the interface.
func (s *Service) storageFor(
	siteID string,
	cfg schema.Media,
	out *MediaRef,
) (StorageIdentity, s3Keys, error) {
	if id, ok := s.boundStorage(siteID, cfg.Name); ok {
		s.mu.Lock()
		x := s.storage[id]
		s.mu.Unlock()
		if err := endpointsAgree(cfg, x); err != nil {
			return x, s3Keys{}, err
		}
		keys, ok := s.storageKeys(id)
		if !ok {
			return x, s3Keys{}, fmt.Errorf(
				"storage %q has no keys on this device; enter them in Settings",
				x.Label,
			)
		}
		return x, keys, nil
	}
	s.mu.Lock()
	var fit []StorageIdentity
	for _, x := range sortedStorage(s.storage) {
		if cfg.S3.Endpoint != "" && sameEndpoint(cfg.S3.Endpoint, x.Endpoint) {
			fit = append(fit, x)
		}
	}
	if cfg.S3.Endpoint == "" && len(s.storage) == 1 {
		fit = sortedStorage(s.storage)
	}
	if len(fit) != 1 {
		s.mu.Unlock()
		return StorageIdentity{}, s3Keys{}, fmt.Errorf(
			"media %q: %w [media-unbound:%s]",
			cfg.Name,
			ErrStorageNotBound,
			cfg.Name,
		)
	}
	err := s.bindLocked(siteID, cfg, fit[0].ID)
	s.mu.Unlock()
	if err != nil {
		return StorageIdentity{}, s3Keys{}, err
	}
	out.BoundTo = fit[0].ID
	out.Warnings = append(
		out.Warnings,
		fmt.Sprintf("media %q now uses storage %q on this device", cfg.Name, fit[0].Label),
	)
	keys, ok := s.storageKeys(fit[0].ID)
	if !ok {
		return fit[0], s3Keys{}, fmt.Errorf(
			"storage %q has no keys on this device; enter them in Settings",
			fit[0].Label,
		)
	}
	return fit[0], keys, nil
}

// GetMedia returns the bytes of an image an entry refers to, for previews:
// from the entry's draft if it has one, else the publish branch, downloading
// it if the partial clone left it out. src is what the page holds: a public
// path under the media output, a site-root path, or a path relative to the
// entry. External URLs are ErrNotFound (the interface loads them itself);
// only images are returned.
func (s *Service) GetMedia(
	ctx context.Context,
	siteID string,
	ref EntryRef,
	src string,
) (MediaData, error) {
	var out MediaData
	err := s.withSiteRepo(
		siteID,
		"get image",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			sch, err := schema.Load(site)
			if err != nil {
				return err
			}
			candidates := mediaPaths(sch.Media, ref.Path, src)
			if len(candidates) == 0 {
				return fmt.Errorf("image %q: %w", src, ErrNotFound)
			}
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			revs := []string{mainRev}
			if d, ok := draftFor(drafts, ref.Path); ok {
				revs = []string{d.info.Rev, mainRev}
			}
			for _, p := range candidates {
				for _, rev := range revs {
					data, err := repo.FetchFile(ctx, rev, p)
					if err != nil {
						continue
					}
					if len(data) > maxPreview {
						return fmt.Errorf("image %s is too large to preview", p)
					}
					mime := media.MIMEOf(data)
					if mime == "" {
						return fmt.Errorf("%s is not an image: %w", p, ErrNotFound)
					}
					out = MediaData{MIME: mime, Data: data}
					return nil
				}
			}
			return fmt.Errorf("image %q: %w", src, ErrNotFound)
		},
	)
	return out, err
}

// mediaPaths lists the repository paths src may name, most likely first.
func mediaPaths(ms []schema.Media, entryPath, src string) []string {
	src = strings.TrimSpace(src)
	if i := strings.IndexAny(src, "?#"); i >= 0 {
		src = src[:i]
	}
	if src == "" || strings.Contains(src, "://") || strings.HasPrefix(src, "//") ||
		strings.HasPrefix(src, "data:") {
		return nil
	}
	decoded, err := url.PathUnescape(src)
	if err != nil {
		return nil
	}
	src = decoded
	var out []string
	add := func(p string) {
		p = strings.TrimPrefix(path.Clean("/"+p), "/")
		if p != "" && fs.ValidPath(p) {
			out = append(out, p)
		}
	}
	if !strings.HasPrefix(src, "/") {
		add(path.Join(path.Dir(entryPath), src)) // page bundles, relative links
		for _, m := range ms {
			if m.Storage == schema.StorageRepo {
				add(path.Join(m.Input, src))
			}
		}
		return out
	}
	for _, m := range ms {
		if m.Storage == schema.StorageRepo && m.Output != "" {
			if rest, ok := strings.CutPrefix(src, strings.TrimSuffix(m.Output, "/")+"/"); ok {
				add(path.Join(m.Input, rest))
			}
		}
	}
	for _, root := range []string{"static", "public", ""} {
		add(path.Join(root, src))
	}
	return out
}

// lfsTracked applies every .gitattributes from the repository root down to
// the file's folder, the nearest deciding, as git does: those above the
// site's folder through the repo, those inside it through the site's view.
func lfsTracked(repo *gitsync.Repo, rev string, site fs.FS, root, sitePath string) bool {
	full := sitePath
	if root != "" {
		full = root + "/" + sitePath
	}
	lfs := false
	apply := func(dir string, data []byte, p string) {
		rel := p
		if dir != "" {
			rel = strings.TrimPrefix(p, dir+"/")
		}
		if v, ok := media.LFSRule(data, rel); ok {
			lfs = v
		}
	}
	for _, a := range repo.RootAttributes(rev) {
		if root != "" && a.Dir == root {
			continue // read below, with the site's own folders
		}
		apply(a.Dir, a.Data, full)
	}
	dir := ""
	for _, part := range append([]string{""}, strings.Split(path.Dir(sitePath), "/")...) {
		if part == "." {
			continue
		}
		dir = strings.TrimPrefix(dir+"/"+part, "/")
		name := ".gitattributes"
		if dir != "" {
			name = dir + "/.gitattributes"
		}
		if b, err := fs.ReadFile(site, name); err == nil {
			apply(dir, b, sitePath)
		}
	}
	return lfs
}

// siteRoot is a site's folder in its repository.
func (s *Service) siteRoot(siteID string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sites[siteID].Root
}
