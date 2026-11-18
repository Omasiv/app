import { useSyncExternalStore } from "react";
import type { Command } from "../registry";
import { useCommandContext } from "./CommandProvider";

/** The commands in effect, for the palette; re-renders as contexts come and go. */
export function useCommandList(): Command[] {
  const { registry } = useCommandContext("useCommandList");
  return useSyncExternalStore(registry.subscribe, () => snapshot(registry));
}

// useSyncExternalStore needs a stable snapshot between changes.
const cache = new WeakMap<object, { version: string; list: Command[] }>();
function snapshot(registry: { list(): Command[] }): Command[] {
  const list = registry.list();
  const version = list.map((c) => `${c.id}\u0000${c.title}\u0000${c.keys ?? ""}`).join("\u0001");
  const hit = cache.get(registry);
  if (hit && hit.version === version) return hit.list;
  cache.set(registry, { version, list });
  return list;
}
