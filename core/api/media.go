package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/media"
	"github.com/webxsid/pressroom/core/schema"
	"github.com/webxsid/pressroom/core/secrets"
)

var (
	// ErrNoMedia: the site has no media folder or storage configured.
	ErrNoMedia = errors.New("this site has no media folder; add one to its config (media in .pages.yml or pressroom.yml, media_folder for Decap)")
	// ErrNoMediaCredentials: S3 storage is configured but this device has no keys for it.
	ErrNoMediaCredentials = errors.New("this site stores images in S3-compatible storage; enter its access key and secret first")
	// ErrLFS: the media folder is tracked by Git LFS, which this app cannot write yet.
	ErrLFS = errors.New("this folder is stored with Git LFS, which this app cannot upload to yet")
)

// maxPreview bounds the bytes GetMedia returns.
const maxPreview = 10 << 20

// MediaUpload is an image to add to an entry.
type MediaUpload struct {
	Entry EntryRef `json:"entry"`
	Base  string   `json:"base"` // Entry.Base as open
	Name  string   `json:"name"` // the original file name
	Data  []byte   `json:"data"` // base64 over JSON
}

// MediaRef is an added image.
type MediaRef struct {
	URL  string `json:"url"`  // what to put in the page: public path or S3 URL
	Path string `json:"path"` // repository path; "" for S3
	// Draft is the entry's draft after the image was committed to it (repo
	// storage only): the entry's new base.
	Draft    *DraftRef `json:"draft,omitempty"`
	Width    int       `json:"width"`
	Height   int       `json:"height"`
	Warnings []string  `json:"warnings,omitempty"`
}

// MediaData is an image's bytes, for previews.
type MediaData struct {
	MIME string `json:"mime"`
	Data []byte `json:"data"` // base64 over JSON
}

// MediaInfo describes a site's media settings on this device.
type MediaInfo struct {
	Configured     bool   `json:"configured"`
	Storage        string `json:"storage"`        // "repo" or "s3"
	Input          string `json:"input"`          // repo folder
	Output         string `json:"output"`         // public prefix
	Inferred       bool   `json:"inferred"`       // guessed, not configured
	HasCredentials bool   `json:"hasCredentials"` // s3: keys are on this device
}

type s3Keys struct {
	AccessKey string `json:"accessKey"`
	Secret    string `json:"secret"`
}

func mediaSecretKey(siteID string) string { return "media-s3:" + siteID }

// SetMediaCredentials keeps S3 keys for a site in the secrets store (the OS
// keychain). Empty keys remove them.
func (s *Service) SetMediaCredentials(siteID, accessKey, secret string) error {
	s.mu.Lock()
	_, ok := s.sites[siteID]
	s.mu.Unlock()
	if !ok {
		return ErrNotFound
	}
	if accessKey == "" && secret == "" {
		if err := s.store.Delete(mediaSecretKey(siteID)); err != nil && !errors.Is(err, secrets.ErrNotFound) {
			return fmt.Errorf("api: remove media keys: %w", err)
		}
		return nil
	}
	if accessKey == "" || secret == "" {
		return errors.New("both the access key and the secret are needed")
	}
	v, _ := json.Marshal(s3Keys{AccessKey: accessKey, Secret: secret})
	if err := s.store.Set(mediaSecretKey(siteID), string(v)); err != nil {
		return fmt.Errorf("api: save media keys: %w", err)
	}
	return nil
}

func (s *Service) mediaKeys(siteID string) (s3Keys, bool) {
	v, err := s.store.Get(mediaSecretKey(siteID))
	var k s3Keys
	if err != nil || json.Unmarshal([]byte(v), &k) != nil || k.AccessKey == "" || k.Secret == "" {
		return s3Keys{}, false
	}
	return k, true
}

// MediaStatus says where the site's images go and whether this device can upload.
func (s *Service) MediaStatus(siteID string) (MediaInfo, error) {
	var out MediaInfo
	err := s.withSiteRepo(siteID, "media status", func(_ *gitsync.Repo, _ string, site fs.FS) error {
		sch, err := schema.Load(site)
		if err != nil {
			return err
		}
		if len(sch.Media) > 0 {
			m := sch.Media[0]
			out = MediaInfo{Configured: true, Storage: string(m.Storage), Input: m.Input, Output: m.Output, Inferred: m.Inferred}
			if m.Storage == schema.StorageS3 {
				_, out.HasCredentials = s.mediaKeys(siteID)
			}
		}
		return nil
	})
	return out, err
}

// AddMedia adds an image to an entry. With repository storage it is
// resized, stripped of metadata and committed to the entry's draft (started
// if needed), which also claims the entry: publishing ships both, discarding
// removes both. m.Base follows SaveDraft's rules (stale or path conflicts).
// With S3 storage it is uploaded at once and the draft is not touched.
func (s *Service) AddMedia(ctx context.Context, siteID string, m MediaUpload) (MediaRef, error) {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return MediaRef{}, ErrNotFound
	}
	var out MediaRef
	err := s.withSiteRepo(siteID, "add image", func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
		sch, err := schema.Load(site)
		if err != nil {
			return err
		}
		if len(sch.Media) == 0 {
			return ErrNoMedia
		}
		cfg := sch.Media[0]
		maxWidth := cfg.MaxWidth
		if maxWidth == 0 {
			maxWidth = schema.DefaultMaxWidth
		}
		img, err := media.Process(m.Data, media.Options{MaxWidth: maxWidth})
		if err != nil {
			return err
		}
		out.Width, out.Height = img.Width, img.Height
		if cfg.Inferred {
			out.Warnings = append(out.Warnings, fmt.Sprintf("no media folder is configured; the image went to %s, guessed from the site's folders", cfg.Input))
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
			if attrs, err := fs.ReadFile(site, ".gitattributes"); err == nil && media.LFSTracked(attrs, path.Join(cfg.Input, "x"+img.Ext)) {
				return ErrLFS
			}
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
			from := ""
			if base == "" {
				from = m.Base
			}
			rev, err := repo.SaveDraft(ctx, name, gitsync.Change{
				Base: base, From: from, Files: map[string][]byte{imgPath: img.Data}, Touch: []string{p},
				Message: "Add image " + imgPath, Author: author,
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
	})
	return out, err
}

func (s *Service) uploadS3(ctx context.Context, siteID string, cfg schema.Media, name string, img media.Result, out *MediaRef) error {
	keys, ok := s.mediaKeys(siteID)
	if !ok {
		return ErrNoMediaCredentials
	}
	up := media.S3{
		Endpoint: cfg.S3.Endpoint, Bucket: cfg.S3.Bucket, Region: cfg.S3.Region, PublicURL: cfg.S3.PublicURL,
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
	file = strings.TrimSuffix(file, img.Ext) + "-" + s.now().UTC().Format("20060102T150405") + "-" + hex.EncodeToString(rnd[:]) + img.Ext
	key := media.Key(cfg.S3.Prefix, file, s.now())
	u, err := up.Put(ctx, key, img.Data, img.MIME)
	if err != nil {
		return err
	}
	out.URL = u
	return nil
}

// GetMedia returns the bytes of an image an entry refers to, for previews:
// from the entry's draft if it has one, else the publish branch, downloading
// it if the partial clone left it out. src is what the page holds: a public
// path under the media output, a site-root path, or a path relative to the
// entry. External URLs are ErrNotFound (the interface loads them itself);
// only images are returned.
func (s *Service) GetMedia(ctx context.Context, siteID string, ref EntryRef, src string) (MediaData, error) {
	var out MediaData
	err := s.withSiteRepo(siteID, "get image", func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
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
	})
	return out, err
}

// mediaPaths lists the repository paths src may name, most likely first.
func mediaPaths(ms []schema.Media, entryPath, src string) []string {
	src = strings.TrimSpace(src)
	if i := strings.IndexAny(src, "?#"); i >= 0 {
		src = src[:i]
	}
	if src == "" || strings.Contains(src, "://") || strings.HasPrefix(src, "//") || strings.HasPrefix(src, "data:") {
		return nil
	}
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
