import { Button, CardGrid, Dialog, Notice, SearchPill, Select } from "@omasiv/components";
import {
  errorText,
  type Bridge,
  type MapList,
  type MapScope,
  type MapSummary,
  type MapView,
  type SiteSummary,
} from "@omasiv/bridge";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { CreateMapDialog } from "./CreateMapDialog";
import { MapCard } from "./MapCard";
import { ScopeDialog } from "./ScopeDialog";
import { MAP_WORDS as W } from "./words";

export interface MapsScreenProps {
  bridge: Bridge;
  sites: SiteSummary[];
  /** The new-map dialog is open. */
  creating: boolean;
  onCreating(open: boolean): void;
  /** Open a map from the list. */
  onOpen(id: string): void;
  /** A map was just made; defaults to onOpen. */
  onCreated?(id: string): void;
}

type Sort = "updated" | "name" | "size";

/** The maps in the order asked: newest first, by name, or biggest first. */
export function sortMaps(maps: MapSummary[], sort: Sort): MapSummary[] {
  const by: Record<Sort, (a: MapSummary, b: MapSummary) => number> = {
    updated: (a, b) => (a.updated < b.updated ? 1 : a.updated > b.updated ? -1 : 0),
    name: (a, b) => a.title.localeCompare(b.title),
    size: (a, b) => b.nodes - a.nodes,
  };
  return [...maps].sort((a, b) => by[sort](a, b) || a.title.localeCompare(b.title));
}

/** Each map as last read, by bridge and "id|updated", so coming back to the page is quick. */
const cache = new WeakMap<Bridge, Map<string, MapView>>();
const keyOf = (m: MapSummary) => `${m.id}|${m.updated}`;

/** The Library's maps as a gallery of cards, and the folders that could not be read. */
export function MapsScreen({
  bridge,
  sites,
  creating,
  onCreating,
  onOpen,
  onCreated,
}: MapsScreenProps) {
  const [list, setList] = useState<MapList | null>(null);
  const [error, setError] = useState("");
  const [query, setQuery] = useState("");
  const [sort, setSort] = useState<Sort>("updated");
  const [views, setViews] = useState<Record<string, MapView | "failed">>({});
  const [visible, setVisible] = useState<Set<string>>(new Set());
  const [scoping, setScoping] = useState<MapView | null>(null);
  const [deleting, setDeleting] = useState<MapSummary | null>(null);
  const [actionError, setActionError] = useState("");
  const busy = useRef(false);

  const load = useCallback(async () => {
    try {
      setList(await bridge.listMaps());
      setError("");
    } catch (e) {
      setError(errorText(e));
    }
  }, [bridge]);

  useEffect(() => {
    void load();
  }, [load]);

  const store = (m: MapSummary, v: MapView) => {
    let c = cache.get(bridge);
    if (!c) cache.set(bridge, (c = new Map()));
    c.set(keyOf(m), v);
    setViews((all) => ({ ...all, [m.id]: v }));
  };

  // Maps in view are read one at a time, each kept by its id and update time.
  useEffect(() => {
    if (!list || busy.current) return;
    const next = list.maps.find((m) => visible.has(m.id) && !views[m.id]);
    if (!next) return;
    const hit = cache.get(bridge)?.get(keyOf(next));
    if (hit) {
      setViews((all) => ({ ...all, [next.id]: hit }));
      return;
    }
    busy.current = true;
    bridge.getMap(next.id).then(
      (v) => {
        busy.current = false;
        store(next, v);
      },
      () => {
        busy.current = false;
        setViews((all) => ({ ...all, [next.id]: "failed" }));
      },
    );
    // store only reads the bridge.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [list, visible, views, bridge]);

  const shown = useMemo(() => {
    const q = query.trim().toLowerCase();
    const maps = (list?.maps ?? []).filter((m) => !q || m.title.toLowerCase().includes(q));
    return sortMaps(maps, sort);
  }, [list, query, sort]);

  const act = async (what: () => Promise<void>) => {
    setActionError("");
    try {
      await what();
    } catch (e) {
      setActionError(errorText(e));
    }
  };

  const editScope = (m: MapSummary) =>
    act(async () => {
      setScoping(await bridge.getMap(m.id));
    });
  const refresh = (m: MapSummary) =>
    act(async () => {
      const v = await bridge.refreshMap(m.id);
      setViews((all) => ({ ...all, [m.id]: v }));
      await load();
    });
  const remove = (m: MapSummary) =>
    act(async () => {
      const v = await bridge.getMap(m.id);
      await bridge.deleteMap(m.id, v.revision);
      setDeleting(null);
      await load();
    });
  const saveScope = async (scope: MapScope): Promise<string> => {
    if (!scoping) return "";
    try {
      const v = await bridge.updateMapScope(scoping.id, scoping.revision, scope);
      setViews((all) => ({ ...all, [v.id]: v }));
      await load();
      return "";
    } catch (e) {
      return errorText(e);
    }
  };

  const empty = list !== null && list.maps.length === 0;
  return (
    <section aria-label={W.title} className="pr-maps">
      {list && !empty && (
        <div className="pr-maps-tools">
          <SearchPill label={W.searchMaps} value={query} onChange={setQuery} />
          <Select
            bare
            size="pill"
            label={W.sortMaps}
            value={sort}
            onChange={(v) => setSort(v as Sort)}
            options={[
              { value: "updated", label: W.sortUpdated },
              { value: "name", label: W.sortName },
              { value: "size", label: W.sortSize },
            ]}
          />
          <Button size="small" variant="primary" onPress={() => onCreating(true)}>
            {W.newMap}
          </Button>
        </div>
      )}
      {error && (
        <Notice kind="error">
          {error} <Button onPress={() => void load()}>{W.retry}</Button>
        </Notice>
      )}
      {actionError && <Notice kind="error">{actionError}</Notice>}
      {list?.diagnostics.map((d) => (
        <Notice key={d.path} kind="error">
          <strong>{d.path}</strong>: {d.message}
        </Notice>
      ))}
      {list === null && !error && <p className="pr-status">{W.loading}</p>}
      {list && !empty && shown.length === 0 && <p className="pr-status">{W.noMatchingMaps}</p>}
      {shown.length > 0 && (
        <CardGrid label={W.listLabel}>
          {shown.map((m) => {
            const v = views[m.id];
            return (
              <MapCard
                key={m.id}
                map={m}
                view={v && v !== "failed" ? v : undefined}
                failed={v === "failed"}
                onVisible={() => setVisible((s) => (s.has(m.id) ? s : new Set(s).add(m.id)))}
                onOpen={() => onOpen(m.id)}
                onEditScope={() => void editScope(m)}
                onRefresh={() => void refresh(m)}
                onDelete={() => setDeleting(m)}
              />
            );
          })}
        </CardGrid>
      )}
      {empty && (
        <section className="pr-start pr-map-empty">
          <h2>{W.emptyTitle}</h2>
          <p>{W.emptyOneLine}</p>
          <Button variant="primary" onPress={() => onCreating(true)}>
            {W.newMap}
          </Button>
        </section>
      )}
      <CreateMapDialog
        bridge={bridge}
        sites={sites}
        open={creating}
        onClose={() => onCreating(false)}
        onCreated={(id) => (onCreated ?? onOpen)(id)}
      />
      {scoping && (
        <ScopeDialog
          bridge={bridge}
          sites={sites}
          scope={scoping.scope}
          titleOf={(key) => scoping.graph.nodes.find((n) => n.key === key)?.title ?? key}
          open
          stale={false}
          onClose={() => setScoping(null)}
          onSave={saveScope}
          onReload={() => {}}
        />
      )}
      <Dialog
        open={deleting !== null}
        onOpenChange={(o) => !o && setDeleting(null)}
        title={W.deleteTitle(deleting?.title ?? "")}
        description={W.deleteBody}
        actions={
          <>
            <Button onPress={() => setDeleting(null)}>{W.cancel}</Button>
            <Button variant="danger" onPress={() => deleting && void remove(deleting)}>
              {W.confirmDelete}
            </Button>
          </>
        }
      />
    </section>
  );
}
