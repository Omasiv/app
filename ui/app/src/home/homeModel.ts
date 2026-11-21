import type { ActivityItem, SiteStats } from "@pressroom/bridge";

export type Attention = "red" | "amber" | "none";
export type SortKey = "attention" | "recent" | "name";
export type ActivityType = "all" | "save" | "publish" | "sync";

/** Red blocks publishing (a conflict or a failed deploy); amber is health issues. Drafts never count. */
export function attention(s: SiteStats): Attention {
  const o = s.overview;
  if (!o) return "none";
  if (o.conflictCount > 0 || o.deploy?.status.state === "failure") return "red";
  if ((o.health?.issues ?? 0) > 0) return "amber";
  return "none";
}

const repoOf = (s: SiteStats) => s.site.repoUrl.replace(/^https?:\/\//, "").replace(/\.git$/, "");
export { repoOf };

/** When each site last had activity, newest first lookups. */
export function lastActive(items: ActivityItem[]): Map<string, string> {
  const out = new Map<string, string>();
  for (const it of items) {
    const have = out.get(it.siteId);
    if (!have || it.at > have) out.set(it.siteId, it.at);
  }
  return out;
}

export interface SiteGroup {
  id: string;
  title: string;
  items: SiteStats[];
}

const rank = { red: 0, amber: 1, none: 2 } as const;

/** Pinned › Needs attention › Other sites; a filter replaces them with one Matching group. */
export function groupSites(
  stats: SiteStats[],
  o: { pins: Set<string>; sort: SortKey; query: string; last: Map<string, string> },
): SiteGroup[] {
  const q = o.query.trim().toLowerCase();
  const order = (a: SiteStats, b: SiteStats) => {
    if (o.sort === "attention") {
      const d = rank[attention(a)] - rank[attention(b)];
      if (d) return d;
    }
    if (o.sort === "recent") {
      const d = (o.last.get(b.site.id) ?? "").localeCompare(o.last.get(a.site.id) ?? "");
      if (d) return d;
    }
    return a.site.name.localeCompare(b.site.name);
  };
  if (q) {
    const hit = stats
      .filter((s) => s.site.name.toLowerCase().includes(q) || repoOf(s).toLowerCase().includes(q))
      .sort(order);
    return hit.length ? [{ id: "match", title: "Matching", items: hit }] : [];
  }
  const sorted = [...stats].sort(order);
  const pinned = sorted.filter((s) => o.pins.has(s.site.id));
  const rest = sorted.filter((s) => !o.pins.has(s.site.id));
  const needs = rest.filter((s) => attention(s) !== "none");
  const other = rest.filter((s) => attention(s) === "none");
  return [
    { id: "pinned", title: "Pinned", items: pinned },
    { id: "attention", title: "Needs attention", items: needs },
    { id: "other", title: "Other sites", items: other },
  ].filter((g) => g.items.length > 0);
}

export interface ActivityRow {
  id: string;
  item: ActivityItem;
  kind: string;
}
export interface ActivityCollapsed {
  id: string;
  collapsed: ActivityItem[];
  kind: "sync-group";
}
export interface ActivityDay {
  id: string;
  label: string;
  rows: (ActivityRow | ActivityCollapsed)[];
}

const dayKey = (at: string) => at.slice(0, 10);
export function dayLabel(at: string, now: Date): string {
  const d = new Date(at);
  const same = (a: Date, b: Date) => a.toDateString() === b.toDateString();
  if (same(d, now)) return "Today";
  const y = new Date(now);
  y.setDate(y.getDate() - 1);
  if (same(d, y)) return "Yesterday";
  return d.toLocaleDateString(undefined, { weekday: "short", day: "numeric", month: "short" });
}

/** Newest first, grouped by day; runs of two or more syncs collapse into one row. Failures never collapse. */
export function groupActivity(
  items: ActivityItem[],
  o: { type: ActivityType; siteId: string; days: number; now: Date },
): { days: ActivityDay[]; more: boolean } {
  const kept = items
    .filter((i) => (o.type === "all" || i.kind === o.type) && (!o.siteId || i.siteId === o.siteId))
    .sort((a, b) => b.at.localeCompare(a.at));
  const keys = [...new Set(kept.map((i) => dayKey(new Date(i.at).toISOString())))];
  const shown = new Set(keys.slice(0, o.days));
  const days: ActivityDay[] = [];
  for (const it of kept) {
    const k = dayKey(new Date(it.at).toISOString());
    if (!shown.has(k)) continue;
    let day = days[days.length - 1];
    if (!day || day.id !== k) {
      day = { id: k, label: dayLabel(it.at, o.now), rows: [] };
      days.push(day);
    }
    const prev = day.rows[day.rows.length - 1];
    if (it.kind === "sync") {
      if (prev && "collapsed" in prev) {
        prev.collapsed.push(it);
        continue;
      }
      if (prev && prev.kind === "sync") {
        day.rows[day.rows.length - 1] = {
          id: `${prev.id}+`,
          kind: "sync-group",
          collapsed: [(prev as ActivityRow).item, it],
        };
        continue;
      }
    }
    day.rows.push({ id: it.id, item: it, kind: it.kind });
  }
  return { days, more: keys.length > o.days };
}
