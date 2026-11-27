import { Badge, Button, Divider, Notice } from "@pressroom/components";
import type { MapEdge, MapGraphEdge, MapGraphNode, MapNodeType } from "@pressroom/bridge";
import { NodeShape } from "./MapShapes";
import {
  ConnectPanel,
  EdgeEdit,
  HiddenConnections,
  NodeEdit,
  type InspectorEdits,
} from "./MapInspectorEdit";
import { MAP_WORDS as W } from "./words";

export interface MapInspectorProps {
  nodes: number;
  edges: number;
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

const LEGEND: (keyof typeof W.legend)[] = ["entry", "note", "saved", "url", "tag", "plan"];

/**
 * The side region of the map: what is selected, the connection being drawn, or the counts and a
 * legend when nothing is. Hidden connections are listed below, whatever is selected.
 */
export function MapInspector({
  nodes,
  edges,
  node,
  edge,
  excluded,
  titleOf,
  openError,
  onOpen,
  onOpenUrl,
  edits,
}: MapInspectorProps) {
  return (
    <aside className="pr-map-inspector" aria-label={W.inspectorTitle}>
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
        <>
          <p className="pr-map-counts">{W.countsLabel(nodes, edges)}</p>
          <p className="pr-map-help">{W.nothingSelected}</p>
          <Divider title={W.legendTitle} as="h3" />
          <ul className="pr-map-legend">
            {LEGEND.map((type) => (
              <li key={type}>
                <svg width={28} height={18} viewBox="-14 -9 28 18" aria-hidden="true">
                  <NodeShape type={type} w={24} h={14} />
                </svg>
                <span>{W.legend[type]}</span>
              </li>
            ))}
          </ul>
        </>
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
