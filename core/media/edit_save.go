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
	"github.com/Omasiv/app/core/storage"
	"github.com/go-git/go-git/v5/plumbing"
)

// EditSource names the image an edit starts from: a repository file (Path), or an object in a storage target (Target and
// Key, with the device's storage). The original is kept in both cases.
type EditSource struct {
	Path   string
	Target string
	Key    string
	S3     *storage.S3
}

// EditPreview applies e to the repository image at p and returns the result. Nothing is saved.
func EditPreview(snap content.Snapshot, p string, e Edit) (Result, error) {
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return Result{}, err
	}
	if _, ok := repoTargetFor(sc.Media, p); !ok {
		return Result{}, invalid(ErrNotInMedia)
	}
	if err := snap.Ensure(p); err != nil {
		return Result{}, err
	}
	data, err := fs.ReadFile(snap.Main, p)
	if err != nil {
		return Result{}, invalid(ErrNotInMedia)
	}
	res, err := Apply(data, e)
	if err != nil {
		return Result{}, invalid(err)
	}
	return res, nil
}

// SaveEdit applies e to the image and saves the result as a new file beside the original, which is kept. The new file
// takes the original's name with the new extension; with the same extension it takes "-edited" added, and a number while
// the name is taken. A repository result is a publish-branch commit; an object result is a conditional create.
func SaveEdit(ctx context.Context, t Target, snap content.Snapshot, src EditSource, e Edit, author repo.Signature, now time.Time) (Ref, error) {
	if src.Key != "" {
		return saveEditObject(ctx, snap, src, e, now)
	}
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return Ref{}, err
	}
	m, ok := repoTargetFor(sc.Media, src.Path)
	if !ok {
		return Ref{}, invalid(ErrNotInMedia)
	}
	return saveCopy(ctx, t, snap, m, src.Path, e, "Edit media", author)
}

// saveCopy commits an edit of the image at p, a file of the target m, as a new file beside it.
func saveCopy(ctx context.Context, t Target, snap content.Snapshot, m schema.Media, p string, e Edit, verb string, author repo.Signature) (Ref, error) {
	res, err := EditPreview(snap, p, e)
	if err != nil {
		return Ref{}, err
	}
	dir := path.Dir(p)
	file := editedName(path.Base(p), res.Ext, func(n string) bool { return taken(snap, path.Join(dir, n)) })
	np := path.Join(dir, file)
	if err := refuseLFS(snap, np); err != nil {
		return Ref{}, err
	}
	if _, err := t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev),
		[]repo.Change{{Path: np, Content: res.Data}}, verb+" "+p+" as "+np, author); err != nil {
		return Ref{}, err
	}
	return Ref{URL: pageURL(m, np), Path: np, Width: res.Width, Height: res.Height, Warnings: warnings(m)}, nil
}

// ReplaceWithEdit applies e to the repository image at p and commits the result in its place, so every reference to it shows
// the edit (ADR 0235). The edit must keep the image's format, because the file keeps its name; ErrFormat otherwise.
func ReplaceWithEdit(ctx context.Context, t Target, snap content.Snapshot, p string, e Edit, author repo.Signature) (Ref, error) {
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return Ref{}, err
	}
	m, ok := repoTargetFor(sc.Media, p)
	if !ok {
		return Ref{}, invalid(ErrNotInMedia)
	}
	if format := writable[strings.ToLower(path.Ext(p))]; format == "" || format != e.Format {
		return Ref{}, invalid(ErrFormat)
	}
	res, err := EditPreview(snap, p, e)
	if err != nil {
		return Ref{}, err
	}
	if err := refuseLFS(snap, p); err != nil {
		return Ref{}, err
	}
	if _, err := t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev),
		[]repo.Change{{Path: p, Content: res.Data}}, "Edit media "+p, author); err != nil {
		return Ref{}, err
	}
	return Ref{URL: pageURL(m, p), Path: p, Width: res.Width, Height: res.Height, Warnings: warnings(m)}, nil
}

// editedName names the saved edit of a file called original, in format ext.
func editedName(original, ext string, exists func(string) bool) string {
	if strings.EqualFold(path.Ext(original), ext) {
		original = strings.TrimSuffix(original, path.Ext(original)) + "-edited" + path.Ext(original)
	}
	return FileName(original, ext, exists)
}

// saveEditObject saves an edit of an object as a new object beside it, never over one.
func saveEditObject(ctx context.Context, snap content.Snapshot, src EditSource, e Edit, now time.Time) (Ref, error) {
	if src.S3 == nil {
		return Ref{}, ErrNoStorage
	}
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return Ref{}, err
	}
	var m schema.Media
	for _, c := range sc.Media {
		if c.Name == src.Target && c.Storage == schema.StorageS3 && c.S3 != nil {
			m = c
		}
	}
	if m.S3 == nil {
		return Ref{}, invalid(fmt.Errorf("%w: %q is not an object-storage target", ErrNoTarget, src.Target))
	}
	if !fs.ValidPath(src.Key) || strings.Contains(src.Key, `\`) {
		return Ref{}, invalid(ErrNotInMedia)
	}
	obj := *src.S3
	obj.Bucket, obj.PublicURL = m.S3.Bucket, m.S3.PublicURL
	data, _, err := obj.Read(ctx, src.Key, MaxInput)
	if err != nil {
		return Ref{}, err
	}
	res, err := Apply(data, e)
	if err != nil {
		return Ref{}, invalid(err)
	}
	dir := path.Dir(src.Key)
	base := editedName(path.Base(src.Key), res.Ext, func(string) bool { return false })
	for n := 1; n <= maxNames; n++ {
		name := base
		if n > 1 {
			name = fmt.Sprintf("%s-%d%s", strings.TrimSuffix(base, res.Ext), n, res.Ext)
		}
		key := path.Join(dir, name)
		url, err := obj.PutIfAbsent(ctx, key, res.Data, res.MIME)
		if errors.Is(err, storage.ErrExists) {
			continue
		}
		if err != nil {
			return Ref{}, err
		}
		return Ref{URL: url, Key: key, Width: res.Width, Height: res.Height, Warnings: []string{}}, nil
	}
	return Ref{}, fmt.Errorf("media: no free name for the edit of %s", src.Key)
}
