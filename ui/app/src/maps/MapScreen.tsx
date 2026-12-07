import { Button, Notice } from "@omasiv/components";
import {
  errorText,
  type Bridge,
  type Collection,
  type MapGraphNode,
  type MapNode,
  type MapOp,
  type SiteSummary,
} from "@omasiv/bridge";
import { useEffect, useMemo, useRef, useState } from "react";
import type { Screen } from "../shell/nav";
import { AddNodeDialog, type AddStart } from "./AddNodeDialog";
import { StartDraftDialog } from "./StartDraftDialog";
import { edgeId, type MapCanvasHandle, type MapSelection } from "./MapCanvas";
import { useMapCommands } from "./mapCommands";
import { minimapVisible, useMapDisplay } from "./mapDisplay";
import { applyFilter, useMapFilter } from "./mapFilter";
import { searchNodes } from "./mapSearch";
import { nodeLabel } from "./nodeLabel";
import { MapStage } from "./MapStage";
import { useMapLayout } from "./useMapLayout";
import { MapInspector } from "./MapInspector";
import type { InspectorEdits } from "./MapInspectorEdit";
import type { MapCandidate } from "./mapOps";
import { RelinkDialog } from "./RelinkDialog";
import { ScopeDialog } from "./ScopeDialog";
import { useMapEdits } from "./useMapEdits";
import { useMapExport } from "./useMapExport";
import { MAP_WORDS as W } from "./words";

/** The node cap discovery applies (core/maps MaxNodes). */
const NODE_CAP = 500;
/** "entry:<siteId>:<path>": the site is between the first two colons, the path is the rest. */
export function parseEntryKey(key: string): { siteId: string; path: string } | null {
  if (!key.startsWith("entry:")) return null;
  const rest = key.slice("entry:".length);
  const i = rest.indexOf(":");
  if (i < 0) return null;
  return { siteId: rest.slice(0, i), path: rest.slice(i + 1) };
}

/** The collection whose folder holds path; the longest folder wins. */
export function collectionFor(path: string, collections: Collection[]): Collection | undefined {
  let best: Collection | undefined;
  let bestLen = -1;
  for (const c of collections) {
    const folder = c.path.replace(/\/+$/, "");
    if (!folder || (path !== folder && !path.startsWith(`${folder}/`))) continue;
    if (folder.length > bestLen) {
      best = c;
      bestLen = folder.length;
    }
  }
  return best;
}

/** A manual edge between two nodes, as the edge ops take it. */
const manualEdge = (from: string, to: string) => ({
  from,
  to,
  kind: "manual" as const,
  reason: "",
  label: "",
});

export interface MapScreenProps {
  bridge: Bridge;
  /** The app's sites; a scope naming one that is gone is flagged in the scope dialog. */
  sites: SiteSummary[];
  mapId: string;
  /** Opens an entry, note or saved item. */
  onNavigate(screen: Screen): void;
}

/** One map: refreshed from its scope on open, drawn as a canvas with an inspector beside it. */
export function MapScreen({ bridge, sites, mapId, onNavigate }: MapScreenProps) {
  const edits = useMapEdits(bridge, mapId);
  const { view } = edits;
  const [selection, setSelection] = useState<MapSelection | null>(null);
  const [openError, setOpenError] = useState("");
  const [adding, setAdding] = useState<AddStart | null>(null);
  const [scoping, setScoping] = useState(false);
  const [display, setDisplay, resetDisplay] = useMapDisplay();
  const [filter, setFilter] = useMapFilter(mapId);
  const canvas = useRef<MapCanvasHandle>(null);
  const [relinking, setRelinking] = useState<MapGraphNode | null>(null);
  const [connectFrom, setConnectFrom] = useState<MapGraphNode | null>(null);
  // The planned idea a draft is being started from; the dialog picks the site and collection.
  const [drafting, setDrafting] = useState<MapGraphNode | null>(null);
  const [connectLabel, setConnectLabel] = useState("");
  /**
   * Set by an add: the node keys on the map before it. The next layout pins the nodes that are
   * not in this set, so the new node keeps the place the layout gave it, and nothing else moves.
   */
  const pinBefore = useRef<Set<string> | null>(null);

  const graph = view?.graph;
  const nodes = graph?.nodes;
  const edges = graph?.edges;
  // Laid out once per graph and once the forces settle: panning, zooming or dragging does not
  // change the graph. The author's own positions are fixed in every run.
  const { auto, version, rearrange } = useMapLayout(nodes, edges, edits.positions, display);
  // The author's own positions win over the automatic ones.
  const positions = useMemo(() => ({ ...auto, ...edits.positions }), [auto, edits.positions]);

  // A node added by the author is placed where the layout put it, and that place is saved.
  useEffect(() => {
    const before = pinBefore.current;
    if (!before || !nodes) return;
    pinBefore.current = null;
    for (const n of nodes) {
      const p = auto[n.key];
      if (!before.has(n.key) && p && !edits.positions[n.key]) edits.moveNode(n.key, p.x, p.y);
    }
    // Runs when the layout is recomputed, which is what an add causes.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [auto]);

  const selectedNode =
    graph && selection?.kind === "node"
      ? graph.nodes.find((n) => n.key === selection.key)
      : undefined;
  /** Ends the connection being drawn: the Cancel button and the Escape command both come here. */
  const stopConnect = () => {
    setConnectFrom(null);
    setConnectLabel("");
  };
  const startConnect = (n: MapGraphNode) => {
    setConnectFrom(n);
    setConnectLabel("");
  };
  const [searchOpen, setSearchOpen] = useState(false);
  const [query, setQuery] = useState("");
  // The filter only hides: the layout above still places every node, so nothing moves.
  const shown = useMemo(
    () => (nodes && edges ? applyFilter(nodes, edges, filter) : { nodes: [], edges: [] }),
    [nodes, edges, filter],
  );
  const matches = useMemo(
    () => (searchOpen ? searchNodes(shown.nodes, shown.edges, query) : []),
    [searchOpen, shown, query],
  );
  const highlight = useMemo(
    () => (searchOpen && query.trim() ? new Set(matches.map((n) => n.key)) : null),
    [searchOpen, query, matches],
  );
  const exporter = useMapExport(bridge, mapId, view?.title ?? "", edits.flush);
  useMapCommands({
    connecting: !!connectFrom,
    cancelConnect: stopConnect,
    exporting: exporter.busy,
    saveAs: (kind) => void exporter.saveAs(kind),
    search: () => setSearchOpen(true),
    refreshing: edits.refreshing,
    connectable: connectFrom ? null : (selectedNode ?? null),
    addNode: () => setAdding({ mode: "plan" }),
    editScope: () => setScoping(true),
    refresh: () => void edits.refresh(),
    startConnect,
  });

  if (!view || !graph) {
    if (edits.error)
      return (
        <Notice kind="error">
          {edits.error} <Button onPress={() => void edits.retry()}>{W.retry}</Button>
        </Notice>
      );
    return <p className="pr-status">{W.mapLoading}</p>;
  }

  const byKey = new Map(graph.nodes.map((n) => [n.key, n]));
  const titleOf = (key: string) => byKey.get(key)?.title ?? key;
  const node = selection?.kind === "node" ? byKey.get(selection.key) : undefined;
  const edge =
    selection?.kind === "edge" ? graph.edges.find((e) => edgeId(e) === selection.id) : undefined;

  const choose = (sel: MapSelection | null) => {
    if (connectFrom && sel?.kind === "node") {
      if (sel.key !== connectFrom.key) void connect(connectFrom, sel.key);
      return;
    }
    // Choosing an edge or the background is a new selection, so it ends the connection in progress.
    if (connectFrom) {
      setConnectFrom(null);
      setConnectLabel("");
    }
    setOpenError("");
    setSelection(sel);
  };

  /** The other end of a connection: one edit, so the edge and its label arrive together. */
  const connect = async (from: MapGraphNode, to: string) => {
    const label = connectLabel.trim();
    const ops: MapOp[] = [{ op: "addEdge", edge: manualEdge(from.key, to) }];
    if (label) ops.push({ op: "annotateEdge", edge: manualEdge(from.key, to), text: label });
    if ((await edits.apply(ops)) !== "") return;
    setConnectFrom(null);
    setConnectLabel("");
    setSelection({ kind: "edge", id: edgeId(manualEdge(from.key, to)) });
  };

  const add = async (added: MapNode): Promise<string> => {
    pinBefore.current = new Set(graph.nodes.map((n) => n.key));
    const failure = await edits.apply([{ op: "addNode", node: added }]);
    if (failure) pinBefore.current = null;
    return failure;
  };

  /** Points a missing entry at another entry: the key moves, and the node takes its title. */
  const relink = async (entry: MapCandidate): Promise<string> => {
    const old = relinking;
    if (!old) return "";
    const failure = await edits.apply([
      { op: "relinkNode", key: old.key, newKey: entry.key },
      {
        op: "updateNode",
        key: entry.key,
        node: {
          key: entry.key,
          type: "entry",
          title: entry.title,
          note: old.note,
          color: old.color,
          url: old.url,
        },
      },
    ]);
    if (!failure) setSelection({ kind: "node", key: entry.key });
    return failure;
  };

  const open = async (n: MapGraphNode) => {
    setOpenError("");
    if (n.type === "note") {
      onNavigate({ kind: "library-notes", noteId: n.key.slice("note:".length) });
      return;
    }
    if (n.type === "saved") {
      onNavigate({ kind: "library", item: n.key.slice("saved:".length) });
      return;
    }
    if (n.type !== "entry") return;
    const parts = parseEntryKey(n.key);
    if (!parts) {
      setOpenError(W.openFailed);
      return;
    }
    try {
      const schema = await bridge.getSchema(parts.siteId);
      const c = collectionFor(parts.path, schema.collections);
      if (!c) {
        setOpenError(W.openNoCollection);
        return;
      }
      onNavigate({
        kind: "entry",
        siteId: parts.siteId,
        ref: { collection: c.name, path: parts.path },
      });
    } catch (e) {
      setOpenError(errorText(e));
    }
  };

  const inspectorEdits: InspectorEdits = {
    busy: edits.editing,
    apply: edits.apply,
    connecting: connectFrom,
    connectLabel,
    onConnectLabel: setConnectLabel,
    onStartConnect: startConnect,
    onCancelConnect: stopConnect,
    targets: graph.nodes,
    onConnectTo: (key) => {
      if (connectFrom) void connect(connectFrom, key);
    },
    onRelink: setRelinking,
    onDeselect: () => setSelection(null),
  };

  return (
    <section aria-label={view.title} className="pr-maps pr-map-screen">
      <header className="pr-map-head">
        <h2>{view.title}</h2>
      </header>
      {edits.staleError && (
        <Notice kind="warn">
          {W.staleMap} <Button onPress={() => void edits.reload()}>{W.reloadMap}</Button>
        </Notice>
      )}
      {edits.error && (
        <Notice kind="error">
          {edits.error} <Button onPress={() => void edits.retry()}>{W.retry}</Button>
        </Notice>
      )}
      {graph.truncated && (
        <Notice
          kind="warn"
          actions={<Button onPress={() => setScoping(true)}>{W.editScope}</Button>}
        >
          {W.nodeCap(NODE_CAP)}
        </Notice>
      )}
      {graph.warnings.map((w) => (
        <Notice key={w} kind="warn">
          {w}
        </Notice>
      ))}
      {view.diagnostics.map((d) => (
        <Notice key={d} kind="warn">
          {d}
        </Notice>
      ))}
      {/* The stage stays even when the map is empty, so its toolbox (Add, Refresh) is still reachable. */}
      {
        <div className="pr-map-view">
          <MapStage
            canvas={canvas}
            nodes={shown.nodes}
            edges={shown.edges}
            positions={positions}
            selection={selection}
            onSelect={choose}
            onViewChange={edits.setView}
            onMoveNode={edits.moveNode}
            connectFrom={connectFrom?.key ?? null}
            banner={connectFrom ? W.connectBanner(nodeLabel(connectFrom)) : undefined}
            empty={
              graph.nodes.length === 0 ? (
                <>
                  <h2 className="pr-map-empty-title">{W.mapEmptyTitle}</h2>
                  <p className="pr-map-empty-help">{W.mapEmptyHelp}</p>
                  <Button
                    variant="primary"
                    disabled={edits.editing}
                    onPress={() => setAdding({ mode: "plan" })}
                  >
                    {W.mapEmptyAdd}
                  </Button>
                </>
              ) : undefined
            }
            display={display}
            fitSignal={version}
            highlight={highlight}
            tools={{
              search: {
                open: searchOpen,
                query,
                matches,
                setOpen: setSearchOpen,
                setQuery,
                pick: (n) => {
                  choose({ kind: "node", key: n.key });
                  canvas.current?.focusOn(n.key);
                },
              },
              busy: edits.editing,
              onAdd: setAdding,
              connect: {
                enabled: !!selectedNode,
                active: !!connectFrom,
                toggle: () => {
                  if (connectFrom) {
                    setConnectFrom(null);
                    setConnectLabel("");
                  } else if (selectedNode) startConnect(selectedNode);
                },
              },
              onRearrange: rearrange,
              refreshing: edits.refreshing,
              onRefresh: () => void edits.refresh(),
              exporter,
              onEditScope: () => setScoping(true),
              filter,
              onFilter: setFilter,
              minimapShown: minimapVisible(display.minimap, shown.nodes.length),
              display,
              onDisplay: setDisplay,
              onResetDisplay: resetDisplay,
            }}
          />
          <MapInspector
            nodes={graph.nodes}
            edges={graph.edges}
            filter={filter}
            onFilter={setFilter}
            shown={{ nodes: shown.nodes.length, edges: shown.edges.length }}
            onSelectEdge={(id) => choose({ kind: "edge", id })}
            onFocus={(key) => canvas.current?.focusOn(key)}
            onEditScope={() => setScoping(true)}
            onPick={(key) => {
              choose({ kind: "node", key });
              canvas.current?.focusOn(key);
            }}
            node={node}
            edge={edge}
            excluded={graph.excluded}
            titleOf={titleOf}
            openError={openError}
            onOpen={(n) => void open(n)}
            onStartDraft={(n) => setDrafting(n)}
            onOpenUrl={(url) => {
              setOpenError("");
              bridge.openUrl(url).catch((e: unknown) => setOpenError(errorText(e)));
            }}
            edits={inspectorEdits}
          />
        </div>
      }
      <AddNodeDialog
        bridge={bridge}
        scope={view.scope}
        graph={graph}
        open={adding !== null}
        start={adding ?? undefined}
        onClose={() => setAdding(null)}
        onAdd={add}
      />
      <StartDraftDialog
        bridge={bridge}
        sites={sites}
        node={drafting}
        onClose={() => setDrafting(null)}
        onChoose={(siteId, collection) => {
          if (!drafting) return;
          const key = drafting.key;
          setDrafting(null);
          onNavigate({ kind: "new-entry", siteId, collection, plan: { mapId, key } });
        }}
      />
      <ScopeDialog
        bridge={bridge}
        sites={sites}
        scope={view.scope}
        titleOf={titleOf}
        open={scoping}
        stale={edits.staleError}
        onClose={() => setScoping(false)}
        onSave={edits.updateScope}
        onReload={() => void edits.reload()}
      />
      <RelinkDialog
        bridge={bridge}
        scope={view.scope}
        graph={graph}
        node={relinking}
        onClose={() => setRelinking(null)}
        onPick={relink}
      />
    </section>
  );
}
