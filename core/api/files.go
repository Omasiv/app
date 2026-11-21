package api

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/webxsid/pressroom/core/datafile"
	"github.com/webxsid/pressroom/core/frontmatter"
	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

// Single files (ADR 0021): a page such as About, or a data or config file
// such as _data/site.yml or Hugo's [params]. They are edited like entries,
// through a draft, and published the same way (Publish with the draft).

// SiteFile is a single file opened for editing.
type SiteFile struct {
	Name   string         `json:"name"`
	Path   string         `json:"path"`
	Fields map[string]any `json:"fields"`
	Keys   []string       `json:"keys"` // in file order
	Body   string         `json:"body"` // pages only
	Format Format         `json:"format"`
	Source string         `json:"source"` // "main" or "draft"
	Base   string         `json:"base"`   // pass back in FileEdit.Base
	// Exists is false for a file the site doesn't have yet: saving creates it.
	Exists   bool   `json:"exists"`
	ReadOnly bool   `json:"readOnly"`
	Why      string `json:"why,omitempty"` // why it's read-only
	// Draft is the draft's name when Source is "draft".
	Draft string `json:"draft,omitempty"`
	// MainRev is the publish branch as read: RestartDraft's seenMain when
	// the file changed there since the draft began.
	MainRev string   `json:"mainRev"`
	Notes   []string `json:"notes,omitempty"`
}

// FileEdit is a save from the file editor.
type FileEdit struct {
	Name   string         `json:"name"`
	Base   string         `json:"base"`
	Fields map[string]any `json:"fields"`
	Delete []string       `json:"delete,omitempty"`
	Body   *string        `json:"body,omitempty"` // pages only; nil = unchanged
}

// fileDraftName is the draft branch name for a single file. Collection
// names can't start with "_", so it never meets an entry's draft.
func fileDraftName(name string) string { return "_files/" + slugify(name) }

func findFile(site fs.FS, name string) (schema.File, error) {
	sc, err := schema.Load(site)
	if err != nil {
		return schema.File{}, err
	}
	for _, f := range sc.Files {
		if f.Name == name {
			return f, nil
		}
	}
	return schema.File{}, fmt.Errorf("file %q: %w", name, ErrNotFound)
}

// GetFile opens a single file: its draft if it has one, else the publish
// branch. No network.
func (s *Service) GetFile(siteID, name string) (SiteFile, error) {
	var out SiteFile
	err := s.withSiteRepo(
		siteID,
		"open file",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			f, err := findFile(site, name)
			if err != nil {
				return err
			}
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			src, source, base, draft := site, "main", mainRev, ""
			if d, ok := draftFor(drafts, f.Path); ok {
				src, source, base, draft = d.fs, "draft", d.info.Rev, d.info.Name
			}
			data, err := fs.ReadFile(src, f.Path)
			exists := err == nil
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			out, err = readFile(f, data, exists)
			out.Source, out.Base, out.Draft, out.MainRev = source, base, draft, mainRev
			if draft != "" && draft != fileDraftName(f.Name) {
				// Another file of the same path (a section of it, or all of it) started the draft.
				out.Notes = append(
					out.Notes,
					"This draft also holds changes made to "+f.Path+" elsewhere in the app; publishing it publishes them too.",
				)
			}
			return err
		},
	)
	return out, err
}

// readFile reads a single file's values.
func readFile(f schema.File, data []byte, exists bool) (SiteFile, error) {
	out := SiteFile{
		Name:   f.Name,
		Path:   f.Path,
		Format: f.Format,
		Exists: exists,
		Fields: map[string]any{},
		Keys:   []string{},
	}
	if f.IsData() {
		if !exists && f.Format == schema.JSONData {
			data = []byte("{}\n")
		}
		d, err := datafile.Open(f.Path, data, f.Section)
		if err != nil {
			return out, err
		}
		out.Fields, out.Keys, out.Notes = d.Fields(), d.Keys(), d.Notes()
		if why := d.ReadOnly(); why != "" {
			out.ReadOnly, out.Why = true, why
		}
		return out, nil
	}
	if !exists {
		return out, nil
	}
	doc, err := frontmatter.Parse(data)
	if err != nil {
		return out, fmt.Errorf("file %s: %w", f.Path, err)
	}
	out.Fields, out.Keys, out.Body = doc.Fields(), doc.Keys(), string(doc.Body())
	out.Format = entryFormat(doc.Format(), f.Format)
	switch {
	case doc.Format() == frontmatter.JSON:
		out.ReadOnly, out.Why = true, "JSON frontmatter is shown but not edited"
	case strings.EqualFold(path.Ext(f.Path), ".mdx"):
		out.ReadOnly, out.Why = true, "MDX is shown but not edited"
	}
	return out, nil
}

// SaveFile writes an edit to the file's draft, starting it if there is
// none. Like SaveDraft: only the edited keys' lines change, nothing is
// committed when nothing differs, and a file or draft that changed since it
// was opened is a ConflictError.
func (s *Service) SaveFile(ctx context.Context, siteID string, e FileEdit) (SaveResult, error) {
	acc, ok := s.siteAccount(siteID)
	if !ok {
		return SaveResult{}, ErrNotFound
	}
	if e.Base == "" {
		return SaveResult{}, errors.New("the file's base revision is required; open the file first")
	}
	var out SaveResult
	err := s.withSiteRepo(
		siteID,
		"save file",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			f, err := findFile(site, e.Name)
			if err != nil {
				return err
			}
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			p := f.Path
			name, base := fileDraftName(f.Name), ""
			var src []byte
			exists := true
			if d, ok := draftFor(drafts, p); ok {
				if e.Base != d.info.Rev {
					return &ConflictError{
						Kind: ConflictStale,
						Path: p,
						Msg:  "draft " + d.info.Name + " changed since it was opened; reload it",
					}
				}
				name, base = d.info.Name, d.info.Rev
				src, err = fs.ReadFile(d.fs, p)
			} else {
				if e.Base != mainRev {
					if err := samePath(repo, e.Base, mainRev, p); err != nil {
						return err
					}
				}
				src, err = fs.ReadFile(site, p)
			}
			if errors.Is(err, fs.ErrNotExist) {
				src, exists, err = nil, false, nil
			}
			if err != nil {
				return err
			}
			data, err := editFile(f, src, exists, e)
			if err != nil {
				return err
			}
			out.Draft = DraftRef{Name: name, Rev: base, Entry: EntryRef{Path: p}}
			if exists && bytes.Equal(data, src) {
				if base == "" {
					out.Draft.Rev = e.Base
				}
				return nil
			}
			from := ""
			if base == "" {
				from = e.Base
			}
			verb := "Update "
			if !exists {
				verb = "Create "
			}
			rev, err := repo.SaveDraft(ctx, name, gitsync.Change{
				Base: base, From: from, Files: map[string][]byte{p: data},
				Message: verb + p, Author: commitAuthor(acc, s.now()),
			})
			if errors.Is(err, gitsync.ErrConflict) {
				return conflictErr(err, p)
			}
			if err != nil {
				return authErr(err)
			}
			out.Draft.Rev, out.Changed = rev, true
			return nil
		},
	)
	if err == nil && out.Changed {
		s.recordActivity(siteID, "save", &out.Draft.Entry, out.Draft.Name, 1)
	}
	return out, err
}

// editFile applies the edit to a single file's bytes (nil: a new file).
func editFile(f schema.File, src []byte, exists bool, e FileEdit) ([]byte, error) {
	if f.IsData() {
		if e.Body != nil {
			return nil, errors.New("a data file has no body")
		}
		if !exists && f.Format == schema.JSONData {
			src = []byte("{}\n")
		}
		d, err := datafile.Open(f.Path, src, f.Section)
		if err != nil {
			return nil, err
		}
		if d.ReadOnly() != "" {
			return nil, fmt.Errorf("%w: %s", ErrReadOnly, d.ReadOnly())
		}
		if err := patchFields(d, f.Fields, e.Fields, e.Delete, false); err != nil {
			return nil, err
		}
		return d.Bytes(), nil
	}
	if strings.EqualFold(path.Ext(f.Path), ".mdx") {
		return nil, ErrReadOnly
	}
	var doc *frontmatter.Doc
	var err error
	if !exists {
		format := frontmatter.YAML
		if f.Format == schema.TOMLFrontmatter {
			format = frontmatter.TOML
		}
		doc, err = frontmatter.New(format)
	} else {
		doc, err = frontmatter.Parse(src)
	}
	if err != nil {
		return nil, err
	}
	if doc.Format() == frontmatter.JSON {
		return nil, ErrReadOnly
	}
	if err := patchFields(doc, f.Fields, e.Fields, e.Delete, true); err != nil {
		return nil, err
	}
	if e.Body != nil {
		doc.SetBody([]byte(*e.Body))
	}
	return doc.Bytes(), nil
}
