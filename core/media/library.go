// Package media is a site's media: the library of images and files (what is kept where, and what uses each one),
// uploads and replacements, image edits, and export and deletion (ADRs 0054 to 0057). The core reads and writes the
// repository and the storage it is given; the shell keeps the storage's keys (ADR 0015).
package media

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/storage"
)

// Kinds of asset, by file name.
const (
	KindImage = "image"
	KindPDF   = "pdf"
	KindFile  = "file"
)

// MaxPageSize bounds one page of the library; the default is DefaultPageSize.
const (
	MaxPageSize     = 5000 // a page lists the whole library again, buckets included, so a shell asks for few of them
	DefaultPageSize = 100
	// maxS3Pages bounds one target's listing. A target with more objects is listed in part, and says so.
	maxS3Pages = 50
)

// Kind is the kind of an asset named name.
func Kind(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".avif", ".svg", ".heic":
		return KindImage
	case ".pdf":
		return KindPDF
	}
	return KindFile
}

// DraftState is a draft that touches an asset: Deleted when the draft removes it.
type DraftState struct {
	Name    string `json:"name"`
	Deleted bool   `json:"deleted"`
}

// Usage is an entry that refers to an asset. Draft is the draft that holds the entry's shown version, "" when the
// publish branch does.
type Usage struct {
	Collection string `json:"collection"`
	Path       string `json:"path"`
	Draft      string `json:"draft"`
}

// Asset is one image or file in a site's library.
type Asset struct {
	ID        string       `json:"id"`
	Source    string       `json:"source"` // "repo" or "s3"
	Target    string       `json:"target"` // the media target it belongs to
	Path      string       `json:"path"`   // the repository path; "" for an object
	Key       string       `json:"key"`    // the object key; "" for a repository file
	URL       string       `json:"url"`    // what a page refers to it by
	Kind      string       `json:"kind"`
	Size      int64        `json:"size"`
	SizeKnown bool         `json:"sizeKnown"`
	OnBranch  bool         `json:"onBranch"` // on the publish branch (or in the bucket)
	Drafts    []DraftState `json:"drafts"`
	Usage     []Usage      `json:"usage"`
	// Metadata is the asset's alt text and focal point, read for the assets on a page. MetaBase is the record's hash
	// (the base an edit names); MetaOwner is the draft that holds the record, "" for the publish branch.
	Metadata  Metadata `json:"metadata"`
	MetaBase  string   `json:"metaBase"`
	MetaOwner string   `json:"metaOwner"`
}

// Query selects a page of the library. Target and Kind filter it; Cursor is the last ID of the previous page.
type Query struct {
	Target string `json:"target"`
	Kind   string `json:"kind"`
	Cursor string `json:"cursor"`
	Limit  int    `json:"limit"`
}

// TargetStatus says whether a target's objects were all listed.
type TargetStatus struct {
	Target   string `json:"target"`
	Complete bool   `json:"complete"`
	Reason   string `json:"reason"`
}

// Page is one page of the library.
type Page struct {
	Assets     []Asset        `json:"assets"`
	Statuses   []TargetStatus `json:"statuses"`
	Incomplete bool           `json:"incomplete"` // an entry could not be read or the entries were truncated, so usage may be short
	NextCursor string         `json:"nextCursor"`
}

// S3Identity is the device's end of one S3 target: the endpoint, region and keys. The bucket and public address come
// from the site's configuration. The core stores none of it.
type S3Identity struct {
	Target    string `json:"target"`
	Endpoint  string `json:"endpoint"`
	Region    string `json:"region"`
	AccessKey string `json:"accessKey"`
	Secret    string `json:"secret"`
}

// s3HTTP is the HTTP client for S3 listings. Nil uses the storage package's default. Tests set it to reach a test server.
var s3HTTP = func() *http.Client { return nil }

// ID of an asset: "repo:<path>" or "s3:<target>:<key>".
func repoID(p string) string         { return "repo:" + p }
func s3ID(target, key string) string { return "s3:" + target + ":" + key }

// Library lists the site's assets for one page, with the usage each has. snap is the site as this device shows it
// (drafts applied); ids are the device's ends of the S3 targets. A target with no identity on this device is listed
// as incomplete, with its reason.
func Library(ctx context.Context, snap content.Snapshot, ids []S3Identity, q Query) (Page, error) {
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return Page{}, err
	}
	assets := map[string]*Asset{}
	var page Page
	page.Statuses = []TargetStatus{}

	if err := addRepo(ctx, snap, sc, assets); err != nil {
		return Page{}, err
	}
	byTarget := map[string]S3Identity{}
	for _, id := range ids {
		byTarget[id.Target] = id
	}
	for _, m := range sc.Media {
		if m.Storage != schema.StorageS3 || (q.Target != "" && m.Name != q.Target) {
			continue
		}
		st := TargetStatus{Target: m.Name, Complete: true}
		id, ok := byTarget[m.Name]
		if !ok {
			st.Complete, st.Reason = false, "this device has no storage for the target"
		} else if err := listS3(ctx, sc, m, id, assets, &st); err != nil {
			st.Complete, st.Reason = false, err.Error()
		}
		page.Statuses = append(page.Statuses, st)
	}

	incomplete, err := scanUsage(ctx, snap, sc, assets)
	if err != nil {
		return Page{}, err
	}
	page.Incomplete = incomplete

	all := make([]*Asset, 0, len(assets))
	for _, a := range assets {
		if (q.Target == "" || a.Target == q.Target) && (q.Kind == "" || a.Kind == q.Kind) {
			all = append(all, a)
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ID < all[j].ID })
	limit := q.Limit
	if limit <= 0 {
		limit = DefaultPageSize
	}
	if limit > MaxPageSize {
		limit = MaxPageSize
	}
	page.Assets = []Asset{}
	for _, a := range all {
		if q.Cursor != "" && a.ID <= q.Cursor {
			continue
		}
		if len(page.Assets) == limit {
			page.NextCursor = page.Assets[len(page.Assets)-1].ID
			break
		}
		page.Assets = append(page.Assets, *a)
	}
	// The metadata is read for this page only: a blob-free clone fetches each record it reads.
	for i := range page.Assets {
		m, base, owner, err := ReadMetadata(snap, page.Assets[i].ID)
		if err != nil {
			page.Incomplete = true
			continue
		}
		page.Assets[i].Metadata, page.Assets[i].MetaBase, page.Assets[i].MetaOwner = m, base, owner
	}
	return page, nil
}

// addRepo adds the repository media of every repo target: the files in its folder on the publish branch, and the
// ones the drafts touch (added, or deleted).
func addRepo(ctx context.Context, snap content.Snapshot, sc schema.Schema, assets map[string]*Asset) error {
	for _, m := range sc.Media {
		if m.Storage != schema.StorageRepo {
			continue
		}
		if _, err := fs.Stat(snap.Main, m.Input); err == nil {
			err := fs.WalkDir(snap.Main, m.Input, func(p string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if err := ctx.Err(); err != nil {
					return err
				}
				if d.Type().IsRegular() {
					a := repoAsset(m, p)
					a.OnBranch = true
					if info, err := d.Info(); err == nil {
						a.Size, a.SizeKnown = info.Size(), true
					}
					assets[a.ID] = a
				}
				return nil
			})
			if err != nil {
				return err
			}
		}
		for _, d := range snap.Drafts {
			for _, p := range d.Touched {
				if !strings.HasPrefix(p, m.Input+"/") {
					continue
				}
				a := assets[repoID(p)]
				if a == nil {
					a = repoAsset(m, p)
					assets[a.ID] = a
				}
				_, err := fs.Stat(d.FS, p)
				a.Drafts = append(a.Drafts, DraftState{Name: d.Name, Deleted: errors.Is(err, fs.ErrNotExist)})
			}
		}
	}
	return nil
}

// repoAsset is the library entry for a repository file of target m. Its size is known only when the file's contents
// are local: a blob-free clone lists a file before it fetches it, and then its size is not shown.
func repoAsset(m schema.Media, p string) *Asset {
	return &Asset{
		ID: repoID(p), Source: "repo", Target: m.Name, Path: p, Kind: Kind(p),
		URL: pageURL(m, p), Drafts: []DraftState{}, Usage: []Usage{},
	}
}

// pageURL is the address a page uses for repository file p of target m.
func pageURL(m schema.Media, p string) string {
	rest := strings.TrimPrefix(p, m.Input+"/")
	return strings.TrimSuffix(m.Output, "/") + "/" + (&url.URL{Path: rest}).EscapedPath()
}

// listS3 adds the objects of an S3 target under its prefix.
func listS3(ctx context.Context, sc schema.Schema, m schema.Media, id S3Identity, assets map[string]*Asset, st *TargetStatus) error {
	if m.S3 == nil {
		return fmt.Errorf("target %q has no bucket in the site's configuration", m.Name)
	}
	obj := storage.S3{
		Endpoint: id.Endpoint, Bucket: m.S3.Bucket, Region: id.Region, PublicURL: m.S3.PublicURL,
		AccessKey: id.AccessKey, Secret: id.Secret, Client: s3HTTP(),
	}
	prefix := listPrefix(m.S3.Prefix)
	token := ""
	for page := 0; ; page++ {
		if page == maxS3Pages {
			st.Complete, st.Reason = false, "the bucket has more objects than the library lists at once"
			return nil
		}
		p, err := obj.List(ctx, prefix, token)
		if err != nil {
			return err
		}
		for _, o := range p.Objects {
			if strings.HasSuffix(o.Key, "/") {
				continue
			}
			a := &Asset{
				ID: s3ID(m.Name, o.Key), Source: "s3", Target: m.Name, Key: o.Key,
				URL:  strings.TrimSuffix(m.S3.PublicURL, "/") + "/" + (&url.URL{Path: o.Key}).EscapedPath(),
				Kind: Kind(o.Key), Size: o.Size, SizeKnown: true, OnBranch: true,
				Drafts: []DraftState{}, Usage: []Usage{},
			}
			assets[a.ID] = a
		}
		if p.NextToken == "" {
			return nil
		}
		token = p.NextToken
	}
}

// listPrefix is the part of an object prefix before any {year} or {month} token: the listing covers all of them.
func listPrefix(p string) string {
	if i := strings.Index(p, "{"); i >= 0 {
		p = p[:i]
	}
	return p
}

var (
	// markdownDest is the destination of a Markdown link or image: the part in ](…), in angle brackets, where it may
	// hold spaces, or bare.
	markdownDest = regexp.MustCompile(`\]\(\s*(?:<([^<>\n]+)>|([^)\s<>][^)\s>]*))`)
)

// scanUsage records which entries refer to which assets. An entry's references are its image fields and the link and
// image destinations in its body; a reference resolves to the repository file or object it names.
// It reports incomplete when an entry could not be read.
func scanUsage(ctx context.Context, snap content.Snapshot, sc schema.Schema, assets map[string]*Asset) (bool, error) {
	incomplete := false
	for _, c := range sc.Collections {
		list, err := content.Entries(snap, c, 0)
		if err != nil {
			return false, err
		}
		if list.Truncated {
			incomplete = true
		}
		for _, s := range list.Entries {
			if err := ctx.Err(); err != nil {
				return false, err
			}
			e, err := content.Open(snap, c, s.Ref.Path)
			if err != nil {
				incomplete = true
				continue
			}
			draft := draftOf(snap, s.Ref.Path)
			refs := fieldRefs(c.Fields, e.Fields, nil)
			for _, m := range markdownDest.FindAllStringSubmatch(e.Body, -1) {
				refs = append(refs, m[1]+m[2]) // only one of the two matches
			}
			for _, ref := range refs {
				for _, id := range resolve(sc.Media, s.Ref.Path, ref) {
					if a := assets[id]; a != nil {
						a.Usage = append(a.Usage, Usage{Collection: c.Name, Path: s.Ref.Path, Draft: draft})
					}
				}
			}
		}
	}
	for _, a := range assets {
		sort.Slice(a.Usage, func(i, j int) bool {
			if a.Usage[i].Path != a.Usage[j].Path {
				return a.Usage[i].Path < a.Usage[j].Path
			}
			return a.Usage[i].Draft < a.Usage[j].Draft
		})
		a.Usage = dedupe(a.Usage)
	}
	return incomplete, nil
}

// draftOf is the draft that holds entry p's shown version, "" when the publish branch does.
func draftOf(snap content.Snapshot, p string) string {
	for _, d := range snap.Drafts {
		for _, t := range d.Touched {
			if t == p {
				return d.Name
			}
		}
	}
	return ""
}

func dedupe(in []Usage) []Usage {
	out := in[:0]
	for i, u := range in {
		if i > 0 && u == in[i-1] {
			continue
		}
		out = append(out, u)
	}
	return out
}

// fieldRefs is every image reference in the fields of an entry: image fields, and the images of objects and lists.
func fieldRefs(fields []schema.Field, values map[string]any, out []string) []string {
	for _, f := range fields {
		v := values[f.Name]
		switch f.Type {
		case schema.Image:
			if s, ok := v.(string); ok {
				out = append(out, s)
			}
		case schema.Object:
			if m, ok := v.(map[string]any); ok {
				out = fieldRefs(f.Fields, m, out)
			}
		case schema.List:
			items, _ := v.([]any)
			for _, item := range items {
				switch f.Of {
				case schema.Image:
					if s, ok := item.(string); ok {
						out = append(out, s)
					}
				case schema.Object:
					if m, ok := item.(map[string]any); ok {
						out = fieldRefs(f.Fields, m, out)
					}
				}
			}
		}
	}
	return out
}

// resolve is the assets a reference names: a repository file under a media target's public folder, relative to the
// entry's folder when the entry is a bundle, or an object under an S3 target's public address.
func resolve(media []schema.Media, entryPath, ref string) []string {
	ref = strings.TrimSpace(ref)
	if i := strings.IndexAny(ref, "?#"); i >= 0 {
		ref = ref[:i]
	}
	if ref == "" || strings.HasPrefix(ref, "//") {
		return nil
	}
	if u, err := url.PathUnescape(ref); err == nil {
		ref = u
	}
	var out []string
	for _, m := range media {
		switch m.Storage {
		case schema.StorageRepo:
			out = append(out, repoCandidates(m, entryPath, ref)...)
		case schema.StorageS3:
			if m.S3 == nil || m.S3.PublicURL == "" {
				continue
			}
			base := strings.TrimSuffix(m.S3.PublicURL, "/") + "/"
			if strings.HasPrefix(ref, base) {
				out = append(out, s3ID(m.Name, strings.TrimPrefix(ref, base)))
			}
		}
	}
	return out
}

// repoCandidates are the repository paths a reference may name in target m.
func repoCandidates(m schema.Media, entryPath, ref string) []string {
	var out []string
	if pub := strings.TrimSuffix(m.Output, "/") + "/"; m.Output != "" && strings.HasPrefix(ref, pub) {
		out = append(out, repoID(m.Input+"/"+strings.TrimPrefix(ref, pub)))
	}
	if strings.Contains(ref, "://") || strings.HasPrefix(ref, "/") {
		return out
	}
	dir := path.Dir(entryPath)
	base := path.Base(entryPath)
	if (base == "index.md" || base == "_index.md") && dir != "." {
		// A bundle's files sit beside the entry, not in a media folder. Whether one is a library asset is decided by the
		// lookup: only a file the library lists gets the usage.
		if p := path.Clean(path.Join(dir, ref)); !strings.HasPrefix(p, "../") && p != ".." {
			out = append(out, repoID(p))
		}
	}
	return out
}
