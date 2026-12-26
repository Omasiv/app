package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/media"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/storage"
	"github.com/Omasiv/app/core/wire"
)

// Media upload and replacement (ADR 0055). Bytes do not cross the bridge: the shell copies the chosen file into its upload
// folder and names the file's path, and the bridge reads it only from inside that folder (ADR 0080 in pressroom).

// newS3HTTP is the HTTP client for object storage. Nil uses the storage package's default. Tests set it.
var newS3HTTP = func() *http.Client { return nil }

// errUploadFolder is the refusal for a file outside the shell's upload folder.
var errUploadFolder = errors.New("the file must be in the upload folder")

// readUploadFile reads the file at p when it is inside root, the shell's upload folder. Symbolic links are followed
// first, so a link out of the folder is refused too.
func readUploadFile(root, p string) ([]byte, string, error) {
	if root == "" || p == "" {
		return nil, "", &repo.Error{Code: repo.CodeInvalid, Err: errUploadFolder}
	}
	rootReal, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, "", &repo.Error{Code: repo.CodeInvalid, Err: errUploadFolder}
	}
	real, err := filepath.EvalSymlinks(p)
	if err != nil {
		return nil, "", &repo.Error{Code: repo.CodeInvalid, Err: errUploadFolder}
	}
	rel, err := filepath.Rel(rootReal, real)
	if err != nil || filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil, "", &repo.Error{Code: repo.CodeInvalid, Err: errUploadFolder}
	}
	info, err := os.Stat(real)
	if err != nil {
		return nil, "", &repo.Error{Code: repo.CodeInvalid, Err: err}
	}
	if !info.Mode().IsRegular() {
		return nil, "", &repo.Error{Code: repo.CodeInvalid, Err: errors.New("the upload is not a file")}
	}
	if info.Size() > media.MaxInput {
		return nil, "", &repo.Error{Code: repo.CodeInvalid, Err: media.ErrTooLarge}
	}
	data, err := os.ReadFile(real)
	if err != nil {
		return nil, "", &repo.Error{Code: repo.CodeInvalid, Err: err}
	}
	return data, filepath.Base(p), nil
}

// MediaUploadFile stores the file at filePath (inside uploadRoot) in a media target. mediaTarget "" is the default
// target; folder is a subfolder of it; attachment marks a downloadable file rather than an image. identitiesJSON is a
// JSON array of wire.MediaS3Identity, for an object-storage target. Value is a wire.MediaRef.
func MediaUploadFile(dir, branch, prefix, username, token, identitiesJSON, uploadRoot, filePath, mediaTarget, folder string, attachment bool, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	data, base, err := readUploadFile(uploadRoot, filePath)
	if err != nil {
		return failureReply(err)
	}
	s3, err := s3IdentityFor(st.snap, identitiesJSON, mediaTarget)
	if err != nil {
		return failureReply(err)
	}
	ref, err := media.Upload(context.Background(), media.Target{Site: st.s}, st.snap, media.UploadInput{
		Media: mediaTarget, Folder: folder, Name: base, Data: data, Attachment: attachment, S3: s3,
	}, signature(name, email), time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(mediaRefWire(ref))}
}

// MediaAddToEntry adds the file at filePath (inside uploadRoot) to an entry, or to the single file named siteFile when that
// is not "" (ADR 0248), such as a picture in its text: committed
// to the entry's draft with the entry, against base, the entry's Base as the editor opened it (ADR 0189). It goes in mediaFolder inside the target, "" for the target's own folder. Value is a
// wire.MediaAdded; its Rev is the entry's new base.
func MediaAddToEntry(dir, branch, prefix, username, token, identitiesJSON, uploadRoot, filePath, mediaTarget, mediaFolder, collection, path, siteFile, base string, attachment bool, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	data, fileName, err := readUploadFile(uploadRoot, filePath)
	if err != nil {
		return failureReply(err)
	}
	s3, err := s3IdentityFor(st.snap, identitiesJSON, mediaTarget)
	if err != nil {
		return failureReply(err)
	}
	in := media.UploadInput{Media: mediaTarget, Folder: mediaFolder, Name: fileName, Data: data, Attachment: attachment, S3: s3}
	var added media.Added
	if siteFile != "" {
		f, ferr := st.siteFile(siteFile)
		if ferr != nil {
			return failureReply(ferr)
		}
		added, err = media.AddToSiteFile(context.Background(), st.s, st.snap, f, base, in, signature(name, email), time.Now())
	} else {
		c, cerr := content.CollectionNamed(st.sch.Collections, collection)
		if cerr != nil {
			return failureReply(cerr)
		}
		added, err = media.AddToEntry(context.Background(), st.s, st.snap, c, content.Ref{Collection: collection, Path: path}, base,
			in, signature(name, email), time.Now())
	}
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.MediaAdded{Ref: mediaRefWire(added.Ref), Draft: added.Draft, Rev: added.Rev})}
}

// MediaReplaceFile stores the file at filePath (inside uploadRoot) over the repository file at target. The new file keeps
// the old one's name, and is converted to its format when it has another. Value is a wire.MediaRef.
func MediaReplaceFile(dir, branch, prefix, username, token, uploadRoot, filePath, target, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	data, base, err := readUploadFile(uploadRoot, filePath)
	if err != nil {
		return failureReply(err)
	}
	ref, err := media.Replace(context.Background(), media.Target{Site: st.s}, st.snap, target,
		media.UploadInput{Name: base, Data: data}, signature(name, email), time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(mediaRefWire(ref))}
}

// s3IdentityFor is the device's storage for the target a file goes to, built with the site's bucket and address by the
// media package. It is nil for a repository target. A target in object storage with no identity is noStorage.
func s3IdentityFor(snap content.Snapshot, identitiesJSON, mediaTarget string) (*storage.S3, error) {
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return nil, err
	}
	name := mediaTarget
	if name == "" && len(sc.Media) > 0 {
		name = sc.Media[0].Name
	}
	var m *schema.Media
	for i := range sc.Media {
		if sc.Media[i].Name == name {
			m = &sc.Media[i]
		}
	}
	if m == nil || m.Storage != schema.StorageS3 {
		return nil, nil
	}
	var rows []wire.MediaS3Identity
	if identitiesJSON != "" {
		if err := json.Unmarshal([]byte(identitiesJSON), &rows); err != nil {
			return nil, &repo.Error{Code: repo.CodeInvalid, Err: err}
		}
	}
	for _, r := range rows {
		if r.Target == name {
			return &storage.S3{Endpoint: r.Endpoint, Region: r.Region, AccessKey: r.AccessKey, Secret: r.Secret, Client: newS3HTTP()}, nil
		}
	}
	return nil, media.ErrNoStorage
}

// mediaRefWire is the wire shape of a stored file.
func mediaRefWire(r media.Ref) wire.MediaRef {
	out := wire.MediaRef{URL: r.URL, Path: r.Path, Key: r.Key, Width: r.Width, Height: r.Height, Warnings: []string{}}
	out.Warnings = append(out.Warnings, r.Warnings...)
	return out
}

// MediaConvert writes a copy of the repository image at target in another format (".jpg", ".png", ".webp" or ".avif") on the publish
// branch, and drafts each entry that refers to the image so it refers to the copy. The original is kept. Value is a
// wire.MediaConvertResult.
func MediaConvert(dir, branch, prefix, username, token, target, toExt, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	res, err := media.Convert(context.Background(), media.Target{Site: st.s}, st.snap, target, toExt, signature(name, email), time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(convertResultWire(res))}
}

// convertResultWire is the wire shape of a new file and the entries that now use it.
func convertResultWire(res media.ConvertResult) wire.MediaConvertResult {
	out := wire.MediaConvertResult{Ref: mediaRefWire(res.Ref), Entries: []wire.MediaUsage{}, Skipped: []wire.MediaUsage{}}
	for _, u := range res.Entries {
		out.Entries = append(out.Entries, wire.MediaUsage{Collection: u.Collection, Path: u.Path, Draft: u.Draft})
	}
	for _, u := range res.Skipped {
		out.Skipped = append(out.Skipped, wire.MediaUsage{Collection: u.Collection, Path: u.Path, Draft: u.Draft})
	}
	return out
}
