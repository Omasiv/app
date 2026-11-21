import { describe, expect, it } from "vitest";
import type { ActivityItem, SiteStats } from "@pressroom/bridge";
import { attention, groupActivity, groupSites, lastActive } from "../../src/home/homeModel";

const site = (
  id: string,
  over: { conflicts?: number; issues?: number; failed?: boolean; none?: boolean } = {},
): SiteStats => ({
  site: { id, name: id, repoUrl: `https://github.com/me/${id}.git` } as SiteStats["site"],
  overview: over.none
    ? null
    : {
        rev: "r",
        draftCount: 3,
        conflictCount: over.conflicts ?? 0,
        health: { rev: "r", checkedAt: "", issues: over.issues ?? 0, truncated: false, skipped: 0 },
        deploy: over.failed ? { checkedAt: "", status: { state: "failure" } as never } : null,
      },
});
const ev = (id: string, kind: string, at: string, siteId = "a"): ActivityItem => ({
  id,
  kind,
  at,
  siteId,
});

describe("attention", () => {
  it("red for a conflict or failed deploy, amber for health, none for drafts", () => {
    expect(attention(site("a", { conflicts: 1 }))).toBe("red");
    expect(attention(site("a", { failed: true }))).toBe("red");
    expect(attention(site("a", { issues: 2 }))).toBe("amber");
    expect(attention(site("a"))).toBe("none");
    expect(attention(site("a", { none: true }))).toBe("none");
  });
});

describe("groupSites", () => {
  const stats = [
    site("zed"),
    site("amy", { issues: 1 }),
    site("bob", { conflicts: 1 }),
    site("cat"),
  ];
  const last = new Map([
    ["cat", "2026-11-20T10:00:00Z"],
    ["zed", "2026-11-19T10:00:00Z"],
  ]);
  const names = (g: ReturnType<typeof groupSites>) =>
    g.map((x) => `${x.id}:${x.items.map((s) => s.site.id).join(",")}`);

  it("puts pinned first, then needs attention (red before amber), then the rest", () => {
    expect(
      names(groupSites(stats, { pins: new Set(["zed"]), sort: "attention", query: "", last })),
    ).toEqual(["pinned:zed", "attention:bob,amy", "other:cat"]);
  });
  it("sorts within groups by recent activity or name, and hides empty groups", () => {
    expect(names(groupSites(stats, { pins: new Set(), sort: "recent", query: "", last }))[1]).toBe(
      "other:cat,zed",
    );
    expect(
      groupSites([site("a")], { pins: new Set(), sort: "name", query: "", last }).map((g) => g.id),
    ).toEqual(["other"]);
  });
  it("a filter matches name or repo and replaces the groups with one Matching group", () => {
    expect(
      names(groupSites(stats, { pins: new Set(["zed"]), sort: "name", query: "A", last })),
    ).toEqual(["match:amy,cat"]);
    expect(groupSites(stats, { pins: new Set(), sort: "name", query: "nope", last })).toEqual([]);
  });
});

describe("activity", () => {
  const now = new Date("2026-11-20T12:00:00Z");
  it("finds when each site last had activity", () => {
    expect(
      lastActive([
        ev("1", "save", "2026-11-19T10:00:00Z"),
        ev("2", "save", "2026-11-20T10:00:00Z"),
        ev("3", "save", "2026-11-18T10:00:00Z", "b"),
      ]).get("a"),
    ).toBe("2026-11-20T10:00:00Z");
  });
  it("groups by day, filters by type and site, and collapses runs of syncs", () => {
    const items = [
      ev("1", "sync", "2026-11-20T09:00:00Z", "a"),
      ev("2", "sync", "2026-11-20T09:01:00Z", "b"),
      ev("3", "sync", "2026-11-20T09:02:00Z", "c"),
      ev("4", "publish", "2026-11-20T08:00:00Z"),
      ev("5", "sync", "2026-11-20T07:00:00Z"),
      ev("6", "save", "2026-11-18T08:00:00Z"),
    ];
    const g = groupActivity(items, { type: "all", siteId: "", days: 7, now });
    expect(g.days.map((d) => d.rows.length)).toEqual([3, 1]);
    const first = g.days[0]!.rows[0]!;
    expect("collapsed" in first && first.collapsed.length).toBe(3);
    expect(
      groupActivity(items, { type: "publish", siteId: "", days: 7, now }).days[0]!.rows,
    ).toHaveLength(1);
    expect(
      groupActivity(items, { type: "all", siteId: "b", days: 7, now }).days[0]!.rows,
    ).toHaveLength(1);
  });
  it("shows a limited number of days and says there are more", () => {
    const items = [
      ev("1", "save", "2026-11-20T09:00:00Z"),
      ev("2", "save", "2026-11-18T09:00:00Z"),
      ev("3", "save", "2026-11-10T09:00:00Z"),
    ];
    const g = groupActivity(items, { type: "all", siteId: "", days: 2, now });
    expect(g.days).toHaveLength(2);
    expect(g.more).toBe(true);
    expect(groupActivity(items, { type: "all", siteId: "", days: 9, now }).more).toBe(false);
  });
});
