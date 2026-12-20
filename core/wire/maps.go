package wire

// CodeAlreadyExists is a create refused because a map with the id already exists (ADR 0059).
const CodeAlreadyExists = "alreadyExists"

// MapSiteScope is a site that a map is drawn from (ADR 0143). No collections means all of them.
type MapSiteScope struct {
	Site        string   `json:"site"`
	Collections []string `json:"collections"`
}

// MapSite is a site as the shell knows it, so that the core can read its clone. Username and Token are for files that the
// clone has not fetched yet. They are used for the call and not kept.
type MapSite struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Dir      string `json:"dir"`
	Branch   string `json:"branch"`
	Prefix   string `json:"prefix"`
	Username string `json:"username"`
	Token    string `json:"token"`
}

// MapScope says what a map is drawn from (ADR 0141, 0143): posts, notes and saved links. With Tags, only what has one of
// them. Seeds are node keys that are always drawn.
type MapScope struct {
	Notes bool           `json:"notes"`
	Saved bool           `json:"saved"`
	Sites []MapSiteScope `json:"sites"`
	Tags  []string       `json:"tags"`
	Seeds []string       `json:"seeds"`
}

// MapSummary is a map in the list. Nodes is the number of nodes it draws. Updated is RFC 3339, UTC.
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

// MapEdge is an edge of a map as the author wrote it, or as an excluded discovered edge.
type MapEdge struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Kind   string `json:"kind"`
	Reason string `json:"reason"`
	Label  string `json:"label"`
}

// MapCanvas is the saved pan and zoom of a map canvas.
type MapCanvas struct {
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Zoom float64 `json:"zoom"`
}

// MapGraphNode is a node as drawn. HasPosition says whether X and Y are the saved position, or a place
// the core chose for it (ADR 0142); Missing is set for a
// note or saved link the Library no longer has; Manual is set for a node the author added.
type MapGraphNode struct {
	Key         string  `json:"key"`
	Type        string  `json:"type"`
	Title       string  `json:"title"`
	Note        string  `json:"note"`
	Color       string  `json:"color"`
	URL         string  `json:"url"`
	Missing     bool    `json:"missing"`
	Manual      bool    `json:"manual"`
	HasPosition bool    `json:"hasPosition"`
	X           float64 `json:"x"`
	Y           float64 `json:"y"`
}

// MapGraphEdge is an edge as drawn. Vanished is set for an annotated edge discovery no longer finds.
type MapGraphEdge struct {
	From      string `json:"from"`
	To        string `json:"to"`
	Kind      string `json:"kind"`
	Reason    string `json:"reason"`
	Label     string `json:"label"`
	Manual    bool   `json:"manual"`
	Annotated bool   `json:"annotated"`
	Vanished  bool   `json:"vanished"`
}

// MapGraph is a map as drawn: its nodes and edges with the exclusions applied, the excluded edges so the author can
// restore them, the canvas, and the warnings (the node cap, hidden edges).
type MapGraph struct {
	Nodes     []MapGraphNode `json:"nodes"`
	Edges     []MapGraphEdge `json:"edges"`
	Excluded  []MapEdge      `json:"excluded"`
	View      MapCanvas      `json:"view"`
	Truncated bool           `json:"truncated"`
	Warnings  []string       `json:"warnings"`
}

// MapAnnotation is the author's note on one edge. Edge is the edge's key.
type MapAnnotation struct {
	Edge string `json:"edge"`
	Text string `json:"text"`
}

// MapView is one map as drawn. Revision identifies the bytes it was read from, and is the base an edit names.
// Diagnostics name damaged layers that were ignored.
type MapView struct {
	ID          string          `json:"id"`
	Title       string          `json:"title"`
	Purpose     string          `json:"purpose"`
	Revision    string          `json:"revision"`
	Created     string          `json:"created"`
	Updated     string          `json:"updated"`
	Scope       MapScope        `json:"scope"`
	Exclusions  []string        `json:"exclusions"`
	Dismissed   []string        `json:"dismissed"`
	Annotations []MapAnnotation `json:"annotations"`
	Graph       MapGraph        `json:"graph"`
	Diagnostics []string        `json:"diagnostics"`
}

// MapNew is the editable part of a new map.
type MapNew struct {
	Title   string   `json:"title"`
	Purpose string   `json:"purpose"`
	Scope   MapScope `json:"scope"`
}

// MapPosition is a node's saved place on the canvas.
type MapPosition struct {
	Key string  `json:"key"`
	X   float64 `json:"x"`
	Y   float64 `json:"y"`
}

// MapLayout is the canvas state a caller saves: the positions it sets (others keep theirs) and the view.
type MapLayout struct {
	Positions []MapPosition `json:"positions"`
	View      MapCanvas     `json:"view"`
}

// MapNodeRow is a manual node as the author writes it.
type MapNodeRow struct {
	Key   string `json:"key"`
	Type  string `json:"type"`
	Title string `json:"title"`
	Note  string `json:"note"`
	Color string `json:"color"`
	URL   string `json:"url"`
}

// MapOp is one edit to a map (ADR 0061). Name says which change. HasNode and HasEdge say whether Node and Edge are set;
// Key, NewKey and Text are used by the ops that name them. HasPlace says whether X and Y are set, for the ops that place a
// node (ADR 0145).
type MapOp struct {
	Name     string     `json:"name"`
	HasNode  bool       `json:"hasNode"`
	Node     MapNodeRow `json:"node"`
	HasEdge  bool       `json:"hasEdge"`
	Edge     MapEdge    `json:"edge"`
	Key      string     `json:"key"`
	NewKey   string     `json:"newKey"`
	Text     string     `json:"text"`
	HasPlace bool       `json:"hasPlace"`
	X        float64    `json:"x"`
	Y        float64    `json:"y"`
}

// MapRenders is a map drawn as an SVG and a Mermaid flowchart, with the warnings of each render alone (ADR 0062).
type MapRenders struct {
	Svg             string   `json:"svg"`
	Mermaid         string   `json:"mermaid"`
	SvgWarnings     []string `json:"svgWarnings"`
	MermaidWarnings []string `json:"mermaidWarnings"`
}

// MapExportResult is the result of exporting a map: where the renders are stored, their contents, and whether this call
// changed them. Warnings is both renders' warnings, SVG first.
type MapExportResult struct {
	Files           []string `json:"files"`
	Svg             string   `json:"svg"`
	Mermaid         string   `json:"mermaid"`
	Changed         bool     `json:"changed"`
	Warnings        []string `json:"warnings"`
	SvgWarnings     []string `json:"svgWarnings"`
	MermaidWarnings []string `json:"mermaidWarnings"`
}
