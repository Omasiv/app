import { Service } from "../../../bindings/github.com/omasiv/app/core/api";
import type { Bridge } from "@omasiv/bridge";

// Reader cleanup: the plans for failing, moved, duplicate and stale feeds, and applying them.

/** A Go time as RFC 3339; Go's zero time ("0001-01-01...") becomes "". */
function goTime(t: unknown): string {
  const s = String(t ?? "");
  return s.startsWith("0001-01-01") ? "" : s;
}

export const cleanupBridge = {
  listCleanupPlans: async () =>
    ((await Service.ListCleanupPlans()) ?? []).map((p) => ({
      id: p.id,
      createdAt: goTime(p.createdAt),
      entries: p.entries,
    })),
  getCleanupPlan: async (id) => {
    const p = await Service.GetCleanupPlan(id);
    return {
      id: p.id,
      createdAt: goTime(p.createdAt),
      entries: (p.entries ?? []).map((e) => ({
        sourceId: e.sourceID,
        title: e.title,
        url: e.url,
        action: e.action as "remove" | "replace_address",
        reason: e.reason,
        newAddress: e.newAddress,
        keep: e.keep,
        review: e.review,
        problem: e.problem,
        evidence: (e.evidence ?? []).map((v) => ({
          kind: v.kind as "failing" | "moved" | "duplicate" | "stale",
          failingSince: goTime(v.failingSince),
          failures: v.failures,
          status: v.status,
          error: v.error,
          movedTo: v.movedTo,
          newestPost: goTime(v.newestPost),
          duplicateOf: v.duplicateOf ?? [],
        })),
      })),
    };
  },
  applyCleanupPlan: async (id, sourceIds) => {
    const r = await Service.ApplyCleanupPlan(id, sourceIds);
    return {
      removed: r.removed,
      replaced: r.replaced,
      skipped: (r.skipped ?? []).map((k) => ({
        sourceId: k.sourceID,
        title: k.title,
        reason: k.reason,
      })),
    };
  },
  discardCleanupPlan: (id) => Service.DiscardCleanupPlan(id),
} satisfies Partial<Bridge>;
