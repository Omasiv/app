import { Button, Notice } from "@pressroom/components";
import {
  errorText,
  type Bridge,
  type Collection,
  type MapGraphNode,
  type MapView,
} from "@pressroom/bridge";
import { useCallback, useEffect, useMemo, useState } from "react";
import type { Screen } from "../shell/nav";
import { forceLayout } from "./forceLayout";
import { MapCanvas, edgeId, type MapSelection } from "./MapCanvas";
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

  const load = useCallback(async () => {
    setBusy(true);
    try {
      setView(await bridge.refreshMap(mapId));
      setError("");
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }, [bridge, mapId]);

  useEffect(() => {
    void load();
  }, [load]);

  const graph = view?.graph;
  const positions = useMemo(() => {
    if (!graph) return {};
    const keys = new Set(graph.nodes.map((n) => n.key));
    return forceLayout(
      graph.nodes.map((n) => ({ key: n.key, x: n.x ?? undefined, y: n.y ?? undefined })),
      graph.edges
        .filter((e) => !e.vanished && keys.has(e.from) && keys.has(e.to))
        .map((e) => ({ from: e.from, to: e.to })),
      LAYOUT_SEED,
    );
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [view]);

  if (!view || !graph) {
    if (error) return <Notice kind="error">{error}</Notice>;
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
            view={graph.view}
            selection={selection}
            onSelect={choose}
          />
          <MapInspector
            nodes={graph.nodes.length}
            edges={graph.edges.length}
            node={node}
            edge={edge}
            titleOf={titleOf}
            openError={openError}
            onOpen={(n) => void open(n)}
          />
        </div>
      )}
    </section>
  );
}
