package media

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/storage"
	"github.com/go-git/go-git/v5/plumbing"
)

// ErrInUse: a file is used by entries. The caller shows the uses and deletes again with Force, or removes the uses first.
var ErrInUse = errors.New("media: the file is used by entries")

// ErrUsageUnknown: an entry could not be read, so what uses the file is not known. Deleting then needs Force.
var ErrUsageUnknown = errors.New("media: an entry could not be read, so the uses of this file are not known")

// InUse is the refusal of a delete: each file that is used, with the entries that use it. It is ErrInUse.
type InUse struct {
	Files map[string][]Usage
}

func (e *InUse) Error() string {
	names := make([]string, 0, len(e.Files))
	for f := range e.Files {
		names = append(names, f)
	}
	sort.Strings(names)
	return fmt.Sprintf("media: %s is used by %d entries; delete again with force to delete it anyway", strings.Join(names, ", "), len(e.Files))
}

// Is makes an InUse match ErrInUse.
func (e *InUse) Is(target error) bool { return target == ErrInUse }

// usesOf is the entries that use each of ids, as the site shows now (drafts applied). It is ErrUsageUnknown when an entry
// could not be read: the uses then may be short.
func usesOf(ctx context.Context, snap content.Snapshot, ids []string) (map[string][]Usage, error) {
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return nil, err
	}
	assets := map[string]*Asset{}
	for _, id := range ids {
		assets[id] = &Asset{ID: id}
	}
	incomplete, err := scanUsage(ctx, snap, sc, assets)
	if err != nil {
		return nil, err
	}
	if incomplete {
		return nil, invalid(ErrUsageUnknown)
	}
	out := map[string][]Usage{}
	for id, a := range assets {
		if len(a.Usage) > 0 {
			out[id] = a.Usage
		}
	}
	return out, nil
}

// DeleteRepo removes repository files from the publish branch in one commit. Each file must be in a media folder and exist
// there. A file that entries use is refused as *InUse unless force is set; nothing is removed then.
func DeleteRepo(ctx context.Context, t Target, snap content.Snapshot, paths []string, force bool, author repo.Signature) error {
	if len(paths) == 0 {
		return nil
	}
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return err
	}
	ids := make([]string, 0, len(paths))
	for _, p := range paths {
		if _, ok := repoTargetFor(sc.Media, p); !ok {
			return invalid(ErrNotInMedia)
		}
		if _, err := fs.Stat(snap.Main, p); err != nil {
			return invalid(fmt.Errorf("%s is not on the publish branch", p))
		}
		ids = append(ids, repoID(p))
	}
	if !force {
		if err := refuseInUse(ctx, snap, ids); err != nil {
			return err
		}
	}
	changes := make([]repo.Change, 0, len(paths))
	for _, p := range paths {
		changes = append(changes, repo.Change{Path: p, Delete: true})
	}
	msg := "Remove image " + paths[0]
	if len(paths) > 1 {
		msg = fmt.Sprintf("Remove %d images", len(paths))
	}
	_, err = t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev), changes, msg, author)
	return err
}

// DeleteObjects removes objects from an object-storage target. Each key must be under the target's folder, with no "..".
// An object that entries use is refused as *InUse unless force is set.
func DeleteObjects(ctx context.Context, snap content.Snapshot, target string, keys []string, id *storage.S3, force bool) error {
	if len(keys) == 0 {
		return nil
	}
	m, err := s3TargetNamed(snap, target)
	if err != nil {
		return err
	}
	prefix := listPrefix(m.S3.Prefix)
	ids := make([]string, 0, len(keys))
	for _, k := range keys {
		if strings.Contains(k, "..") || !fs.ValidPath(k) || !strings.HasPrefix(k, prefix) {
			return invalid(fmt.Errorf("%q is outside the folder media %q uses", k, m.Name))
		}
		ids = append(ids, s3ID(m.Name, k))
	}
	if id == nil {
		return ErrNoStorage
	}
	if !force {
		if err := refuseInUse(ctx, snap, ids); err != nil {
			return err
		}
	}
	obj := *id
	obj.Bucket, obj.PublicURL = m.S3.Bucket, m.S3.PublicURL
	for _, k := range keys {
		if err := obj.Delete(ctx, k); err != nil {
			return err
		}
	}
	return nil
}

// refuseInUse returns an *InUse for the ids that entries use, or ErrUsageUnknown when the uses cannot be read.
func refuseInUse(ctx context.Context, snap content.Snapshot, ids []string) error {
	uses, err := usesOf(ctx, snap, ids)
	if err != nil {
		return err
	}
	if len(uses) == 0 {
		return nil
	}
	files := map[string][]Usage{}
	for id, us := range uses {
		files[displayOf(id)] = us
	}
	return &InUse{Files: files}
}

// displayOf is the path or key an ID names.
func displayOf(id string) string {
	if strings.HasPrefix(id, "repo:") {
		return strings.TrimPrefix(id, "repo:")
	}
	// s3:<target>:<key>; the key may itself contain colons, so the target is the part before the first.
	rest := strings.TrimPrefix(id, "s3:")
	if i := strings.Index(rest, ":"); i >= 0 {
		return rest[i+1:]
	}
	return rest
}
