/** The kind of thing a map node stands for; its key prefix names the same kind. */
export type MapNodeType = "entry" | "note" | "saved" | "reader" | "url" | "tag" | "plan";

/** How an edge was found, or that the author drew it ("manual"). */
export type MapEdgeKind = "link" | "note-link" | "relation" | "tag" | "manual";

export interface MapNode {
  key: string;
  type: MapNodeType;
  title: string;
  note: string;
  color: string;
  url: string;
}

export interface MapEdge {
  from: string;
  to: string;
  kind: MapEdgeKind;
  /** Shown to the author for discovered edges. */
  reason: string;
  /** The author's annotation. */
  label: string;
}

export interface MapSiteScope {
  siteId: string;
  /** Empty means every collection. */
  collections: string[];
}

export interface MapLibraryScope {
  notes: boolean;
  saved: boolean;
}

/** What discovery scans. */
export interface MapScope {
  sites: MapSiteScope[];
  library: MapLibraryScope;
  tags: string[];
  /** Node keys the map starts from. */
  seeds: string[];
}

export interface MapPosition {
  x: number;
  y: number;
}

/** The saved pan and zoom of a map canvas. */
export interface MapViewport {
  x: number;
  y: number;
  zoom: number;
}

/** The per-device canvas state (layout.yml). */
export interface MapLayout {
  version: number;
  positions: Record<string, MapPosition>;
  view: MapViewport;
}

/** A node as drawn. Missing: its source is gone. Manual: the author added or overrode it. */
export interface MapGraphNode extends MapNode {
  missing: boolean;
  manual: boolean;
  x: number | null;
  y: number | null;
}

/**
 * An edge as drawn. Vanished: an annotated edge discovery no longer finds. Excluded
 * edges are not in graph.edges; they are listed in graph.excluded.
 */
export interface MapGraphEdge extends MapEdge {
  manual: boolean;
  annotated: boolean;
  vanished: boolean;
  excluded: boolean;
}

export interface MapGraph {
  nodes: MapGraphNode[];
  edges: MapGraphEdge[];
  excluded: MapEdge[];
  view: MapViewport;
  truncated: boolean;
  warnings: string[];
}

export interface MapSummary {
  id: string;
  title: string;
  nodes: number;
  updated: string;
}

/** A map folder that could not be listed. */
export interface MapDiagnostic {
  path: string;
  message: string;
}

export interface MapList {
  maps: MapSummary[];
  diagnostics: MapDiagnostic[];
}

/** A map as drawn, with the revision its files had when read. */
export interface MapView {
  id: string;
  title: string;
  purpose: string;
  revision: string;
  scope: MapScope;
  graph: MapGraph;
  /** Damaged layers that were ignored. */
  diagnostics: string[];
}

/** The result of exporting a map: its SVG and Mermaid renders and where they are stored. */
export interface MapExport {
  /** Library paths of the renders, SVG first. */
  files: string[];
  svg: string;
  mermaid: string;
  /** False when both files already held these bytes and nothing was committed. */
  changed: boolean;
  /** Both renders' warnings, SVG first. */
  warnings: string[];
  /** Only the SVG's, and only the Mermaid diagram's, so saving one format shows its own. */
  svgWarnings: string[];
  mermaidWarnings: string[];
}

/** The result of saving an export through the system save dialog. */
export interface SavedExport {
  /** The file name written, with the extension the shell forced; empty when cancelled. */
  name: string;
  cancelled: boolean;
}

export interface MapCreate {
  title: string;
  purpose: string;
  scope: MapScope;
}

export type MapOpName =
  | "addNode"
  | "removeNode"
  | "updateNode"
  | "addEdge"
  | "removeEdge"
  | "excludeEdge"
  | "restoreEdge"
  | "annotateEdge"
  | "dismissEdge"
  | "relinkNode"
  | "draftPlan";

/**
 * One author edit. Each op reads only the fields it needs: node for the node ops, edge
 * for the edge ops, key for removeNode and updateNode, key and newKey for relinkNode and
 * draftPlan (text is draftPlan's title), and text for annotateEdge.
 */
export interface MapOp {
  op: MapOpName;
  node?: MapNode | null;
  edge?: MapEdge | null;
  key?: string;
  newKey?: string;
  text?: string;
}
