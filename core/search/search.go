// Package search finds entries and tags on a site as the editor sees it: the publish branch with each entry's draft
// applied (ADR 0064). It takes one snapshot, so it never mixes two states of the site.
package search

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/schema"
)

// Kinds of hit.
const (
	KindEntry = "entry" // the query matches an entry's title or body
	KindTag   = "tag"   // the query matches a tag of an entry
)

const (
	// MaxQueryRunes is the longest query accepted.
	MaxQueryRunes = 200
	// DefaultLimit and MaxLimit bound the hits returned.
	DefaultLimit = 30
	MaxLimit     = 100
	// snippetRunes is how much of an entry's body a hit shows.
	snippetRunes = 180
)

// ErrQuery is a query this package refuses: too long, or a kind it does not know. It wraps no other error, so the
// bridge maps it to "invalid".
var ErrQuery = errors.New("search: invalid query")

// Query is what to find. Text is literal, matched without regard to case. Kinds limits the hits to some kinds; empty
// means all. Limit is the most hits returned; 0 means DefaultLimit.
type Query struct {
	Text  string
	Kinds []string
	Limit int
}

// Hit is one match.
type Hit struct {
	Kind       string
	Title      string
	Snippet    string // entry hits only: the start of the body
	Ref        content.Ref
	Collection string // tag hits: the entry's collection
	Field      string // tag hits: the field the tag is in
	Draft      bool   // the entry has a draft that changes it
	Score      int
}

// Coverage says whether every entry of the site was searched. When it is not, Skipped counts the entries left out and
// Reason says why, so a missing hit is not mistaken for no match.
type Coverage struct {
	Complete bool
	Skipped  int
	Reason   string
}

// Page is the ranked hits and what was searched.
type Page struct {
	Hits     []Hit
	Coverage Coverage
}

// Reasons coverage can give.
const (
	ReasonLimit  = "entry limit reached"
	ReasonUnread = "entries could not be read"
)

// Run searches the site at snap for q.
func Run(ctx context.Context, snap content.Snapshot, q Query) (Page, error) {
	text := strings.TrimSpace(q.Text)
	if utf8.RuneCountInString(text) > MaxQueryRunes {
		return Page{}, fmt.Errorf("%w: longer than %d characters", ErrQuery, MaxQueryRunes)
	}
	for _, k := range q.Kinds {
		if k != KindEntry && k != KindTag {
			return Page{}, fmt.Errorf("%w: unknown kind %q", ErrQuery, k)
		}
	}
	limit := q.Limit
	if limit <= 0 {
		limit = DefaultLimit
	}
	limit = min(limit, MaxLimit)

	out := Page{Hits: []Hit{}, Coverage: Coverage{Complete: true}}
	if text == "" {
		return out, nil
	}
	needle := strings.ToLower(text)
	include := func(kind string) bool { return len(q.Kinds) == 0 || slices.Contains(q.Kinds, kind) }

	sch, err := schema.Load(snap.Main)
	if err != nil {
		return Page{}, err
	}
	seenTags := map[string]bool{}
	for _, c := range sch.Collections {
		if err := ctx.Err(); err != nil {
			return Page{}, err
		}
		list, err := content.Entries(snap, c, content.MaxEntries)
		if err != nil {
			return Page{}, err
		}
		if list.Truncated {
			out.Coverage = Coverage{Complete: false, Reason: ReasonLimit}
		}
		for _, row := range list.Entries {
			if err := ctx.Err(); err != nil {
				return Page{}, err
			}
			if row.Pending != "" {
				// A draft deletes this entry: it is shown on the publish branch only, and is not searched here.
				continue
			}
			e, err := content.Open(snap, c, row.Ref.Path)
			if err != nil {
				out.Coverage.Complete = false
				out.Coverage.Skipped++
				out.Coverage.Reason = ReasonUnread
				continue
			}
			// The title is read from the opened entry: a listing titles an entry by its slug when its file is not yet on the
			// device, and the search has the file now.
			title := content.TitleOf(e.Fields, row.Slug)
			if include(KindEntry) {
				if score := entryScore(needle, e.Body, title); score > 0 {
					out.Hits = append(out.Hits, Hit{
						Kind: KindEntry, Title: title, Snippet: snippet(e.Body),
						Ref: row.Ref, Draft: row.HasDraft, Score: score,
					})
				}
			}
			if include(KindTag) {
				for _, tag := range tagsOf(c, e.Fields) {
					if !strings.Contains(strings.ToLower(tag.value), needle) {
						continue
					}
					id := c.Name + "\x00" + row.Ref.Path + "\x00" + tag.field + "\x00" + tag.value
					if seenTags[id] {
						continue
					}
					seenTags[id] = true
					out.Hits = append(out.Hits, Hit{
						Kind: KindTag, Title: tag.value, Ref: row.Ref,
						Collection: c.Name, Field: tag.field, Draft: row.HasDraft, Score: 2,
					})
				}
			}
		}
	}
	slices.SortStableFunc(out.Hits, func(a, b Hit) int {
		if a.Score != b.Score {
			return b.Score - a.Score
		}
		if n := strings.Compare(a.Ref.Path, b.Ref.Path); n != 0 {
			return n
		}
		return strings.Compare(a.Kind, b.Kind)
	})
	if len(out.Hits) > limit {
		out.Hits = out.Hits[:limit]
	}
	return out, nil
}

// entryScore ranks an entry for needle (lowercase): 5 for an exact title, 4 for a title prefix, 3 for a title
// containing it, 1 for a body containing it, 0 for no match.
func entryScore(needle, body, title string) int {
	lt := strings.ToLower(title)
	switch {
	case lt == needle:
		return 5
	case strings.HasPrefix(lt, needle):
		return 4
	case strings.Contains(lt, needle):
		return 3
	case strings.Contains(strings.ToLower(body), needle):
		return 1
	}
	return 0
}

// snippet is the start of an entry's body on one line.
func snippet(body string) string {
	s := strings.Join(strings.Fields(body), " ")
	if utf8.RuneCountInString(s) <= snippetRunes {
		return s
	}
	return string([]rune(s)[:snippetRunes]) + "…"
}

type tag struct{ field, value string }

// tagsOf is the tags of an entry: the values of its list fields of strings, each once.
func tagsOf(c schema.Collection, fields map[string]any) []tag {
	var out []tag
	for _, f := range c.Fields {
		if f.Type != schema.List || (f.Of != "" && f.Of != schema.String) {
			continue
		}
		switch values := fields[f.Name].(type) {
		case []any:
			for _, v := range values {
				if s, ok := v.(string); ok {
					if t := (tag{f.Name, s}); !slices.Contains(out, t) {
						out = append(out, t)
					}
				}
			}
		case string:
			out = append(out, tag{f.Name, values})
		}
	}
	return out
}
