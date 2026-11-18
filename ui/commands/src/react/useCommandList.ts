import { useSyncExternalStore } from "react";
import type { Command, Registry } from "../registry";
import { useCommandContext } from "./CommandProvider";

/** The commands in effect, for the palette; re-renders on any change to the registry. */
export function useCommandList(): Command[] {
  const { registry } = useCommandContext("useCommandList");
  return useSyncExternalStore(registry.subscribe, () => snapshot(registry));
}

// useSyncExternalStore needs the same array until the registry changes.
const cache = new WeakMap<Registry, { version: number; list: Command[] }>();
function snapshot(registry: Registry): Command[] {
  const hit = cache.get(registry);
  if (hit && hit.version === registry.version()) return hit.list;
  const list = registry.list();
  cache.set(registry, { version: registry.version(), list });
  return list;
}
