/** How a subscription is fetched. */
export type SubscriptionKind = "feed" | "bluesky" | "standard-site";

/** One subscription, with what this device knows about it. */
export interface Subscription {
  id: string;
  kind: SubscriptionKind;
  url: string;
  title: string;
  siteUrl: string;
  /** "" = no folder. */
  folder: string;
  unread: number;
  /** "" = never fetched. */
  lastFetch: string;
  /** Why the last fetch failed; "" = it worked. */
  error: string;
  /** The HTTP status of that failure, 0 when there was none. */
  errorStatus: number;
}

/** A feed that can be followed, as discoverFeeds found it. */
export interface FeedCandidate {
  kind: SubscriptionKind;
  url: string;
  title: string;
}

export interface SubscribeInput {
  kind: SubscriptionKind;
  url: string;
  title?: string;
  folder?: string;
}

/** A post in a list: no body. */
export interface FeedItem {
  id: string;
  sourceId: string;
  sourceTitle: string;
  title: string;
  url: string;
  author: string;
  published: string;
  summary: string;
  read: boolean;
}

/** A post with its body as Markdown. */
export interface FeedItemDetail extends FeedItem {
  content: string;
}

/** Everything, one subscription or one folder; newest first. */
export interface FeedItemQuery {
  sourceId?: string;
  folder?: string;
  unreadOnly?: boolean;
  /** 0 or missing = 200. */
  limit?: number;
}

export interface FeedRefresh {
  sourceId: string;
  added: number;
  /** "" = it worked. */
  error: string;
}
