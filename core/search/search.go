// Package search finds the entries of a site by title, text and tags, as the editor sees it: the publish branch with each
// entry's draft applied (ADR 0064, 0233). It takes one snapshot, so it never mixes two states of the site.
package search

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

const (
	// MaxQueryRunes is the longest query accepted.
	MaxQueryRunes = 200
	// DefaultLimit and MaxLimit bound the hits returned.
	DefaultLimit = 30
	MaxLimit     = 100
	// snippetRunes is how much of an entry's body a hit shows.
	snippetRunes = 180
	// snippetLead is how much of it comes before the match, so that the match shows in a short row.
	snippetLead = 30
)

// ErrQuery is a query this package refuses, as too long. It wraps no other error, so the bridge maps it to "invalid".
var ErrQuery = errors.New("search: invalid query")

// Query is what to find. Text is literal, matched without regard to case. Limit is the most hits returned; 0 means
// DefaultLimit. With a Collection, only its entries are searched, and every hit is returned.
type Query struct {
	Text       string
	Collection string
	Limit      int
}

// Hit is one entry that matches, once, however many ways it does.
type Hit struct {
	Title   string
	Snippet string // the text around the match, or the start of the body
	Ref     content.Ref
	Tags    []string // the tags that match
	Draft   bool     // the entry has a draft that changes it
	Score   int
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
	More     bool // there are hits over the limit
}

// Reasons coverage can give.
const (
	ReasonLimit  = "entry limit reached"
	ReasonUnread = "entries could not be read"
	// ReasonNotLocal: entries are not on this device, and the snapshot does not fetch.
	ReasonNotLocal = "entries are not on this device"
)

func (q Query) check() error {
	if utf8.RuneCountInString(strings.TrimSpace(q.Text)) > MaxQueryRunes {
		return fmt.Errorf("%w: longer than %d characters", ErrQuery, MaxQueryRunes)
	}
	return nil
}

// Run searches the site at snap for q.
func Run(ctx context.Context, snap content.Snapshot, q Query) (Page, error) {
	text := strings.TrimSpace(q.Text)
	if err := q.check(); err != nil {
		return Page{}, err
	}
	limit := q.limit()

	out := Page{Hits: []Hit{}, Coverage: Coverage{Complete: true}}
	if text == "" {
		return out, nil
	}
	needle := strings.ToLower(text)

	sch, err := schema.Load(snap.Main)
	if err != nil {
		return Page{}, err
	}
	for _, c := range sch.Collections {
		if q.Collection != "" && c.Name != q.Collection {
			continue
		}
		if err := ctx.Err(); err != nil {
			return Page{}, err
		}
		list, err := content.Entries(snap, c, content.MaxEntries)
		if err != nil {
			return Page{}, err
		}
		if list.Truncated {
			out.Coverage.Complete = false
			if out.Coverage.Reason == "" {
				out.Coverage.Reason = ReasonLimit
			}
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
				if out.Coverage.Reason != ReasonNotLocal {
					out.Coverage.Reason = ReasonUnread
				}
				if errors.Is(err, repo.ErrBlobNotLocal) {
					out.Coverage.Reason = ReasonNotLocal
				}
				continue
			}
			// The title is read from the opened entry: a listing titles an entry by its slug when its file is not yet on the
			// device, and the search has the file now.
			title := content.TitleOf(e.Fields, row.Slug)
			tags := matchingTags(needle, c, e.Fields)
			score := entryScore(needle, e.Body, title)
			if len(tags) > 0 {
				score = max(score, tagScore)
			}
			if score > 0 {
				out.Hits = append(out.Hits, Hit{
					Title: title, Snippet: snippet(e.Body, needle), Ref: content.Ref{Collection: c.Name, Path: row.Ref.Path},
					Tags: tags, Draft: row.HasDraft, Score: score,
				})
			}
		}
	}
	slices.SortStableFunc(out.Hits, func(a, b Hit) int {
		if a.Score != b.Score {
			return b.Score - a.Score
		}
		return strings.Compare(a.Ref.Path, b.Ref.Path)
	})
	if q.Collection == "" && len(out.Hits) > limit {
		out.Hits, out.More = out.Hits[:limit], true
	}
	return out, nil
}

// tagScore ranks a matching tag: under a title, over the body.
const tagScore = 2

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

// snippet is the body around the first place of needle (lowercase), or its start, on one line.
func snippet(body, needle string) string {
	text := []rune(strings.Join(strings.Fields(body), " "))
	start := 0
	// Lowercasing goes rune by rune, so a place in the one text is the same place in the other.
	if low := strings.ToLower(string(text)); strings.Contains(low, needle) {
		start = utf8.RuneCountInString(low[:strings.Index(low, needle)])
	}
	if start <= snippetLead {
		start = 0
	} else {
		start -= snippetLead
		// From the start of a word, when one is near.
		if i := slices.Index(text[start:start+snippetLead], ' '); i >= 0 {
			start += i + 1
		}
	}
	end := min(start+snippetRunes, len(text))
	out := string(text[start:end])
	if start > 0 {
		out = "…" + out
	}
	if end < len(text) {
		out += "…"
	}
	return out
}

// matchingTags is the entry's tags that have needle (lowercase): the values of its list fields of strings, each once.
func matchingTags(needle string, c schema.Collection, fields map[string]any) []string {
	out := []string{}
	add := func(v any) {
		if s, ok := v.(string); ok && strings.Contains(strings.ToLower(s), needle) && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	for _, f := range c.Fields {
		if f.Type != schema.List || (f.Of != "" && f.Of != schema.String) {
			continue
		}
		if list, ok := fields[f.Name].([]any); ok {
			for _, v := range list {
				add(v)
			}
		} else {
			add(fields[f.Name])
		}
	}
	return out
}
