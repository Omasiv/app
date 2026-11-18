import type { Command, ContextHandle } from "./types";

export interface Registry {
  /** Registers a context; contexts added later win. */
  add(commands: Command[]): ContextHandle;
  /** The commands in effect: one per id (newest context), enabled only, in registration order. */
  list(): Command[];
  /** The command a shortcut runs: the newest enabled one with these keys. */
  forKeys(keys: string): Command | undefined;
  /** Every shortcut in use. */
  allKeys(): string[];
  subscribe(fn: () => void): () => void;
}

const on = (c: Command) => c.enabled !== false;

export function createRegistry(): Registry {
  // Contexts in mount order; a Map keeps insertion order.
  const contexts = new Map<number, Command[]>();
  const listeners = new Set<() => void>();
  let next = 0;
  const notify = () => listeners.forEach((fn) => fn());
  const newestFirst = () => [...contexts.values()].reverse();

  return {
    add(commands) {
      const key = next++;
      contexts.set(key, commands);
      notify();
      return {
        update(cs) {
          if (!contexts.has(key)) return;
          contexts.set(key, cs);
          notify();
        },
        remove() {
          if (contexts.delete(key)) notify();
        },
      };
    },
    list() {
      const winner = new Map<string, Command>();
      for (const cs of newestFirst()) for (const c of cs) if (!winner.has(c.id)) winner.set(c.id, c);
      const out: Command[] = [];
      const seen = new Set<string>();
      for (const cs of contexts.values())
        for (const c of cs) {
          if (seen.has(c.id)) continue;
          seen.add(c.id);
          const w = winner.get(c.id)!;
          if (on(w)) out.push(w);
        }
      return out;
    },
    forKeys(keys) {
      for (const cs of newestFirst()) for (const c of cs) if (c.keys === keys && on(c)) return c;
      return undefined;
    },
    allKeys() {
      const ks = new Set<string>();
      for (const cs of contexts.values()) for (const c of cs) if (c.keys) ks.add(c.keys);
      return [...ks];
    },
    subscribe(fn) {
      listeners.add(fn);
      return () => void listeners.delete(fn);
    },
  };
}
