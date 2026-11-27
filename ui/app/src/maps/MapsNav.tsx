import { NavIcon, NavItem, NavSection } from "@pressroom/components";
import type { Bridge, MapSummary } from "@pressroom/bridge";
import { useEffect, useState } from "react";
import type { Screen } from "../shell/nav";
import { MAP_WORDS as W } from "./words";

export interface MapsNavProps {
  bridge: Bridge;
  /** The map open now, highlighted; none on the list. */
  mapId?: string;
  onGo(screen: Screen): void;
  compact: boolean;
}

/** The Library sidebar on the Maps tab: every map, the open one highlighted, and New map. */
export function MapsNav({ bridge, mapId, onGo, compact }: MapsNavProps) {
  const [maps, setMaps] = useState<MapSummary[]>([]);
  const [error, setError] = useState("");
  // Read again when the open map changes: a map made or opened since is in the list.
  useEffect(() => {
    let live = true;
    bridge.listMaps().then(
      (list) => {
        if (!live) return;
        setMaps(list.maps);
        setError("");
      },
      () => live && setError(W.listFailed),
    );
    return () => {
      live = false;
    };
  }, [bridge, mapId]);
  return (
    <NavSection title={compact ? undefined : W.title}>
      <NavItem
        label={W.newMap}
        icon={<NavIcon name="pen" />}
        compact={compact}
        selected={false}
        onPress={() => onGo({ kind: "library-maps", create: true })}
      />
      {maps.map((m) => (
        <NavItem
          key={m.id}
          label={m.title}
          icon={<NavIcon name="overview" />}
          count={m.nodes || undefined}
          compact={compact}
          selected={m.id === mapId}
          onPress={() => onGo({ kind: "library-map", mapId: m.id })}
        />
      ))}
      {error && !compact && <span className="pr-sub-plain">{error}</span>}
      {!maps.length && !error && !compact && <span className="pr-sub-plain">{W.noMaps}</span>}
    </NavSection>
  );
}
