import { noFilters, type Filters, type SortKey } from "./query";

export interface ListMemory {
  filters: Filters;
  sort: SortKey;
  /** Reversed: newest or last first. */
  desc?: boolean;
}

const memory = new Map<string, ListMemory>();

/**
 * The filters and sort last used on a collection, kept while the app is open. Before any, the list
 * opens in `opening`: the order its view sets.
 */
export const recallList = (
  key: string,
  opening: { sort: SortKey; desc: boolean } = { sort: "title", desc: false },
): ListMemory => memory.get(key) ?? { filters: noFilters, ...opening };
export const rememberList = (key: string, m: ListMemory) => void memory.set(key, m);
/** For tests. */
export const resetListMemory = () => memory.clear();
