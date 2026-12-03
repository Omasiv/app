import {
  EntryRef as BoundEntryRef,
  Service,
  type PreviewStatus as BoundPreviewStatus,
} from "../../../bindings/github.com/omasiv/app/core/api";
import type { Bridge, PreviewLimit, PreviewState, PreviewStatus } from "@omasiv/bridge";
import { toBoundEdit } from "./shared";

// The site's local preview: its status, start and stop, and the page for one entry.

const toPreview = (p: BoundPreviewStatus): PreviewStatus => ({
  state: p.state as PreviewState,
  ...(p.generator ? { generator: p.generator } : {}),
  ...(p.url ? { url: p.url } : {}),
  ...(p.message ? { message: p.message } : {}),
  ...(p.log ? { log: p.log } : {}),
  needs: (p.needs ?? []).map((n) => ({
    name: n.name,
    ...(n.program ? { program: n.program } : {}),
    ...(n.path ? { path: n.path } : {}),
    command: n.command,
    url: n.url,
  })),
  limits: (p.limits ?? []).map((l) => ({
    kind: l.kind as PreviewLimit["kind"],
    text: l.text,
    fetchable: l.fetchable,
    ...(l.count ? { count: l.count } : {}),
    ...(l.paths?.length ? { paths: [...l.paths] } : {}),
  })),
});

export const previewBridge = {
  previewStatus: async (siteId) => toPreview(await Service.PreviewStatus(siteId)),
  startPreview: (siteId) => Service.StartPreview(siteId),
  stopPreview: (siteId) => Service.StopPreview(siteId),
  restartPreview: (siteId) => Service.RestartPreview(siteId),
  updatePreview: (siteId, edit) => Service.UpdatePreview(siteId, toBoundEdit(edit)),
  previewPage: async (siteId, ref) => {
    const r = await Service.PreviewPage(siteId, new BoundEntryRef(ref));
    return { url: r.url, ...(r.note ? { note: r.note } : {}) };
  },
  getCompleteSite: async (siteId) => toPreview(await Service.GetCompleteSite(siteId)),
} satisfies Partial<Bridge>;
