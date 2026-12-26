package content

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
)

// Review is what publishing a draft would do, for the person to look at first (ADR 0225).
type Review struct {
	Draft site.View
	// Entries are the draft's entries, Files its other files.
	Entries []EntryChange
	Files   []TextChange
	// Rules are the entries that break a field rule. While there are any, Publish refuses the draft.
	Rules []EntryIssues
}

// EntryChange is one entry before and after the publish. Was is nil for a new entry and Now for a deleted one. A renamed
// entry has both, at two paths.
type EntryChange struct {
	Change   site.FileChange
	Was, Now *Entry
}

// TextChange is a file that is not an entry. Was and Now are its text when IsText.
type TextChange struct {
	Change   site.FileChange
	IsText   bool
	Was, Now string
}

// maxReviewText is the longest text file whose contents a review holds.
const maxReviewText = 64 << 10

// ReviewDraft reads what publishing draft would change. Its text files are fetched when this device does not have them;
// pictures and other files are only named.
func ReviewDraft(ctx context.Context, s *site.Site, snap Snapshot, sch schema.Schema, draft string) (Review, error) {
	v, ok, err := s.Draft(draft)
	if err != nil {
		return Review{}, err
	}
	if !ok {
		return Review{}, fmt.Errorf("content: draft %s: %w", draft, site.ErrNoDraft)
	}
	changes, err := s.Changes(v)
	if err != nil {
		return Review{}, err
	}
	out := Review{Draft: v, Entries: []EntryChange{}, Files: []TextChange{}}
	for _, ch := range changes {
		c, isEntry := entryCollection(sch, ch.Path)
		if !isEntry && !isReviewText(ch.Path) {
			out.Files = append(out.Files, TextChange{Change: ch})
			continue
		}
		if err := s.Fetch(ctx, v.Tip, ch.Path); err != nil {
			return Review{}, err
		}
		if err := snap.Ensure(ch.Path); err != nil {
			return Review{}, err
		}
		if isEntry {
			e := EntryChange{Change: ch}
			if e.Was, err = entryIn(c, ch.Path, snap.Main); err != nil {
				return Review{}, err
			}
			if e.Now, err = entryIn(c, ch.Path, v.FS); err != nil {
				return Review{}, err
			}
			out.Entries = append(out.Entries, e)
			continue
		}
		t, err := textChange(ch, snap.Main, v.FS)
		if err != nil {
			return Review{}, err
		}
		out.Files = append(out.Files, t)
	}
	out.Entries = joinRename(out.Entries)
	if out.Rules, err = checkDraft(snap, sch, v, nil); err != nil {
		return Review{}, err
	}
	return out, nil
}

// entryCollection is the collection p is an entry of.
func entryCollection(sch schema.Schema, p string) (schema.Collection, bool) {
	for _, c := range sch.Collections {
		if _, err := CheckPath(c, p); err == nil {
			return c, true
		}
	}
	return schema.Collection{}, false
}

// entryIn reads entry p from files, or nil when it is not there.
func entryIn(c schema.Collection, p string, files fs.FS) (*Entry, error) {
	e, err := readEntry(c, p, files)
	if errors.Is(err, repo.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &e, nil
}

// joinRename makes one change of a rename: a draft that adds one entry and deletes one other.
func joinRename(in []EntryChange) []EntryChange {
	if len(in) != 2 {
		return in
	}
	added, deleted := in[0], in[1]
	if added.Now == nil {
		added, deleted = deleted, added
	}
	if added.Was != nil || added.Now == nil || deleted.Was == nil || deleted.Now != nil {
		return in
	}
	added.Was = deleted.Was
	added.Change.Clashes = added.Change.Clashes || deleted.Change.Clashes
	return []EntryChange{added}
}

func textChange(ch site.FileChange, was, now fs.FS) (TextChange, error) {
	t := TextChange{Change: ch, IsText: true}
	for _, side := range []struct {
		files fs.FS
		into  *string
	}{{was, &t.Was}, {now, &t.Now}} {
		data, err := fs.ReadFile(side.files, ch.Path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return TextChange{}, err
		}
		if len(data) > maxReviewText || !utf8.Valid(data) {
			return TextChange{Change: ch}, nil
		}
		*side.into = string(data)
	}
	return t, nil
}

// isReviewText reports whether p is a kind of file a person can read as text: the site's settings and code.
func isReviewText(p string) bool {
	switch strings.ToLower(path.Ext(p)) {
	case ".yml", ".yaml", ".toml", ".json", ".js", ".mjs", ".cjs", ".ts", ".md", ".mdx", ".xml", ".txt", ".html", ".njk", ".astro":
		return true
	}
	return false
}
