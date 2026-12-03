import { Events } from "@wailsio/runtime";
import {
  FeedItemQuery as BoundFeedItemQuery,
  FeedItemRef as BoundFeedItemRef,
  FeedOptions as BoundFeedOptions,
  Service,
  SubscribeInput as BoundSubscribeInput,
  type AtprotoIdentity as BoundAtproto,
  type FeedItem as BoundFeedItem,
  type FeedSource as BoundFeedSource,
} from "../../../bindings/github.com/omasiv/app/core/api";
import type {
  Bridge,
  FeedItem,
  HNComment,
  HNThread,
  ReactionState,
  Subscription,
  SubscriptionKind,
} from "@omasiv/bridge";
import { toAtproto } from "./atproto";

// Feeds and the reader: subscriptions, explore, feed items, reactions on the Fediverse and
// Bluesky, and Hacker News threads.

const isZeroTime = (t: unknown) => !t || String(t).startsWith("0001-");

const toSubscription = (x: BoundFeedSource): Subscription => ({
  id: x.id,
  kind: x.kind as SubscriptionKind,
  url: x.url,
  title: x.title,
  siteUrl: x.siteURL,
  folder: x.folder,
  unread: x.unread,
  lastFetch: isZeroTime(x.lastFetch) ? "" : String(x.lastFetch),
  error: x.error,
  errorStatus: x.errorStatus,
  lastPost: isZeroTime(x.lastPost) ? "" : String(x.lastPost),
  options: {
    paused: !!x.options?.paused,
    everyMinutes: x.options?.everyMinutes ?? 0,
    readable: !!x.options?.readable,
  },
});

const toFeedItem = (x: BoundFeedItem): FeedItem => ({
  id: x.id,
  sourceId: x.sourceID,
  sourceTitle: x.sourceTitle,
  title: x.title,
  url: x.url,
  author: x.author,
  published: isZeroTime(x.published) ? "" : String(x.published),
  summary: x.summary,
  read: x.read,
  words: x.words ?? 0,
  points: x.points ?? 0,
  image: x.image ?? "",
  comments: x.comments ?? "",
  tags: x.tags ?? [],
  votes: x.votes ?? 0,
  replies: x.replies ?? 0,
  ...(x.enclosure
    ? {
        enclosure: {
          url: x.enclosure.url,
          type: x.enclosure.type,
          bytes: x.enclosure.bytes ?? 0,
          seconds: x.enclosure.seconds ?? 0,
          image: x.enclosure.image ?? "",
        },
      }
    : {}),
});

type BoundHNComment = {
  id: number;
  author: string;
  text: string;
  at: unknown;
  removed?: boolean;
  replies: BoundHNComment[] | null;
};
const toHNComment = (c: BoundHNComment): HNComment => ({
  id: c.id,
  author: c.author,
  text: c.text,
  at: String(c.at ?? ""),
  ...(c.removed ? { removed: true } : {}),
  replies: (c.replies ?? []).map(toHNComment),
});
const toHNThread = (t: {
  id: number;
  title: string;
  url: string;
  author: string;
  points: number;
  comments: number;
  at: unknown;
  text: string;
  link: string;
  trimmed?: boolean;
  replies: BoundHNComment[] | null;
}): HNThread => ({
  id: t.id,
  title: t.title,
  url: t.url,
  author: t.author,
  points: t.points,
  comments: t.comments,
  at: String(t.at ?? ""),
  text: t.text,
  link: t.link,
  ...(t.trimmed ? { trimmed: true } : {}),
  replies: (t.replies ?? []).map(toHNComment),
});

const toReactions = (r: {
  available: boolean;
  reason: string;
  liked: boolean;
  canReact: boolean;
  identities: BoundAtproto[] | null;
}): ReactionState => ({
  available: r.available,
  reason: r.reason,
  liked: r.liked,
  canReact: r.canReact,
  identities: (r.identities ?? []).map(toAtproto),
});

export const feedBridge = {
  listFeedSources: async () => ((await Service.ListFeedSources()) ?? []).map(toSubscription),
  getHNThread: async (id) => toHNThread(await Service.GetHNThread(id)),
  readArticle: async (url) => {
    const a = await Service.ReadArticle(url);
    return { url: a.url, title: a.title, byline: a.byline, site: a.site, markdown: a.markdown };
  },
  discoverFeeds: async (input) =>
    ((await Service.DiscoverFeeds(input)) ?? []).map((c) => ({
      kind: c.kind as SubscriptionKind,
      url: c.url,
      title: c.title,
    })),
  subscribe: async (input) =>
    toSubscription(
      await Service.Subscribe(
        new BoundSubscribeInput({
          kind: input.kind,
          url: input.url,
          title: input.title ?? "",
          folder: input.folder ?? "",
          limit: input.limit ?? 0,
        }),
      ),
    ),
  unsubscribe: (sourceId) => Service.Unsubscribe(sourceId),
  updateSubscription: (sourceId, title, folder) =>
    Service.UpdateSubscription(sourceId, title, folder),
  exportSubscriptions: () => Service.ExportSubscriptions(),
  importSubscriptions: (opml) => Service.ImportSubscriptions(opml),
  listExploreSources: async () =>
    ((await Service.ListExploreSources()) ?? []).map((x) => ({
      id: x.id,
      title: x.title,
      description: x.description,
      group: x.group,
      license: x.license,
    })),
  getExploreSource: async (id, refresh) => {
    const l = await Service.GetExploreSource(id, refresh ?? false);
    return {
      source: {
        id: l.source.id,
        title: l.source.title,
        description: l.source.description,
        group: l.source.group,
        license: l.source.license,
      },
      feeds: (l.feeds ?? []).map((f) => ({
        id: f.id,
        kind: f.kind as SubscriptionKind,
        url: f.url,
        title: f.title,
        siteUrl: f.siteURL,
        category: f.category,
        followed: f.followed,
      })),
      fetchedAt: String(l.fetchedAt),
      stale: l.stale,
    };
  },
  exploreDirectory: async (cursor) => {
    const p = await Service.ExploreDirectory(cursor ?? "");
    return {
      next: p.next,
      publications: (p.publications ?? []).map((x) => ({
        id: x.id,
        name: x.name,
        description: x.description,
        siteUrl: x.siteURL,
        address: x.address,
        followed: x.followed,
      })),
    };
  },
  followFeeds: (items, folder) =>
    Service.FollowFeeds(
      items.map(
        (i) =>
          new BoundSubscribeInput({
            kind: i.kind,
            url: i.url,
            title: i.title ?? "",
            folder: i.folder ?? "",
            limit: 0,
          }),
      ),
      folder,
    ),
  // The core's feed watcher: the cadence it checks on, and the event when a check brought news.
  setFeedCadence: (everyMs, auto) => Service.SetFeedCadence(everyMs, auto),
  onFeedsChanged: (callback) => Events.On("feeds-changed", () => callback()),
  refreshFeeds: async (sourceIds) =>
    ((await Service.RefreshFeeds(sourceIds ?? [])) ?? []).map((r) => ({
      sourceId: r.sourceID,
      added: r.added,
      error: r.error,
    })),
  listFeedItems: async (q) =>
    (
      (await Service.ListFeedItems(
        new BoundFeedItemQuery({
          sourceID: q?.sourceId ?? "",
          folder: q?.folder ?? "",
          unreadOnly: q?.unreadOnly ?? false,
          limit: q?.limit ?? 0,
        }),
      )) ?? []
    ).map(toFeedItem),
  getFeedItem: async (sourceId, itemId) => {
    const x = await Service.GetFeedItem(sourceId, itemId);
    return { ...toFeedItem(x), content: x.content };
  },
  markFeedItem: (sourceId, itemId, read) => Service.MarkFeedItem(sourceId, itemId, read),
  getReactions: async (sourceId, itemId) =>
    toReactions(await Service.GetReactions(sourceId, itemId)),
  likeFeedItem: async (sourceId, itemId, identityId, like) =>
    toReactions(await Service.LikeFeedItem(sourceId, itemId, identityId, like)),
  replyToFeedItem: async (sourceId, itemId, identityId, text) => {
    const r = await Service.ReplyToFeedItem(sourceId, itemId, identityId, text);
    return { uri: r.uri, url: r.url };
  },
  markFeedItems: (items, read) =>
    Service.MarkFeedItems(
      items.map((i) => new BoundFeedItemRef({ sourceID: i.sourceId, itemID: i.itemId })),
      read,
    ),
  markFeedsRead: (sourceId, folder) => Service.MarkFeedsRead(sourceId, folder),
  markFeedsReadBefore: (sourceId, folder, before) =>
    Service.MarkFeedsReadBefore(sourceId, folder, before),
  setFeedOptions: (sourceId, o) => Service.SetFeedOptions(sourceId, new BoundFeedOptions({ ...o })),
} satisfies Partial<Bridge>;
