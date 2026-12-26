package media

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
	"github.com/Omasiv/app/core/storage"
	"github.com/go-git/go-git/v5/plumbing"
)

// Errors the caller can name (ADR 0055).
var (
	// ErrNoTarget: the site has no media target, or none by the name given.
	ErrNoTarget = errors.New("media: the site has no media target for this")
	// ErrNoStorage: the target is in object storage, and this device has no storage for it.
	ErrNoStorage = errors.New("media: this device has no storage for the target; sign in to its storage first")
	// ErrLFS: the file's path is tracked by Git LFS, which this app cannot write.
	ErrLFS = errors.New("media: this folder is tracked by Git LFS, which this app cannot write; add the file another way")
	// ErrReplaceS3: an object in storage is not replaced in place.
	ErrReplaceS3 = errors.New("media: an object in storage is not replaced; upload the new file under a new name")
	// ErrFormat: a replacement keeps the file's format, and the app cannot write that one from another.
	ErrFormat = errors.New("media: this file can only be replaced by one of the same format")
	// ErrNotInMedia: the path is not a file in a repository media folder.
	ErrNotInMedia = errors.New("media: the file is not in a media folder of this site")
)

// invalid marks a failure the caller can fix: it reaches the shell as the invalid code, with its message.
func invalid(err error) error { return &repo.Error{Code: repo.CodeInvalid, Err: err} }

// Target is the site the library writes to.
type Target struct {
	Site *site.Site
}

// UploadInput is one file to add. Media names the target ("" is the default), Folder is a subfolder of the target's
// folder, Name is the file's own name, and Attachment marks a downloadable file rather than an image. S3 is the device's
// end of an object-storage target and is required for one; the repository needs nothing else.
type UploadInput struct {
	Media      string
	Folder     string
	Name       string
	Data       []byte
	Attachment bool
	S3         *storage.S3
}

// Ref is a file that was stored: the address a page uses, its repository path or object key, and its size.
type Ref struct {
	URL      string   `json:"url"`
	Path     string   `json:"path"`
	Key      string   `json:"key"`
	Width    int      `json:"width"`
	Height   int      `json:"height"`
	Warnings []string `json:"warnings"`
}

// chooseTarget is the media target named name; "" is the first (the default).
func chooseTarget(ms []schema.Media, name string) (schema.Media, error) {
	if len(ms) == 0 {
		return schema.Media{}, invalid(ErrNoTarget)
	}
	if name == "" {
		return ms[0], nil
	}
	for _, m := range ms {
		if m.Name == name {
			return m, nil
		}
	}
	return schema.Media{}, invalid(fmt.Errorf("%w: %q", ErrNoTarget, name))
}

// cleanFolder is a folder inside a media target: slash-separated, no dots, no backslash; "" is the target's folder.
func cleanFolder(f string) (string, error) {
	f = strings.Trim(strings.TrimSpace(f), "/")
	if f == "" {
		return "", nil
	}
	if !fs.ValidPath(f) || strings.Contains(f, `\`) {
		return "", fmt.Errorf("the folder %q must be a path inside the media folder, like 2026/travel", f)
	}
	return f, nil
}

// maxWidth is the width images of target m are shrunk to.
func maxWidth(m schema.Media) int {
	if m.MaxWidth == 0 {
		return DefaultMaxWidth
	}
	return m.MaxWidth
}

// process prepares the file for its target: an attachment as it is, an image through Process.
func process(name string, data []byte, attachment bool, m schema.Media) (Result, error) {
	if attachment {
		return Attachment(name, data)
	}
	return Process(data, Options{MaxWidth: maxWidth(m)})
}

// warnings says what the shell should show about a stored file.
func warnings(m schema.Media) []string {
	if !m.Inferred {
		return []string{}
	}
	return []string{fmt.Sprintf("no media folder is configured; the file went to %s, guessed from the site's folders", m.Input)}
}

// Upload stores a file in a media target. A repository file is committed to the publish branch, with the same base check
// every publish write has; an object is created in storage only if no object has its key (ADR 0015).
func Upload(ctx context.Context, t Target, snap content.Snapshot, in UploadInput, author repo.Signature, now time.Time) (Ref, error) {
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return Ref{}, err
	}
	m, err := chooseTarget(sc.Media, in.Media)
	if err != nil {
		return Ref{}, err
	}
	folder, err := cleanFolder(in.Folder)
	if err != nil {
		return Ref{}, invalid(err)
	}
	img, err := process(in.Name, in.Data, in.Attachment, m)
	if err != nil {
		return Ref{}, invalid(err)
	}
	if m.Storage == schema.StorageS3 {
		return uploadS3(ctx, m, folder, in.Name, img, in.S3, now)
	}
	dir := path.Join(m.Input, folder)
	file := FileName(in.Name, img.Ext, func(n string) bool { return taken(snap, path.Join(dir, n)) })
	p := path.Join(dir, file)
	if err := refuseLFS(snap, p); err != nil {
		return Ref{}, err
	}
	if _, err := t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev),
		[]repo.Change{{Path: p, Content: img.Data}}, "Add media "+p, author); err != nil {
		return Ref{}, err
	}
	return Ref{URL: pageURL(m, p), Path: p, Width: img.Width, Height: img.Height, Warnings: warnings(m)}, nil
}

// Added is a file added to an entry: where it is, and the draft that holds it, whose revision is the entry's new base.
// Draft and Rev are empty for an object in storage, which no draft holds.
type Added struct {
	Ref   Ref
	Draft string
	Rev   string
}

// AddToEntry adds a file to an entry, such as a picture in its text (ADR 0189). It is processed as Upload does; a
// repository file is committed to the entry's draft with the entry's file, which claims the entry, against the base
// the editor opened. An object-storage target is uploaded at once and no draft is written.
func AddToEntry(ctx context.Context, store content.Store, snap content.Snapshot, c schema.Collection, ref content.Ref, base string, in UploadInput, author repo.Signature, now time.Time) (Added, error) {
	return addWith(ctx, snap, in, now, func(p string, data []byte) (content.Saved, error) {
		return content.AddFile(store, snap, c, ref, base, p, data, author)
	})
}

// AddToSiteFile is AddToEntry for a single file of the site (ADR 0248).
func AddToSiteFile(ctx context.Context, store content.Store, snap content.Snapshot, f schema.File, base string, in UploadInput, author repo.Signature, now time.Time) (Added, error) {
	return addWith(ctx, snap, in, now, func(p string, data []byte) (content.Saved, error) {
		return content.AddToSiteFile(store, snap, f, base, p, data, author)
	})
}

// addWith processes a file, then uploads it to its target's bucket or commits it with put.
func addWith(ctx context.Context, snap content.Snapshot, in UploadInput, now time.Time, put func(p string, data []byte) (content.Saved, error)) (Added, error) {
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return Added{}, err
	}
	m, err := chooseTarget(sc.Media, in.Media)
	if err != nil {
		return Added{}, err
	}
	folder, err := cleanFolder(in.Folder)
	if err != nil {
		return Added{}, invalid(err)
	}
	img, err := process(in.Name, in.Data, in.Attachment, m)
	if err != nil {
		return Added{}, invalid(err)
	}
	if m.Storage == schema.StorageS3 {
		r, err := uploadS3(ctx, m, folder, in.Name, img, in.S3, now)
		return Added{Ref: r}, err
	}
	dir := path.Join(m.Input, folder)
	file := FileName(in.Name, img.Ext, func(n string) bool { return taken(snap, path.Join(dir, n)) })
	p := path.Join(dir, file)
	if err := refuseLFS(snap, p); err != nil {
		return Added{}, err
	}
	saved, err := put(p, img.Data)
	if err != nil {
		return Added{}, err
	}
	return Added{
		Ref:   Ref{URL: pageURL(m, p), Path: p, Width: img.Width, Height: img.Height, Warnings: warnings(m)},
		Draft: saved.Draft, Rev: saved.Rev,
	}, nil
}

// uploadS3 creates the object under the target's prefix. It tries the name and then numbered names, and never
// overwrites: a conditional create that finds an object there moves on to the next name.
func uploadS3(ctx context.Context, m schema.Media, folder, original string, img Result, id *storage.S3, now time.Time) (Ref, error) {
	if id == nil {
		return Ref{}, ErrNoStorage
	}
	if m.S3 == nil {
		return Ref{}, invalid(fmt.Errorf("%w: target %q has no bucket in the site's configuration", ErrNoTarget, m.Name))
	}
	obj := *id
	obj.Bucket, obj.PublicURL = m.S3.Bucket, m.S3.PublicURL
	base := FileName(original, "", func(string) bool { return false })
	for n := 1; n <= maxNames; n++ {
		name := base + img.Ext
		if n > 1 {
			name = fmt.Sprintf("%s-%d%s", base, n, img.Ext)
		}
		key := storage.Key(m.S3.Prefix, path.Join(folder, name), now)
		url, err := obj.PutIfAbsent(ctx, key, img.Data, img.MIME)
		if errors.Is(err, storage.ErrExists) {
			continue
		}
		if err != nil {
			return Ref{}, err
		}
		return Ref{URL: url, Key: key, Width: img.Width, Height: img.Height, Warnings: []string{}}, nil
	}
	return Ref{}, fmt.Errorf("media: no free name for %s in %s", original, m.Name)
}

// maxNames bounds how many numbered names an upload tries before it gives up.
const maxNames = 50

// Replace stores a new file over the one at p in the repository, on the publish branch. The new file keeps the old one's
// name, so a picture in another format is converted to the old one's (ADR 0229); an SVG or a GIF, which the app cannot
// write, is replaced only by its own kind. An object in storage is not replaced in place.
func Replace(ctx context.Context, t Target, snap content.Snapshot, p string, in UploadInput, author repo.Signature, now time.Time) (Ref, error) {
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return Ref{}, err
	}
	m, ok := repoTargetFor(sc.Media, p)
	if !ok {
		return Ref{}, invalid(ErrNotInMedia)
	}
	if _, err := fs.Stat(snap.Main, p); err != nil {
		return Ref{}, invalid(ErrNotInMedia)
	}
	img, err := process(in.Name, in.Data, in.Attachment, m)
	if err != nil {
		return Ref{}, invalid(err)
	}
	if !sameFormat(path.Ext(p), img.Ext) {
		format, ok := writable[strings.ToLower(path.Ext(p))]
		if !ok || in.Attachment {
			return Ref{}, invalid(ErrFormat)
		}
		if img, err = Apply(in.Data, Edit{Format: format, Width: max(maxWidth(m), 0)}); err != nil {
			return Ref{}, invalid(err)
		}
	}
	if err := refuseLFS(snap, p); err != nil {
		return Ref{}, err
	}
	if _, err := t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev),
		[]repo.Change{{Path: p, Content: img.Data}}, "Replace media "+p, author); err != nil {
		return Ref{}, err
	}
	return Ref{URL: pageURL(m, p), Path: p, Width: img.Width, Height: img.Height, Warnings: warnings(m)}, nil
}

// repoTargetFor is the repository media target whose folder holds p.
func repoTargetFor(ms []schema.Media, p string) (schema.Media, bool) {
	for _, m := range ms {
		if m.Storage == schema.StorageRepo && m.Input != "" && strings.HasPrefix(p, m.Input+"/") {
			return m, true
		}
	}
	return schema.Media{}, false
}

// taken reports whether a file at p exists on the publish branch or in any draft.
func taken(snap content.Snapshot, p string) bool {
	if _, err := fs.Stat(snap.Main, p); err == nil {
		return true
	}
	for _, d := range snap.Drafts {
		if _, err := fs.Stat(d.FS, p); err == nil {
			return true
		}
	}
	return false
}

// refuseLFS refuses a path that the publish branch's .gitattributes sends through Git LFS. The root file is the one
// read: a site whose media folder is tracked by a nested file is not refused here.
func refuseLFS(snap content.Snapshot, p string) error {
	// A blob-free clone lists the file but does not hold its contents until they are fetched.
	if err := snap.Ensure(".gitattributes"); err != nil {
		return err
	}
	ga, err := fs.ReadFile(snap.Main, ".gitattributes")
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if LFSTracked(ga, p) {
		return ErrLFS
	}
	return nil
}
