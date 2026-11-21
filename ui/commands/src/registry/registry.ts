import type { Command, ContextHandle } from "./types";

export interface Registry {
  /** Registers a context. Higher rank wins; without one, contexts added later win. */
  add(commands: Command[], rank?: number): ContextHandle;
  /** A rank above every one handed out so far (useCommands takes it at first render, parents before children). */
  nextRank(): number;
  /** Changes on every add, update or remove. */
  version(): number;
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
  // Each context's commands and rank; a Map keeps insertion order for equal ranks.
  const contexts = new Map<number, { rank: number; commands: Command[] }>();
  const listeners = new Set<() => void>();
  let next = 0;
  let ranks = 0;
  let ver = 0;
  const notify = () => {
    ver++;
    listeners.forEach((fn) => fn());
  };
  const ordered = () =>
    [...contexts.values()].sort((a, b) => a.rank - b.rank).map((c) => c.commands);
  const newestFirst = () => ordered().reverse();

  return {
    add(commands, rank) {
      const key = next++;
      contexts.set(key, { rank: rank ?? ranks++, commands });
      notify();
      return {
        update(cs) {
          const c = contexts.get(key);
          if (!c) return;
          c.commands = cs;
          notify();
        },
        remove() {
          if (contexts.delete(key)) notify();
        },
      };
    },
    list() {
      const winner = new Map<string, Command>();
      for (const cs of newestFirst())
        for (const c of cs) if (!winner.has(c.id)) winner.set(c.id, c);
      const out: Command[] = [];
      const seen = new Set<string>();
      for (const cs of ordered())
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
      for (const { commands } of contexts.values())
        for (const c of commands) if (c.keys) ks.add(c.keys);
      return [...ks];
    },
    nextRank() {
      return ranks++;
    },
    version() {
      return ver;
    },
    subscribe(fn) {
      listeners.add(fn);
      return () => void listeners.delete(fn);
    },
  };
}
