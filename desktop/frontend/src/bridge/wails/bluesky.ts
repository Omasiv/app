import {
  BlueskySettingsInput as BoundBlueskyInput,
  EntryRef as BoundEntryRef,
  Service,
  type BlueskySiteStatus as BoundBlueskyStatus,
} from "../../../bindings/github.com/omasiv/app/core/api";
import type { Bluesky as BoundBlueskySettings } from "../../../bindings/github.com/omasiv/app/core/schema";
import type { Bridge, BlueskySettings, BlueskySiteStatus } from "@omasiv/bridge";
import { toAtproto } from "./atproto";
import { toPostImage, toPostMode } from "./shared";

// Bluesky posting: the site's settings, each entry's post, and the preview before posting.

const toBlueskySettings = (b: BoundBlueskySettings): BlueskySettings => ({
  did: b.did,
  url: b.url,
  key: b.key,
  collections: Object.fromEntries(
    Object.entries(b.collections ?? {}).map(([k, c]) => [
      k,
      {
        post: toPostMode(c?.post),
        url: c?.url ?? "",
        template: c?.template ?? "",
        linkCard: !!c?.linkCard,
      },
    ]),
  ),
});
const toBlueskyStatus = (s: BoundBlueskyStatus): BlueskySiteStatus => ({
  on: s.on,
  ...(s.settings ? { settings: toBlueskySettings(s.settings) } : {}),
  suggestion: toBlueskySettings(s.suggestion),
  ...(s.identity ? { identity: toAtproto(s.identity) } : {}),
  ...(s.problem ? { problem: s.problem } : {}),
});

export const blueskyBridge = {
  getBlueskySettings: async (siteId) => toBlueskyStatus(await Service.GetBlueskySettings(siteId)),
  saveBlueskySettings: async (siteId, input) =>
    toBlueskyStatus(
      await Service.SaveBlueskySettings(
        siteId,
        BoundBlueskyInput.createFrom({ ...input, key: input.key ?? "" }),
      ),
    ),
  disableBluesky: (siteId) => Service.DisableBluesky(siteId),
  getEntryBluesky: async (siteId, ref) => {
    const r = await Service.GetEntryBluesky(siteId, new BoundEntryRef(ref));
    return {
      state:
        r.state === "posted" || r.state === "ready" || r.state === "signedout" ? r.state : "off",
      ...(r.post ? { post: { uri: r.post.uri, cid: r.post.cid, url: r.post.url } } : {}),
      ...(r.key ? { key: r.key } : {}),
    };
  },
  previewBlueskyPost: async (siteId, ref) => {
    const p = await Service.PreviewBlueskyPost(siteId, new BoundEntryRef(ref));
    return {
      text: p.text,
      link: p.link,
      title: p.title,
      description: p.description,
      limit: p.limit,
      ...(p.image ? { image: p.image } : {}),
      ...(p.images?.length ? { images: p.images.map(toPostImage) } : {}),
    };
  },
  postToBluesky: async (siteId, ref, post) => {
    const p = await Service.PostToBluesky(siteId, new BoundEntryRef(ref), {
      ...post,
      images: !!post.images,
    });
    return { uri: p.uri, cid: p.cid, url: p.url };
  },
} satisfies Partial<Bridge>;
