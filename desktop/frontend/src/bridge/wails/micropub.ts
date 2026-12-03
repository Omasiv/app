import {
  EntryRef as BoundEntryRef,
  MicropubPostInput as BoundMicropubPostInput,
  MicropubSettingsInput as BoundMicropubInput,
  Service,
  type MicropubIdentity as BoundMicropub,
  type MicropubSiteStatus as BoundMicropubStatus,
} from "../../../bindings/github.com/omasiv/app/core/api";
import type { Micropub as BoundMicropubSettings } from "../../../bindings/github.com/omasiv/app/core/schema";
import type {
  Bridge,
  MicropubIdentity,
  MicropubSettings,
  MicropubSiteStatus,
} from "@omasiv/bridge";
import { toPostImage, toPostMode } from "./shared";

// Micropub: endpoints (IndieWeb-style posting), the site's settings, and each entry's post.

const toMicropub = (x: BoundMicropub): MicropubIdentity => ({
  id: x.id,
  endpoint: x.endpoint,
  label: x.label,
  createdAt: String(x.createdAt),
  ...(x.signedOut ? { signedOut: true } : {}),
});
const toMicropubSettings = (m: BoundMicropubSettings): MicropubSettings => ({
  endpoint: m.endpoint,
  url: m.url,
  key: m.key,
  collections: Object.fromEntries(
    Object.entries(m.collections ?? {}).map(([k, c]) => [
      k,
      {
        post: toPostMode(c?.post),
        url: c?.url ?? "",
        template: c?.template ?? "",
        title: !!c?.title,
        tags: !!c?.tags,
      },
    ]),
  ),
});
const toMicropubStatus = (s: BoundMicropubStatus): MicropubSiteStatus => ({
  on: s.on,
  ...(s.settings ? { settings: toMicropubSettings(s.settings) } : {}),
  suggestion: toMicropubSettings(s.suggestion),
  ...(s.identity ? { identity: toMicropub(s.identity) } : {}),
  ...(s.problem ? { problem: s.problem } : {}),
});

export const micropubBridge = {
  listMicropub: async () => ((await Service.ListMicropub()) ?? []).map(toMicropub),
  addMicropub: async (endpoint, token) => toMicropub(await Service.AddMicropub(endpoint, token)),
  removeMicropub: (id) => Service.RemoveMicropub(id),
  getMicropubSettings: async (siteId) =>
    toMicropubStatus(await Service.GetMicropubSettings(siteId)),
  saveMicropubSettings: async (siteId, input) =>
    toMicropubStatus(
      await Service.SaveMicropubSettings(
        siteId,
        BoundMicropubInput.createFrom({ ...input, key: input.key ?? "" }),
      ),
    ),
  disableMicropub: (siteId) => Service.DisableMicropub(siteId),
  previewMicropubPost: async (siteId, ref) => {
    const r = await Service.PreviewMicropubPost(siteId, new BoundEntryRef(ref));
    return {
      text: r.text,
      link: r.link,
      title: r.title,
      name: r.name,
      tags: r.tags ?? [],
      limit: r.limit,
      ...(r.images?.length ? { images: r.images.map(toPostImage) } : {}),
    };
  },
  postEntryToMicropub: async (siteId, ref, input) => {
    const r = await Service.PostEntryToMicropub(
      siteId,
      new BoundEntryRef(ref),
      new BoundMicropubPostInput(input),
    );
    return { url: r.url };
  },
} satisfies Partial<Bridge>;
