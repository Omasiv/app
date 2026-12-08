import type { Collection, EntrySummary } from "@omasiv/bridge";

export type EntryState = "published" | "draft" | "new";

export interface Filters {
  /** Matches the title, the slug or the view's search fields, ignoring case. */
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

/** "date", "title", "state", or the name of a field a column shows. */
export type SortKey = string;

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
/**
 * The rows matching the filters, in sort order. `desc` reverses the order; it defaults to newest
 * first for the date. An entry with no value for the sort key goes last whichever way it runs.
 */
export function applyQuery(
  rows: EntrySummary[],
  f: Filters,
  sort: SortKey,
  desc = sort === "date",
  search: string[] = [],
): EntrySummary[] {
  const q = f.text.trim().toLowerCase();
  const wanted = f.fields.map((x) => [x.name, x.value.toLowerCase()] as const);
  const out = rows.filter((e) => {
    if (
      q &&
      !e.title.toLowerCase().includes(q) &&
      !e.slug.toLowerCase().includes(q) &&
      !search.some((n) => items(e.fields[n]).some((x) => x.toLowerCase().includes(q)))
    )
      return false;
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
  const sortValue = (e: EntrySummary): string | number | undefined => {
    if (sort === "title") return e.title.toLowerCase();
    if (sort === "state") return STATE_ORDER[entryState(e)];
    if (sort === "date") return e.date || undefined;
    return cellText(e.fields[sort]).toLowerCase() || undefined;
  };
  // Ties run newest first, then by title.
  const byDate = (a: EntrySummary, b: EntrySummary) =>
    a.date === b.date ? byTitle(a, b) : !a.date ? 1 : !b.date ? -1 : a.date < b.date ? 1 : -1;
  return out.sort((a, b) => {
    const va = sortValue(a);
    const vb = sortValue(b);
    if (va === undefined || vb === undefined) {
      return va === undefined && vb === undefined ? byDate(a, b) : va === undefined ? 1 : -1;
    }
    const c = va < vb ? -1 : va > vb ? 1 : 0;
    return (desc ? -c : c) || byDate(a, b);
  });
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

/**
 * The fields a collection's entry list shows, in order: exactly the ones ticked in its settings.
 * Until any is ticked, the settings show the default (the tags field), and so does the list.
 */
export const shownFields = (c: Collection): string[] => {
  if (c.view?.fields?.length) return c.view.fields;
  const tags = c.fields.find((f) => f.name === "tags") ?? c.fields.find((f) => f.type === "list");
  return tags ? [tags.name] : [];
};

/** The fields the search box matches besides the title and slug; none unless the view names some. */
export const searchFields = (c: Collection): string[] => c.view?.search ?? [];

/** Whether a column can be sorted by: any, unless the view names the ones a reader may use. */
export const sortableBy = (c: Collection, key: SortKey): boolean =>
  !c.view?.sort?.length || c.view.sort.includes(key);

/** The sort a list opens in: the view's default, else the title, A to Z. */
export const openingOrder = (c: Collection): { sort: SortKey; desc: boolean } => {
  const d = c.view?.default;
  if (!d?.sort) return { sort: "title", desc: false };
  return { sort: d.sort, desc: d.order === "desc" };
};

/**
 * The table's columns after the title and state: one for each shown field. The title field is
 * left out: the row's own title column already shows it, so ticking it adds nothing.
 */
export const listColumns = (c: Collection): string[] => shownFields(c).filter((n) => n !== "title");

/** The values of one field as text: a list's items, a yes for true, nothing for false or empty. */
const items = (v: unknown): string[] =>
  (Array.isArray(v) ? v : [v]).flatMap((x) =>
    x === true
      ? ["yes"]
      : x === undefined || x === null || x === false || x === ""
        ? []
        : [String(x)],
  );

/** A row cell's text: the field's values, comma-separated. */
export const cellText = (v: unknown): string => items(v).join(", ");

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
