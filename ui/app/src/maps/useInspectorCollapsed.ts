import { useCallback, useState } from "react";

const KEY = "pr-map-inspector-collapsed-v1";

function load(): boolean {
  try {
    return localStorage.getItem(KEY) === "1";
  } catch {
    return false;
  }
}

/** Whether the map's side panel is folded away: a view setting kept on this device. */
export function useInspectorCollapsed(): [boolean, (collapsed: boolean) => void] {
  const [collapsed, setState] = useState(load);
  const set = useCallback((next: boolean) => {
    setState(next);
    try {
      if (next) localStorage.setItem(KEY, "1");
      else localStorage.removeItem(KEY);
    } catch {
      /* kept for this session only */
    }
  }, []);
  return [collapsed, set];
}
