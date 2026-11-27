import { Button, Notice, RowButton } from "@pressroom/components";
import { errorText, type Bridge, type MapList, type SiteSummary } from "@pressroom/bridge";
import { useCallback, useEffect, useState } from "react";
import { whenText } from "../library/badges";
import { CreateMapDialog } from "./CreateMapDialog";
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

/** The Library's maps: every map with its size, and the folders that could not be read. */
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

  return (
    <section aria-label={W.title} className="pr-maps">
      <div className="pr-maps-tools">
        <Button size="small" variant="primary" onPress={() => onCreating(true)}>
          {W.newMap}
        </Button>
      </div>
      {error && (
        <Notice kind="error">
          {error} <Button onPress={() => void load()}>{W.retry}</Button>
        </Notice>
      )}
      {list?.diagnostics.map((d) => (
        <Notice key={d.path} kind="error">
          <strong>{d.path}</strong>: {d.message}
        </Notice>
      ))}
      {list === null && !error && <p className="pr-status">{W.loading}</p>}
      {list && list.maps.length > 0 && (
        <ul aria-label={W.listLabel} className="pr-maps-list">
          {list.maps.map((m) => (
            <li key={m.id}>
              <RowButton align="top" onPress={() => onOpen(m.id)}>
                <span className="pr-map-row">
                  <strong>{m.title}</strong>
                  <small className="pr-map-meta">
                    <span>{W.nodes(m.nodes)}</span>
                    <span>{W.updated(whenText(m.updated))}</span>
                  </small>
                </span>
              </RowButton>
            </li>
          ))}
        </ul>
      )}
      {list && list.maps.length === 0 && (
        <section className="pr-start pr-map-empty">
          <h2>{W.emptyTitle}</h2>
          <p>{W.emptyBody}</p>
        </section>
      )}
      <CreateMapDialog
        bridge={bridge}
        sites={sites}
        open={creating}
        onClose={() => onCreating(false)}
        onCreated={onCreated ?? onOpen}
      />
    </section>
  );
}
