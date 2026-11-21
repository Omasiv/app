import { errorText, type Bridge, type EntrySummary } from "@pressroom/bridge";

export type BulkAction =
  | { kind: "tag"; field: string; value: string }
  | {
      kind: "set";
      field: string;
      value: string;
      /** The field's type, to write numbers and booleans as such. */ type?: string;
    }
  | { kind: "move"; collection: string }
  /** Skip (or un-skip) a cross-post destination for each entry, as a draft each. */
  | { kind: "crossskip"; dest: string; skip: boolean }
  | { kind: "delete" };

export interface BulkOutcome {
  path: string;
  title: string;
  result: "done" | "skipped" | "failed";
  detail?: string;
}

/** The value as the field stores it; throws a sentence for text that does not fit. */
function coerce(value: string, type?: string): unknown {
  if (type === "number") {
    const n = Number(value);
    if (value.trim() === "" || Number.isNaN(n)) throw new Error(`"${value}" is not a number`);
    return n;
  }
  if (type === "boolean") {
    if (!/^(true|false)$/i.test(value.trim())) throw new Error(`"${value}" is not true or false`);
    return value.trim().toLowerCase() === "true";
  }
  return value;
}

/**
 * Does `action` on each row, one at a time and in order, with the single-entry
 * calls (each entry stays its own draft; nothing is atomic). A row that cannot
 * take the action is skipped with a reason; an error fails that row only.
 */
export async function runBulk(
  bridge: Bridge,
  siteId: string,
  rows: EntrySummary[],
  action: BulkAction,
  onProgress: (done: number, total: number) => void,
): Promise<BulkOutcome[]> {
  const out: BulkOutcome[] = [];
  for (const row of rows) {
    const o: BulkOutcome = { path: row.ref.path, title: row.title, result: "done" };
    try {
      await one(bridge, siteId, row, action, o);
    } catch (e) {
      o.result = "failed";
      o.detail = errorText(e);
    }
    out.push(o);
    onProgress(out.length, rows.length);
  }
  return out;
}

async function one(
  bridge: Bridge,
  siteId: string,
  row: EntrySummary,
  action: BulkAction,
  o: BulkOutcome,
): Promise<void> {
  const skip = (why: string) => {
    o.result = "skipped";
    o.detail = why;
  };
  if (row.pending) return skip("waiting on a delete or move");
  if (action.kind === "move" && action.collection === row.ref.collection)
    return skip("already in that collection");
  const e = await bridge.getEntry(siteId, row.ref);
  if (e.readOnly) return skip("read-only");
  switch (action.kind) {
    case "tag": {
      const cur = e.fields[action.field] ?? undefined; // an empty YAML list reads back as null
      if (cur !== undefined && !Array.isArray(cur)) return skip(`${action.field} is not a list`);
      const list = (cur as unknown[] | undefined) ?? [];
      if (list.map(String).includes(action.value)) return skip("already had it");
      await bridge.saveDraft(siteId, {
        ref: e.ref,
        base: e.base,
        fields: { [action.field]: [...list, action.value] },
      });
      return;
    }
    case "set":
      await bridge.saveDraft(siteId, {
        ref: e.ref,
        base: e.base,
        fields: { [action.field]: coerce(action.value, action.type) },
      });
      return;
    case "crossskip": {
      const cur = e.fields.crosspost;
      const next: Record<string, unknown> =
        typeof cur === "object" && cur !== null ? { ...(cur as Record<string, unknown>) } : {};
      if (action.skip === (next[action.dest] === false)) return skip("already that way");
      if (action.skip) next[action.dest] = false;
      else delete next[action.dest];
      const has = Object.keys(next).length > 0;
      await bridge.saveDraft(siteId, {
        ref: e.ref,
        base: e.base,
        fields: has ? { crosspost: next } : {},
        delete: has ? [] : ["crosspost"],
      });
      return;
    }
    case "move":
      await bridge.renameEntry(siteId, e.ref, e.base, {
        collection: action.collection,
        slug: row.slug,
      });
      return;
    case "delete":
      await bridge.deleteEntry(siteId, e.ref, e.base);
  }
}
