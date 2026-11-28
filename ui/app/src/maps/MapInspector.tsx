import { Badge, Button, IconButton, Notice } from "@pressroom/components";
import type { MapEdge, MapGraphEdge, MapGraphNode, MapNodeType } from "@pressroom/bridge";
import type { MapFilter } from "./mapFilter";
import { PanelIcon } from "./MapIcons";
import { MapOverview } from "./MapOverview";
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
  /** Opens a web link in the system browser. */
  onOpenUrl(url: string): void;
  edits: InspectorEdits;
}

/** Only web addresses are opened from a map; anything else (javascript:, file:) is refused. */
export const isWebUrl = (url: string) => /^https?:\/\//i.test(url.trim());

/**
 * The side region of the map: what is selected, the connection being drawn, or the counts when
 * nothing is. Hidden connections are listed below, whatever is selected.
 */
export function MapInspector({
  nodes,
  edges,
  filter,
  onFilter,
  onPick,
  shown,
  node,
  edge,
  excluded,
  titleOf,
  openError,
  onOpen,
  onOpenUrl,
  edits,
}: MapInspectorProps) {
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
        <NodeDetails
          node={node}
          openError={openError}
          onOpen={onOpen}
          onOpenUrl={onOpenUrl}
          edits={edits}
        />
      ) : edge ? (
        <EdgeDetails edge={edge} titleOf={titleOf} edits={edits} />
      ) : (
        <MapOverview
          nodes={nodes}
          edges={edges}
          filter={filter}
          onFilter={onFilter}
          onPick={onPick}
          shown={shown}
        />
      )}
      <HiddenConnections excluded={excluded} titleOf={titleOf} edits={edits} />
    </aside>
  );
}

const OPENABLE = new Set<MapNodeType>(["entry", "note", "saved"]);

function NodeDetails({
  node,
  openError,
  onOpen,
  onOpenUrl,
  edits,
}: {
  node: MapGraphNode;
  openError: string;
  onOpen(node: MapGraphNode): void;
  onOpenUrl(url: string): void;
  edits: InspectorEdits;
}) {
  const openable = OPENABLE.has(node.type);
  return (
    <div className="pr-map-detail">
      <h3 className="pr-map-detail-title">{node.title}</h3>
      <div className="pr-map-meta">
        <Badge state="neutral">{W.typeNames[node.type]}</Badge>
        {node.missing && <Badge state="warn">{W.missingNode}</Badge>}
      </div>
      <dl className="pr-map-facts">
        <dt>{W.sourceLabel}</dt>
        <dd>{node.manual ? W.sourceManual : W.sourceDiscovered}</dd>
        {node.missing && (
          <>
            <dt>{W.missingTitle}</dt>
            <dd>{node.title}</dd>
          </>
        )}
        {node.url && node.type !== "url" && (
          <>
            <dt>{W.linkLabel}</dt>
            <dd className="pr-map-break">{node.url}</dd>
          </>
        )}
        {node.note && (
          <>
            <dt>{W.nodeNoteLabel}</dt>
            <dd>{node.note}</dd>
          </>
        )}
      </dl>
      {openable && !node.missing && (
        <Button size="small" variant="primary" onPress={() => onOpen(node)}>
          {W.open}
        </Button>
      )}
      {node.type === "url" && !node.missing && (
        <>
          <Button
            size="small"
            variant="primary"
            disabled={!isWebUrl(node.url)}
            onPress={() => onOpenUrl(node.url)}
          >
            {W.openLink}
          </Button>
          {!isWebUrl(node.url) && <p className="pr-map-help">{W.openLinkBlocked}</p>}
        </>
      )}
      {(openable || node.type === "url") && node.missing && (
        <>
          <Button size="small" disabled>
            {W.open}
          </Button>
          <p className="pr-map-help">{W.openMissing}</p>
        </>
      )}
      {!openable && node.type !== "url" && <p className="pr-map-help">{W.noOpen}</p>}
      {openError && <Notice kind="error">{openError}</Notice>}
      <NodeEdit node={node} edits={edits} />
    </div>
  );
}

function EdgeDetails({
  edge,
  titleOf,
  edits,
}: {
  edge: MapGraphEdge;
  titleOf(key: string): string;
  edits: InspectorEdits;
}) {
  return (
    <div className="pr-map-detail">
      <h3 className="pr-map-detail-title">{W.kindNames[edge.kind]}</h3>
      <p className="pr-map-break">{W.endpoints(titleOf(edge.from), titleOf(edge.to))}</p>
      {edge.vanished ? (
        <Notice kind="warn">{W.vanishedEdge}</Notice>
      ) : (
        <dl className="pr-map-facts">
          <dt>{W.sourceLabel}</dt>
          <dd>{edge.manual ? W.sourceManual : W.sourceDiscovered}</dd>
          {!edge.manual && edge.reason && (
            <>
              <dt>{W.reasonLabel}</dt>
              <dd>{edge.reason}</dd>
            </>
          )}
        </dl>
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
