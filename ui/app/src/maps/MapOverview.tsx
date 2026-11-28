import { Divider, RowButton } from "@pressroom/components";
import { useMemo } from "react";
import type { MapEdgeKind, MapGraphEdge, MapGraphNode } from "@pressroom/bridge";
import { KindGlyph } from "./KindGlyph";
import { NODE_KINDS, toggleKind, type MapFilter } from "./mapFilter";
import { mapOverview } from "./mapStats";
import { nodeLabel } from "./nodeLabel";
import { MAP_WORDS as W } from "./words";

const EDGE_KINDS: MapEdgeKind[] = ["link", "note-link", "relation", "tag", "manual"];

export interface MapOverviewProps {
  /** Every node and edge of the map, before the filter, so a hidden kind can be shown again. */
  nodes: MapGraphNode[];
  edges: MapGraphEdge[];
  filter: MapFilter;
  onFilter(patch: Partial<MapFilter>): void;
  /** Selects a node and brings it into view. */
  onPick(key: string): void;
  /** How many of them the filter leaves on the canvas. */
  shown: { nodes: number; edges: number };
}

/** What the map holds, when nothing is selected: counts, kinds (each a filter), hubs, gaps. */
export function MapOverview({ nodes, edges, filter, onFilter, onPick, shown }: MapOverviewProps) {
  const s = useMemo(() => mapOverview(nodes, edges), [nodes, edges]);
  const hiddenNode = new Set(filter.hiddenNodes);
  const hiddenEdge = new Set(filter.hiddenEdges);
  return (
    <div className="pr-map-overview">
      {(shown.nodes !== s.nodes || shown.edges !== s.edges) && (
        <p className="pr-map-counts">
          {`${W.nodesOfTotal(shown.nodes, s.nodes)}, ${W.edgeCount(shown.edges)}`}
        </p>
      )}
      <ul className="pr-map-tiles" aria-label={W.countsLabel(s.nodes, s.edges)}>
        <li>
          <strong>{s.nodes}</strong>
          <span>{W.tileNodes(s.nodes)}</span>
        </li>
        <li>
          <strong>{s.edges}</strong>
          <span>{W.tileLinks(s.edges)}</span>
        </li>
        <li>
          <strong>{s.orphans}</strong>
          <span>{W.tileOrphans(s.orphans)}</span>
        </li>
      </ul>

      <Divider title={W.overviewKinds} as="h3" />
      <ul className="pr-map-kind-rows">
        {NODE_KINDS.filter((k) => s.byNode[k]).map((k) => (
          <li key={k}>
            <RowButton
              onPress={() =>
                onFilter({ hiddenNodes: toggleKind(filter.hiddenNodes, k, hiddenNode.has(k)) })
              }
              aria-label={W.kindRow(W.typeNames[k], s.byNode[k] ?? 0, !hiddenNode.has(k))}
              title={hiddenNode.has(k) ? W.showKind : W.hideKind}
            >
              <span className={`pr-map-kind-row ${hiddenNode.has(k) ? "pr-map-off" : ""}`}>
                <KindGlyph type={k} />
                <span className="pr-map-kind-name">{W.typeNames[k]}</span>
                <span className="pr-map-kind-count">{s.byNode[k]}</span>
              </span>
            </RowButton>
          </li>
        ))}
      </ul>

      {s.edges > 0 && (
        <>
          <Divider title={W.overviewEdges} as="h3" />
          <ul className="pr-map-kind-rows">
            {EDGE_KINDS.filter((k) => s.byEdge[k]).map((k) => (
              <li key={k}>
                <RowButton
                  onPress={() =>
                    onFilter({ hiddenEdges: toggleKind(filter.hiddenEdges, k, hiddenEdge.has(k)) })
                  }
                  aria-label={W.kindRow(W.kindNames[k], s.byEdge[k] ?? 0, !hiddenEdge.has(k))}
                  title={hiddenEdge.has(k) ? W.showKind : W.hideKind}
                >
                  <span className={`pr-map-kind-row ${hiddenEdge.has(k) ? "pr-map-off" : ""}`}>
                    <span className="pr-map-kind-name">{W.kindNames[k]}</span>
                    <span className="pr-map-kind-count">{s.byEdge[k]}</span>
                  </span>
                </RowButton>
              </li>
            ))}
          </ul>
        </>
      )}

      {s.hubs.length > 0 && (
        <>
          <Divider title={W.overviewHubs} as="h3" />
          <ul className="pr-map-kind-rows" aria-label={W.overviewHubs}>
            {s.hubs.map(({ node, degree }) => (
              <li key={node.key}>
                <RowButton
                  onPress={() => onPick(node.key)}
                  aria-label={W.hubRow(nodeLabel(node), degree)}
                >
                  <span className="pr-map-kind-row">
                    <KindGlyph type={node.type} missing={node.missing} />
                    <span className="pr-map-kind-name">{nodeLabel(node)}</span>
                    <span className="pr-map-kind-count">{degree}</span>
                  </span>
                </RowButton>
              </li>
            ))}
          </ul>
        </>
      )}

      {s.missing.length > 0 && (
        <>
          <Divider title={W.overviewMissing} count={s.missing.length} as="h3" />
          <ul className="pr-map-kind-rows" aria-label={W.overviewMissing}>
            {s.missing.map((n) => (
              <li key={n.key}>
                <RowButton onPress={() => onPick(n.key)} aria-label={W.missingRow(nodeLabel(n))}>
                  <span className="pr-map-kind-row">
                    <KindGlyph type={n.type} missing />
                    <span className="pr-map-kind-name">{nodeLabel(n)}</span>
                  </span>
                </RowButton>
              </li>
            ))}
          </ul>
        </>
      )}

      <p className="pr-map-help pr-map-hint">{W.overviewHint}</p>
    </div>
  );
}
