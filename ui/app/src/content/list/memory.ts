import { noFilters, type Filters, type SortKey } from "./query";
import type { EntryView } from "./ViewToggle";

export interface ListMemory {
  filters: Filters;
  sort: SortKey;
  view?: EntryView;
}

const memory = new Map<string, ListMemory>();

/** The filters and sort last used on a collection, kept while the app is open. */
export const recallList = (key: string): ListMemory =>
  memory.get(key) ?? { filters: noFilters, sort: "date" };
export const rememberList = (key: string, m: ListMemory) => void memory.set(key, m);
/** For tests. */
export const resetListMemory = () => memory.clear();
