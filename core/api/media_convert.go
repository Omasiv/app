package api

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"net/url"
	"path"
	"strings"

	"github.com/webxsid/pressroom/core/frontmatter"
	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

// ConvertResult is what ConvertImage did.
type ConvertResult struct {
	// Media is the new file, saved next to the original (which is kept).
	Media MediaRef `json:"media"`
	// Drafts are the entries now pointing at the new file, each as a draft to publish.
	Drafts []DraftRef `json:"drafts"`
	// Skipped are entries that use the original but were not changed: they
	// already have a draft, which must be updated by hand.
	Skipped []EntryRef `json:"skipped"`
}

// ConvertImage saves an edited copy of an image (SaveImageEdit) and starts a
// draft for every published entry that uses the original, pointing it at the
// copy. Nothing goes live until those drafts are published. The original file
// stays, so entries that were skipped keep working; remove it once nothing
// uses it.
func (s *Service) ConvertImage(
	ctx context.Context,
	siteID string,
	e ImageEdit,
) (ConvertResult, error) {
	acc, ok := s.siteAccount(siteID)
	if !ok {
		return ConvertResult{}, ErrNotFound
	}
	ref, err := s.SaveImageEdit(ctx, siteID, e)
	if err != nil {
		return ConvertResult{}, err
	}
	out := ConvertResult{Media: ref, Drafts: []DraftRef{}, Skipped: []EntryRef{}}
	oldPath, newName := path.Clean(e.Path), path.Base(ref.Path)
	err = s.withSiteRepo(
		siteID,
		"rewrite image links",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			sch, err := schema.Load(site)
			if err != nil {
				return err
			}
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			for _, c := range sch.Collections {
				list, err := listEntries(site, c, nil, maxEntries)
				if err != nil {
					return err
				}
				for _, entry := range list.Entries {
					if err := ctx.Err(); err != nil {
						return err
					}
					data, err := fs.ReadFile(site, entry.Ref.Path)
					if err != nil {
						continue
					}
					next, changed := rewriteMediaRefs(
						sch,
						c,
						entry.Ref.Path,
						data,
						oldPath,
						newName,
					)
					if !changed {
						continue
					}
					if _, held := draftFor(drafts, entry.Ref.Path); held {
						out.Skipped = append(out.Skipped, entry.Ref)
						continue
					}
					name := uniqueDraftName(draftName(c.Name, entrySlug(entry.Ref.Path)), drafts)
					rev, err := repo.SaveDraft(
						ctx,
						name,
						gitsync.Change{
							From:    mainRev,
							Files:   map[string][]byte{entry.Ref.Path: next},
							Message: "Use " + newName + " in " + entry.Ref.Path,
							Author:  commitAuthor(acc, s.now()),
						},
					)
					if errors.Is(err, gitsync.ErrConflict) {
						return conflictErr(err, entry.Ref.Path)
					}
					if err != nil {
						return authErr(err)
					}
					out.Drafts = append(
						out.Drafts,
						DraftRef{Name: name, Rev: rev, Entry: entry.Ref},
					)
					drafts, err = draftViews(repo)
					if err != nil {
						return err
					}
				}
			}
			return nil
		},
	)
	return out, err
}

// rewriteMediaRefs points every reference to the file at oldPath to newName
// (same folder). Only the reference text changes; the rest is byte-identical.
func rewriteMediaRefs(
	sch schema.Schema,
	c schema.Collection,
	entryPath string,
	data []byte,
	oldPath, newName string,
) ([]byte, bool) {
	doc, err := frontmatter.Parse(data)
	if err != nil {
		return data, false
	}
	refs := imageRefs(c, doc.Fields(), string(doc.Body()))
	refs = appendMediaFields(refs, c.Fields, doc.Fields())
	for _, l := range extractLinks(string(doc.Body())) {
		refs = append(refs, l.URL)
	}
	out, changed := data, false
	seen := map[string]bool{}
	for _, ref := range refs {
		ref = strings.TrimSpace(ref)
		if ref == "" || seen[ref] {
			continue
		}
		seen[ref] = true
		match := false
		for _, cand := range mediaPaths(sch.Media, entryPath, ref) {
			if cand == oldPath {
				match = true
				break
			}
		}
		if !match {
			continue
		}
		bare, tail := ref, ""
		if i := strings.IndexAny(ref, "?#"); i >= 0 {
			bare, tail = ref[:i], ref[i:]
		}
		dir, base := path.Split(bare)
		if raw, err := url.PathUnescape(base); err != nil || raw != path.Base(oldPath) {
			if base != path.Base(oldPath) {
				continue
			}
		}
		replacement := dir + url.PathEscape(newName) + tail
		var b bytes.Buffer
		rest := out
		for {
			i := bytes.Index(rest, []byte(ref))
			if i < 0 {
				b.Write(rest)
				break
			}
			end := i + len(ref)
			if boundaryBefore(rest, i) && boundaryAfter(rest, end) {
				b.Write(rest[:i])
				b.WriteString(replacement)
				changed = true
			} else {
				b.Write(rest[:end])
			}
			rest = rest[end:]
		}
		out = b.Bytes()
	}
	return out, changed
}

const pathChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_.-%/"

// boundaryBefore: the reference does not start in the middle of a longer path.
func boundaryBefore(b []byte, i int) bool {
	return i == 0 || !strings.ContainsRune(pathChars, rune(b[i-1]))
}

// boundaryAfter: the reference does not stop in the middle of a longer file name.
func boundaryAfter(b []byte, end int) bool {
	return end >= len(b) || !strings.ContainsRune(pathChars, rune(b[end]))
}
