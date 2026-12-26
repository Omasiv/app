// Package overview reports a site's status from the copy on this device: drafts, the drafts that conflict with the
// publish branch, and the things on the site that need attention (ADR 0063). It contacts no host and stores nothing; it
// is computed when asked.
package overview

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/links"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
	"github.com/go-git/go-git/v5/plumbing"
)

// Checks, as Issue.Check names them.
const (
	CheckDraft        = "draft"        // a draft saved more than OldDraftDays ago
	CheckSEO          = "seo"          // an entry whose description field is empty
	CheckValidation   = "validation"   // an entry a field rule rejects: required, min, max, pattern or unique (ADR 0080)
	CheckMissingImage = "missingImage" // an image an entry refers to that is not in the site (ADR 0080)
	CheckRelation     = "relation"     // a relation field that names an entry its collection does not have (ADR 0242)
	CheckLargeImage   = "largeImage"   // an image in a repository media folder over LargeImageBytes
	CheckBrokenLink   = "brokenLink"   // an internal link to an entry that does not exist
)

const (
	// OldDraftDays is how long a draft may sit unsaved before it is reported.
	OldDraftDays = 30
	// LargeImageBytes is the size above which an image is reported.
	LargeImageBytes = 500 << 10
	// MaxIssuesPerCheck caps the issues of one check; Truncated says a check was cut short.
	MaxIssuesPerCheck = 500
)

// Issue is one thing on the site that needs attention.
type Issue struct {
	Check  string
	Ref    content.Ref // the entry; zero for largeImage, and for a draft that changes no entry
	File   string      // the image's path, for largeImage
	Title  string
	Detail string
	Draft  string // the draft's name, for draft
	// Field is the dotted path of the field, for validation, for relation and for an image in a field ("" for the body).
	Field string
	// Size is a large image's size in bytes.
	Size int64
}

// Overview is the site's status as this device sees it.
type Overview struct {
	Rev           string
	CheckedAt     time.Time
	DraftCount    int
	ConflictCount int
	// Conflicts are the names of the drafts that conflict: a path a draft changes also changed on the publish branch
	// since the draft started.
	Conflicts []string
	Issues    []Issue // never nil; grouped by check in the order of the constants above
	// Entries is how many entries were listed for the checks; Skipped counts entries whose file could not be read.
	Entries int
	Skipped int
	// Unmeasured counts repository images whose file is not on this device, so their size is not known. Measuring
	// them needs a fetch, and the overview makes no network calls.
	Unmeasured int
	Truncated  bool
}

// Build reads the site's status at snap. now dates the draft check. s is the site the snapshot came from; it is needed
// for the conflict check, which compares a draft's start with the publish branch.
func Build(s *site.Site, snap content.Snapshot, now time.Time) (Overview, error) {
	out := Overview{Rev: snap.Rev, CheckedAt: now, Issues: []Issue{}, Conflicts: []string{}, DraftCount: len(snap.Drafts)}
	conflicts, err := draftConflicts(s, snap)
	if err != nil {
		return Overview{}, err
	}
	out.ConflictCount = len(conflicts)
	out.Conflicts = append(out.Conflicts, conflicts...)

	capped := func(is []Issue) []Issue {
		if len(is) > MaxIssuesPerCheck {
			out.Truncated = true
			return is[:MaxIssuesPerCheck]
		}
		return is
	}
	sch, err := schema.Load(snap.Main)
	if err != nil {
		return Overview{}, err
	}
	out.Issues = append(out.Issues, capped(oldDrafts(snap.Drafts, sch, now))...)
	seo, validation, missing, relations, entries, skipped, truncated, err := entryChecks(snap, sch)
	if err != nil {
		return Overview{}, err
	}
	out.Entries, out.Skipped = entries, skipped
	out.Truncated = out.Truncated || truncated
	out.Issues = append(out.Issues, capped(seo)...)
	out.Issues = append(out.Issues, capped(validation)...)
	out.Issues = append(out.Issues, capped(missing)...)
	out.Issues = append(out.Issues, capped(relations)...)

	images, unmeasured := largeImages(snap.Main, sch.Media)
	out.Unmeasured = unmeasured
	out.Issues = append(out.Issues, capped(images)...)

	broken, err := brokenLinks(snap)
	if err != nil {
		return Overview{}, err
	}
	out.Issues = append(out.Issues, capped(broken)...)
	return out, nil
}

// draftConflicts names the drafts that change a path the publish branch changed since the draft's base. A draft
// whose base is the current publish tip cannot conflict.
func draftConflicts(s *site.Site, snap content.Snapshot) ([]string, error) {
	tip := plumbing.NewHash(snap.Rev)
	changedFrom := map[plumbing.Hash]map[string]bool{}
	out := []string{}
	for _, d := range snap.Drafts {
		if d.Base == tip {
			continue
		}
		changed, ok := changedFrom[d.Base]
		if !ok {
			paths, err := s.ChangedPaths(d.Base, tip)
			if err != nil {
				return nil, fmt.Errorf("overview: draft %s: %w", d.Name, err)
			}
			changed = map[string]bool{}
			for _, p := range paths {
				changed[p] = true
			}
			changedFrom[d.Base] = changed
		}
		for _, p := range d.Touched {
			if changed[p] {
				out = append(out, d.Name)
				break
			}
		}
	}
	sort.Strings(out)
	return out, nil
}

// oldDrafts reports drafts last saved more than OldDraftDays before now, oldest first.
func oldDrafts(ds []site.View, sch schema.Schema, now time.Time) []Issue {
	out := []Issue{}
	cutoff := now.Add(-OldDraftDays * 24 * time.Hour)
	ds = append([]site.View(nil), ds...)
	sort.SliceStable(ds, func(i, j int) bool { return ds[i].When.Before(ds[j].When) })
	for _, d := range ds {
		if d.When.IsZero() || !d.When.Before(cutoff) {
			continue
		}
		days := int(now.Sub(d.When).Hours() / 24)
		out = append(out, Issue{
			Check: CheckDraft, Ref: draftEntry(d, sch), Title: d.Name, Draft: d.Name,
			Detail: fmt.Sprintf("Last saved %d days ago", days),
		})
	}
	return out
}

// draftEntry is the entry a draft changes, so it can be opened (ADR 0223): one the draft still has before one it deletes,
// as a rename does both. It is zero when the draft changes no entry, such as the site's settings.
func draftEntry(d site.View, sch schema.Schema) content.Ref {
	var deleted content.Ref
	for _, p := range d.Touched {
		for _, c := range sch.Collections {
			if _, err := content.CheckPath(c, p); err != nil {
				continue
			}
			ref := content.Ref{Collection: c.Name, Path: p}
			if _, err := fs.Stat(d.FS, p); err == nil {
				return ref
			}
			if deleted == (content.Ref{}) {
				deleted = ref
			}
		}
	}
	return deleted
}

// descriptionField is the collection's description-like field, "" when it has none.
func descriptionField(c schema.Collection) string {
	for _, want := range []string{"description", "summary", "excerpt"} {
		for _, f := range c.Fields {
			if f.Name == want {
				return want
			}
		}
	}
	return ""
}

var imageExts = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".avif": true, ".svg": true,
}

// largeImages reports images in the repository media folders over LargeImageBytes, biggest first. Only images whose file
// is on this device are measured; the others are counted in unmeasured. A Git LFS pointer gives the real size. Object-
// storage targets are not in the tree and are skipped.
func largeImages(site fs.FS, targets []schema.Media) (issues []Issue, unmeasured int) {
	out := []Issue{}
	seen := map[string]bool{}
	for _, m := range targets {
		if m.Storage != schema.StorageRepo || m.Input == "" {
			continue
		}
		_ = fs.WalkDir(site, m.Input, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || seen[p] || !imageExts[strings.ToLower(path.Ext(p))] {
				return nil
			}
			seen[p] = true
			f, err := site.Open(p)
			if errors.Is(err, repo.ErrBlobNotLocal) {
				unmeasured++
				return nil
			}
			if err != nil {
				return nil
			}
			defer func() { _ = f.Close() }()
			info, err := f.Stat()
			if err != nil {
				return nil
			}
			size := info.Size()
			if size < 1024 {
				data, err := io.ReadAll(f)
				if err != nil {
					return nil
				}
				if n, ok := lfsPointerSize(data); ok {
					size = n
				}
			}
			if size <= LargeImageBytes {
				return nil
			}
			out = append(out, Issue{
				Check: CheckLargeImage, File: p, Title: path.Base(p), Size: size, Detail: humanSize(size),
			})
			return nil
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Size > out[j].Size })
	return out, unmeasured
}

// lfsPointerSize reads the size from a Git LFS pointer file. ok is false when data is not a pointer.
func lfsPointerSize(data []byte) (int64, bool) {
	if !bytes.HasPrefix(data, []byte("version https://git-lfs.github.com/spec/v1\n")) {
		return 0, false
	}
	for _, line := range bytes.Split(data, []byte("\n")) {
		if v, ok := bytes.CutPrefix(line, []byte("size ")); ok {
			if n, err := strconv.ParseInt(string(v), 10, 64); err == nil {
				return n, true
			}
		}
	}
	return 0, true
}

// humanSize is "700 KB" below 1 MiB and "2.9 MB" above.
func humanSize(n int64) string {
	if n < 1<<20 {
		return fmt.Sprintf("%d KB", (n+512)>>10)
	}
	return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
}

// brokenLinks reports internal links whose entry does not exist, from the publish branch.
func brokenLinks(snap content.Snapshot) ([]Issue, error) {
	idx, err := links.Scan(snap)
	if err != nil {
		return nil, err
	}
	out := []Issue{}
	for _, l := range idx.Broken() {
		out = append(out, Issue{
			Check: CheckBrokenLink, Ref: l.Ref, Title: l.Title,
			Detail: fmt.Sprintf("Link to %s: %s", l.URL, l.Detail),
		})
	}
	return out, nil
}
