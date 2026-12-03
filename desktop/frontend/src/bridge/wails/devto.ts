import {
  DevtoSettingsInput as BoundDevtoInput,
  EntryRef as BoundEntryRef,
  Service,
  type DevtoIdentity as BoundDevto,
  type DevtoSiteStatus as BoundDevtoStatus,
} from "../../../bindings/github.com/omasiv/app/core/api";
import type { Devto as BoundDevtoSettings } from "../../../bindings/github.com/omasiv/app/core/schema";
import type { Bridge, DevtoIdentity, DevtoSettings, DevtoSiteStatus } from "@omasiv/bridge";
import { toPostMode } from "./shared";

// dev.to: the account key, the site's settings, and each entry's article.

const toDevto = (x: BoundDevto): DevtoIdentity => ({
  id: x.id,
  username: x.username,
  label: x.label,
  createdAt: String(x.createdAt),
  ...(x.signedOut ? { signedOut: true } : {}),
});
const toDevtoSettings = (d: BoundDevtoSettings): DevtoSettings => ({
  ...(d.account ? { account: d.account } : {}),
  url: d.url,
  key: d.key,
  collections: Object.fromEntries(
    Object.entries(d.collections ?? {}).map(([k, c]) => [
      k,
      {
        post: toPostMode(c?.post),
        url: c?.url ?? "",
        publish: !!c?.publish,
        tags: !!c?.tags,
        cover: !!c?.cover,
      },
    ]),
  ),
});
const toDevtoStatus = (s: BoundDevtoStatus): DevtoSiteStatus => ({
  on: s.on,
  ...(s.settings ? { settings: toDevtoSettings(s.settings) } : {}),
  suggestion: toDevtoSettings(s.suggestion),
  ...(s.identity ? { identity: toDevto(s.identity) } : {}),
  identities: (s.identities ?? []).map(toDevto),
  ...(s.problem ? { problem: s.problem } : {}),
});

export const devtoBridge = {
  listDevto: async () => ((await Service.ListDevto()) ?? []).map(toDevto),
  addDevto: async (key, name) => toDevto(await Service.AddDevto(key, name ?? "")),
  removeDevto: (id) => Service.RemoveDevto(id),
  getDevtoSettings: async (siteId) => toDevtoStatus(await Service.GetDevtoSettings(siteId)),
  saveDevtoSettings: async (siteId, input) =>
    toDevtoStatus(
      await Service.SaveDevtoSettings(
        siteId,
        BoundDevtoInput.createFrom({
          ...input,
          key: input.key ?? "",
          account: input.account ?? "",
        }),
      ),
    ),
  disableDevto: (siteId) => Service.DisableDevto(siteId),
  previewDevtoArticle: async (siteId, ref) => {
    const r = await Service.PreviewDevtoArticle(siteId, new BoundEntryRef(ref));
    return {
      title: r.title,
      markdown: r.markdown,
      canonicalUrl: r.canonicalUrl,
      tags: r.tags ?? [],
      ...(r.cover ? { cover: r.cover } : {}),
      publish: r.publish,
      warnings: r.warnings ?? [],
    };
  },
  postEntryToDevto: async (siteId, ref) => {
    const r = await Service.PostEntryToDevto(siteId, new BoundEntryRef(ref));
    return { url: r.url, id: r.id };
  },
} satisfies Partial<Bridge>;
