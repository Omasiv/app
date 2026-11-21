import type { EntrySummary } from "@pressroom/bridge";

export type EntryState = "published" | "draft" | "new";

export interface Filters {
  /** Matches the title or slug, ignoring case. */
  text: string;
  /** Any of these states; empty = all. */
  states: EntryState[];
  /** Every one must match: a list field contains the value, a scalar field equals it (ignoring case). */
  fields: Array<{ name: string; value: string }>;
  /** Dates compare by their first 10 characters; an entry with no date never matches a range. */
  from?: string;
  to?: string;
}

export const noFilters: Filters = { text: "", states: [], fields: [] };

export type SortKey = "date" | "title" | "state";

export const entryState = (e: EntrySummary): EntryState =>
  e.draftOnly ? "new" : e.hasDraft ? "draft" : "published";

const STATE_ORDER: Record<EntryState, number> = { new: 0, draft: 1, published: 2 };
const text = (v: unknown) => String(v).toLowerCase();
const day = (d: string) => d.slice(0, 10);

const hasValue = (v: unknown, wanted: string): boolean =>
  Array.isArray(v)
    ? v.some((x) => text(x) === wanted)
    : v !== undefined && v !== null && text(v) === wanted;

/** The rows that match the filters, in the order asked for. The input is not changed. */
export function applyQuery(rows: EntrySummary[], f: Filters, sort: SortKey): EntrySummary[] {
  const q = f.text.trim().toLowerCase();
  const wanted = f.fields.map((x) => [x.name, x.value.toLowerCase()] as const);
  const out = rows.filter((e) => {
    if (q && !e.title.toLowerCase().includes(q) && !e.slug.toLowerCase().includes(q)) return false;
    if (f.states.length > 0 && !f.states.includes(entryState(e))) return false;
    if (!wanted.every(([name, v]) => hasValue(e.fields[name], v))) return false;
    if (f.from || f.to) {
      if (!e.date) return false;
      const d = day(e.date);
      if (f.from && d < f.from) return false;
      if (f.to && d > f.to) return false;
    }
    return true;
  });
  const byTitle = (a: EntrySummary, b: EntrySummary) =>
    a.title.toLowerCase().localeCompare(b.title.toLowerCase());
  // Newest first; an entry with no date sorts after every dated one.
  const byDate = (a: EntrySummary, b: EntrySummary) =>
    a.date === b.date ? byTitle(a, b) : !a.date ? 1 : !b.date ? -1 : a.date < b.date ? 1 : -1;
  return out.sort(
    sort === "title"
      ? byTitle
      : sort === "state"
        ? (a, b) => STATE_ORDER[entryState(a)] - STATE_ORDER[entryState(b)] || byDate(a, b)
        : byDate,
  );
}

/** The distinct values a field takes across the rows, most used first. */
export function fieldValues(rows: EntrySummary[], name: string): string[] {
  const counts = new Map<string, number>();
  for (const r of rows) {
    const v = r.fields[name];
    for (const x of Array.isArray(v) ? v : v === undefined || v === null ? [] : [v])
      counts.set(String(x), (counts.get(String(x)) ?? 0) + 1);
  }
  return [...counts].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0])).map(([k]) => k);
}

/** The tags shown for an entry: the `tags` field, else the first list field; at most three. */
export const entryTags = (e: EntrySummary): string[] => {
  const v = e.fields.tags ?? Object.values(e.fields).find(Array.isArray);
  return Array.isArray(v) ? [...new Set(v.map(String))].slice(0, 3) : [];
};

const DESCRIPTION_LIMIT = 160;

/** What to fix in a row before it goes out, in words: a description search results would cut, or none. */
export function entryWarning(e: EntrySummary, hasDescriptionField: boolean): string {
  const d = e.fields.description;
  if (typeof d === "string" && d.length > DESCRIPTION_LIMIT)
    return `Description is longer than ${DESCRIPTION_LIMIT} characters`;
  if (hasDescriptionField && (d === undefined || d === null || d === ""))
    return "Missing description";
  return "";
}

/** For each row, whether the rows above and below it are selected, so a run of them reads as one block. */
export function selectionRuns(
  paths: string[],
  selected: (path: string) => boolean,
): Array<"" | "only" | "top" | "mid" | "bot"> {
  return paths.map((p, i) => {
    if (!selected(p)) return "";
    const up = i > 0 && selected(paths[i - 1]);
    const down = i < paths.length - 1 && selected(paths[i + 1]);
    return up && down ? "mid" : down ? "top" : up ? "bot" : "only";
  });
}
