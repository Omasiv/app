package content

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"

	"github.com/Omasiv/app/core/datafile"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

// SiteFile is one single file of a site, opened for reading or editing (ADR 0248): a page with a body, or a data file with
// fields only. Its Ref has no collection.
type SiteFile struct {
	Entry
	// Notes are what the person should know, such as tables left out of a section.
	Notes []string
	// missing: the site does not have the file.
	missing bool
}

// SiteFiles returns the site's single files. A blob-free clone may not hold the files they are found from and take their
// fields from, so those are fetched and the schema is read again.
func SiteFiles(snap Snapshot, sch schema.Schema) ([]schema.File, error) {
	paths := schema.FileSources(snap.Main)
	for _, f := range sch.Files {
		paths = append(paths, f.Path)
	}
	if len(paths) == 0 {
		return nil, nil
	}
	if err := snap.Ensure(paths...); err != nil {
		return nil, err
	}
	again, err := schema.Load(snap.Main)
	if err != nil {
		return nil, err
	}
	return again.Files, nil
}

// SiteFileNamed is the file called name, or a notFound error.
func SiteFileNamed(files []schema.File, name string) (schema.File, error) {
	for _, f := range files {
		if f.Name == name {
			return f, nil
		}
	}
	return schema.File{}, fmt.Errorf("content: no file %q: %w", name, repo.ErrNotFound)
}

// OpenSiteFile reads f as the snapshot shows it: its draft's version when a draft changes it. A file the site does not
// have opens empty, with no Source, and its first save makes it (ADR 0256).
func OpenSiteFile(snap Snapshot, f schema.File) (SiteFile, error) {
	src, source, base := snap.Main, "main", snap.Rev
	if err := snap.Ensure(f.Path); err != nil {
		return SiteFile{}, err
	}
	pending := false
	if d, has := snap.owner(f.Path); has {
		if deletedIn(d, f.Path) {
			pending = true
		} else {
			src, source, base = d.FS, "draft", d.Tip.String()
		}
	}
	out, err := readSiteFile(f, src)
	if err != nil {
		return SiteFile{}, err
	}
	out.Base = base
	if !out.missing {
		out.Source = source
	}
	if pending {
		out.Pending, out.ReadOnly, out.ReadOnlyReason = "delete", true, "a draft deletes this file"
	}
	return out, nil
}

func readSiteFile(f schema.File, src fs.FS) (SiteFile, error) {
	out := SiteFile{Notes: []string{}}
	data, err := fs.ReadFile(src, f.Path)
	if errors.Is(err, fs.ErrNotExist) {
		out.missing = true
		out.Entry = Entry{Ref: Ref{Path: f.Path}, Slug: Slug(f.Path), Fields: map[string]any{}, Keys: []string{}, Format: f.Format}
		switch {
		case mdxRefused(f.Path):
			out.ReadOnly, out.ReadOnlyReason = true, "the site does not have this file yet, and MDX is not edited here"
		case f.IsData() && len(f.Fields) == 0:
			out.ReadOnly, out.ReadOnlyReason = true, "the site does not have this file yet, and its config names no fields for it"
		default:
			out.Notes = []string{"The site does not have this file yet. The first thing you write makes it, in a draft."}
		}
		return out, nil
	}
	if err != nil {
		return SiteFile{}, err
	}
	if !f.IsData() {
		out.Entry, err = readEntry(schema.Collection{Format: f.Format}, f.Path, src)
		return out, err
	}
	d, err := datafile.Open(f.Path, data, f.Section)
	if err != nil {
		return SiteFile{}, err
	}
	out.Entry = Entry{
		Ref: Ref{Path: f.Path}, Slug: Slug(f.Path), Fields: d.Fields(), Keys: d.Keys(), Format: f.Format,
		ReadOnly: d.ReadOnly() != "", ReadOnlyReason: d.ReadOnly(), Locked: d.Locked(),
	}
	out.Notes = d.Notes()
	return out, nil
}

// SaveSiteFile records an edit to f in its draft, as Save does for an entry. Files that share a path, such as two sections
// of a config, share its draft. Comments are never dropped: a value with comments in it is refused.
func SaveSiteFile(store Store, snap Snapshot, f schema.File, e Edit, author repo.Signature) (Saved, error) {
	if mdxRefused(f.Path) {
		return Saved{}, ErrReadOnly
	}
	name, src, err := openSiteFileForSave(store, snap, f, e.Base)
	if err != nil {
		return Saved{}, err
	}
	data, err := applySiteFileEdit(src, f, e)
	if err != nil {
		return Saved{}, err
	}
	if bytes.Equal(data, src) {
		return Saved{Draft: name, Rev: e.Base}, nil
	}
	rev, err := store.Save(name, []repo.Change{{Path: f.Path, Content: data}}, author)
	if err != nil {
		return Saved{}, err
	}
	return Saved{Draft: name, Rev: rev.String(), Changed: true}, nil
}

// openSiteFileForSave is openForSave for a single file. One that the site does not have yet starts empty, unless the site had it
// when it was opened.
func openSiteFileForSave(store Store, snap Snapshot, f schema.File, base string) (name string, src []byte, err error) {
	name, src, err = openForSave(store, snap, siteFileDraft(f), f.Path, base)
	if !errors.Is(err, repo.ErrNotFound) {
		return name, src, err
	}
	if _, gone := fs.Stat(snap.Main, f.Path); !errors.Is(gone, fs.ErrNotExist) {
		return "", nil, err
	}
	if base != snap.Rev {
		then, err := store.Revision(base)
		if err == nil {
			_, err = fs.Stat(then, f.Path)
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", nil, &ConflictError{Kind: ConflictPath, Path: f.Path, Msg: f.Path + " is no longer on the publish branch"}
		}
	}
	switch {
	case !f.IsData():
		src = []byte(newEntryTemplate)
	case f.Format == schema.JSONData:
		src = []byte("{}\n")
	}
	return uniqueDraftName(siteFileDraft(f), snap.Drafts), src, nil
}

func applySiteFileEdit(src []byte, f schema.File, e Edit) ([]byte, error) {
	if !f.IsData() {
		return applyEdit(src, schema.Collection{Fields: f.Fields}, e)
	}
	d, err := datafile.Open(f.Path, src, f.Section)
	if err != nil {
		return nil, err
	}
	if d.ReadOnly() != "" {
		return nil, fmt.Errorf("%w: %s", ErrReadOnly, d.ReadOnly())
	}
	fields := f.Fields
	if f.Format == schema.JSONData {
		fields = nil // JSON has no dates: a date is text
	}
	if err := patchFields(commentedFile{d}, fields, e.Fields, e.Delete, false); err != nil {
		return nil, err
	}
	return d.Bytes(), nil
}

// commentedFile is a data file whose values with comments are not rewritten.
type commentedFile struct{ *datafile.File }

func (d commentedFile) Set(key string, v any) error { return d.SetPreservingComments(key, v) }

// siteFileDraft is the name of the draft that a file's first edit starts. The file's name can have slashes, which would
// make one branch name a folder of another.
func siteFileDraft(f schema.File) string { return "_files/" + slugify(f.Name) }
