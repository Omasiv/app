// Package maps is the mind maps of the Library: their nodes, edges, scope and the author's annotations, kept in
// maps/<id>/ (ADR 0141). The files are read and written through a Store.
package maps

import (
	"net/url"
	"strings"
)

// SupportedVersion is the only map.yml version this build reads and writes.
const SupportedVersion = 1

// MaxNodes caps the number of nodes a single map may draw.
const MaxNodes = 500

// NodeType classifies a node by the kind of thing it stands for.
type NodeType string

const (
	Entry  NodeType = "entry"
	Note   NodeType = "note"
	Saved  NodeType = "saved"
	Reader NodeType = "reader"
	URL    NodeType = "url"
	Tag    NodeType = "tag"
	Plan   NodeType = "plan"
)

// Node is a point on a map. Key is the stable identity; Title is a label
// only, kept as the last known title so a missing node stays readable.
type Node struct {
	Key   string   `json:"key"   yaml:"key"`
	Type  NodeType `json:"type"  yaml:"type"`
	Title string   `json:"title" yaml:"title"`
	Note  string   `json:"note"  yaml:"note,omitempty"`
	Color string   `json:"color" yaml:"color,omitempty"`
	URL   string   `json:"url"   yaml:"url,omitempty"`
}

// EdgeKind says how an edge was found or whether the author drew it.
type EdgeKind string

const (
	KindLink     EdgeKind = "link"
	KindNoteLink EdgeKind = "note-link"
	KindRelation EdgeKind = "relation"
	KindTag      EdgeKind = "tag"
	KindManual   EdgeKind = "manual"
)

// Edge connects two nodes. Reason is shown to the author for discovered
// edges; Label is an optional author annotation.
type Edge struct {
	From   string   `json:"from"   yaml:"from"`
	To     string   `json:"to"     yaml:"to"`
	Kind   EdgeKind `json:"kind"   yaml:"kind"`
	Reason string   `json:"reason" yaml:"reason,omitempty"`
	Label  string   `json:"label"  yaml:"label,omitempty"`
}

// ID identifies an edge by (from, to, kind).
func (e Edge) ID() string {
	return e.From + "|" + e.To + "|" + string(e.Kind)
}

// Scope says what discovery scans. Empty fields mean "nothing of that kind"
// except SiteScope.Collections, where empty means every collection.
type Scope struct {
	Sites   []SiteScope  `json:"sites"   yaml:"sites"`
	Library LibraryScope `json:"library" yaml:"library"`
	Tags    []string     `json:"tags"    yaml:"tags"`
	// Seeds are node keys (for example "entry:<siteId>:<path>") that the map
	// starts from; they are not titles or raw paths.
	Seeds []string `json:"seeds"   yaml:"seeds"`
}

// SiteScope selects one site; empty Collections means all of them.
type SiteScope struct {
	SiteID      string   `json:"siteId"      yaml:"siteId"`
	Collections []string `json:"collections" yaml:"collections"`
}

// LibraryScope selects which Library areas discovery reads.
type LibraryScope struct {
	Notes bool `json:"notes" yaml:"notes"`
	Saved bool `json:"saved" yaml:"saved"`
}

// Position is a node's place on the canvas.
type Position struct {
	X float64 `json:"x" yaml:"x"`
	Y float64 `json:"y" yaml:"y"`
}

// EntryKey returns the identity of an entry at path within a site.
func EntryKey(siteID, path string) string {
	return "entry:" + siteID + ":" + path
}

// NoteKey returns the identity of a Library note.
func NoteKey(id string) string {
	return "note:" + id
}

// SavedKey returns the identity of a saved Library item.
func SavedKey(id string) string {
	return "saved:" + id
}

// ReaderKey returns the identity of a Reader item within a feed.
func ReaderKey(src, item string) string {
	return "reader:" + src + ":" + item
}

// URLKey normalizes raw to lowercase scheme and host, without fragment or
// trailing slash, and returns its identity.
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

// TagKey returns the identity of a tag: trimmed and lowercased.
func TagKey(tag string) string {
	return "tag:" + strings.ToLower(strings.TrimSpace(tag))
}

// PlanKey returns the identity of a Planned node owned by the map.
func PlanKey(id string) string {
	return "plan:" + id
}

// TypeOf returns the node type named by a key's prefix, and false when the
// prefix is not a known node type.
func TypeOf(key string) (NodeType, bool) {
	prefix, _, found := strings.Cut(key, ":")
	if !found {
		return "", false
	}
	switch t := NodeType(prefix); t {
	case Entry, Note, Saved, Reader, URL, Tag, Plan:
		return t, true
	}
	return "", false
}
