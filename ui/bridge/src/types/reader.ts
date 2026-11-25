import type { AtprotoIdentity } from "./atproto";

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
  /** When its newest stored post was published; "" = none stored. */
  lastPost: string;
  options: FeedOptions;
}

/** A subscription's own settings, shared by every device. */
export interface FeedOptions {
  /** Refreshing everything skips it. */
  paused: boolean;
  /** Least minutes between fetches when refreshing everything; 0 = every refresh. */
  everyMinutes: number;
  /** Open its posts as the page's readable copy. */
  readable: boolean;
}

/** Posts hidden everywhere in the Reader. Words are whole words, any case; domains include their subdomains. */
export interface ReaderFilters {
  words: string[];
  domains: string[];
  /** Hide Hacker News stories below this score; 0 = none hidden. */
  minHNPoints: number;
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
  /** How many of the newest posts to keep on first follow; omitted = 20. */
  limit?: number;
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
  /** For reading time. */
  words: number;
  /** A Hacker News story's score; 0 = not one. */
  points: number;
  /** The audio or video file a podcast episode carries; absent = none. */
  enclosure?: FeedEnclosure;
  /** The first picture in the post, for a thumbnail in lists; "" = none. */
  image: string;
  /** The discussion page of a post that links elsewhere; "" = none. */
  comments: string;
  /** The post's categories. */
  tags: string[];
  /** A link post's score and comment count when the feed says; 0 = unknown. */
  votes: number;
  replies: number;
}

/** A post's playable file; the app plays it from its address and saves nothing. */
export interface FeedEnclosure {
  url: string;
  /** "audio/mpeg", "video/mp4"…: always audio/* or video/*. */
  type: string;
  /** File size in bytes; 0 = unknown. */
  bytes: number;
  /** Running time; 0 = unknown. */
  seconds: number;
  /** Cover art address; "" = none. */
  image: string;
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

/** A curated list in Explore, before it is opened. */
export interface ExploreSource {
  id: string;
  title: string;
  description: string;
  /** Lists are shown under their group, e.g. "Topics". */
  group: string;
  license: string;
}

/** One feed in a curated list. */
export interface ExploreFeed {
  id: string;
  kind: SubscriptionKind;
  url: string;
  title: string;
  siteUrl: string;
  /** The list's own grouping; "" = none. */
  category: string;
  followed: boolean;
}

/** An opened list. `stale`: the network failed and `fetchedAt` is an older copy. */
export interface ExploreList {
  source: ExploreSource;
  feeds: ExploreFeed[];
  fetchedAt: string;
  stale: boolean;
}

/** A Standard.site publication that opted in to discovery. */
export interface ExplorePublication {
  id: string;
  name: string;
  description: string;
  siteUrl: string;
  /** What to follow: at://<did>/site.standard.publication/<rkey>. */
  address: string;
  followed: boolean;
}

/** One page of the directory; `next` is "" at the end. */
export interface ExplorePage {
  publications: ExplorePublication[];
  next: string;
}

/** What the Reader shows for one post's reactions (Bluesky and Standard.site posts only). */
export interface ReactionState {
  /** The post can be liked and replied to. When not, `reason` says why. */
  available: boolean;
  reason: string;
  /** This device liked it. */
  liked: boolean;
  /** At least one signed-in atproto account may write likes. */
  canReact: boolean;
  /** The signed-in atproto accounts. */
  identities: AtprotoIdentity[];
}

/** A posted comment. */
export interface ReplyResult {
  uri: string;
  /** Opens it on bsky.app. */
  url: string;
}

/** One Hacker News comment and its replies. text is HN's HTML. */
export interface HNComment {
  id: number;
  author: string;
  text: string;
  /** RFC 3339. */
  at: string;
  /** Deleted or flagged: no author or text, but its replies stay. */
  removed?: boolean;
  replies: HNComment[];
}

/** A Hacker News story and its discussion. url is "" for a text post (Ask HN). */
export interface HNThread {
  id: number;
  title: string;
  url: string;
  author: string;
  points: number;
  /** Every comment, as HN counts them. */
  comments: number;
  at: string;
  /** A text post's body, HTML. */
  text: string;
  /** The discussion on news.ycombinator.com. */
  link: string;
  /** Longer than the app keeps: the rest is on HN. */
  trimmed?: boolean;
  replies: HNComment[];
}

/** A web page's main content as Markdown, for reading in the app (many sites refuse to be framed). */
export interface ReadableArticle {
  /** After redirects. */
  url: string;
  title: string;
  byline: string;
  site: string;
  markdown: string;
}
