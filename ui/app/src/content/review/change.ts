import type {
  Bridge,
  DraftChanges,
  DraftRef,
  Entry,
  FileChange,
  SiteSummary,
} from "@pressroom/bridge";
import type { CardKind } from "../ReviewCards";
import { diffFields, type FieldDiff } from "./fields";
import { diffLines, type LineOp } from "./lines";

/** What the review needs to know about one draft. */
export interface Loaded {
  entry: Entry;
  published: Entry | null;
  changes: DraftChanges;
  site: SiteSummary | null;
}

export const plural = (n: number, one: string, many = `${one}s`) => `${n} ${n === 1 ? one : many}`;
export const repoOf = (url: string) =>
  url.replace(/^[a-z+]+:\/\/[^/]+\//i, "").replace(/\.git$/, "");
const words = (s: string) => s.trim().split(/\s+/).filter(Boolean).length;

/** Reads the draft's entry, what it changes, the published version (none for a new entry) and the site. */
export async function loadChange(bridge: Bridge, siteId: string, draft: DraftRef): Promise<Loaded> {
  const [entry, changes, published, sites] = await Promise.all([
    bridge.getEntry(siteId, draft.entry),
    bridge.getDraftChanges(siteId, draft),
    bridge.getPublished(siteId, draft.entry).catch(() => null), // a new entry has no published version
    bridge.listSites().catch(() => [] as SiteSummary[]),
  ]);
  return { entry, changes, published, site: sites.find((s) => s.id === siteId) ?? null };
}

export interface ChangeView {
  entry: Entry;
  kind: CardKind;
  fields: FieldDiff[];
  lines: LineOp[];
  summary: string;
  others: FileChange[];
  warnings: string[];
}

/** The entry's diff and the other files it brings, ready to show. */
export function describeChange({ entry, published, changes }: Loaded): ChangeView {
  const kind: CardKind = entry.pending === "delete" ? "deleted" : published ? "changed" : "added";
  const fields =
    kind === "deleted" ? [] : diffFields(published?.fields ?? {}, entry.fields, entry.keys);
  const lines = kind === "deleted" ? [] : diffLines(published?.body ?? "", entry.body);
  const delta = kind === "deleted" ? 0 : words(entry.body) - words(published?.body ?? "");
  const summary = [
    delta !== 0 && `${delta > 0 ? "+" : "−"}${plural(Math.abs(delta), "word")}`,
    fields.length > 0 && plural(fields.length, "field"),
  ]
    .filter(Boolean)
    .join(" · ");
  const others = changes.files.filter((f) => f.path !== entry.ref.path);
  const warnings = [
    ...(entry.warnings ?? []),
    ...(changes.behind
      ? [
          "The published version changed since your draft began; publishing will ask you to choose a version.",
        ]
      : []),
  ];
  return { entry, kind, fields, lines, summary, others, warnings };
}
