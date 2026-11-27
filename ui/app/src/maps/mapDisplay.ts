import { useCallback, useState } from "react";

/** How a map is drawn and laid out, kept on this device (not in the map's files). */
export interface MapDisplay {
  /** A multiple of the base node size. */
  nodeSize: number;
  /** Label text size, in map units. */
  textSize: number;
  /** Link thickness, in map units. */
  linkWidth: number;
  /** How far linked nodes settle apart (a layout force). */
  linkDistance: number;
  /** A multiple of the push between nodes (a layout force). */
  repel: number;
  /** The pull toward the middle (a layout force). */
  centre: number;
  /** Labels are hidden while the canvas is zoomed out below this. */
  hideLabelsBelow: number;
  showLabels: boolean;
  showArrows: boolean;
  showTags: boolean;
  /** The minimap: shown for big maps unless chosen ("auto"), or always ("on") or never ("off"). */
  minimap: "auto" | "on" | "off";
  /** A soft shape behind each group of linked nodes. */
  tintClusters: boolean;
}

/** A map with more nodes than this opens with its minimap showing. */
export const MINIMAP_AUTO_NODES = 60;

/** Whether the minimap shows for a map of this many nodes. */
export function minimapVisible(setting: MapDisplay["minimap"], nodeCount: number): boolean {
  return setting === "auto" ? nodeCount > MINIMAP_AUTO_NODES : setting === "on";
}

export const MAP_DISPLAY_DEFAULTS: MapDisplay = {
  nodeSize: 1.6,
  textSize: 14,
  linkWidth: 1.8,
  linkDistance: 200,
  repel: 1,
  centre: 0.3,
  // Labels are decluttered, not hidden, when zoomed out; this only switches them off below a zoom.
  hideLabelsBelow: 0,
  showLabels: true,
  showArrows: true,
  showTags: true,
  minimap: "auto",
  tintClusters: false,
};

type Numeric = {
  [K in keyof MapDisplay]: MapDisplay[K] extends number ? K : never;
}[keyof MapDisplay];

/** The slider range of each number. */
export const MAP_DISPLAY_RANGE: Record<Numeric, { min: number; max: number; step: number }> = {
  nodeSize: { min: 0.6, max: 3, step: 0.1 },
  textSize: { min: 8, max: 28, step: 1 },
  linkWidth: { min: 0.5, max: 6, step: 0.1 },
  linkDistance: { min: 60, max: 500, step: 10 },
  repel: { min: 0, max: 3, step: 0.1 },
  centre: { min: 0, max: 1, step: 0.05 },
  hideLabelsBelow: { min: 0, max: 1, step: 0.05 },
};

// v2: the old default hid every label when zoomed out; settings saved under it are dropped.
const KEY = "pr-map-display-v2";

/** Keeps a stored value only when it has the right type, and numbers inside their range. */
function clean(stored: unknown): MapDisplay {
  const out: MapDisplay = { ...MAP_DISPLAY_DEFAULTS };
  if (!stored || typeof stored !== "object") return out;
  const s = stored as Record<string, unknown>;
  for (const k of Object.keys(MAP_DISPLAY_RANGE) as Numeric[]) {
    const v = s[k];
    const r = MAP_DISPLAY_RANGE[k];
    if (typeof v === "number" && Number.isFinite(v)) out[k] = Math.min(r.max, Math.max(r.min, v));
  }
  for (const k of ["showLabels", "showArrows", "showTags", "tintClusters"] as const) {
    if (typeof s[k] === "boolean") out[k] = s[k];
  }
  if (s.minimap === "auto" || s.minimap === "on" || s.minimap === "off") out.minimap = s.minimap;
  return out;
}

function load(): MapDisplay {
  try {
    return clean(JSON.parse(localStorage.getItem(KEY) ?? "null"));
  } catch {
    return { ...MAP_DISPLAY_DEFAULTS };
  }
}

/** The display settings, saved on this device as they change. */
export function useMapDisplay(): [MapDisplay, (p: Partial<MapDisplay>) => void, () => void] {
  const [display, setDisplay] = useState(load);
  const write = (next: MapDisplay) => {
    try {
      localStorage.setItem(KEY, JSON.stringify(next));
    } catch {
      /* kept for this session only */
    }
  };
  const set = useCallback((p: Partial<MapDisplay>) => {
    setDisplay((cur) => {
      const next = clean({ ...cur, ...p });
      write(next);
      return next;
    });
  }, []);
  const reset = useCallback(() => {
    const next = { ...MAP_DISPLAY_DEFAULTS };
    write(next);
    setDisplay(next);
  }, []);
  return [display, set, reset];
}
