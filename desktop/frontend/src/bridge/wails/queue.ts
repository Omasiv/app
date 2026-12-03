import { Events } from "@wailsio/runtime";
import { Service } from "../../../bindings/github.com/omasiv/app/core/api";
import type { Bridge, QueueItem } from "@omasiv/bridge";
import { toSite } from "./sites";
import { toRef } from "./shared";

// The write queue: work waiting for the host (offline or signed out), held publish-branch commits,
// and the drafts that need a decision.

export const queueBridge = {
  listQueue: async (siteId) => {
    const q = await Service.ListQueue(siteId);
    return {
      offline: q.offline,
      needsSignIn: q.needsSignIn,
      ...(q.error ? { error: q.error } : {}),
      items: (q.items ?? []).map((i): QueueItem => ({
        id: i.id,
        kind: i.kind as QueueItem["kind"],
        draft: i.draft,
        entry: toRef(i.entry),
        title: i.title,
        state: i.state as QueueItem["state"],
        ...(i.reason ? { reason: i.reason } : {}),
        since: String(i.since),
      })),
    };
  },
  queueCount: (siteId) => Service.QueueCount(siteId),
  listHeld: async (siteId) =>
    (await Service.ListHeld(siteId)).map((h) => ({
      rev: h.rev,
      message: h.message,
      paths: [...(h.paths ?? [])],
      labels: [...(h.labels ?? [])],
      at: String(h.at),
      quiet: h.quiet,
      ...(h.blocked?.length ? { blocked: [...h.blocked] } : {}),
    })),
  pushHeld: async (siteId) => {
    const r = await Service.PushHeld(siteId);
    return { rev: r.rev, pushed: r.pushed };
  },
  discardHeld: (siteId, rev) => Service.DiscardHeld(siteId, rev),
  resolveHeld: (siteId, rev, keep) => Service.ResolveHeld(siteId, rev, keep),
  // The core announces each move of a site's waiting changes; the event carries only the site.
  onHeldChanged: (siteId, callback) =>
    Events.On("held-changed", (event) => {
      if (event.data === siteId) callback();
    }),
  discardQueued: (siteId, id) => Service.DiscardQueued(siteId, id),
  retryQueued: async (siteId, id) => {
    const r = await Service.RetryQueued(siteId, id);
    return {
      site: toSite(r.site),
      mainRev: r.mainRev,
      published: [...(r.published ?? [])],
      pushed: [...(r.pushed ?? [])],
      blocked: (r.blocked ?? []).map((b) => ({ draft: b.draft, message: b.message })),
    };
  },
} satisfies Partial<Bridge>;
