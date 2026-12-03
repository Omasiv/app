import {
  EntryRef as BoundEntryRef,
  OutboxItem as BoundOutboxItem,
  Service,
} from "../../../bindings/github.com/omasiv/app/core/api";
import { Events } from "@wailsio/runtime";
import type { Bridge, BulkPlan, OutboxJobState, OutboxState } from "@omasiv/bridge";

// The cross-post outbox: a durable, paced queue of posts, plus the catch-up plan that fills it.

function toOutbox(o: Awaited<ReturnType<typeof Service.GetOutbox>>): OutboxState {
  return {
    jobs: (o.jobs ?? []).map((j) => ({ ...j, state: j.state as OutboxJobState })),
    running: o.running,
    stopped: o.stopped,
    offline: o.offline,
    done: o.done,
    total: o.total,
    paceSeconds: o.paceSeconds,
  };
}

export function toBulkPlan(p: Awaited<ReturnType<typeof Service.PlanCrosspost>>): BulkPlan {
  return {
    send: (p.send ?? []).map((b) => ({ ...b, warnings: b.warnings ?? [] })),
    posted: p.posted,
    skipped: p.skipped,
    drafts: p.drafts,
    signedOut: p.signedOut,
    needEdit: p.needEdit,
    seconds: p.seconds,
  };
}

export const outboxBridge = {
  planCatchUp: async (siteId, dest) => toBulkPlan(await Service.PlanCatchUp(siteId, dest)),
  enqueueCrosspost: async (siteId, items) =>
    toOutbox(
      await Service.EnqueueCrosspost(
        siteId,
        items.map((i) => new BoundOutboxItem({ ...i, ref: new BoundEntryRef(i.ref) })),
      ),
    ),
  getOutbox: async (siteId) => toOutbox(await Service.GetOutbox(siteId)),
  stopOutbox: async (siteId) => toOutbox(await Service.StopOutbox(siteId)),
  resumeOutbox: async (siteId) => toOutbox(await Service.ResumeOutbox(siteId)),
  retryOutbox: async (siteId, ids) => toOutbox(await Service.RetryOutbox(siteId, ids ?? [])),
  clearOutbox: async (siteId) => toOutbox(await Service.ClearOutbox(siteId)),
  discardOutboxJob: async (siteId, id) => toOutbox(await Service.DiscardOutboxJob(siteId, id)),
  // The core announces each change to a site's Outbox; the event carries only the site.
  onOutboxChanged: (siteId, callback) =>
    Events.On("outbox-changed", (event) => {
      if (event.data === siteId) callback();
    }),
} satisfies Partial<Bridge>;
