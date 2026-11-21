package api

import (
	"errors"
	"io/fs"
	"regexp"

	"github.com/webxsid/pressroom/core/frontmatter"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
	"github.com/webxsid/pressroom/core/validate"
)

// FieldIssue is a rule a field's value breaks (ADR 0033).
type FieldIssue = validate.Issue

// hasRules says whether any field (or object sub-field) has a rule to check.
func hasRules(fields []schema.Field) bool {
	for _, f := range fields {
		if f.Required || f.Min != nil || f.Max != nil || f.Pattern != "" || f.Unique {
			return true
		}
		if f.Type == schema.Object && hasRules(f.Fields) {
			return true
		}
	}
	return false
}

func hasUnique(fields []schema.Field) bool {
	for _, f := range fields {
		if f.Unique || f.Type == schema.Object && hasUnique(f.Fields) {
			return true
		}
	}
	return false
}

// readValues reads an entry file's frontmatter values from fsys.
func readValues(fsys fs.FS, p string) (map[string]any, bool) {
	data, err := fs.ReadFile(fsys, p)
	if err != nil {
		return nil, false
	}
	vals, err := validationValues(data)
	if err != nil {
		return nil, false
	}
	return vals, true
}

// validationValues are the values the rules check: the front matter, plus the
// file body under "body", because a markdown field named "body" is the file's
// body and not a front matter key (so it must not be reported as missing).
func validationValues(data []byte) (map[string]any, error) {
	doc, err := frontmatter.Parse(data)
	if err != nil {
		return nil, err
	}
	vals := make(map[string]any, len(doc.Fields())+1)
	for k, v := range doc.Fields() {
		vals[k] = v
	}
	vals["body"] = string(doc.Body())
	return vals, nil
}

// entryIssue is an issue with the entry it is in.
type entryIssue struct {
	Ref   EntryRef
	Title string
	Issue FieldIssue
}

// collectionIssues checks the entries of one collection listing. read gives an
// entry's values; only (nil = all) picks the entries to report on. Values are
// read from the files, not the list summaries, which cut long text. The unique
// rule compares every entry listed, whether or not it is reported. unread
// counts entries whose file could not be read.
func collectionIssues(
	c schema.Collection,
	list EntryList,
	read func(path string) (map[string]any, bool),
	only func(path string) bool,
) (issues []entryIssue, unread int) {
	if !hasRules(c.Fields) {
		return nil, 0
	}
	values := map[string]map[string]any{}
	var idx *validate.Index
	if hasUnique(c.Fields) {
		idx = validate.NewIndex(c.Fields)
	}
	for _, e := range list.Entries {
		v, ok := read(e.Ref.Path)
		if !ok {
			unread++
			continue
		}
		values[e.Ref.Path] = v
		if idx != nil {
			idx.Add(e.Ref.Path, v)
		}
	}
	for _, e := range list.Entries {
		v, ok := values[e.Ref.Path]
		if !ok || only != nil && !only(e.Ref.Path) {
			continue
		}
		for _, is := range validate.Entry(c.Fields, v, e.Ref.Path, idx) {
			issues = append(
				issues,
				entryIssue{
					Ref:   EntryRef{Collection: c.Name, Path: e.Ref.Path},
					Title: e.Title,
					Issue: is,
				},
			)
		}
	}
	return issues, unread
}

// ValidateEntry checks an entry as it would be after the edit, against the
// rules of its fields, without saving anything. The unique rule compares the
// collection's other entries, drafts included. No network. The edit applies to
// the entry's draft if it has one, else its published file; a new entry is
// checked as the file it would be.
func (s *Service) ValidateEntry(siteID string, e EntryEdit) ([]FieldIssue, error) {
	out := []FieldIssue{}
	err := s.withSiteRepo(
		siteID,
		"validate entry",
		func(repo *gitsync.Repo, _ string, site fs.FS) error {
			c, err := findCollection(site, e.Ref.Collection)
			if err != nil {
				return err
			}
			if !hasRules(c.Fields) {
				return nil
			}
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			var p string
			var src []byte
			if e.New {
				if p, _, err = s.newEntryPath(c, e.Slug, e.Fields, site, drafts); err != nil {
					return err
				}
			} else {
				if p, err = checkEntryPath(c, e.Ref.Path); err != nil {
					return err
				}
				from := site
				if d, ok := draftFor(drafts, p); ok {
					from = d.fs
				}
				if src, err = fs.ReadFile(from, p); err != nil && !errors.Is(err, fs.ErrNotExist) {
					return err
				}
			}
			data, err := applyEdit(c, src, e)
			if err != nil {
				return err
			}
			vals, err := validationValues(data)
			if err != nil {
				return err
			}
			var idx *validate.Index
			if hasUnique(c.Fields) {
				list, err := listEntries(site, c, drafts, maxEntries)
				if err != nil {
					return err
				}
				idx = validate.NewIndex(c.Fields)
				for _, other := range list.Entries {
					if other.Ref.Path == p {
						continue
					}
					from := site
					if d, ok := draftFor(drafts, other.Ref.Path); ok {
						from = d.fs
					}
					if v, ok := readValues(from, other.Ref.Path); ok {
						idx.Add(other.Ref.Path, v)
					}
				}
			}
			out = append(out, validate.Entry(c.Fields, vals, p, idx)...)
			return nil
		},
	)
	return out, err
}

// PatternTest is what TestPattern found.
type PatternTest struct {
	Valid   bool   `json:"valid"`   // the pattern compiles (Go's RE2 syntax)
	Matches bool   `json:"matches"` // the sample matches it as a whole, as the pattern rule does
	Error   string `json:"error,omitempty"`
}

// TestPattern tries a pattern on a sample value with the engine the pattern
// rule uses, so Settings can show what a rule will do before it is saved.
func TestPattern(pattern, sample string) PatternTest {
	re, err := regexp.Compile(`^(?:` + pattern + `)$`)
	if err != nil {
		return PatternTest{Error: err.Error()}
	}
	return PatternTest{Valid: true, Matches: re.MatchString(sample)}
}

// TestPattern is the service method behind the Settings pattern tester.
func (s *Service) TestPattern(pattern, sample string) PatternTest {
	return TestPattern(pattern, sample)
}
