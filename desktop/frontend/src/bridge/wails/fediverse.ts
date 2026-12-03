import {
  EntryRef as BoundEntryRef,
  FediversePostInput as BoundFediversePostInput,
  FediverseSettingsInput as BoundFediverseInput,
  Service,
  type EntryFediverse as BoundEntryFediverse,
  type FediverseIdentity as BoundFediverse,
  type FediverseSiteStatus as BoundFediverseStatus,
} from "../../../bindings/github.com/omasiv/app/core/api";
import type { Fediverse as BoundFediverseSettings } from "../../../bindings/github.com/omasiv/app/core/schema";
import type {
  Bridge,
  EntryFediverse,
  FediverseIdentity,
  FediverseSettings,
  FediverseSiteStatus,
} from "@omasiv/bridge";
import { toPostImage, toPostMode } from "./shared";

// Fediverse (Mastodon API): accounts and sign-in, the site's settings, and each entry's post.

const toFediverse = (x: BoundFediverse): FediverseIdentity => ({
  id: x.id,
  instance: x.instance,
  acct: x.acct,
  accountId: x.accountId,
  displayName: x.displayName,
  avatar: x.avatar,
  createdAt: String(x.createdAt),
  ...(x.signedOut ? { signedOut: true } : {}),
});
const toFediverseSettings = (f: BoundFediverseSettings): FediverseSettings => ({
  acct: f.acct,
  instance: f.instance,
  url: f.url,
  key: f.key,
  collections: Object.fromEntries(
    Object.entries(f.collections ?? {}).map(([k, c]) => [
      k,
      {
        post: toPostMode(c?.post),
        url: c?.url ?? "",
        template: c?.template ?? "",
        visibility: c?.visibility === "unlisted" ? "unlisted" : "public",
      },
    ]),
  ),
});
const toFediverseStatus = (s: BoundFediverseStatus): FediverseSiteStatus => ({
  on: s.on,
  ...(s.settings ? { settings: toFediverseSettings(s.settings) } : {}),
  suggestion: toFediverseSettings(s.suggestion),
  ...(s.identity ? { identity: toFediverse(s.identity) } : {}),
  ...(s.problem ? { problem: s.problem } : {}),
});
const toEntryFediverse = (r: BoundEntryFediverse): EntryFediverse => ({
  state: r.state as EntryFediverse["state"],
  ...(r.post ? { post: { url: r.post.url, id: r.post.id, instance: r.post.instance } } : {}),
  counts: { replies: r.counts.replies, favourites: r.counts.favourites, boosts: r.counts.boosts },
  replies: (r.replies ?? []).map((x) => ({
    id: x.id,
    url: x.url,
    authorAcct: x.authorAcct,
    authorName: x.authorName,
    avatar: x.avatar,
    html: x.html,
    at: String(x.at),
  })),
  ...(r.linkPending ? { linkPending: true } : {}),
  ...(r.elsewhere ? { elsewhere: true } : {}),
  ...(r.gone ? { gone: true } : {}),
  ...(r.error ? { error: r.error } : {}),
});

export const fediverseBridge = {
  listFediverse: async () => ((await Service.ListFediverse()) ?? []).map(toFediverse),
  startFediverseSignIn: async (instance) => {
    const r = await Service.StartFediverseSignIn(instance);
    return { id: r.id, authUrl: r.authUrl, needsCode: r.needsCode };
  },
  submitFediverseCode: (id, code) => Service.SubmitFediverseCode(id, code),
  waitFediverseSignIn: async (id) => toFediverse(await Service.WaitFediverseSignIn(id)),
  cancelFediverseSignIn: (id) => Service.CancelFediverseSignIn(id),
  removeFediverse: (id) => Service.RemoveFediverse(id),
  getFediverseSettings: async (siteId) =>
    toFediverseStatus(await Service.GetFediverseSettings(siteId)),
  saveFediverseSettings: async (siteId, input) =>
    toFediverseStatus(
      await Service.SaveFediverseSettings(
        siteId,
        BoundFediverseInput.createFrom({ ...input, key: input.key ?? "" }),
      ),
    ),
  disableFediverse: (siteId) => Service.DisableFediverse(siteId),
  previewFediversePost: async (siteId, ref) => {
    const r = await Service.PreviewFediversePost(siteId, new BoundEntryRef(ref));
    return {
      text: r.text,
      visibility: r.visibility === "unlisted" ? "unlisted" : "public",
      link: r.link,
      limit: r.limit,
      used: r.used,
      ...(r.images?.length ? { images: r.images.map(toPostImage) } : {}),
    };
  },
  postEntryToFediverse: async (siteId, ref, input) => {
    const r = await Service.PostEntryToFediverse(
      siteId,
      new BoundEntryRef(ref),
      new BoundFediversePostInput(input),
    );
    return { url: r.url, id: r.id, instance: r.instance };
  },
  getEntryFediverse: async (siteId, ref) =>
    toEntryFediverse(await Service.GetEntryFediverse(siteId, new BoundEntryRef(ref))),
} satisfies Partial<Bridge>;
