import {
  EntryRef as BoundEntryRef,
  Service,
  type AtprotoIdentity as BoundAtproto,
  type AtprotoSiteStatus as BoundAtprotoStatus,
} from "../../../bindings/github.com/omasiv/app/core/api";
import type { Atproto as BoundAtprotoSettings } from "../../../bindings/github.com/omasiv/app/core/schema";
import type {
  AtprotoIdentity,
  AtprotoSettings,
  AtprotoSiteStatus,
  AtprotoState,
  Bridge,
} from "@omasiv/bridge";
import { toOutcome } from "./shared";

// AT Protocol (Bluesky's network): accounts and sign-in, the site's settings, and each entry's
// record. Bluesky posting and its preview are in bluesky.ts.

export const toAtproto = (x: BoundAtproto): AtprotoIdentity => ({
  id: x.id,
  handle: x.handle,
  did: x.did,
  pds: x.pds,
  createdAt: String(x.createdAt),
  canReact: x.canReact,
});

const toAtprotoSettings = (a: BoundAtprotoSettings): AtprotoSettings => ({
  did: a.did,
  publication: a.publication,
  url: a.url,
  key: a.key,
  wellKnown: a.wellKnown,
  collections: Object.fromEntries(
    Object.entries(a.collections ?? {}).map(([k, c]) => [
      k,
      { publish: c?.publish === "explicit" ? "explicit" : "all", url: c?.url ?? "" },
    ]),
  ),
});
const toAtprotoStatus = (s: BoundAtprotoStatus): AtprotoSiteStatus => ({
  ...(s.settings ? { settings: toAtprotoSettings(s.settings) } : {}),
  suggestion: toAtprotoSettings(s.suggestion),
  ...(s.identityId ? { identityId: s.identityId, handle: s.handle ?? "" } : {}),
  ...(s.name ? { name: s.name } : {}),
  ...(s.description ? { description: s.description } : {}),
  ...(s.error ? { error: s.error } : {}),
});

export const atprotoBridge = {
  atprotoStatus: async (siteId) => toAtprotoStatus(await Service.AtprotoStatus(siteId)),
  enableAtproto: async (siteId, input) =>
    toAtprotoStatus(await Service.EnableAtproto(siteId, input)),
  updateAtproto: async (siteId, input) =>
    toAtprotoStatus(await Service.UpdateAtproto(siteId, input)),
  disableAtproto: (siteId) => Service.DisableAtproto(siteId),
  checkAtprotoLive: async (siteId) => {
    const r = await Service.CheckAtprotoLive(siteId);
    return { ok: r.ok, url: r.url, detail: r.detail };
  },
  listAtproto: async () => ((await Service.ListAtproto()) ?? []).map(toAtproto),
  startAtprotoSignIn: async (handle) => {
    const r = await Service.StartAtprotoSignIn(handle);
    return { id: r.id, authUrl: r.authUrl };
  },
  waitAtprotoSignIn: async (id) => toAtproto(await Service.WaitAtprotoSignIn(id)),
  cancelAtprotoSignIn: (id) => Service.CancelAtprotoSignIn(id),
  removeAtproto: (id) => Service.RemoveAtproto(id),
  getEntryAtproto: async (siteId, ref, rev) => {
    const r = await Service.GetEntryAtproto(siteId, new BoundEntryRef(ref), rev ?? "");
    return {
      enabled: r.enabled,
      optedIn: r.optedIn,
      ...(r.key ? { key: r.key } : {}),
      ...(r.mode ? { mode: r.mode === "explicit" ? ("explicit" as const) : ("all" as const) } : {}),
      ...(r.uri ? { uri: r.uri } : {}),
      ...(r.state ? { state: r.state as AtprotoState } : {}),
      ...(r.handle ? { handle: r.handle } : {}),
    };
  },
  retryAtproto: async (siteId, ref) =>
    toOutcome(await Service.RetryAtproto(siteId, new BoundEntryRef(ref))),
} satisfies Partial<Bridge>;
