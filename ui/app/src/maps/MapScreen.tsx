import { Button, Notice } from "@pressroom/components";
import {
  errorText,
  type Bridge,
  type Collection,
  type MapGraphNode,
  type MapView,
} from "@pressroom/bridge";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import type { Screen } from "../shell/nav";
import { forceLayout } from "./forceLayout";
import { MapCanvas, edgeId, type MapSelection } from "./MapCanvas";
import type { CanvasView } from "./viewport";
import { MapInspector } from "./MapInspector";
import { MAP_WORDS as W } from "./words";

/** The node cap discovery applies (core/maps MaxNodes). */
const NODE_CAP = 500;
/** The layout seed: the same map always lays out its unplaced nodes the same way. */
const LAYOUT_SEED = 7;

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

export interface MapScreenProps {
  bridge: Bridge;
  mapId: string;
  /** Opens an entry, note or saved item. */
  onNavigate(screen: Screen): void;
}

/** One map: refreshed from its scope on open, drawn as a canvas with an inspector beside it. */
export function MapScreen({ bridge, mapId, onNavigate }: MapScreenProps) {
  const [view, setView] = useState<MapView | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [selection, setSelection] = useState<MapSelection | null>(null);
  const [openError, setOpenError] = useState("");
  /** The pan and zoom as the author left them; kept across refreshes (saved by Task 13). */
  const [canvasView, setCanvasView] = useState<CanvasView | null>(null);
  // Each load gets a sequence number: only the newest one may write, and nothing is set after unmount.
  const seq = useRef(0);
  const alive = useRef(false);
  useEffect(() => {
    alive.current = true;
    return () => {
      alive.current = false;
    };
  }, []);

  const load = useCallback(async () => {
    const mine = ++seq.current;
    const current = () => alive.current && mine === seq.current;
    setBusy(true);
    try {
      const next = await bridge.refreshMap(mapId);
      if (current()) {
        setView(next);
        setError("");
      }
    } catch (e) {
      if (current()) setError(errorText(e));
    } finally {
      if (current()) setBusy(false);
    }
  }, [bridge, mapId]);

  useEffect(() => {
    void load();
  }, [load]);

  const graph = view?.graph;
  const nodes = graph?.nodes;
  const edges = graph?.edges;
  // Laid out once per graph: panning or zooming does not change the graph.
  const positions = useMemo(() => {
    if (!nodes || !edges) return {};
    const keys = new Set(nodes.map((n) => n.key));
    return forceLayout(
      nodes.map((n) => ({ key: n.key, x: n.x ?? undefined, y: n.y ?? undefined })),
      edges
        .filter((e) => !e.vanished && keys.has(e.from) && keys.has(e.to))
        .map((e) => ({ from: e.from, to: e.to })),
      LAYOUT_SEED,
    );
  }, [nodes, edges]);

  if (!view || !graph) {
    if (error)
      return (
        <Notice kind="error">
          {error} <Button onPress={() => void load()}>{W.retry}</Button>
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
    setOpenError("");
    setSelection(sel);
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

  return (
    <section aria-label={view.title} className="pr-maps pr-map-screen">
      <header className="pr-map-head">
        <h2>{view.title}</h2>
        <Button size="small" onPress={() => void load()} disabled={busy}>
          {busy ? W.refreshing : W.refresh}
        </Button>
      </header>
      {error && (
        <Notice kind="error">
          {error} <Button onPress={() => void load()}>{W.retry}</Button>
        </Notice>
      )}
      {graph.truncated && <Notice kind="warn">{W.nodeCap(NODE_CAP)}</Notice>}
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
      {graph.nodes.length === 0 ? (
        <p className="pr-status">{W.mapEmpty}</p>
      ) : (
        <div className="pr-map-view">
          <MapCanvas
            nodes={graph.nodes}
            edges={graph.edges}
            positions={positions}
            view={canvasView ?? graph.view}
            selection={selection}
            onSelect={choose}
            onViewChange={setCanvasView}
          />
          <MapInspector
            nodes={graph.nodes.length}
            edges={graph.edges.length}
            node={node}
            edge={edge}
            titleOf={titleOf}
            openError={openError}
            onOpen={(n) => void open(n)}
            onOpenUrl={(url) => {
              setOpenError("");
              bridge.openUrl(url).catch((e: unknown) => setOpenError(errorText(e)));
            }}
          />
        </div>
      )}
    </section>
  );
}
