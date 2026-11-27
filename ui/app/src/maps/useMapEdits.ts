import {
  errorText,
  isMapStale,
  type Bridge,
  type MapOp,
  type MapPosition,
  type MapScope,
  type MapView,
  type MapViewport,
} from "@pressroom/bridge";
import { useEffect, useRef, useState } from "react";
import { useDirtyGuard } from "../shell/dirty";
import { positionsOf } from "./mapOps";
import { MAP_WORDS as W } from "./words";
import type { CanvasView } from "./viewport";

/** How long the layout waits after the last move or pan before it is saved. */
export const LAYOUT_DELAY = 750;

export type Positions = Record<string, MapPosition>;

/** The per-device canvas state that is drawn but not yet saved. */
interface LayoutBuffer {
  positions: Positions;
  view: MapViewport;
  /** Changed since the last save. */
  dirty: boolean;
  /** Counts each change, so a save knows whether a newer change arrived while it ran. */
  seq: number;
}

const UNSET_VIEW: MapViewport = { x: 0, y: 0, zoom: 0 };

export interface MapEdits {
  /** The map as the core last returned it. */
  view: MapView | null;
  /** Where each node is drawn by the author, by key. Nodes not here are placed automatically. */
  positions: Positions;
  /** The saved pan and zoom; null until the map has loaded. */
  canvas: MapViewport | null;
  /** Layout changes not yet saved, or an edit still running. */
  pending: boolean;
  /** An edit is in flight. */
  editing: boolean;
  refreshing: boolean;
  /** The last failure that is not a stale revision. */
  error: string;
  /** The map changed elsewhere since it was opened: reload before editing. */
  staleError: boolean;
  /** Applies ops atomically. Resolves "" when the core accepted them, else why it did not. */
  apply(ops: MapOp[]): Promise<string>;
  /** Saves a new scope; the core returns the map with discovery run again. Resolves like apply. */
  updateScope(scope: MapScope): Promise<string>;
  moveNode(key: string, x: number, y: number): void;
  setView(view: CanvasView): void;
  /** Saves the layout buffer now; resolves true when nothing is left unsaved. */
  flush(): Promise<boolean>;
  /** After a stale revision: fetches the map as it is now and re-applies the layout buffer. */
  reload(): Promise<void>;
  /** Refreshes what discovery finds. */
  refresh(): Promise<void>;
  /** Retries the failure shown: a failed layout save is saved again; anything else refreshes. */
  retry(): Promise<void>;
}

/**
 * Owns a map's state on its screen. Edits and layout saves go through one queue, so each one
 * sends the newest revision and adopts the one the core returns. Layout (positions and the
 * pan and zoom) is buffered locally and saved after a pause; unsaved layout is reported to the
 * dirty guard so leaving the screen asks first.
 */
export function useMapEdits(bridge: Bridge, mapId: string): MapEdits {
  const [view, setServer] = useState<MapView | null>(null);
  const [buf, setBuf] = useState<LayoutBuffer>({
    positions: {},
    view: UNSET_VIEW,
    dirty: false,
    seq: 0,
  });
  const bufRef = useRef(buf);
  const [editing, setEditing] = useState(0);
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState("");
  /** The error came from a layout save, so retry means saving the layout again. */
  const retryFlush = useRef(false);
  const [staleError, setStale] = useState(false);
  const revision = useRef("");
  const chain = useRef<Promise<unknown>>(Promise.resolve());
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);

  const commit = (next: LayoutBuffer) => {
    bufRef.current = next;
    setBuf(next);
  };

  /** Takes the core's view. Unsaved layout is kept; otherwise the layout is what the core holds. */
  const adoptView = (next: MapView) => {
    revision.current = next.revision;
    setServer(next);
    setError("");
    retryFlush.current = false;
    if (!bufRef.current.dirty)
      commit({
        ...bufRef.current,
        positions: positionsOf(next.graph),
        view: next.graph.view,
      });
  };

  /** Queues a task after the ones already queued, so each sees the previous result. */
  const run = <T>(task: () => Promise<T>): Promise<T> => {
    const next = chain.current.then(task);
    chain.current = next.catch(() => undefined);
    return next;
  };

  const schedule = () => {
    clearTimeout(timer.current);
    timer.current = setTimeout(() => void flush(), LAYOUT_DELAY);
  };

  /** Writes the buffer as it is now. Runs inside the queue. */
  const saveLayoutNow = async (): Promise<boolean> => {
    const sent = bufRef.current;
    if (!sent.dirty) return true;
    try {
      const next = await bridge.saveMapLayout(mapId, revision.current, {
        version: 1,
        positions: sent.positions,
        view: sent.view,
      });
      // A layout save changes no graph the screen shows, so only the revision moves.
      revision.current = next.revision;
      // A save that works again clears the layout failure it was retrying.
      if (retryFlush.current) {
        retryFlush.current = false;
        setError("");
      }
      if (bufRef.current.seq === sent.seq) commit({ ...bufRef.current, dirty: false });
      else schedule();
      return true;
    } catch (e) {
      if (isMapStale(e)) setStale(true);
      else {
        setError(errorText(e));
        retryFlush.current = true;
      }
      return false;
    }
  };

  const flush = (): Promise<boolean> => {
    clearTimeout(timer.current);
    return run(saveLayoutNow);
  };

  /** Sends a write with the newest revision, queued, and adopts the view it returns. */
  const write = (send: (rev: string) => Promise<MapView>): Promise<string> => {
    if (!revision.current) return Promise.resolve(W.mapNotLoaded);
    setEditing((n) => n + 1);
    return run(async () => {
      try {
        adoptView(await send(revision.current));
        setStale(false);
        return "";
      } catch (e) {
        // The ops are not kept: the author sees the notice and makes the edit again after reload.
        if (isMapStale(e)) {
          setStale(true);
          return W.staleMap;
        }
        setError(errorText(e));
        retryFlush.current = false;
        return errorText(e);
      } finally {
        setEditing((n) => n - 1);
      }
    });
  };

  const apply = (ops: MapOp[]): Promise<string> => write((rev) => bridge.editMap(mapId, rev, ops));

  const updateScope = (scope: MapScope): Promise<string> =>
    write((rev) => bridge.updateMapScope(mapId, rev, scope));

  const changeLayout = (change: (cur: LayoutBuffer) => Partial<LayoutBuffer>) => {
    const cur = bufRef.current;
    commit({ ...cur, ...change(cur), dirty: true, seq: cur.seq + 1 });
    schedule();
  };

  const refresh = (): Promise<void> =>
    run(async () => {
      setRefreshing(true);
      try {
        adoptView(await bridge.refreshMap(mapId));
      } catch (e) {
        setError(errorText(e));
        retryFlush.current = false;
      } finally {
        setRefreshing(false);
      }
    });

  const reload = (): Promise<void> =>
    run(async () => {
      try {
        adoptView(await bridge.getMap(mapId));
        setStale(false);
      } catch (e) {
        setError(errorText(e));
        retryFlush.current = false;
        return;
      }
      if (bufRef.current.dirty) await saveLayoutNow();
    });

  useEffect(() => {
    void refresh();
    return () => clearTimeout(timer.current);
    // The screen is keyed by map; refresh reads only the bridge and the map id.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [bridge, mapId]);

  const pending = buf.dirty || editing > 0;
  useDirtyGuard(`map:${mapId}`, { dirty: pending, label: view?.title, save: flush });

  return {
    view,
    positions: buf.positions,
    canvas: view ? buf.view : null,
    pending,
    editing: editing > 0,
    refreshing,
    error,
    staleError,
    apply,
    updateScope,
    moveNode: (key, x, y) =>
      changeLayout((cur) => ({ positions: { ...cur.positions, [key]: { x, y } } })),
    setView: (v) => changeLayout(() => ({ view: { x: v.x, y: v.y, zoom: v.zoom } })),
    flush,
    reload,
    refresh,
    retry: async () => {
      if (retryFlush.current) await flush();
      else await refresh();
    },
  };
}
