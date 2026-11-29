// Per-device Home choices: pinned sites, layout and sort. A convenience only; Home works without them.
import type { SortKey } from "./homeModel";

const read = <T>(key: string, fallback: T): T => {
  try {
    const v = localStorage.getItem(key);
    return v === null ? fallback : (JSON.parse(v) as T);
  } catch {
    return fallback;
  }
};
const write = (key: string, value: unknown) => {
  try {
    localStorage.setItem(key, JSON.stringify(value));
  } catch {
    // Not remembered.
  }
};

export const loadPins = (): string[] => read<string[]>("omasiv.home.pins", []);
export const savePins = (ids: string[]) => write("omasiv.home.pins", ids);
/** null = never chosen: the count decides. */
export const loadView = (): "grid" | "list" | null =>
  read<"grid" | "list" | null>("omasiv.home.view", null);
export const saveView = (v: "grid" | "list") => write("omasiv.home.view", v);
export const loadSort = (): SortKey => read<SortKey>("omasiv.home.sort", "attention");
export const saveSort = (s: SortKey) => write("omasiv.home.sort", s);
