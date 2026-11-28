import { Divider, Menu, RowButton } from "@pressroom/components";
import { useMemo } from "react";
import type { MapEdgeKind, MapGraphEdge, MapGraphNode } from "@pressroom/bridge";
import { KindGlyph } from "./KindGlyph";
import { edgeId } from "./MapCanvas";
import type { InspectorEdits } from "./MapInspectorEdit";
import { connectionsOf } from "./mapStats";
import { toEdge } from "./mapOps";
import { nodeLabel } from "./nodeLabel";
import { MAP_WORDS as W } from "./words";

const KIND_ORDER: MapEdgeKind[] = ["manual", "link", "note-link", "relation", "tag"];

export interface MapConnectionsProps {
  node: MapGraphNode;
  nodes: MapGraphNode[];
  edges: MapGraphEdge[];
  /** Selects the node at the other end and brings it into view. */
  onPick(key: string): void;
  /** Selects a connection, to give it a note. */
  onSelectEdge(id: string): void;
  edits: InspectorEdits;
}

/** The edges that touch a node, grouped by kind, each with its reason and the node at the other end. */
export function MapConnections({
  node,
  nodes,
  edges,
  onPick,
  onSelectEdge,
  edits,
}: MapConnectionsProps) {
  const all = useMemo(() => connectionsOf(node.key, nodes, edges), [node.key, nodes, edges]);
  if (all.length === 0)
    return (
      <>
        <Divider title={W.connectionsTitle} as="h3" />
        <p className="pr-map-help">{W.noConnections}</p>
      </>
    );
  return (
    <>
      <Divider title={W.connectionsTitle} count={all.length} as="h3" />
      {KIND_ORDER.map((kind) => {
        const rows = all.filter((c) => c.edge.kind === kind);
        if (rows.length === 0) return null;
        return (
          <section key={kind} className="pr-map-conn-group" aria-label={W.kindNames[kind]}>
            <h4 className="pr-map-conn-kind">{W.kindNames[kind]}</h4>
            <ul className="pr-map-conn-list">
              {rows.map(({ edge, other, outgoing }) => {
                const name = nodeLabel(other);
                const remove = edge.manual
                  ? { label: W.removeConnection, op: "removeEdge" as const }
                  : { label: W.hideConnection, op: "excludeEdge" as const };
                return (
                  <li key={edgeId(edge)} className="pr-map-conn">
                    <RowButton
                      onPress={() => onPick(other.key)}
                      aria-label={W.connectionRow(outgoing, name)}
                      align="top"
                    >
                      <span className="pr-map-conn-body">
                        <span className="pr-map-conn-name">
                          <span aria-hidden="true">{outgoing ? "→" : "←"}</span>
                          <KindGlyph type={other.type} missing={other.missing} />
                          <span className="pr-map-kind-name">{name}</span>
                        </span>
                        {(edge.label || edge.reason) && (
                          <span className="pr-map-conn-reason">{edge.label || edge.reason}</span>
                        )}
                        {edge.vanished && (
                          <span className="pr-map-conn-reason">{W.vanishedShort}</span>
                        )}
                      </span>
                    </RowButton>
                    <Menu
                      label={W.connectionActions(name)}
                      disabled={edits.busy}
                      items={
                        edge.vanished
                          ? [
                              {
                                label: W.dismissConnection,
                                onSelect: () =>
                                  void edits.apply([{ op: "dismissEdge", edge: toEdge(edge) }]),
                              },
                            ]
                          : [
                              {
                                label: remove.label,
                                onSelect: () =>
                                  void edits.apply([{ op: remove.op, edge: toEdge(edge) }]),
                              },
                              { label: W.addNote, onSelect: () => onSelectEdge(edgeId(edge)) },
                            ]
                      }
                    />
                  </li>
                );
              })}
            </ul>
          </section>
        );
      })}
    </>
  );
}
