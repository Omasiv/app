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
	if len(s.Collections) == 0 {
		parts = append(parts, "every collection")
	} else {
		parts = append(parts, "collections "+strings.Join(s.Collections, ", "))
	}
	if len(s.Tags) > 0 {
		parts = append(parts, "tags "+strings.Join(s.Tags, ", "))
	}
	return "This map draws from " + strings.Join(parts, "; ") + "."
}

// escapeLinkText backslash-escapes the brackets that would end a Markdown link label.
func escapeLinkText(s string) string {
	r := strings.NewReplacer("[", `\[`, "]", `\]`)
	return r.Replace(s)
}
