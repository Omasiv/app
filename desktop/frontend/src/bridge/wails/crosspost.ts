import {
  EntryRef as BoundEntryRef,
  PostTemplateInput as BoundPostTemplateInput,
  Service,
} from "../../../bindings/github.com/omasiv/app/core/api";
import type { Bridge, CrossDest } from "@omasiv/bridge";
import { toBulkPlan } from "./outbox";
import { toBoundDraft } from "./shared";

// Cross-posting: where an entry goes (its destinations), previews, the post template and the
// bulk plan. The queue that sends the posts is in outbox.ts.

type BoundCrossDest = Awaited<ReturnType<typeof Service.GetEntryCrosspost>>["destinations"][number];

function toCrossDest(d: BoundCrossDest): CrossDest {
  return {
    id: d.id,
    name: d.name,
    mode: d.mode === "auto" || d.mode === "explicit" ? d.mode : ("off" as const),
    state:
      d.state === "posted" || d.state === "ready" || d.state === "signedout"
        ? d.state
        : ("off" as const),
    skipped: d.skipped,
    willAuto: d.willAuto,
    ...(d.liveOnPush ? { liveOnPush: true } : {}),
    ...(d.post ? { post: { url: d.post.url } } : {}),
    ...(d.linkUnsaved ? { linkUnsaved: true } : {}),
    ...(d.queued ? { queued: d.queued, queuedReason: d.queuedReason } : {}),
  };
}

export const crosspostBridge = {
  unlinkCrosspost: async (siteId, ref, dest) => {
    await Service.UnlinkCrosspost(siteId, new BoundEntryRef(ref), dest);
  },
  getEntryCrosspost: async (siteId, ref) => {
    const r = await Service.GetEntryCrosspost(siteId, new BoundEntryRef(ref));
    return {
      key: r.key,
      destinations: (r.destinations ?? []).map(toCrossDest),
    };
  },
  planCrosspost: async (siteId, refs, dests) =>
    toBulkPlan(
      await Service.PlanCrosspost(
        siteId,
        refs.map((r) => new BoundEntryRef(r)),
        dests ?? [],
      ),
    ),
  listCrosspostStatus: async (siteId, collection) => {
    const r = await Service.ListCrosspostStatus(siteId, collection);
    const out: Record<string, CrossDest[]> = {};
    for (const [path, list] of Object.entries(r ?? {})) out[path] = (list ?? []).map(toCrossDest);
    return out;
  },
  previewCrosspost: async (siteId, draft) =>
    (await Service.PreviewCrosspost(siteId, toBoundDraft(draft))).map((p) => ({
      dest: p.dest,
      name: p.name,
      mode: p.mode === "auto" ? ("auto" as const) : ("explicit" as const),
      text: p.text,
      count: p.count,
      limit: p.limit,
      warnings: p.warnings ?? [],
      ...(p.blocked === "signedout" ? { blocked: "signedout" as const } : {}),
      skipped: p.skipped,
      ...(p.whole ? { whole: true } : {}),
      ...(p.images ? { images: p.images } : {}),
    })),
  countCrosspostText: async (dest, text) => {
    const c = await Service.CountCrosspostText(dest, text);
    return { count: c.count, limit: c.limit, over: c.over };
  },
  previewPostTemplate: async (siteId, input) => {
    const p = await Service.PreviewPostTemplate(siteId, new BoundPostTemplateInput(input));
    return { text: p.text, count: p.count, limit: p.limit, hasEntry: p.hasEntry, entry: p.entry };
  },
} satisfies Partial<Bridge>;
