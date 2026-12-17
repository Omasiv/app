package bridge

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"sort"

	"github.com/Omasiv/app/core/media"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

// MediaExport returns a library file's whole bytes, base64, so the phone can save a copy. A repository file is named by
// path; an object by target and key, with the device's storage for the target in identitiesJSON.
func MediaExport(dir, branch, prefix, username, token, identitiesJSON, path, target, key string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	src := media.EditSource{Path: path, Target: target, Key: key}
	if key != "" {
		src.S3, err = s3IdentityFor(st.snap, identitiesJSON, target)
		if err != nil {
			return failureReply(err)
		}
	}
	ex, err := media.Export(context.Background(), st.snap, src)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.MediaExport{Name: ex.Name, MIME: ex.MIME, DataBase64: base64.StdEncoding.EncodeToString(ex.Data)})}
}

// MediaDelete removes library files: the repository paths in pathsJSON (one publish-branch commit) and the object keys in
// keysJSON from target (JSON arrays of strings). A file that entries use is refused with code "inUse" and a
// MediaInUseDetail, unless force is set. Nothing is removed by a refused call.
func MediaDelete(dir, branch, prefix, username, token, identitiesJSON, pathsJSON, target, keysJSON string, force bool, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	var paths, keys []string
	if pathsJSON != "" {
		if err := json.Unmarshal([]byte(pathsJSON), &paths); err != nil {
			return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
		}
	}
	if keysJSON != "" {
		if err := json.Unmarshal([]byte(keysJSON), &keys); err != nil {
			return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
		}
	}
	author := signature(name, email)
	if len(paths) > 0 {
		if err := media.DeleteRepo(context.Background(), media.Target{Site: st.s}, st.snap, paths, force, author); err != nil {
			return inUseReply(err)
		}
	}
	if len(keys) > 0 {
		id, err := s3IdentityFor(st.snap, identitiesJSON, target)
		if err != nil {
			return failureReply(err)
		}
		if err := media.DeleteObjects(context.Background(), st.snap, target, keys, id, force); err != nil {
			return inUseReply(err)
		}
	}
	return &Reply{}
}

// inUseReply is a refusal of a delete with the files in use and their entries as its detail.
func inUseReply(err error) *Reply {
	var u *media.InUse
	if !errors.As(err, &u) {
		return failureReply(err)
	}
	d := wire.MediaInUseDetail{Files: []wire.MediaInUseFile{}}
	paths := make([]string, 0, len(u.Files))
	for p := range u.Files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		f := wire.MediaInUseFile{Path: p, Uses: []wire.MediaUsage{}}
		for _, us := range u.Files[p] {
			f.Uses = append(f.Uses, wire.MediaUsage{Collection: us.Collection, Path: us.Path, Draft: us.Draft})
		}
		d.Files = append(d.Files, f)
	}
	r := failureReply(err)
	r.DetailJSON = encode(d)
	return r
}
