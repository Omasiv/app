package maps

import (
	"bytes"
	"fmt"
	"sort"
	"strings"
)

// RenderIndex writes a map's index.md: the title, purpose, the scope in words
// and a list of the notes the graph draws, each linked to its Library file.
// The output depends only on its inputs, so the same map renders the same bytes.
func RenderIndex(m MapFile, g Graph) []byte {
	var b bytes.Buffer
	title := strings.TrimSpace(m.Title)
	if title == "" {
		title = "Untitled map"
	}
	fmt.Fprintf(&b, "# %s\n\n", title)
	if purpose := strings.TrimSpace(m.Purpose); purpose != "" {
		fmt.Fprintf(&b, "%s\n\n", purpose)
	}
	fmt.Fprintf(&b, "%s\n\n", scopeSentence(m.Scope))

	var notes []GraphNode
	for _, n := range g.Nodes {
		if n.Type == Note {
			notes = append(notes, n)
		}
	}
	sort.SliceStable(notes, func(i, j int) bool { return notes[i].Key < notes[j].Key })

	b.WriteString("## Notes\n\n")
	for _, n := range notes {
		id := strings.TrimPrefix(n.Key, "note:")
		label := strings.TrimSpace(n.Title)
		if label == "" {
			label = id
		}
		fmt.Fprintf(&b, "- [%s](../../notes/%s.md)\n", escapeLinkText(label), id)
	}
	if len(notes) == 0 {
		b.WriteString("No notes on this map yet.\n")
	}
	return b.Bytes()
}

// scopeSentence describes what discovery reads, in words.
func scopeSentence(s Scope) string {
	var parts []string
	for _, site := range s.Sites {
		if len(site.Collections) == 0 {
			parts = append(parts, fmt.Sprintf("site %s (all collections)", site.SiteID))
			continue
		}
		parts = append(
			parts,
			fmt.Sprintf(
				"site %s (collections %s)",
				site.SiteID,
				strings.Join(site.Collections, ", "),
			),
		)
	}
	if s.Library.Notes && s.Library.Saved {
		parts = append(parts, "library notes and saved items")
	} else if s.Library.Notes {
		parts = append(parts, "library notes")
	} else if s.Library.Saved {
		parts = append(parts, "library saved items")
	}
	if len(s.Tags) > 0 {
		parts = append(parts, "tags "+strings.Join(s.Tags, ", "))
	}
	if len(parts) == 0 {
		return "This map draws from nothing yet; it only shows what you add by hand."
	}
	return "This map draws from " + strings.Join(parts, "; ") + "."
}

// escapeLinkText backslash-escapes the brackets that would end a Markdown link label.
func escapeLinkText(s string) string {
	r := strings.NewReplacer("[", `\[`, "]", `\]`)
	return r.Replace(s)
}
