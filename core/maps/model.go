// Package maps is the map file of a mind map: its nodes, edges, scope and the author's annotations, kept in
// maps/<id>/map.yml on the publish branch (ADR 0059).
package maps

import (
	"net/url"
	"strings"
)

// SupportedVersion is the only map.yml version this build reads and writes.
const SupportedVersion = 1

// MaxNodes bounds the nodes of one map.
const MaxNodes = 500

// NodeType says what a node points at.
type NodeType string

const (
	Entry  NodeType = "entry"  // a content entry of the site
	Tag    NodeType = "tag"    // a tag
	URL    NodeType = "url"    // an external address
	Plan   NodeType = "plan"   // a note the author writes on the map
	Note   NodeType = "note"   // a Library note; read from maps made elsewhere, not created here yet
	Saved  NodeType = "saved"  // a saved Library item; as Note
	Reader NodeType = "reader" // a Reader item; as Note
)

// Node is a point on a map. Key is the stable identity; Title is a label only, kept as the last known title so a
// missing node stays readable.
type Node struct {
	Key   string   `json:"key"   yaml:"key"`
	Type  NodeType `json:"type"  yaml:"type"`
	Title string   `json:"title" yaml:"title"`
	Note  string   `json:"note"  yaml:"note,omitempty"`
	Color string   `json:"color" yaml:"color,omitempty"`
	URL   string   `json:"url"   yaml:"url,omitempty"`
}

// EdgeKind says how two nodes are connected.
type EdgeKind string

const (
	KindLink     EdgeKind = "link"      // one entry links to the other
	KindNoteLink EdgeKind = "note-link" // one Library note links to another; read, not created here yet
	KindRelation EdgeKind = "relation"  // the entries share a relation
	KindTag      EdgeKind = "tag"       // both carry a tag
	KindManual   EdgeKind = "manual"    // the author drew it
)

// Edge connects two nodes. Reason is shown to the author for discovered edges; Label is an optional author annotation.
type Edge struct {
	From   string   `json:"from"   yaml:"from"`
	To     string   `json:"to"     yaml:"to"`
	Kind   EdgeKind `json:"kind"   yaml:"kind"`
	Reason string   `json:"reason" yaml:"reason,omitempty"`
	Label  string   `json:"label"  yaml:"label,omitempty"`
}

// Scope says which content a map is drawn from. Collections are the site's collection names; Tags are tags; Seeds are
// node keys (for example "entry:<path>") the map starts from.
type Scope struct {
	Collections []string `json:"collections" yaml:"collections"`
	Tags        []string `json:"tags"        yaml:"tags"`
	Seeds       []string `json:"seeds"       yaml:"seeds"`
}

// EntryKey is the key of a content entry, by its path in the site.
func EntryKey(path string) string {
	return "entry:" + path
}

// TagKey is the key of a tag, lowercased and trimmed.
func TagKey(tag string) string {
	return "tag:" + strings.ToLower(strings.TrimSpace(tag))
}

// ID identifies an edge by (from, to, kind).
func (e Edge) ID() string {
	return e.From + "|" + e.To + "|" + string(e.Kind)
}

// Position is a node's place on the canvas.
type Position struct {
	X float64 `json:"x" yaml:"x"`
	Y float64 `json:"y" yaml:"y"`
}

// URLKey normalizes raw to lowercase scheme and host, without fragment or trailing slash, and returns its identity.
func URLKey(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "url:" + strings.TrimSuffix(strings.TrimSpace(raw), "/")
	}
	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)
	u.Fragment = ""
	u.RawFragment = ""
	u.Path = strings.TrimSuffix(u.Path, "/")
	u.RawPath = strings.TrimSuffix(u.RawPath, "/")
	// '|' separates the parts of an edge ID, so it is percent-encoded here.
	return "url:" + strings.ReplaceAll(u.String(), "|", "%7C")
}

// PlanKey is the identity of a plan node the map owns.
func PlanKey(id string) string {
	return "plan:" + id
}

// NoteKey is the identity of a Library note.
func NoteKey(id string) string {
	return "note:" + id
}

// SavedKey is the identity of a saved Library item.
func SavedKey(id string) string {
	return "saved:" + id
}

// ReaderKey is the identity of a Reader item within a feed.
func ReaderKey(src, item string) string {
	return "reader:" + src + ":" + item
}

// TypeOf returns the node type named by a key's prefix, and false when the prefix is not a node type this build knows.
func TypeOf(key string) (NodeType, bool) {
	prefix, _, found := strings.Cut(key, ":")
	if !found {
		return "", false
	}
	switch t := NodeType(prefix); t {
	case Entry, Tag, URL, Plan, Note, Saved, Reader:
		return t, true
	}
	return "", false
}
