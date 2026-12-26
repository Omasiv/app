package content

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/Omasiv/app/core/frontmatter"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

// isBundleEntry reports whether p is the index file of a page bundle: an index file one folder down in the
// collection. Only the path decides, so a bundle with just its index file is a bundle too.
func isBundleEntry(c schema.Collection, p string) bool {
	col := strings.TrimSuffix(collectionDir(c), "/")
	if col == "" {
		col = "."
	}
	d := path.Dir(p)
	return strings.HasPrefix(path.Base(p), "index.") && d != col && path.Dir(d) == col
}

// checkFreeFolder refuses a folder that the publish branch or a draft already holds anything in.
func checkFreeFolder(snap Snapshot, dir string) error {
	if _, err := fs.Stat(snap.Main, dir); err == nil {
		return &ConflictError{Kind: ConflictPath, Path: dir, Msg: dir + " already exists"}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	for _, d := range snap.Drafts {
		for _, t := range d.Touched {
			if strings.HasPrefix(t, dir+"/") {
				return &ConflictError{Kind: ConflictHasDraft, Path: t,
					Msg: t + " has a draft (" + d.Name + "); publish or discard it first"}
			}
		}
	}
	return nil
}

// ensureFiles makes sure the publish branch's copies of paths are on this device before they are read.
func ensureFiles(snap Snapshot, paths ...string) error {
	return snap.Ensure(paths...)
}

// withoutLinks drops the keys that link an entry to what was made from it (its atproto document and its posts) from
// a copied entry, changing no other line. The copy is a new entry: it gets its own document and its own posts. A
// file with no such keys is returned as it is.
func withoutLinks(main fs.FS, b []byte) ([]byte, error) {
	sc, err := schema.Load(main)
	if err != nil {
		return nil, err
	}
	keys := sc.CrossKeys()
	if len(keys) == 0 {
		return b, nil
	}
	doc, err := frontmatter.Parse(b)
	if err != nil {
		return nil, err
	}
	changed := false
	for k := range keys {
		if _, ok := doc.Fields()[k]; !ok {
			continue
		}
		if err := doc.Delete(k); err != nil {
			return nil, fmt.Errorf("content: copy without its links: %w", ErrReadOnly)
		}
		changed = true
	}
	if !changed {
		return b, nil
	}
	return doc.Bytes(), nil
}

// withLinksOf gives old, an earlier version of an entry, the links that cur, the entry now, has to what was made from it
// (withoutLinks' keys, and the skips): one made since is kept, and one taken off since stays off. A file whose links are
// the same is returned as it is.
func withLinksOf(main fs.FS, old, cur []byte) ([]byte, error) {
	sc, err := schema.Load(main)
	if err != nil {
		return nil, err
	}
	was, err := frontmatter.Parse(old)
	if err != nil {
		return nil, err
	}
	now, err := frontmatter.Parse(cur)
	if err != nil {
		return nil, err
	}
	keys := []string{schema.CrosspostKey}
	for _, k := range sc.CrossKeys() {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	changed := false
	for _, k := range keys {
		had, inOld := was.Fields()[k]
		has, inCur := now.Fields()[k]
		switch {
		case inOld == inCur && (!inCur || sameOverJSON(had, has)):
			continue
		case inCur:
			err = was.Set(k, has)
		default:
			err = was.Delete(k)
		}
		if err != nil {
			return nil, fmt.Errorf("content: restore with its links: %w", ErrReadOnly)
		}
		changed = true
	}
	if !changed {
		return old, nil
	}
	return was.Bytes(), nil
}

// bundleFiles lists the files of entry p and reads each one from src: the whole folder of a bundle, or just p. The
// publish branch's files are fetched first when src is the publish branch.
func bundleFiles(c schema.Collection, snap Snapshot, src fs.FS, p string) ([]string, error) {
	files, err := entryFiles(c, src, p)
	if err != nil {
		return nil, err
	}
	if err := ensureFiles(snap, files...); err != nil {
		return nil, err
	}
	return files, nil
}

// notExist is the error for an entry that is not there.
func notExist(p string) error {
	return fmt.Errorf("content: entry %s: %w", p, repo.ErrNotFound)
}
