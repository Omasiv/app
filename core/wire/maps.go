package wire

// CodeAlreadyExists is a create refused because a map with the id already exists (ADR 0059).
const CodeAlreadyExists = "alreadyExists"

// MapScope says which content a map is drawn from (ADR 0059).
type MapScope struct {
	Collections []string `json:"collections"`
	Tags        []string `json:"tags"`
	Seeds       []string `json:"seeds"`
}

// MapSummary is a map in the list. Updated is RFC 3339, UTC.
type MapSummary struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Nodes   int    `json:"nodes"`
	Updated string `json:"updated"`
}

// MapDiagnostic is a map folder the list could not read.
type MapDiagnostic struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

// MapList is the maps that can be read, newest first, and the folders that could not be.
type MapList struct {
	Maps        []MapSummary    `json:"maps"`
	Diagnostics []MapDiagnostic `json:"diagnostics"`
}

// MapNode is a point on a map.
type MapNode struct {
	Key   string `json:"key"`
	Type  string `json:"type"`
	Title string `json:"title"`
	Note  string `json:"note"`
	Color string `json:"color"`
	URL   string `json:"url"`
}

// MapEdge connects two nodes of a map.
type MapEdge struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Kind   string `json:"kind"`
	Reason string `json:"reason"`
	Label  string `json:"label"`
}

// MapAnnotation is the author's note on one edge. Edge is the edge's key.
type MapAnnotation struct {
	Edge string `json:"edge"`
	Text string `json:"text"`
}

// MapView is one map as its file holds it. Revision identifies the bytes it was read from, and is the base an edit
// names.
type MapView struct {
	ID          string          `json:"id"`
	Title       string          `json:"title"`
	Purpose     string          `json:"purpose"`
	Revision    string          `json:"revision"`
	Created     string          `json:"created"`
	Updated     string          `json:"updated"`
	Scope       MapScope        `json:"scope"`
	Nodes       []MapNode       `json:"nodes"`
	Edges       []MapEdge       `json:"edges"`
	Exclusions  []string        `json:"exclusions"`
	Dismissed   []string        `json:"dismissed"`
	Annotations []MapAnnotation `json:"annotations"`
}

// MapNew is the editable part of a new map.
type MapNew struct {
	Title   string   `json:"title"`
	Purpose string   `json:"purpose"`
	Scope   MapScope `json:"scope"`
}
