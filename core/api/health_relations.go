package api

import (
	"fmt"
	"io/fs"
	"strings"

	"github.com/webxsid/pressroom/core/schema"
)

// brokenRelations flags relation fields (or lists of them) whose value names
// an entry that is not in the target collection. Relations store the target's
// repository path, so a move or rename of the target breaks them, and they are
// not rewritten (the check is how the editor learns of it). lists holds one
// listing per collection of sch, in order.
func brokenRelations(sch schema.Schema, lists []EntryList) []HealthIssue {
	out := []HealthIssue{}
	paths := map[string]map[string]bool{} // collection -> entry paths
	for i, c := range sch.Collections {
		if i >= len(lists) {
			break
		}
		set := map[string]bool{}
		for _, e := range lists[i].Entries {
			set[e.Ref.Path] = true
		}
		paths[c.Name] = set
	}
	for i, c := range sch.Collections {
		if i >= len(lists) {
			break
		}
		for _, f := range c.Fields {
			if f.Type != schema.Relation && !(f.Type == schema.List && f.Of == schema.Relation) {
				continue
			}
			label := f.Label
			if label == "" {
				label = f.Name
			}
			for _, e := range lists[i].Entries {
				for _, v := range relationValues(e.Fields[f.Name]) {
					if paths[f.To][v] {
						continue
					}
					ref := e.Ref
					ref.Collection = c.Name
					out = append(
						out,
						HealthIssue{
							Check:  "relation",
							Ref:    &ref,
							Title:  e.Title,
							Detail: fmt.Sprintf("%s: %s not found", label, v),
						},
					)
				}
			}
		}
	}
	return out
}

// relationValues are the non-empty paths a relation field holds.
func relationValues(v any) []string {
	var out []string
	add := func(x any) {
		if s, ok := x.(string); ok && strings.TrimSpace(s) != "" {
			out = append(out, strings.TrimSpace(s))
		}
	}
	if list, ok := v.([]any); ok {
		for _, x := range list {
			add(x)
		}
	} else {
		add(v)
	}
	return out
}

// validationIssues reports values that break their field's rules (ADR 0033),
// read from the entries' files, one issue per broken rule.
func validationIssues(site fs.FS, sch schema.Schema, lists []EntryList) []HealthIssue {
	out := []HealthIssue{}
	for i, c := range sch.Collections {
		if i >= len(lists) {
			break
		}
		issues, _ := collectionIssues(
			c,
			lists[i],
			func(p string) (map[string]any, bool) { return readValues(site, p) },
			nil,
		)
		for _, is := range issues {
			ref := is.Ref
			out = append(
				out,
				HealthIssue{
					Check:  "validation",
					Ref:    &ref,
					Title:  is.Title,
					Detail: is.Issue.Message,
				},
			)
		}
	}
	return out
}
