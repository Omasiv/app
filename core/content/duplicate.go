package content

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"time"

	"github.com/Omasiv/app/core/frontmatter"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

// Duplicate records a draft with a copy of entry p under slug, in the same collection. The copy takes the entry's
// draft if it has one. The copy drops the keys that link the original to what was made from it, so it gets its own
// document and posts. A page bundle is copied as a folder. Pending deletes and MDX are refused.
func Duplicate(store Store, snap Snapshot, c schema.Collection, p, slug string, now time.Time, author repo.Signature) (Saved, error) {
	p, err := CheckPath(c, p)
	if err != nil {
		return Saved{}, err
	}
	if mdxRefused(p) {
		return Saved{}, ErrReadOnly
	}
	src := snap.Main
	if d, has := snap.owner(p); has {
		if deletedIn(d, p) {
			return Saved{}, &ConflictError{Kind: ConflictPending, Path: p,
				Msg: p + " is deleted by draft " + d.Name + "; discard the draft first"}
		}
		src = d.FS
	} else if err := snap.Ensure(p); err != nil {
		return Saved{}, err
	}
	if _, err := fs.Stat(src, p); errors.Is(err, fs.ErrNotExist) {
		return Saved{}, notExist(p)
	} else if err != nil {
		return Saved{}, err
	}
	files, err := bundleFiles(c, snap, src, p)
	if err != nil {
		return Saved{}, err
	}

	var target string
	var targetDir string
	if isBundleEntry(c, p) {
		slugName := slugify(slug)
		if slugName == "" {
			return Saved{}, fmt.Errorf("content: the slug must be a name: %w", repo.ErrInvalid)
		}
		targetDir = path.Join(c.Path, slugName)
		target = path.Join(targetDir, path.Base(p))
		if _, err := CheckPath(c, target); err != nil {
			return Saved{}, err
		}
		if err := checkFreeFolder(snap, targetDir); err != nil {
			return Saved{}, err
		}
	} else {
		pdata, err := fs.ReadFile(src, p)
		if err != nil {
			return Saved{}, err
		}
		pdoc, err := frontmatter.Parse(pdata)
		if err != nil {
			return Saved{}, err
		}
		target, err = newPath(c, slug, now, pdoc.Fields())
		if err != nil {
			return Saved{}, err
		}
		if err := checkFree(snap, target); err != nil {
			return Saved{}, err
		}
	}
	if target == p {
		return Saved{}, fmt.Errorf("content: %s is the entry itself: %w", p, repo.ErrInvalid)
	}

	changes := make([]repo.Change, 0, len(files))
	for _, f := range files {
		data, err := fs.ReadFile(src, f)
		if err != nil {
			return Saved{}, err
		}
		dst := target
		if targetDir != "" {
			dst = path.Join(targetDir, strings.TrimPrefix(f, path.Dir(p)+"/"))
		}
		if f == p {
			if data, err = withoutLinks(snap.Main, data); err != nil {
				return Saved{}, err
			}
		}
		changes = append(changes, repo.Change{Path: dst, Content: data})
	}
	name := uniqueDraftName(draftName(c.Name, Slug(target)), snap.Drafts)
	rev, err := store.Save(name, changes, author)
	if err != nil {
		return Saved{}, err
	}
	return Saved{Draft: name, Rev: rev.String(), Changed: true, Path: target}, nil
}
