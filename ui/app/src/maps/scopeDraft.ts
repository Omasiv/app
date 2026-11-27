import type { MapScope } from "@pressroom/bridge";

/** A map's scope as the scope form holds it: sites picked, tags as typed. */
export interface ScopeDraft {
  siteIds: string[];
  /** The collections picked per site; empty or missing means every collection. */
  collections: Record<string, string[]>;
  notes: boolean;
  saved: boolean;
  /** Comma-separated, as typed. */
  tags: string;
}

export const EMPTY_DRAFT: ScopeDraft = {
  siteIds: [],
  collections: {},
  notes: false,
  saved: false,
  tags: "",
};

/** The form's view of a saved scope. */
export function draftOf(scope: MapScope): ScopeDraft {
  return {
    siteIds: scope.sites.map((s) => s.siteId),
    collections: Object.fromEntries(scope.sites.map((s) => [s.siteId, s.collections])),
    notes: scope.library.notes,
    saved: scope.library.saved,
    tags: scope.tags.join(", "),
  };
}

/** The scope the form describes. Seeds are not part of the form; the caller keeps them. */
export function scopeOf(draft: ScopeDraft, seeds: string[]): MapScope {
  return {
    sites: draft.siteIds.map((siteId) => ({
      siteId,
      collections: draft.collections[siteId] ?? [],
    })),
    library: { notes: draft.notes, saved: draft.saved },
    tags: draft.tags
      .split(",")
      .map((t) => t.trim())
      .filter(Boolean),
    seeds,
  };
}

/** The tags in a comma-separated draft. */
export const tagsOf = (tags: string): string[] =>
  tags
    .split(",")
    .map((t) => t.trim())
    .filter(Boolean);

/** A scope in a line: "2 sites, Notes, 3 tags"; empty when it covers nothing. */
export function scopeLine(draft: ScopeDraft): string {
  const parts: string[] = [];
  const n = draft.siteIds.length;
  if (n) parts.push(n === 1 ? "1 site" : `${n} sites`);
  if (draft.notes) parts.push("Notes");
  if (draft.saved) parts.push("Saved items");
  const t = tagsOf(draft.tags).length;
  if (t) parts.push(t === 1 ? "1 tag" : `${t} tags`);
  return parts.join(", ");
}

/** What the form says discovery will scan: "Scans 2 sites, Notes, 3 tags". */
export function scopeSummary(draft: ScopeDraft): string {
  const line = scopeLine(draft);
  return line ? `Scans ${line}` : "Scans nothing yet";
}

/** Adds the value to a list when absent, removes it when present. */
export const toggle = (list: string[], value: string): string[] =>
  list.includes(value) ? list.filter((x) => x !== value) : [...list, value];
