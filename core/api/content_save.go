package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/webxsid/pressroom/core/frontmatter"
	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

// The commit author when a site has no account. One place, so a rename of
// the codename finds it.
const (
	defaultAuthorName  = "Pressroom"
	defaultAuthorEmail = "pressroom@localhost"
)

// EntryEdit is a save from the editor.
type EntryEdit struct {
	Ref    EntryRef       `json:"ref"`              // Path "" when New
	Base   string         `json:"base"`             // Entry.Base as opened; "" when New
	New    bool           `json:"new,omitempty"`    // create a new entry
	Slug   string         `json:"slug,omitempty"`   // New only: the new file's slug
	Fields map[string]any `json:"fields"`           // values to set; keys not here are kept
	Delete []string       `json:"delete,omitempty"` // keys to remove
	Body   *string        `json:"body,omitempty"`   // nil = unchanged
}

// DraftRef names a draft and the entry it holds.
type DraftRef struct {
	Name  string   `json:"name"` // "<collection>/<slug>"
	Rev   string   `json:"rev"`  // the draft's tip after the save
	Entry EntryRef `json:"entry"`
}

// SaveResult is what SaveDraft did.
type SaveResult struct {
	Draft   DraftRef `json:"draft"`
	Changed bool     `json:"changed"` // false: nothing differed, no commit was made
}

// SaveDraft writes an edit to the entry's draft branch, starting the draft
// if it has none. Only the edited keys' lines and the body change; a save
// that changes nothing makes no commit. If the draft or the file on the
// publish branch changed since the entry was opened, it is ErrConflict and
// nothing is written: reload and edit again.
func (s *Service) SaveDraft(ctx context.Context, siteID string, e EntryEdit) (SaveResult, error) {
	s.mu.Lock()
	site, ok := s.sites[siteID]
	var acc *Account
	if a, found := s.accounts[site.AccountID]; found {
		acc = &a
	} else {
		acc = localAuthorAccount(site)
	}
	s.mu.Unlock()
	if !ok {
		return SaveResult{}, ErrNotFound
	}
	var out SaveResult
	err := s.withSiteRepo(
		siteID,
		"save draft",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			c, err := findCollection(site, e.Ref.Collection)
			if err != nil {
				return err
			}
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			var p, name, base string
			var src []byte
			if e.New {
				if p, name, err = s.newEntryPath(c, e.Slug, e.Fields, site, drafts); err != nil {
					return err
				}
			} else {
				if p, err = checkEntryPath(c, e.Ref.Path); err != nil {
					return err
				}
				if src, name, base, err = openForSave(repo, c, p, e.Base, mainRev, site, drafts); err != nil {
					return err
				}
			}
			if strings.EqualFold(path.Ext(p), ".mdx") {
				return ErrReadOnly
			}
			data, err := applyEdit(c, src, e)
			if err != nil {
				return err
			}
			out.Draft = DraftRef{
				Name:  name,
				Rev:   base,
				Entry: EntryRef{Collection: c.Name, Path: p},
			}
			if !e.New && bytes.Equal(data, src) {
				if base == "" {
					out.Draft.Rev = e.Base
				}
				return nil
			}
			verb := "Update "
			if e.New {
				verb = "Create "
			}
			from := ""
			if base == "" && !e.New {
				from = e.Base // opened from main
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

// openForSave reads the entry as the editor opened it and decides which
// draft the save goes to. base is the draft's tip to continue, or "" to
// start a draft from the publish branch.
func openForSave(
	repo *gitsync.Repo,
	c schema.Collection,
	p, opened, mainRev string,
	site fs.FS,
	drafts []draftView,
) (src []byte, name, base string, err error) {
	if opened == "" {
		return nil, "", "", errors.New(
			"the entry's base revision is required; open the entry first",
		)
	}
	if d, ok := draftFor(drafts, p); ok {
		if opened != d.info.Rev {
			// Opened from main or an older draft tip; the draft has moved on.
			return nil, "", "", &ConflictError{
				Kind: ConflictStale,
				Path: p,
				Msg:  "draft " + d.info.Name + " changed since it was opened; reload it",
			}
		}
		src, err = fs.ReadFile(d.fs, p)
		if errors.Is(err, fs.ErrNotExist) {
			return nil, "", "", fmt.Errorf("entry %s: %w", p, ErrNotFound)
		}
		return src, d.info.Name, d.info.Rev, err
	}
	src, err = fs.ReadFile(site, p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, "", "", fmt.Errorf("entry %s: %w", p, ErrNotFound)
	}
	if err != nil {
		return nil, "", "", err
	}
	if opened != mainRev {
		// The file must be the same as when it was opened.
		then, err := repo.FS(opened)
		if err != nil {
			return nil, "", "", &ConflictError{
				Kind: ConflictPath,
				Path: p,
				Msg:  p + " changed on the publish branch",
			}
		}
		old, err := fs.ReadFile(then, p)
		if err != nil || !bytes.Equal(old, src) {
			return nil, "", "", &ConflictError{
				Kind: ConflictPath,
				Path: p,
				Msg:  p + " changed on the publish branch",
			}
		}
	}
	paths, err := mainEntryPaths(site, c)
	if err != nil {
		return nil, "", "", err
	}
	name = uniqueDraftName(draftNames(c.Name, append(paths, p))[p], drafts)
	return src, name, "", nil
}

// newEntryPath is the path for a new entry from the collection's filename
// pattern, refused with ErrExists if the file exists on the publish branch
// or in a draft.
func (s *Service) newEntryPath(
	c schema.Collection,
	slug string,
	fields map[string]any,
	site fs.FS,
	drafts []draftView,
) (p, name string, err error) {
	slug = slugify(slug)
	pattern := c.Filename
	if pattern == "" {
		pattern = "{slug}.md"
	}
	now := s.now()
	file := strings.NewReplacer(
		"{slug}",
		slug,
		"{year}",
		now.Format("2006"),
		"{month}",
		now.Format("01"),
		"{day}",
		now.Format("02"),
		"{hour}",
		now.Format("15"),
		"{minute}",
		now.Format("04"),
		"{second}",
		now.Format("05"),
	).Replace(pattern)
	// Any other token names a field ("{updatedAt}", "{fields.title}"): its value, as a slug.
	var missing []string
	file = fieldToken.ReplaceAllStringFunc(file, func(tok string) string {
		key := strings.TrimPrefix(tok[1:len(tok)-1], "fields.")
		v, ok := fields[key]
		if !ok || v == nil || fmt.Sprint(v) == "" {
			missing = append(missing, key)
			return tok
		}
		return slugify(fmt.Sprint(v))
	})
	if len(missing) > 0 {
		return "", "", fmt.Errorf(
			"the file name is made from %s; fill in %s first",
			strings.Join(missing, ", "),
			strings.Join(missing, ", "),
		)
	}
	if p, err = checkEntryPath(c, collectionDir(c)+file); err != nil {
		return "", "", fmt.Errorf(
			"the collection's filename pattern %q does not make an entry path: %w",
			pattern,
			err,
		)
	}
	if _, err := fs.Stat(site, p); err == nil {
		return "", "", fmt.Errorf("%w: %s", ErrExists, p)
	}
	if _, ok := draftFor(drafts, p); ok {
		return "", "", fmt.Errorf("%w: %s (in a draft)", ErrExists, p)
	}
	return p, uniqueDraftName(draftName(c.Name, entrySlug(p)), drafts), nil
}

var fieldToken = regexp.MustCompile(`\{[^{}]+\}`)

// mainEntryPaths lists the entry paths of c on the publish branch.
func mainEntryPaths(site fs.FS, c schema.Collection) ([]string, error) {
	list, err := listEntries(site, c, nil, maxEntries)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(list.Entries))
	for i, e := range list.Entries {
		out[i] = e.Ref.Path
	}
	return out, nil
}

// uniqueDraftName adds "-2", "-3"... while another draft has the name.
func uniqueDraftName(name string, drafts []draftView) string {
	taken := map[string]bool{}
	for _, d := range drafts {
		taken[d.info.Name] = true
	}
	out := name
	for n := 2; taken[out]; n++ {
		out = fmt.Sprintf("%s-%d", name, n)
	}
	return out
}

// applyEdit patches src (nil for a new entry) with the edit.
func applyEdit(c schema.Collection, src []byte, e EntryEdit) ([]byte, error) {
	var doc *frontmatter.Doc
	var err error
	if src == nil {
		format := frontmatter.YAML
		if c.Format == schema.TOMLFrontmatter {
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
	if err := patchFields(doc, c.Fields, e.Fields, e.Delete, true); err != nil {
		return nil, err
	}
	if e.Body != nil {
		doc.SetBody([]byte(*e.Body))
	}
	// A new file with nothing but a body (a "raw" collection, like notes) has no front matter block.
	if src == nil && len(doc.Keys()) == 0 && e.Body != nil {
		return []byte(*e.Body), nil
	}
	return doc.Bytes(), nil
}

// fieldDoc is a file whose top-level keys can be edited: a frontmatter
// block or a data file.
type fieldDoc interface {
	Fields() map[string]any
	Set(key string, v any) error
	Delete(key string) error
}

// patchFields sets the edited fields and deletes the deleted ones, skipping
// values unchanged as the interface saw them. hasBody: a markdown field
// named body is the file body, not a key.
func patchFields(
	doc fieldDoc,
	schemaFields []schema.Field,
	fields map[string]any,
	del []string,
	hasBody bool,
) error {
	types := map[string]schema.FieldType{}
	var order []string
	for _, f := range schemaFields {
		types[f.Name] = f.Type
		order = append(order, f.Name)
	}
	current := doc.Fields()
	for _, k := range fieldOrder(order, fields) {
		if hasBody && k == "body" && types[k] == schema.Markdown {
			continue // the body field is the file body
		}
		if old, ok := current[k]; ok && sameOverJSON(old, fields[k]) {
			continue // unchanged as the interface saw it (e.g. an integer past 2^53)
		}
		if err := doc.Set(k, fieldValue(fields[k], types[k])); err != nil {
			return fmt.Errorf("field %q: %w", k, err)
		}
	}
	for _, k := range del {
		if err := doc.Delete(k); err != nil {
			return fmt.Errorf("field %q: %w", k, err)
		}
	}
	return nil
}

// sameOverJSON reports whether a and b are equal after both cross JSON, as
// values do on their way to and from the interface.
func sameOverJSON(a, b any) bool {
	ja, err1 := json.Marshal(a)
	jb, err2 := json.Marshal(b)
	if err1 != nil || err2 != nil {
		return false
	}
	var va, vb any
	if json.Unmarshal(ja, &va) != nil || json.Unmarshal(jb, &vb) != nil {
		return false
	}
	ja, _ = json.Marshal(va)
	jb, _ = json.Marshal(vb)
	return bytes.Equal(ja, jb)
}

// fieldOrder is the schema's fields first, then any others sorted.
func fieldOrder(schemaOrder []string, fields map[string]any) []string {
	var out, rest []string
	seen := map[string]bool{}
	for _, k := range schemaOrder {
		if _, ok := fields[k]; ok && !seen[k] {
			out = append(out, k)
			seen[k] = true
		}
	}
	for k := range fields {
		if !seen[k] {
			rest = append(rest, k)
		}
	}
	sort.Strings(rest)
	return append(out, rest...)
}

// fieldValue turns a value from the interface into what frontmatter writes:
// a date field's text unquoted, a whole JSON number as an integer.
func fieldValue(v any, t schema.FieldType) any {
	switch x := v.(type) {
	case string:
		if t == schema.Date || t == schema.DateTime {
			return frontmatter.Plain(x)
		}
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1<<53 {
			return int64(x)
		}
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = fieldValue(e, "")
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[k] = fieldValue(e, "")
		}
		return out
	}
	return v
}

// commitAuthor is who a save is recorded as.
func commitAuthor(a *Account, now time.Time) gitsync.Author {
	au := hostAuthor(a, now)
	if a != nil && a.AuthorName != "" {
		au.Name = a.AuthorName
	}
	if a != nil && a.AuthorEmail != "" {
		au.Email = a.AuthorEmail
	}
	// Whatever the accounts file holds, the author line stays well formed.
	au.Name, au.Email = safeAuthor(au.Name), safeAuthor(au.Email)
	return au
}

func safeAuthor(v string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == '<' || r == '>' || unicode.IsControl(r) {
			return -1
		}
		return r
	}, v))
}

// hostAuthor is the commit author a host account gets by default.
func hostAuthor(a *Account, now time.Time) gitsync.Author {
	switch {
	case a == nil:
		return gitsync.Author{Name: defaultAuthorName, Email: defaultAuthorEmail, When: now}
	case a.Auth == AuthGitHubApp && a.RemoteID != "":
		return gitsync.Author{
			Name:  a.Username,
			Email: a.RemoteID + "+" + a.Username + "@users.noreply.github.com",
			When:  now,
		}
	case a.Auth == AuthGitLab && a.RemoteID != "":
		return gitsync.Author{
			Name:  a.Username,
			Email: a.RemoteID + "-" + a.Username + "@users.noreply.gitlab.com",
			When:  now,
		}
	}
	name := a.Username
	if name == "" {
		name = a.Label
	}
	return gitsync.Author{Name: name, Email: name + "@" + a.Host, When: now}
}
