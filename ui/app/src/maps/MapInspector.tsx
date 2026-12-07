import { Badge, Button, IconButton, Notice } from "@omasiv/components";
import type { MapEdge, MapGraphEdge, MapGraphNode, MapNodeType } from "@omasiv/bridge";
import { useState } from "react";
import { KindGlyph } from "./KindGlyph";
import type { MapFilter } from "./mapFilter";
import { MapConnections } from "./MapConnections";
import { PanelIcon } from "./MapIcons";
import { MapOverview } from "./MapOverview";
import { nodeLabel } from "./nodeLabel";
import { useInspectorCollapsed } from "./useInspectorCollapsed";
import {
  ConnectPanel,
  EdgeEdit,
  HiddenConnections,
  NodeEdit,
  type InspectorEdits,
} from "./MapInspectorEdit";
import { MAP_WORDS as W } from "./words";

export interface MapInspectorProps {
  /** Every node and edge of the map, before the filter. */
  nodes: MapGraphNode[];
  edges: MapGraphEdge[];
  filter: MapFilter;
  onFilter(patch: Partial<MapFilter>): void;
  /** Selects a node and brings it into view. */
  onPick(key: string): void;
  /** Selects a connection, to give it a note. */
  onSelectEdge(id: string): void;
  /** Brings a node into view and lets its neighbours stand out. */
  onFocus(key: string): void;
  onEditScope(): void;
  /** Counts left on the canvas by the filter. */
  shown: { nodes: number; edges: number };
  node?: MapGraphNode;
  edge?: MapGraphEdge;
  /** The connections the author hid from this map. */
  excluded: MapEdge[];
  /** The title of a node by key, for an edge's ends. */
  titleOf(key: string): string;
  openError: string;
  onOpen(node: MapGraphNode): void;
  /** Starts a draft from a planned idea. */
  onStartDraft(node: MapGraphNode): void;
  /** Opens a web link in the system browser. */
  onOpenUrl(url: string): void;
  edits: InspectorEdits;
}

/** Only web addresses are opened from a map; anything else (javascript:, file:) is refused. */
export const isWebUrl = (url: string) => /^https?:\/\//i.test(url.trim());

/**
 * The side region of the map: what is selected, the connection being drawn, or an overview when
 * nothing is. Hidden connections are listed below, whatever is selected.
 */
export function MapInspector(p: MapInspectorProps) {
  const { node, edge, edits } = p;
  const [collapsed, setCollapsed] = useInspectorCollapsed();
  if (collapsed)
    return (
      <aside className="pr-map-inspector pr-map-inspector-collapsed" aria-label={W.inspectorTitle}>
        <IconButton label={W.expandPanel} onPress={() => setCollapsed(false)}>
          <PanelIcon />
        </IconButton>
      </aside>
    );
  return (
    <aside className="pr-map-inspector" aria-label={W.inspectorTitle}>
      <div className="pr-map-inspector-head">
        <IconButton label={W.collapsePanel} size="small" onPress={() => setCollapsed(true)}>
          <PanelIcon />
        </IconButton>
      </div>
      {edits.connecting ? (
        <ConnectPanel from={edits.connecting} edits={edits} />
      ) : node ? (
        <NodeDetails key={node.key} {...p} node={node} />
      ) : edge ? (
        <EdgeDetails edge={edge} nodes={p.nodes} onPick={p.onPick} edits={edits} />
      ) : (
        <MapOverview
          nodes={p.nodes}
          edges={p.edges}
          filter={p.filter}
          onFilter={p.onFilter}
          onPick={p.onPick}
          shown={p.shown}
        />
      )}
      <HiddenConnections excluded={p.excluded} titleOf={p.titleOf} edits={edits} />
    </aside>
  );
}

const OPENABLE = new Set<MapNodeType>(["entry", "note", "saved"]);

/** Where a node comes from, in a line or two: an entry's site and file, a link's domain. */
function subtitle(node: MapGraphNode): { text: string; mono?: string } | null {
  if (node.type === "entry") {
    const rest = node.key.slice("entry:".length);
    const i = rest.indexOf(":");
    return i < 0 ? null : { text: rest.slice(0, i), mono: rest.slice(i + 1) };
  }
  if (node.type === "url" || node.type === "saved") {
    try {
      return { text: new URL(node.url).hostname.replace(/^www\./, "") };
    } catch {
      return null;
    }
  }
  return null;
}

function NodeDetails({
  node,
  nodes,
  edges,
  openError,
  onOpen,
  onStartDraft,
  onOpenUrl,
  onPick,
  onFocus,
  onSelectEdge,
  onEditScope,
  edits,
}: MapInspectorProps & { node: MapGraphNode }) {
  const [editing, setEditing] = useState(false);
  const openable = OPENABLE.has(node.type);
  const sub = subtitle(node);
  const status = node.missing ? W.statusMissing : node.manual ? W.sourceManual : W.sourceDiscovered;
  return (
    <div className="pr-map-detail">
      <header className="pr-map-node-head">
        <span className={`pr-map-k-${node.type}`}>
          <KindGlyph type={node.type} missing={node.missing} />
        </span>
        <h3 className="pr-map-detail-title">{node.title || nodeLabel(node)}</h3>
      </header>
      {sub && (
        <p className="pr-map-subtitle">
          {sub.text}
          {sub.mono && <code className="pr-map-path">{sub.mono}</code>}
        </p>
      )}
      <div className="pr-map-meta">
        <Badge state="neutral">{W.typeNames[node.type]}</Badge>
        <Badge state={node.missing ? "warn" : "neutral"}>{status}</Badge>
      </div>
      {node.url && node.type !== "url" && <p className="pr-map-break">{node.url}</p>}
      {node.note && <p className="pr-map-note">{node.note}</p>}

      <div className="pr-map-actions">
        {openable && !node.missing && (
          <Button size="small" variant="primary" onPress={() => onOpen(node)}>
            {W.open}
          </Button>
        )}
        {node.type === "plan" && !node.missing && (
          <Button size="small" variant="primary" onPress={() => onStartDraft(node)}>
            {W.startDraft}
          </Button>
        )}
        {node.type === "url" && !node.missing && (
          <Button
            size="small"
            variant="primary"
            disabled={!isWebUrl(node.url)}
            onPress={() => onOpenUrl(node.url)}
          >
            {W.openLink}
          </Button>
        )}
        {(openable || node.type === "url") && node.missing && (
          <Button size="small" disabled>
            {W.open}
          </Button>
        )}
        <Button size="small" disabled={edits.busy} onPress={() => edits.onStartConnect(node)}>
          {W.connectButton}
        </Button>
        <Button size="small" onPress={() => onFocus(node.key)}>
          {W.focusButton}
        </Button>
        {node.manual && (
          <Button size="small" onPress={() => setEditing(!editing)}>
            {editing ? W.doneEditing : W.editButton}
          </Button>
        )}
      </div>
      {node.type === "url" && !isWebUrl(node.url) && !node.missing && (
        <p className="pr-map-help">{W.openLinkBlocked}</p>
      )}
      {(openable || node.type === "url") && node.missing && (
        <p className="pr-map-help">{W.openMissing}</p>
      )}
      {openError && <Notice kind="error">{openError}</Notice>}
      {!node.manual && (
        <p className="pr-map-help">
          {W.discoveredInline}{" "}
          <Button size="small" variant="link" onPress={onEditScope}>
            {W.editScope}
          </Button>
        </p>
      )}
      <NodeEdit node={node} editing={editing} edits={edits} />
      <MapConnections
        node={node}
        nodes={nodes}
        edges={edges}
        onPick={onPick}
        onSelectEdge={onSelectEdge}
        edits={edits}
      />
    </div>
  );
}

function EdgeDetails({
  edge,
  nodes,
  onPick,
  edits,
}: {
  edge: MapGraphEdge;
  nodes: MapGraphNode[];
  onPick(key: string): void;
  edits: InspectorEdits;
}) {
  const byKey = new Map(nodes.map((n) => [n.key, n]));
  const end = (key: string) => {
    const n = byKey.get(key);
    return (
      <Button size="small" variant="ghost" onPress={() => onPick(key)}>
        {n && <KindGlyph type={n.type} missing={n.missing} />}
        <span className="pr-map-kind-name">{n ? nodeLabel(n) : key}</span>
      </Button>
    );
  };
  return (
    <div className="pr-map-detail">
      <div className="pr-map-ends">
        {end(edge.from)}
        <span aria-hidden="true">→</span>
        {end(edge.to)}
      </div>
      <div className="pr-map-meta">
        <Badge state="neutral">{W.kindNames[edge.kind]}</Badge>
        <Badge state="neutral">{edge.manual ? W.sourceManual : W.sourceDiscovered}</Badge>
      </div>
      {edge.vanished ? (
        <Notice kind="warn">{W.vanishedEdge}</Notice>
      ) : (
        !edge.manual &&
        edge.reason && (
          <>
            <p className="pr-map-subtitle">{W.whyConnected}</p>
            <p className="pr-map-break">{edge.reason}</p>
          </>
        )
      )}
      {edge.label && (
        <dl className="pr-map-facts">
          <dt>{W.noteLabel}</dt>
          <dd>{edge.label}</dd>
        </dl>
      )}
      <EdgeEdit edge={edge} edits={edits} />
    </div>
  );
}
