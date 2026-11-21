package api

import (
	"context"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/webxsid/pressroom/core/frontmatter"
	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
	"github.com/webxsid/pressroom/core/validate"
)

// TermCount is one exact term and the entries that use it.
type TermCount struct {
	Value   string   `json:"value"`
	Count   int      `json:"count"`
	Entries []string `json:"entries"`
	Blocked []string `json:"blocked"`
}

// TermList is the published taxonomy at the specified revision.
type TermList struct {
	Rev        string      `json:"rev"`
	Terms      []TermCount `json:"terms"`
	Incomplete bool        `json:"incomplete"`
	Unreadable []string    `json:"unreadable"`
}

// TermEdit describes a bulk change confirmed against a published revision.
type TermEdit struct {
	Collection string   `json:"collection"`
	Field      string   `json:"field"`
	Base       string   `json:"base"`
	Sources    []string `json:"sources"`
	Target     string   `json:"target"`
}

const taxonomyDraftPrefix = "_taxonomies/"

type taxonomyEntry struct {
	ref     EntryRef
	data    []byte
	fields  map[string]any
	terms   []string
	blocked bool
}

func readTaxonomy(
	site fs.FS,
	collection schema.Collection,
	field string,
	drafts []draftView,
) ([]taxonomyEntry, bool, []string, error) {
	if !slices.ContainsFunc(collection.Fields, func(f schema.Field) bool {
		return f.Name == field &&
			(f.Type == schema.String || (f.Type == schema.List && (f.Of == "" || f.Of == schema.String)))
	}) {
		return nil, false, nil, fmt.Errorf("field %q is not a string or list of strings", field)
	}
	list, err := listEntries(site, collection, nil, maxEntries)
	if err != nil {
		return nil, false, nil, err
	}
	var entries []taxonomyEntry
	incomplete := list.Truncated
	unreadable := []string{}
	for _, row := range list.Entries {
		data, err := fs.ReadFile(site, row.Ref.Path)
		if err != nil {
			incomplete = true
			unreadable = append(unreadable, row.Ref.Path)
			continue
		}
		doc, err := frontmatter.Parse(data)
		if err != nil {
			incomplete = true
			unreadable = append(unreadable, row.Ref.Path)
			continue
		}
		fields := doc.Fields()
		fields["body"] = string(
			doc.Body(),
		) // a markdown "body" field is the file body; the rules read it from here
		e := taxonomyEntry{ref: row.Ref, data: data, fields: fields}
		_, e.blocked = draftFor(drafts, row.Ref.Path)
		e.blocked = e.blocked || doc.Format() == frontmatter.JSON ||
			strings.EqualFold(path.Ext(row.Ref.Path), ".mdx")
		switch value := fields[field].(type) {
		case string:
			if strings.TrimSpace(value) != "" {
				e.terms = append(e.terms, value)
			}
		case []any:
			for _, item := range value {
				if term, ok := item.(string); ok && strings.TrimSpace(term) != "" && !slices.Contains(e.terms, term) {
					e.terms = append(e.terms, term)
				}
			}
		}
		entries = append(entries, e)
	}
	return entries, incomplete, unreadable, nil
}

// ListTerms lists terms from the locally synced published revision.
func (s *Service) ListTerms(siteID, collection, field string) (TermList, error) {
	out := TermList{Terms: []TermCount{}}
	err := s.withSiteRepo(
		siteID,
		"list terms",
		func(repo *gitsync.Repo, rev string, site fs.FS) error {
			c, err := findCollection(site, collection)
			if err != nil {
				return err
			}
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			entries, incomplete, unreadable, err := readTaxonomy(site, c, field, drafts)
			if err != nil {
				return err
			}
			out.Rev, out.Incomplete, out.Unreadable = rev, incomplete, unreadable
			terms := map[string]*TermCount{}
			for _, e := range entries {
				for _, value := range e.terms {
					term := terms[value]
					if term == nil {
						term = &TermCount{Value: value, Blocked: []string{}}
						terms[value] = term
					}
					term.Count++
					term.Entries = append(term.Entries, e.ref.Path)
					if e.blocked {
						term.Blocked = append(term.Blocked, e.ref.Path)
					}
				}
			}
			for _, term := range terms {
				out.Terms = append(out.Terms, *term)
			}
			slices.SortFunc(
				out.Terms,
				func(a, b TermCount) int { return strings.Compare(a.Value, b.Value) },
			)
			return nil
		},
	)
	return out, err
}

// RenameTerm stages a rename to a new term as one local draft.
func (s *Service) RenameTerm(ctx context.Context, siteID string, edit TermEdit) (DraftRef, error) {
	if len(edit.Sources) != 1 {
		return DraftRef{}, fmt.Errorf("rename requires one source term")
	}
	return s.changeTerms(ctx, siteID, edit, false)
}

// MergeTerms stages a merge into an existing term as one local draft.
func (s *Service) MergeTerms(ctx context.Context, siteID string, edit TermEdit) (DraftRef, error) {
	return s.changeTerms(ctx, siteID, edit, true)
}

func (s *Service) changeTerms(
	ctx context.Context,
	siteID string,
	edit TermEdit,
	merge bool,
) (DraftRef, error) {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return DraftRef{}, ErrNotFound
	}
	sources := map[string]bool{}
	for _, source := range edit.Sources {
		if strings.TrimSpace(source) == "" || source == edit.Target || sources[source] {
			return DraftRef{}, fmt.Errorf("invalid or duplicate source term %q", source)
		}
		sources[source] = true
	}
	if len(sources) == 0 || strings.TrimSpace(edit.Target) == "" {
		return DraftRef{}, fmt.Errorf("source and destination terms are required")
	}
	var out DraftRef
	changedFiles := 0
	err := s.withSiteRepo(
		siteID,
		"edit taxonomy",
		func(repo *gitsync.Repo, rev string, site fs.FS) error {
			if rev != edit.Base {
				return &ConflictError{
					Kind: ConflictStale,
					Msg:  "published terms changed since they were listed; reload them",
				}
			}
			c, err := findCollection(site, edit.Collection)
			if err != nil {
				return err
			}
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			entries, incomplete, unreadable, err := readTaxonomy(site, c, edit.Field, drafts)
			if err != nil {
				return err
			}
			if incomplete {
				if len(unreadable) > 0 {
					return fmt.Errorf(
						"taxonomy scan could not read: %s",
						strings.Join(unreadable, ", "),
					)
				}
				return fmt.Errorf(
					"taxonomy scan reached the entry limit; narrow the collection before retrying",
				)
			}
			seen := map[string]bool{}
			for _, e := range entries {
				for _, value := range e.terms {
					seen[value] = true
				}
			}
			if merge && !seen[edit.Target] {
				return fmt.Errorf("destination term %q must already exist for a merge", edit.Target)
			}
			if !merge && seen[edit.Target] {
				return fmt.Errorf(
					"destination term %q already exists; merge the terms instead",
					edit.Target,
				)
			}
			for _, source := range edit.Sources {
				if !seen[source] {
					return fmt.Errorf("source term %q: %w", source, ErrNotFound)
				}
			}
			files := map[string][]byte{}
			var first EntryRef
			for _, e := range entries {
				if err := ctx.Err(); err != nil {
					return err
				}
				if !slices.ContainsFunc(e.terms, func(term string) bool { return sources[term] }) {
					continue
				}
				if _, found := draftFor(drafts, e.ref.Path); found {
					return &ConflictError{
						Kind: ConflictHasDraft,
						Path: e.ref.Path,
						Msg:  "taxonomy edit overlaps an existing draft",
					}
				}
				if e.blocked {
					return fmt.Errorf("%s: %w", e.ref.Path, ErrReadOnly)
				}
				value := replaceTerms(e.fields[edit.Field], sources, edit.Target)
				doc, err := frontmatter.Parse(e.data)
				if err != nil {
					return err
				}
				if err := doc.SetPreservingComments(edit.Field, value); err != nil {
					return fmt.Errorf("%s: %w", e.ref.Path, err)
				}
				files[e.ref.Path] = doc.Bytes()
				e.fields[edit.Field] = value
				if first.Path == "" {
					first = e.ref
				}
			}
			index := validate.NewIndex(c.Fields)
			for _, e := range entries {
				index.Add(e.ref.Path, e.fields)
			}
			for _, e := range entries {
				if _, changed := files[e.ref.Path]; !changed {
					continue
				}
				if issues := validate.Entry(c.Fields, e.fields, e.ref.Path, index); len(
					issues,
				) > 0 {
					return fmt.Errorf("%s: %s", e.ref.Path, issues[0].Message)
				}
			}
			name := uniqueDraftName(taxonomyDraftPrefix+slugify(c.Name+"-"+edit.Field), drafts)
			tip, err := repo.SaveDraft(
				ctx,
				name,
				gitsync.Change{
					From:    rev,
					Files:   files,
					Message: "Update " + edit.Field + " terms",
					Author:  author,
				},
			)
			if err != nil {
				return conflictErr(err, first.Path)
			}
			out = DraftRef{Name: name, Rev: tip, Entry: first}
			changedFiles = len(files)
			return nil
		},
	)
	if err == nil {
		s.recordActivity(siteID, "save", &out.Entry, out.Name, changedFiles)
	}
	return out, err
}

func replaceTerms(value any, sources map[string]bool, target string) any {
	list, ok := value.([]any)
	if !ok {
		return target
	}
	hasTarget := slices.ContainsFunc(
		list,
		func(v any) bool { term, ok := v.(string); return ok && term == target },
	)
	out := make([]any, 0, len(list))
	inserted := false
	for _, item := range list {
		term, ok := item.(string)
		if ok && (term == target || sources[term]) {
			if !inserted && (term == target || !hasTarget) {
				out = append(out, target)
				inserted = true
			}
			continue
		}
		out = append(out, item)
	}
	return out
}
