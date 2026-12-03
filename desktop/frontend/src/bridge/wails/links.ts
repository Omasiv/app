import { Events } from "@wailsio/runtime";
import {
  EntryRef as BoundEntryRef,
  LinkFix as BoundLinkFix,
  Service,
  type Link as BoundLink,
} from "../../../bindings/github.com/omasiv/app/core/api";
import type { Bridge, HealthIssue, Link } from "@omasiv/bridge";
import { toDraftRef, toRef } from "./shared";

// Site health and links: the health check, link checks (including the external pass), fixes and
// the headings and links of one entry.

const toLink = (l: BoundLink): Link => ({
  ref: toRef(l.ref),
  title: l.title,
  line: l.line,
  bodyLine: l.bodyLine,
  col: l.col,
  text: l.text,
  url: l.url,
  kind: l.kind as Link["kind"],
  status: l.status as Link["status"],
  detail: l.detail,
  ...(l.to ? { to: l.to } : {}),
  ...(l.target ? { target: toRef(l.target) } : {}),
  ...(l.ignored ? { ignored: true } : {}),
  ...(l.stale ? { stale: true } : {}),
});

export const linksBridge = {
  checkHealth: async (siteId) => {
    const r = await Service.CheckHealth(siteId);
    return {
      issues: (r.issues ?? []).map((i) => ({
        check: i.check as HealthIssue["check"],
        title: i.title,
        detail: i.detail,
        ...(i.ref ? { ref: toRef(i.ref) } : {}),
        ...(i.file ? { file: i.file } : {}),
        ...(i.draft ? { draft: toDraftRef(i.draft) } : {}),
        ...(i.size ? { size: i.size } : {}),
        ...(i.overLimit ? { overLimit: true } : {}),
        ...(i.usedBy?.length ? { usedBy: i.usedBy.map(toRef), usedByCount: i.usedByCount } : {}),
      })),
      entries: r.entries,
      checkedAt: String(r.checkedAt),
      rev: r.rev,
      truncated: r.truncated,
      skipped: r.skipped,
    };
  },
  checkLinks: async (siteId) => {
    const r = await Service.CheckLinks(siteId);
    return {
      links: (r.links ?? []).map(toLink),
      total: r.total,
      unchecked: [...(r.unchecked ?? [])],
      uncheckedExternal: r.uncheckedExternal,
      checkedAt: String(r.checkedAt),
      ...(r.externalAt ? { externalAt: String(r.externalAt) } : {}),
      rev: r.rev,
      truncated: r.truncated,
    };
  },
  startExternalCheck: (siteId) => Service.StartExternalCheck(siteId),
  externalCheckStatus: async (siteId) => {
    const s = await Service.ExternalCheckStatus(siteId);
    return { running: s.running, done: s.done, total: s.total, cancelled: s.cancelled };
  },
  cancelExternalCheck: (siteId) => Service.CancelExternalCheck(siteId),
  // The core announces each change to a site's external pass; the event carries only the site.
  onExternalCheckChanged: (siteId, callback) =>
    Events.On("external-check-changed", (event) => {
      if (event.data === siteId) callback();
    }),
  ignoreLink: (siteId, url, ignore) => Service.IgnoreLink(siteId, url, ignore),
  recheckLink: async (siteId, url) => toLink(await Service.RecheckLink(siteId, url)),
  fixLink: async (siteId, fix) => {
    const r = await Service.FixLink(
      siteId,
      new BoundLinkFix({
        ref: fix.ref,
        bodyLine: fix.bodyLine,
        col: fix.col,
        old: fix.old,
        new: fix.new ?? "",
        to: fix.to ? new BoundEntryRef(fix.to) : null,
      }),
    );
    return { draft: toDraftRef(r.draft), changed: r.changed };
  },
  waybackCopy: (url) => Service.WaybackCopy(url),
  entryLinks: async (siteId, ref) => {
    const r = await Service.EntryLinks(siteId, new BoundEntryRef(ref));
    return { outgoing: (r.outgoing ?? []).map(toLink), incoming: (r.incoming ?? []).map(toLink) };
  },
  entryHeadings: async (siteId, ref) => [
    ...((await Service.EntryHeadings(siteId, new BoundEntryRef(ref))) ?? []),
  ],
} satisfies Partial<Bridge>;
