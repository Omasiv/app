package media

import (
	"context"
	"fmt"
	"io/fs"
	"mime"
	"path"
	"strings"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/schema"
)

// Exported is a file's whole bytes, with the name and type it has in the library.
type Exported struct {
	Name string
	MIME string
	Data []byte
}

// Export returns the whole bytes of one library file: a repository file from the publish branch, or an object through its
// target's storage. Both are bounded by MaxInput, the limit an upload has, so anything that can be uploaded can be saved back.
func Export(ctx context.Context, snap content.Snapshot, src EditSource) (Exported, error) {
	if src.Key != "" {
		return exportObject(ctx, snap, src)
	}
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return Exported{}, err
	}
	if _, ok := repoTargetFor(sc.Media, src.Path); !ok {
		return Exported{}, invalid(ErrNotInMedia)
	}
	if err := snap.Ensure(src.Path); err != nil {
		return Exported{}, err
	}
	info, err := fs.Stat(snap.Main, src.Path)
	if err != nil {
		return Exported{}, invalid(ErrNotInMedia)
	}
	if err := sizeOK(info); err != nil {
		return Exported{}, err
	}
	data, err := fs.ReadFile(snap.Main, src.Path)
	if err != nil {
		return Exported{}, err
	}
	return Exported{Name: path.Base(src.Path), MIME: mimeOf(src.Path, data), Data: data}, nil
}

// exportObject reads an object of an object-storage target through the device's storage.
func exportObject(ctx context.Context, snap content.Snapshot, src EditSource) (Exported, error) {
	if src.S3 == nil {
		return Exported{}, ErrNoStorage
	}
	m, err := s3TargetNamed(snap, src.Target)
	if err != nil {
		return Exported{}, err
	}
	if !fs.ValidPath(src.Key) || strings.Contains(src.Key, `\`) || !strings.HasPrefix(src.Key, listPrefix(m.S3.Prefix)) {
		return Exported{}, invalid(fmt.Errorf("%q is outside the folder media %q uses", src.Key, m.Name))
	}
	obj := *src.S3
	obj.Bucket, obj.PublicURL = m.S3.Bucket, m.S3.PublicURL
	data, _, err := obj.Read(ctx, src.Key, MaxInput)
	if err != nil {
		return Exported{}, err
	}
	return Exported{Name: path.Base(src.Key), MIME: mimeOf(src.Key, data), Data: data}, nil
}

// s3TargetNamed is the object-storage target named name, with its bucket.
func s3TargetNamed(snap content.Snapshot, name string) (schema.Media, error) {
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return schema.Media{}, err
	}
	for _, m := range sc.Media {
		if m.Name == name && m.Storage == schema.StorageS3 && m.S3 != nil {
			return m, nil
		}
	}
	return schema.Media{}, invalid(fmt.Errorf("%w: %q is not an object-storage target", ErrNoTarget, name))
}

// mimeOf is the type a file is served as: its extension's, else what its bytes say, else a generic type.
func mimeOf(name string, data []byte) string {
	if t := mime.TypeByExtension(strings.ToLower(path.Ext(name))); t != "" {
		return t
	}
	if m := MIMEOf(data); m != "" {
		return m
	}
	return "application/octet-stream"
}

// sizeOK refuses a file over the limit before it is read.
func sizeOK(info fs.FileInfo) error {
	if info.Size() > MaxInput {
		return invalid(ErrTooLarge)
	}
	return nil
}
