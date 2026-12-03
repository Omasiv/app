import {
  FeedEdit as BoundFeedEdit,
  SEOEdit as BoundSEOEdit,
  Service,
  type FeedStatus as BoundFeedStatus,
  type SEOStatus as BoundSEOStatus,
} from "../../../bindings/github.com/omasiv/app/core/api";
import type { Part as BoundSEOPart } from "../../../bindings/github.com/omasiv/app/core/feed";
import type {
  Bridge,
  FeedKind,
  FeedStatus,
  SEOPart,
  SEOPartState,
  SEOStatus,
} from "@omasiv/bridge";
import { toField } from "./schema";

// The site's own SEO (sitemap, robots, social tags) and its generated feed. Reader feeds are in feed.ts.

const toPart = (p: BoundSEOPart): SEOPart => ({
  state: p.state as SEOPartState,
  how: p.how,
  can: p.can,
  ...(p.path ? { path: p.path } : {}),
  ...(p.files?.length ? { files: [...p.files] } : {}),
  ...(p.notes?.length ? { notes: [...p.notes] } : {}),
});

const toSeo = (s: BoundSEOStatus): SEOStatus => ({
  generator: s.generator,
  sitemap: toPart(s.sitemap),
  robots: toPart(s.robots),
  social: toPart(s.social),
  siteUrl: s.siteUrl,
  key: s.key,
  fields: (s.fields ?? []).map((f) => ({
    collection: f.collection,
    missing: (f.missing ?? []).map(toField),
  })),
  recommended: (s.recommended ?? []).map(toField),
});

const toFeed = (f: BoundFeedStatus): FeedStatus => ({
  generator: f.generator,
  kind: f.kind as FeedKind,
  how: f.how,
  feedPath: f.feedPath,
  files: [...(f.files ?? [])],
  settings: {
    enabled: f.settings.enabled,
    title: f.settings.title,
    description: f.settings.description,
    limit: f.settings.limit,
    fullContent: f.settings.fullContent,
    siteUrl: f.settings.siteUrl,
    collections: (f.settings.collections ?? []).map((c) => ({
      name: c.name,
      ...(c.path ? { path: c.path } : {}),
      ...(c.url ? { url: c.url } : {}),
      ...(c.date ? { date: c.date } : {}),
    })),
  },
  can: { ...f.can },
  read: { ...f.read },
  ...(f.preview ? { preview: f.preview, previewFile: f.previewFile } : {}),
  ...(f.fixed?.length ? { fixed: [...f.fixed] } : {}),
  ...(f.notes?.length ? { notes: [...f.notes] } : {}),
});

export const seoBridge = {
  getSeo: async (siteId) => toSeo(await Service.GetSEO(siteId)),
  saveSeo: async (siteId, seen, change) =>
    toSeo(await Service.SaveSEO(siteId, BoundSEOEdit.createFrom({ seen, change: { ...change } }))),
  getFeed: async (siteId) => toFeed(await Service.GetFeed(siteId)),
  saveFeed: async (siteId, seen, settings) =>
    toFeed(await Service.SaveFeed(siteId, BoundFeedEdit.createFrom({ seen, settings }))),
  checkFeedLive: async (siteId) => {
    const r = await Service.CheckFeedLive(siteId);
    return { ok: r.ok, url: r.url, detail: r.detail };
  },
} satisfies Partial<Bridge>;
