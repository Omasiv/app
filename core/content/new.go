package content

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"

	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

// newEntryTemplate is an empty YAML front matter block: the file a new entry starts from.
const newEntryTemplate = "---\n---\n"

// New records a draft that adds an entry to collection c. Its file name comes from the collection's pattern with the
// slug and the date, and the file starts from the given fields and body. Nothing is written when the path is taken
// on the publish branch or by a draft. Only YAML front matter is written here.
func New(store Store, snap Snapshot, c schema.Collection, slug string, fields map[string]any, body string, now time.Time, author repo.Signature) (Saved, error) {
	if c.Format != schema.YAMLFrontmatter {
		return Saved{}, fmt.Errorf("content: new entries are written as YAML front matter; collection %q uses %s: %w", c.Name, c.Format, repo.ErrInvalid)
	}
	p, err := newPath(c, slug, now)
	if err != nil {
		return Saved{}, err
	}
	if err := checkFree(snap, p); err != nil {
		return Saved{}, err
	}
	data, err := applyEdit([]byte(newEntryTemplate), c, Edit{Fields: fields, Body: &body})
	if err != nil {
		return Saved{}, err
	}
	name := uniqueDraftName(draftName(c.Name, slug), snap.Drafts)
	rev, err := store.Save(name, []repo.Change{{Path: p, Content: data}}, author)
	if err != nil {
		return Saved{}, err
	}
	return Saved{Draft: name, Rev: rev.String(), Changed: true}, nil
}

// Move records a draft that moves entry from to path to: the file is written at to and removed from from. A page
// bundle (a folder of files) is not moved yet, and is refused. base is Entry.Base as it was opened. Links to the
// entry from other entries are not rewritten.
func Move(store Store, snap Snapshot, c schema.Collection, from, to, base string, author repo.Signature) (Saved, error) {
	from, err := CheckPath(c, from)
	if err != nil {
		return Saved{}, err
	}
	to, err = CheckPath(c, to)
	if err != nil {
		return Saved{}, err
	}
	if from == to {
		return Saved{}, fmt.Errorf("content: %s is already at that path: %w", from, repo.ErrInvalid)
	}
	if mdxRefused(from) || mdxRefused(to) {
		return Saved{}, ErrReadOnly
	}
	if d, has := snap.owner(from); has {
		return Saved{}, &ConflictError{Kind: ConflictHasDraft, Path: from,
			Msg: from + " has a draft (" + d.Name + "); publish or discard it first"}
	}
	if base == "" {
		return Saved{}, fmt.Errorf("content: the entry's base revision is required; open the entry first: %w", repo.ErrInvalid)
	}
	if err := snap.Ensure(from); err != nil {
		return Saved{}, err
	}
	src, err := fs.ReadFile(snap.Main, from)
	if errors.Is(err, fs.ErrNotExist) {
		return Saved{}, fmt.Errorf("content: entry %s: %w", from, repo.ErrNotFound)
	}
	if err != nil {
		return Saved{}, err
	}
	if err := sameAt(store, snap, base, from, src); err != nil {
		return Saved{}, err
	}
	files, err := entryFiles(c, snap.Main, from)
	if err != nil {
		return Saved{}, err
	}
	if len(files) != 1 {
		return Saved{}, fmt.Errorf("content: %s is a page bundle; moving bundles is not supported yet: %w", from, repo.ErrInvalid)
	}
	if err := checkFree(snap, to); err != nil {
		return Saved{}, err
	}
	name := uniqueDraftName(draftName(c.Name, Slug(to)), snap.Drafts)
	rev, err := store.Save(name, []repo.Change{
		{Path: to, Content: src},
		{Path: from, Delete: true},
	}, author)
	if err != nil {
		return Saved{}, err
	}
	return Saved{Draft: name, Rev: rev.String(), Changed: true}, nil
}

// newPath is the path a new entry gets: the collection's folder and filename pattern (tokens {slug}, {year},
// {month}, {day}), checked as an entry path.
func newPath(c schema.Collection, slug string, now time.Time) (string, error) {
	if slug == "" || strings.ContainsAny(slug, "/\\") {
		return "", fmt.Errorf("content: the slug must be a name without slashes: %w", repo.ErrInvalid)
	}
	pattern := c.Filename
	if pattern == "" {
		pattern = "{slug}.md"
	}
	name := strings.NewReplacer(
		"{slug}", slug,
		"{year}", now.Format("2006"),
		"{month}", now.Format("01"),
		"{day}", now.Format("02"),
	).Replace(pattern)
	if strings.ContainsAny(name, "/\\") {
		return "", fmt.Errorf("content: the filename pattern %q makes a path, not a name: %w", pattern, repo.ErrInvalid)
	}
	return CheckPath(c, collectionDir(c)+name)
}

// checkFree refuses a path that the publish branch or a draft already holds.
func checkFree(snap Snapshot, p string) error {
	if d, has := snap.owner(p); has {
		return &ConflictError{Kind: ConflictHasDraft, Path: p,
			Msg: p + " has a draft (" + d.Name + "); publish or discard it first"}
	}
	if err := snap.Ensure(p); err != nil {
		return err
	}
	if _, err := fs.Stat(snap.Main, p); err == nil {
		return &ConflictError{Kind: ConflictPath, Path: p, Msg: p + " already exists"}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
