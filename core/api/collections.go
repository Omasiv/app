package api

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"strings"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

// Editing collections from the app (ADR 0018). The app always writes
// pressroom.yml: a site whose collections come from .pages.yml, Decap or
// inference gets a pressroom.yml holding them, which then takes precedence.
// Entry files are never moved or changed.

// CollectionEdit is one collection as the user left it. Was is the name it
// had when the editor opened ("" for a new one), so a rename can follow it.
type CollectionEdit struct {
	Was        string            `json:"was,omitempty"`
	Collection schema.Collection `json:"collection"`
}

// CollectionsEdit is the whole list, in order.
type CollectionsEdit struct {
	// Seen is the collections as the editor showed them, from GetSchema: if
	// the site's collections changed since, the save is a stale conflict.
	Seen        []schema.Collection `json:"seen"`
	Collections []CollectionEdit    `json:"collections"`
}

// SaveCollections writes the site's collections to pressroom.yml on the
// publish branch and returns the schema as it now loads. Collections named
// in the atproto settings follow a rename and are dropped with a removal,
// in the same commit.
func (s *Service) SaveCollections(
	ctx context.Context,
	siteID string,
	e CollectionsEdit,
) (Schema, error) {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return Schema{}, ErrNotFound
	}
	cs := make([]schema.Collection, len(e.Collections))
	renames := map[string]string{} // was -> now
	kept := map[string]bool{}
	for i, c := range e.Collections {
		c.Collection.Name = strings.TrimSpace(c.Collection.Name)
		c.Collection.Path = strings.Trim(strings.TrimSpace(c.Collection.Path), "/")
		if err := checkCollection(c.Collection); err != nil {
			return Schema{}, err
		}
		cs[i] = c.Collection
		if c.Was != "" {
			if kept[c.Was] {
				return Schema{}, fmt.Errorf("collection %q is listed twice", c.Was)
			}
			kept[c.Was] = true
			if c.Was != c.Collection.Name {
				renames[c.Was] = c.Collection.Name
			}
		}
	}
	var out Schema
	err := s.withSiteRepo(
		siteID,
		"save collections",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			cur, err := schema.Load(site)
			if err != nil {
				return err
			}
			if !sameCollections(cur.Collections, e.Seen) {
				return &ConflictError{
					Kind: ConflictStale,
					Path: "pressroom.yml",
					Msg:  "the site's collections changed since they were opened; reload them",
				}
			}
			target := "pressroom.yml"
			var existing []byte
			for _, name := range []string{"pressroom.yml", "pressroom.yaml"} {
				if b, err := fs.ReadFile(site, name); err == nil {
					target, existing = name, b
					break
				}
			}
			data, err := schema.WritePressroom(existing, cs, cur.Media)
			if err != nil {
				return err
			}
			if existing == nil && cur.Source != schema.SourceInferred &&
				cur.Source != schema.SourcePressroom &&
				len(cur.Files) > 0 {
				// The old config's single files move with its collections, so
				// their names (and drafts) stay.
				fb, err := schema.FilesBlock(cur.Files)
				if err != nil {
					return err
				}
				data = append(data, fb...)
			}
			files := map[string][]byte{}
			if existing == nil || string(data) != string(existing) {
				files[target] = data
			}
			if cur.Atproto != nil {
				if b, changed, err := followCollections(cur.Atproto, renames, kept); err != nil {
					return err
				} else if changed {
					files[schema.AtprotoFile] = b
				}
			}
			if len(files) > 0 {
				msg := "Update collections"
				if existing == nil {
					msg = "Add pressroom.yml with this site's collections"
				}
				if _, err := repo.CommitToMain(ctx, gitsync.Change{Base: mainRev, Files: files, Message: msg, Author: author}); err != nil {
					if errors.Is(err, gitsync.ErrConflict) {
						return conflictErr(err, target)
					}
					return authErr(err)
				}
			}
			return nil
		},
	)
	if err != nil {
		return Schema{}, err
	}
	out, err = s.GetSchema(siteID)
	return out, err
}

// checkCollection catches what the config parser would only report by line.
func checkCollection(c schema.Collection) error {
	switch {
	case c.Name == "":
		return errors.New("every collection needs a name")
	case c.Path == "" || !fs.ValidPath(c.Path) || strings.Contains(c.Path, ".."):
		return fmt.Errorf(
			"collection %q: the folder must be a path in the site, like content/posts",
			c.Name,
		)
	case c.Filename != "" && !fieldToken.MatchString(c.Filename):
		// {slug}, {year}…, or a field like {updatedAt}: something must differ between entries.
		return fmt.Errorf(
			"collection %q: the filename pattern needs a token such as {slug} or a field name like {date}, so entries get different files",
			c.Name,
		)
	}
	var check func(fs []schema.Field, where string) error
	check = func(fields []schema.Field, where string) error {
		seen := map[string]bool{}
		for _, f := range fields {
			if strings.TrimSpace(f.Name) == "" {
				return fmt.Errorf("collection %q%s: every field needs a name", c.Name, where)
			}
			if seen[f.Name] {
				return fmt.Errorf(
					"collection %q%s: field %q is listed twice",
					c.Name,
					where,
					f.Name,
				)
			}
			seen[f.Name] = true
			if f.Type == schema.Select && len(f.Options) == 0 {
				return fmt.Errorf(
					"collection %q%s: select field %q needs options",
					c.Name,
					where,
					f.Name,
				)
			}
			if err := check(f.Fields, where+" > "+f.Name); err != nil {
				return err
			}
		}
		return nil
	}
	return check(c.Fields, "")
}

func sameCollections(a, b []schema.Collection) bool {
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	return reflect.DeepEqual(normal(a), normal(b))
}

// normal makes collections from JSON and from Load comparable (nil vs empty).
func normal(cs []schema.Collection) []schema.Collection {
	out := make([]schema.Collection, len(cs))
	var fix func([]schema.Field) []schema.Field
	fix = func(fs []schema.Field) []schema.Field {
		if len(fs) == 0 {
			return nil
		}
		r := make([]schema.Field, len(fs))
		for i, f := range fs {
			if len(f.Options) == 0 {
				f.Options = nil
			}
			f.Fields = fix(f.Fields)
			r[i] = f
		}
		return r
	}
	for i, c := range cs {
		c.Fields = fix(c.Fields)
		out[i] = c
	}
	return out
}

// followCollections renames and drops collections in the atproto settings.
func followCollections(
	a *schema.Atproto,
	renames map[string]string,
	kept map[string]bool,
) ([]byte, bool, error) {
	next := *a
	next.Collections = map[string]schema.AtprotoCollection{}
	changed := false
	for name, c := range a.Collections {
		switch {
		case renames[name] != "":
			next.Collections[renames[name]] = c
			changed = true
		case kept[name]:
			next.Collections[name] = c
		default:
			changed = true // the collection was removed
		}
	}
	if !changed {
		return nil, false, nil
	}
	b, err := schema.MarshalAtproto(next)
	return b, true, err
}
