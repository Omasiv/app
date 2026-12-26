package content

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/Omasiv/app/core/frontmatter"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

// newEntryTemplate is an empty YAML front matter block: the file a new entry starts from.
const newEntryTemplate = "---\n---\n"

// New records a draft that adds an entry to collection c. Its file name comes from the collection's pattern with the
// slug and the date, and the file starts from the given fields and body. Nothing is written when the path is taken
// on the publish branch or by a draft. Only YAML front matter is written here.
func New(store Store, snap Snapshot, c schema.Collection, slug string, fields map[string]any, body string, now time.Time, author repo.Signature) (Saved, error) {
	return NewWith(store, snap, c, slug, fields, body, nil, now, author)
}

// NewWith is New with files the entry brings along, such as its pictures: they are in the same draft (ADR 0230). The
// caller has given them free paths.
func NewWith(store Store, snap Snapshot, c schema.Collection, slug string, fields map[string]any, body string, files []repo.Change, now time.Time, author repo.Signature) (Saved, error) {
	if c.Format != schema.YAMLFrontmatter {
		return Saved{}, fmt.Errorf("content: new entries are written as YAML front matter; collection %q uses %s: %w", c.Name, c.Format, repo.ErrInvalid)
	}
	p, err := newPath(c, slug, now, fields)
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
	name := uniqueDraftName(draftName(c.Name, Slug(p)), snap.Drafts)
	rev, err := store.Save(name, append([]repo.Change{{Path: p, Content: data}}, files...), author)
	if err != nil {
		return Saved{}, err
	}
	return Saved{Draft: name, Rev: rev.String(), Changed: true, Path: p}, nil
}

// Move records a draft that moves entry from to path to in the same collection, in one commit. A page bundle moves as
// a folder: to is the new index file's path, in a new folder that keeps the index file's name. base is Entry.Base as it
// was opened. Links to the entry from other entries are not rewritten.
func Move(store Store, snap Snapshot, c schema.Collection, from, to, base string, author repo.Signature) (Saved, error) {
	from, err := CheckPath(c, from)
	if err != nil {
		return Saved{}, err
	}
	to, err = CheckPath(c, to)
	if err != nil {
		return Saved{}, err
	}
	return relocate(store, snap, c, c, from, to, base, author)
}

// MoveTo records a draft that moves entry from, in collection src, into collection dst under slug, in one commit. The
// new file name comes from dst's pattern (the slug, the date, and the entry's fields), as for a new entry; a bundle
// keeps its folder shape under dst. The two collections must use the same front matter format. base is Entry.Base as
// it was opened. When dst is src the entry is renamed (ADR 0222): it keeps its folder, a leading date and its extension.
func MoveTo(store Store, snap Snapshot, src, dst schema.Collection, from, slug, base string, now time.Time, author repo.Signature) (Saved, error) {
	from, err := CheckPath(src, from)
	if err != nil {
		return Saved{}, err
	}
	if err := snap.Ensure(from); err != nil {
		return Saved{}, err
	}
	data, err := fs.ReadFile(snap.Main, from)
	if errors.Is(err, fs.ErrNotExist) {
		return Saved{}, notExist(from)
	}
	if err != nil {
		return Saved{}, err
	}
	doc, err := frontmatter.Parse(data)
	if err != nil {
		return Saved{}, err
	}
	if strings.TrimSpace(slug) == "" {
		return Saved{}, fmt.Errorf("content: the slug must be a name: %w", repo.ErrInvalid)
	}
	var to string
	switch base := path.Base(from); {
	case isBundleEntry(src, from):
		to, err = CheckPath(dst, path.Join(dst.Path, slugify(slug), base))
	case src.Name == dst.Name:
		to, err = CheckPath(dst, path.Join(path.Dir(from), datePrefix.FindString(base)+slugify(slug)+path.Ext(base)))
	default:
		to, err = newPath(dst, slug, now, doc.Fields())
	}
	if err != nil {
		return Saved{}, err
	}
	return relocate(store, snap, src, dst, from, to, base, author)
}

// relocate records the draft that moves from (a path in src) to to (a path in dst): the file, or a bundle's folder.
// Both paths have been checked as entry paths of their collections.
func relocate(store Store, snap Snapshot, src, dst schema.Collection, from, to, base string, author repo.Signature) (Saved, error) {
	if from == to {
		return Saved{}, fmt.Errorf("content: %s is already at that path: %w", from, repo.ErrInvalid)
	}
	if mdxRefused(from) || mdxRefused(to) {
		return Saved{}, ErrReadOnly
	}
	if src.Format != dst.Format {
		return Saved{}, fmt.Errorf("content: collections %q and %q use different front matter formats: %w", src.Name, dst.Name, repo.ErrInvalid)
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
	src0, err := fs.ReadFile(snap.Main, from)
	if errors.Is(err, fs.ErrNotExist) {
		return Saved{}, notExist(from)
	}
	if err != nil {
		return Saved{}, err
	}
	if err := sameAt(store, snap, base, from, src0); err != nil {
		return Saved{}, err
	}
	bundle := isBundleEntry(src, from)
	if bundle != isBundleEntry(dst, to) {
		return Saved{}, fmt.Errorf("content: a page bundle moves to a folder with its index file, and a page to a file: %w", repo.ErrInvalid)
	}
	var changes []repo.Change
	var msgPath string
	if bundle {
		if path.Base(to) != path.Base(from) {
			return Saved{}, fmt.Errorf("content: a page bundle's index file keeps its name (%s): %w", path.Base(from), repo.ErrInvalid)
		}
		files, err := bundleFiles(src, snap, snap.Main, from)
		if err != nil {
			return Saved{}, err
		}
		oldDir, newDir := path.Dir(from), path.Dir(to)
		if err := checkFreeFolder(snap, newDir); err != nil {
			return Saved{}, err
		}
		for _, f := range files {
			if d, has := snap.owner(f); has {
				return Saved{}, &ConflictError{Kind: ConflictHasDraft, Path: f,
					Msg: f + " has a draft (" + d.Name + "); publish or discard it first"}
			}
			data, err := fs.ReadFile(snap.Main, f)
			if err != nil {
				return Saved{}, err
			}
			changes = append(changes,
				repo.Change{Path: path.Join(newDir, strings.TrimPrefix(f, oldDir+"/")), Content: data},
				repo.Change{Path: f, Delete: true})
		}
		msgPath = newDir
	} else {
		if err := checkFree(snap, to); err != nil {
			return Saved{}, err
		}
		changes = []repo.Change{{Path: to, Content: src0}, {Path: from, Delete: true}}
		msgPath = to
	}
	name := uniqueDraftName(draftName(dst.Name, Slug(msgPath)), snap.Drafts)
	rev, err := store.Save(name, changes, author)
	if err != nil {
		return Saved{}, err
	}
	return Saved{Draft: name, Rev: rev.String(), Changed: true, Path: to}, nil
}

// newPath is the path a new entry gets: the collection's folder and filename pattern. Tokens are the slug (slugified),
// the date and time from now, and {fields.name} or {name} for an entry field's value. The result is checked as an
// entry path.
func newPath(c schema.Collection, slug string, now time.Time, fields map[string]any) (string, error) {
	slug = slugify(slug)
	if slug == "" {
		return "", fmt.Errorf("content: the slug must be a name: %w", repo.ErrInvalid)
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
		"{hour}", now.Format("15"),
		"{minute}", now.Format("04"),
		"{second}", now.Format("05"),
	).Replace(pattern)
	var missing []string
	name = fieldToken.ReplaceAllStringFunc(name, func(tok string) string {
		key := strings.TrimPrefix(tok[1:len(tok)-1], "fields.")
		v, ok := fields[key]
		if !ok || v == nil || fmt.Sprint(v) == "" {
			missing = append(missing, key)
			return tok
		}
		return slugify(fmt.Sprint(v))
	})
	if len(missing) > 0 {
		return "", fmt.Errorf("content: the file name is made from %s; fill in %s first: %w",
			strings.Join(missing, ", "), strings.Join(missing, ", "), repo.ErrInvalid)
	}
	if strings.ContainsAny(name, "/\\") {
		return "", fmt.Errorf("content: the filename pattern %q makes a path, not a name: %w", pattern, repo.ErrInvalid)
	}
	return CheckPath(c, collectionDir(c)+name)
}

// fieldToken is a filename token that names a field: {name} or {fields.name}.
var fieldToken = regexp.MustCompile(`\{(?:fields\.)?[A-Za-z0-9_-]+\}`)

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
